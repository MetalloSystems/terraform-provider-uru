// Package uru is the provider's client for the Uru HTTP API. It signs in as a
// service account with the client credentials grant and keeps its token fresh.
package uru

import (
	"bytes"
	"context"
	"crypto/tls"
	"crypto/x509"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"golang.org/x/oauth2"
	"golang.org/x/oauth2/clientcredentials"
)

// Client calls the API of one control plane as one service account.
type Client struct {
	endpoint    string
	http        *http.Client
	poll        time.Duration
	taskTimeout time.Duration
}

// Version is what GET /api/v1/version reports.
type Version struct {
	Version string `json:"version"`
	Build   int64  `json:"build"`
	Commit  string `json:"commit"`
}

// APIError is a response with a status other than 200. Message is the
// envelope's error, or the status text when the body has none.
type APIError struct {
	Call    string
	Status  int
	Message string
}

func (e *APIError) Error() string {
	return fmt.Sprintf("%s: %d: %s", e.Call, e.Status, e.Message)
}

// IsNotFound reports whether err is a 404 from the API.
func IsNotFound(err error) bool {
	var apiErr *APIError
	return errors.As(err, &apiErr) && apiErr.Status == http.StatusNotFound
}

// TaskTimeout bounds how long WaitTask waits for one task. Uru lets a node
// work on a datastore's disks for up to 31 minutes, and a task still running
// when this runs out leaves the resource tainted.
const TaskTimeout = 45 * time.Minute

// DefaultTimeout bounds each HTTP request when Config.Timeout is zero.
const DefaultTimeout = 30 * time.Second

// ErrNoCACertificate is a Config.CACertificate that holds no PEM certificate.
var ErrNoCACertificate = errors.New("the CA certificate holds no PEM certificate")

// Config is how to reach and sign in to a control plane.
type Config struct {
	// Endpoint is the control plane's address, such as https://uru.example.com.
	Endpoint     string
	ClientID     string
	ClientSecret string
	// CACertificate is PEM, trusted instead of the system's roots: a
	// control-plane appliance serves HTTPS with a certificate of its own CA.
	CACertificate string
	Timeout       time.Duration
	// TaskPoll is how often WaitTask asks after a task, every second when
	// zero. TaskTimeout is how long it waits, TaskTimeout when zero.
	TaskPoll    time.Duration
	TaskTimeout time.Duration
}

// New signs in to the control plane and fails when the credentials are refused.
func New(ctx context.Context, cfg Config) (*Client, error) {
	httpClient, err := newHTTPClient(cfg)
	if err != nil {
		return nil, err
	}
	endpoint := strings.TrimRight(cfg.Endpoint, "/")
	creds := clientcredentials.Config{
		ClientID:     cfg.ClientID,
		ClientSecret: cfg.ClientSecret,
		TokenURL:     endpoint + "/oauth2/token",
		AuthStyle:    oauth2.AuthStyleInHeader,
	}
	// The token source keeps this context for every later token fetch, and
	// Terraform cancels the configure call's context as soon as it returns.
	tokenCtx := context.WithValue(context.WithoutCancel(ctx), oauth2.HTTPClient, httpClient)
	source := creds.TokenSource(tokenCtx)
	if _, err := source.Token(); err != nil {
		return nil, fmt.Errorf("sign in to %s as %s: %w", endpoint, cfg.ClientID, err)
	}
	return &Client{
		endpoint:    endpoint,
		http:        &http.Client{Timeout: httpClient.Timeout, Transport: &oauth2.Transport{Source: source, Base: httpClient.Transport}},
		poll:        orDefault(cfg.TaskPoll, time.Second),
		taskTimeout: taskTimeoutOf(cfg),
	}, nil
}

func orDefault(d, def time.Duration) time.Duration {
	if d == 0 {
		return def
	}
	return d
}

func taskTimeoutOf(cfg Config) time.Duration { return orDefault(cfg.TaskTimeout, TaskTimeout) }

func newHTTPClient(cfg Config) (*http.Client, error) {
	timeout := cfg.Timeout
	if timeout == 0 {
		timeout = DefaultTimeout
	}
	transport := http.DefaultTransport.(*http.Transport).Clone()
	if cfg.CACertificate != "" {
		roots := x509.NewCertPool()
		if !roots.AppendCertsFromPEM([]byte(cfg.CACertificate)) {
			return nil, ErrNoCACertificate
		}
		transport.TLSClientConfig = &tls.Config{RootCAs: roots}
	}
	return &http.Client{Timeout: timeout, Transport: transport}, nil
}

// Version reads the control plane's release version.
func (c *Client) Version(ctx context.Context) (Version, error) {
	var v Version
	err := c.get(ctx, "/version", &v)
	return v, err
}

func (c *Client) get(ctx context.Context, path string, data any) error {
	res, err := c.Call(ctx, http.MethodGet, path, nil, nil)
	if err != nil {
		return err
	}
	if err := json.Unmarshal(res.Data, data); err != nil {
		return fmt.Errorf("decode GET /api/v1%s: %w", path, err)
	}
	return nil
}

// Result is a successful response: its status and the envelope's data.
type Result struct {
	Status int
	Data   json.RawMessage
}

// Call sends one request to path, under /api/v1, with body as JSON or no body
// when nil. A status of 300 or more is an *APIError.
func (c *Client) Call(ctx context.Context, method, path string, query url.Values, body any) (Result, error) {
	call := method + " /api/v1" + path
	req, err := newRequest(ctx, call, c.endpoint+"/api/v1"+path, query, body)
	if err != nil {
		return Result{}, err
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return Result{}, fmt.Errorf("%s: %w", call, err)
	}
	defer func() { _ = resp.Body.Close() }()

	var envelope struct {
		Data  json.RawMessage `json:"data"`
		Error string          `json:"error"`
	}
	decodeErr := json.NewDecoder(resp.Body).Decode(&envelope)
	if resp.StatusCode >= http.StatusMultipleChoices {
		return Result{}, &APIError{Call: call, Status: resp.StatusCode, Message: errorMessage(envelope.Error, resp.StatusCode)}
	}
	if decodeErr != nil {
		return Result{}, fmt.Errorf("decode %s: %w", call, decodeErr)
	}
	return Result{Status: resp.StatusCode, Data: envelope.Data}, nil
}

// newRequest builds call ("METHOD /api/v1/path") against target.
func newRequest(ctx context.Context, call, target string, query url.Values, body any) (*http.Request, error) {
	method, _, _ := strings.Cut(call, " ")
	var reader io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			return nil, fmt.Errorf("encode %s: %w", call, err)
		}
		reader = bytes.NewReader(b)
	}
	req, err := http.NewRequestWithContext(ctx, method, target, reader)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", call, err)
	}
	req.URL.RawQuery = query.Encode()
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	return req, nil
}

func errorMessage(message string, status int) string {
	if message == "" {
		return http.StatusText(status)
	}
	return message
}
