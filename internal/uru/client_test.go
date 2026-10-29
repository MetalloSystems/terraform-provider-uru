package uru

import (
	"context"
	"crypto/x509"
	"encoding/json"
	"encoding/pem"
	"errors"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"golang.org/x/oauth2"
)

// fakeControl answers the token endpoint for one client and GET /api/v1/version
// for its token only.
type fakeControl struct {
	attempts  int
	tokens    int
	versions  int
	status    int
	body      string
	expiresIn string
}

func (f *fakeControl) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	switch r.URL.Path {
	case "/oauth2/token":
		f.attempts++
		id, secret, ok := r.BasicAuth()
		if !ok || id != "ci" || secret != "s3cret" || r.FormValue("grant_type") != "client_credentials" {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusUnauthorized)
			_, _ = w.Write([]byte(`{"error":"invalid_client"}`))
			return
		}
		f.tokens++
		expires := f.expiresIn
		if expires == "" {
			expires = "3600"
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"access_token":"tok","token_type":"Bearer","expires_in":` + expires + `}`))
	case "/api/v1/version":
		f.versions++
		if r.Header.Get("Authorization") != "Bearer tok" {
			w.WriteHeader(http.StatusUnauthorized)
			_, _ = w.Write([]byte(`{"error":"unauthorized"}`))
			return
		}
		if f.status != 0 {
			w.WriteHeader(f.status)
			_, _ = w.Write([]byte(f.body))
			return
		}
		_, _ = w.Write([]byte(`{"data":{"version":"0.6.0","build":20261029120000,"commit":"abc123"}}`))
	default:
		http.NotFound(w, r)
	}
}

func TestNewSignsInAndVersionUsesTheToken(t *testing.T) {
	fake := &fakeControl{}
	srv := httptest.NewServer(fake)
	defer srv.Close()

	c, err := New(t.Context(), Config{Endpoint: srv.URL + "/", ClientID: "ci", ClientSecret: "s3cret"})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	if fake.tokens != 1 {
		t.Fatalf("New fetched %d tokens, want 1", fake.tokens)
	}
	v, err := c.Version(t.Context())
	if err != nil {
		t.Fatalf("Version: %v", err)
	}
	want := Version{Version: "0.6.0", Build: 20261029120000, Commit: "abc123"}
	if v != want {
		t.Fatalf("Version = %+v, want %+v", v, want)
	}
	if fake.tokens != 1 || fake.versions != 1 {
		t.Fatalf("tokens=%d versions=%d, want 1 and 1", fake.tokens, fake.versions)
	}
}

func TestNewRefusesWrongCredentials(t *testing.T) {
	fake := &fakeControl{}
	srv := httptest.NewServer(fake)
	defer srv.Close()

	_, err := New(t.Context(), Config{Endpoint: srv.URL, ClientID: "ci", ClientSecret: "wrong"})
	var re *oauth2.RetrieveError
	if !errors.As(err, &re) || re.Response.StatusCode != http.StatusUnauthorized {
		t.Fatalf("err = %v, want a 401 *oauth2.RetrieveError", err)
	}
	if !strings.Contains(err.Error(), "sign in to "+srv.URL+" as ci") {
		t.Fatalf("err = %q, want it to name the endpoint and the client", err)
	}
	// oauth2's auto-detection would retry a refusal with the secret in the body.
	if fake.attempts != 1 {
		t.Fatalf("token requests = %d, want 1: the credentials go in the Authorization header only", fake.attempts)
	}
}

// Terraform cancels the context of the configure call once it returns, and the
// client must still fetch tokens afterwards. A token that expires within
// oauth2's 10 second margin is fetched again on every call.
func TestClientOutlivesTheContextItWasMadeWith(t *testing.T) {
	fake := &fakeControl{expiresIn: "1"}
	srv := httptest.NewServer(fake)
	defer srv.Close()

	ctx, cancel := context.WithCancel(t.Context())
	c, err := New(ctx, Config{Endpoint: srv.URL, ClientID: "ci", ClientSecret: "s3cret"})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	cancel()
	if _, err := c.Version(t.Context()); err != nil {
		t.Fatalf("Version after the configure context ended: %v", err)
	}
	if fake.tokens != 2 {
		t.Fatalf("tokens = %d, want a second one fetched after cancel", fake.tokens)
	}
}

func TestVersionReportsTheAPIError(t *testing.T) {
	fake := &fakeControl{status: http.StatusForbidden, body: `{"error":"forbidden: no role"}`}
	srv := httptest.NewServer(fake)
	defer srv.Close()

	c, err := New(t.Context(), Config{Endpoint: srv.URL, ClientID: "ci", ClientSecret: "s3cret"})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	_, err = c.Version(t.Context())
	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("err = %v, want an *APIError", err)
	}
	if apiErr.Status != http.StatusForbidden || apiErr.Message != "forbidden: no role" {
		t.Fatalf("APIError = %+v", apiErr)
	}
	if err.Error() != "GET /api/v1/version: 403: forbidden: no role" {
		t.Fatalf("err = %q", err)
	}
}

func TestVersionRefusesABodyThatIsNotJSON(t *testing.T) {
	fake := &fakeControl{status: http.StatusOK, body: `<html>`}
	srv := httptest.NewServer(fake)
	defer srv.Close()

	c, err := New(t.Context(), Config{Endpoint: srv.URL, ClientID: "ci", ClientSecret: "s3cret"})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	_, err = c.Version(t.Context())
	var syntax *json.SyntaxError
	if !errors.As(err, &syntax) {
		t.Fatalf("err = %v, want it to wrap the *json.SyntaxError", err)
	}
	if err.Error() != "decode GET /api/v1/version: invalid character '<' looking for beginning of value" {
		t.Fatalf("err = %q", err)
	}
}

func TestVersionRefusesAMissingContext(t *testing.T) {
	srv := httptest.NewServer(&fakeControl{})
	defer srv.Close()

	c, err := New(t.Context(), Config{Endpoint: srv.URL, ClientID: "ci", ClientSecret: "s3cret"})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	var ctx context.Context
	_, err = c.Version(ctx)
	if err == nil || err.Error() != "GET /api/v1/version: net/http: nil Context" || errors.Unwrap(err) == nil {
		t.Fatalf("err = %v, want the request error, wrapped", err)
	}
}

func TestErrorStatusWithoutAnEnvelopeKeepsTheStatus(t *testing.T) {
	fake := &fakeControl{status: http.StatusBadGateway, body: `bad gateway`}
	srv := httptest.NewServer(fake)
	defer srv.Close()

	c, err := New(t.Context(), Config{Endpoint: srv.URL, ClientID: "ci", ClientSecret: "s3cret"})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	_, err = c.Version(t.Context())
	var apiErr *APIError
	if !errors.As(err, &apiErr) || apiErr.Status != http.StatusBadGateway || apiErr.Message != "Bad Gateway" {
		t.Fatalf("err = %v, want a 502 APIError with the status text", err)
	}
}

func TestVersionFailsWhenTheServerIsGone(t *testing.T) {
	srv := httptest.NewServer(&fakeControl{})
	c, err := New(t.Context(), Config{Endpoint: srv.URL, ClientID: "ci", ClientSecret: "s3cret"})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	srv.Close()
	if _, err := c.Version(t.Context()); err == nil || !strings.Contains(err.Error(), "GET /api/v1/version") {
		t.Fatalf("err = %v, want a transport error naming the call", err)
	}
}

// tlsControl is fakeControl behind HTTPS with a certificate of its own CA, as
// a control-plane appliance serves by default. It returns the CA as PEM.
func tlsControl(t *testing.T, h http.Handler) (*httptest.Server, string) {
	t.Helper()
	srv := httptest.NewTLSServer(h)
	t.Cleanup(srv.Close)
	ca := pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: srv.Certificate().Raw})
	return srv, string(ca)
}

func TestNewTrustsTheGivenCAForTokenAndAPI(t *testing.T) {
	fake := &fakeControl{}
	srv, ca := tlsControl(t, fake)

	c, err := New(t.Context(), Config{Endpoint: srv.URL, ClientID: "ci", ClientSecret: "s3cret", CACertificate: ca})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	if _, err := c.Version(t.Context()); err != nil {
		t.Fatalf("Version: %v", err)
	}
	if fake.tokens != 1 || fake.versions != 1 {
		t.Fatalf("tokens=%d versions=%d, want 1 and 1", fake.tokens, fake.versions)
	}
}

func TestNewRefusesAnUnknownCA(t *testing.T) {
	srv, _ := tlsControl(t, &fakeControl{})

	_, err := New(t.Context(), Config{Endpoint: srv.URL, ClientID: "ci", ClientSecret: "s3cret"})
	var unknown x509.UnknownAuthorityError
	if !errors.As(err, &unknown) {
		t.Fatalf("err = %v, want x509.UnknownAuthorityError", err)
	}
}

func TestNewRefusesACACertificateThatIsNotPEM(t *testing.T) {
	_, err := New(t.Context(), Config{Endpoint: "https://uru.example", ClientID: "ci", ClientSecret: "s3cret", CACertificate: "not a certificate"})
	if !errors.Is(err, ErrNoCACertificate) {
		t.Fatalf("err = %v, want ErrNoCACertificate", err)
	}
}

func TestCallsGiveUpAfterTheTimeout(t *testing.T) {
	release := make(chan struct{})
	slow := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		select {
		case <-release:
		case <-r.Context().Done():
		}
	})
	srv := httptest.NewServer(slow)
	defer srv.Close()
	// Before Close, which waits for the handler.
	defer close(release)

	start := time.Now()
	_, err := New(t.Context(), Config{Endpoint: srv.URL, ClientID: "ci", ClientSecret: "s3cret", Timeout: 100 * time.Millisecond})
	var netErr net.Error
	if !errors.As(err, &netErr) || !netErr.Timeout() {
		t.Fatalf("err = %v, want a timeout", err)
	}
	if time.Since(start) > 5*time.Second {
		t.Fatalf("the token fetch took %s, past its timeout", time.Since(start))
	}
}

func TestAPICallsHaveTheTimeoutToo(t *testing.T) {
	fake := &fakeControl{}
	release := make(chan struct{})
	h := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api/v1/version" {
			select {
			case <-release:
			case <-r.Context().Done():
			}
			return
		}
		fake.ServeHTTP(w, r)
	})
	srv := httptest.NewServer(h)
	defer srv.Close()
	defer close(release)

	c, err := New(t.Context(), Config{Endpoint: srv.URL, ClientID: "ci", ClientSecret: "s3cret", Timeout: 100 * time.Millisecond})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	_, err = c.Version(t.Context())
	var netErr net.Error
	if !errors.As(err, &netErr) || !netErr.Timeout() {
		t.Fatalf("err = %v, want a timeout", err)
	}
}

func TestTheDefaultTimeoutIsThirtySeconds(t *testing.T) {
	srv := httptest.NewServer(&fakeControl{})
	defer srv.Close()
	c, err := New(t.Context(), Config{Endpoint: srv.URL, ClientID: "ci", ClientSecret: "s3cret"})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	if c.http.Timeout != 30*time.Second {
		t.Fatalf("timeout = %s, want 30s", c.http.Timeout)
	}
}
