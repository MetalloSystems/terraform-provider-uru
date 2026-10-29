// Package uru is the provider's client for the Uru HTTP API. It signs in as a
// service account with the client credentials grant and keeps its token fresh.
package uru

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	"golang.org/x/oauth2"
	"golang.org/x/oauth2/clientcredentials"
)

// Client calls the API of one control plane as one service account.
type Client struct {
	endpoint string
	http     *http.Client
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

// New signs in to the control plane at endpoint, such as
// https://uru.example.com, and fails when the credentials are refused.
func New(ctx context.Context, endpoint, clientID, clientSecret string) (*Client, error) {
	endpoint = strings.TrimRight(endpoint, "/")
	cfg := clientcredentials.Config{
		ClientID:     clientID,
		ClientSecret: clientSecret,
		TokenURL:     endpoint + "/oauth2/token",
		AuthStyle:    oauth2.AuthStyleInHeader,
	}
	// The token source keeps this context for every later token fetch, and
	// Terraform cancels the configure call's context as soon as it returns.
	source := oauth2.ReuseTokenSource(nil, cfg.TokenSource(context.WithoutCancel(ctx)))
	if _, err := source.Token(); err != nil {
		return nil, fmt.Errorf("sign in to %s as %s: %w", endpoint, clientID, err)
	}
	return &Client{
		endpoint: endpoint,
		http:     &http.Client{Transport: &oauth2.Transport{Source: source}},
	}, nil
}

// Version reads the control plane's release version.
func (c *Client) Version(ctx context.Context) (Version, error) {
	var v Version
	err := c.get(ctx, "/api/v1/version", &v)
	return v, err
}

func (c *Client) get(ctx context.Context, path string, data any) error {
	call := "GET " + path
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.endpoint+path, nil)
	if err != nil {
		return fmt.Errorf("%s: %w", call, err)
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return fmt.Errorf("%s: %w", call, err)
	}
	defer func() { _ = resp.Body.Close() }()

	var envelope struct {
		Data  json.RawMessage `json:"data"`
		Error string          `json:"error"`
	}
	decodeErr := json.NewDecoder(resp.Body).Decode(&envelope)
	if resp.StatusCode != http.StatusOK {
		return &APIError{Call: call, Status: resp.StatusCode, Message: errorMessage(envelope.Error, resp.StatusCode)}
	}
	if decodeErr == nil {
		decodeErr = json.Unmarshal(envelope.Data, data)
	}
	if decodeErr != nil {
		return fmt.Errorf("decode %s: %w", call, decodeErr)
	}
	return nil
}

func errorMessage(message string, status int) string {
	if message == "" {
		return http.StatusText(status)
	}
	return message
}
