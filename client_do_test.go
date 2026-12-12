package bridge

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/massigerardi/bridgexyz-sdk/internal/fakeserver"
	"github.com/massigerardi/bridgexyz-sdk/shared"
)

const doVerifyPath = "/customers/c/external_accounts/e/verify"

// doCountingClient returns a client whose injected transport counts requests
// and answers each one 200 with an empty body. A non-sk-test apiKey gives a
// live client.
func doCountingClient(t *testing.T, apiKey string, opts ...Option) (*Client, *atomic.Int64) {
	t.Helper()
	calls := &atomic.Int64{}
	double := roundTripFunc(func(request *http.Request) (*http.Response, error) {
		calls.Add(1)
		return &http.Response{StatusCode: http.StatusOK, Body: http.NoBody, Request: request}, nil
	})
	client, err := New(apiKey, append(opts, WithHTTPClient(&http.Client{Transport: double}))...)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	return client, calls
}

// doFakeClient returns a sandbox client that talks to a fake server serving
// routes.
func doFakeClient(t *testing.T, routes map[string]fakeserver.Route) (*Client, *fakeserver.Server) {
	t.Helper()
	server := fakeserver.New(t, routes)
	client, err := New(fakeserver.APIKey, WithSandbox(), WithHTTPClient(server.HTTPClient()))
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	return client, server
}

func TestDo_Refusals(t *testing.T) {
	body := map[string]any{"a": 1}
	tests := []struct {
		name      string
		method    string
		path      string
		body      any
		key       shared.IdempotencyKey
		wantErr   error
		wantField string
	}{
		{"POST without key", http.MethodPost, "/transfers", body, "", shared.ErrIdempotencyKeyRequired, ""},
		{"GET with key", http.MethodGet, "/exchange_rates", nil, "k1", shared.ErrIdempotencyKeyNotAllowed, ""},
		{"PUT with key", http.MethodPut, "/customers/c", body, "k1", shared.ErrIdempotencyKeyNotAllowed, ""},
		{"DELETE with key", http.MethodDelete, "/customers/c", nil, "k1", shared.ErrIdempotencyKeyNotAllowed, ""},
		{"verify with key", http.MethodPost, doVerifyPath, nil, "k1", shared.ErrIdempotencyKeyNotAllowed, ""},
		{"verify with body", http.MethodPost, doVerifyPath, body, "", shared.ErrBodyNotAllowed, ""},
		{"GET with body", http.MethodGet, "/exchange_rates", body, "", shared.ErrBodyNotAllowed, ""},
		{"POST dot-dot path without key", http.MethodPost, "/customers/..", nil, "", nil, "path"},
		{"empty path", http.MethodGet, "", nil, "", nil, "path"},
		{"relative path", http.MethodGet, "exchange_rates", nil, "", nil, "path"},
		{"escaped dot-dot", http.MethodGet, "/customers/%2e%2e", nil, "", nil, "path"},
		{"dot-dot", http.MethodGet, "/customers/..", nil, "", nil, "path"},
		{"empty segment host", http.MethodGet, "//evil.example/x", nil, "", nil, "path"},
		{"absolute URL", http.MethodGet, "https://evil.example/x", nil, "", nil, "path"},
		{"fragment", http.MethodGet, "/a#b", nil, "", nil, "path"},
		{"fragment after query", http.MethodGet, "/a?b=c#d", nil, "", nil, "path"},
		{"bad query escape", http.MethodGet, "/x?a=%zz", nil, "", nil, "path"},
		{"semicolon query", http.MethodGet, "/x?a=b;c=d", nil, "", nil, "path"},
		{"escaped CRLF", http.MethodGet, "/customers/%0D%0Aevil", nil, "", nil, "path"},
		{"escaped NUL", http.MethodGet, "/customers/%00", nil, "", nil, "path"},
		{"empty method", "", "/exchange_rates", nil, "", nil, "method"},
		{"lower-case method", "get", "/exchange_rates", nil, "", nil, "method"},
		{"PATCH", http.MethodPatch, "/customers/c", nil, "", nil, "method"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			client, calls := doCountingClient(t, "sk-test-do", WithSandbox())
			err := client.Do(t.Context(), test.method, test.path, test.body, test.key, nil)
			if test.wantField != "" {
				validation, ok := errors.AsType[*shared.ValidationError](err)
				if !ok || validation.Field != test.wantField {
					t.Fatalf("error = %v, want a ValidationError for %s", err, test.wantField)
				}
			} else if !errors.Is(err, test.wantErr) {
				t.Fatalf("error = %v, want %v", err, test.wantErr)
			}
			if calls.Load() != 0 {
				t.Errorf("calls = %d, want 0", calls.Load())
			}
			_, query, _ := strings.Cut(test.path, "?")
			for _, echoed := range []string{test.path, query} {
				if echoed != "" && strings.Contains(err.Error(), echoed) {
					t.Errorf("error %q echoes %q", err.Error(), echoed)
				}
			}
		})
	}
}

func TestDo_Simulate(t *testing.T) {
	refused := []string{
		"/customers/c/simulate_kyc_approval",
		"/customers/c/wallets/w/%73imulate_deposit",
		"/customers/a%2Fsimulate_x",
	}
	for _, path := range refused {
		t.Run("refuses "+path, func(t *testing.T) {
			client, calls := doCountingClient(t, "sk-live-do")
			err := client.Do(t.Context(), http.MethodPost, path, nil, "k1", nil)
			if !errors.Is(err, shared.ErrSandboxOnly) {
				t.Fatalf("error = %v, want ErrSandboxOnly", err)
			}
			if calls.Load() != 0 {
				t.Errorf("calls = %d, want 0", calls.Load())
			}
		})
	}
	for _, path := range []string{"/exchange_rates?from=simulate_x", "/x?y=/simulate_deposit"} {
		t.Run("sends "+path, func(t *testing.T) {
			client, calls := doCountingClient(t, "sk-live-do")
			if err := client.Do(t.Context(), http.MethodGet, path, nil, "", nil); err != nil {
				t.Fatalf("error = %v, want nil", err)
			}
			if calls.Load() != 1 {
				t.Errorf("calls = %d, want 1", calls.Load())
			}
		})
	}
}

func TestDo_Query(t *testing.T) {
	const body = `{"midmarket_rate":"20.00025"}`
	var urls []string
	double := roundTripFunc(func(request *http.Request) (*http.Response, error) {
		urls = append(urls, request.URL.String())
		return &http.Response{
			StatusCode: http.StatusOK,
			Header:     http.Header{"Content-Type": {"application/json"}},
			Body:       io.NopCloser(strings.NewReader(body)),
			Request:    request,
		}, nil
	})
	client, err := New("sk-test-do", WithSandbox(), WithHTTPClient(&http.Client{Transport: double}))
	if err != nil {
		t.Fatalf("New: %v", err)
	}

	var raw json.RawMessage
	if err := client.Do(t.Context(), http.MethodGet, "/exchange_rates?from=usd&to=mxn", nil, "", &raw); err != nil {
		t.Fatalf("Do: %v", err)
	}
	if string(raw) != body {
		t.Errorf("raw = %s, want %s", raw, body)
	}
	if err := client.Do(t.Context(), http.MethodGet, "/exchange_rates?", nil, "", nil); err != nil {
		t.Fatalf("Do with empty query: %v", err)
	}

	want := []string{
		"https://api.sandbox.bridge.xyz/v0/exchange_rates?from=usd&to=mxn",
		"https://api.sandbox.bridge.xyz/v0/exchange_rates",
	}
	if strings.Join(urls, " ") != strings.Join(want, " ") {
		t.Errorf("URLs = %q, want %q", urls, want)
	}
}

func TestDo_NotFound(t *testing.T) {
	client, _ := doFakeClient(t, map[string]fakeserver.Route{
		"GET /exchange_rates": {Status: http.StatusNotFound, Fixture: "errors/404_not_found.json"},
	})
	err := client.Do(t.Context(), http.MethodGet, "/exchange_rates", nil, "", nil)
	if !shared.IsNotFound(err) {
		t.Fatalf("IsNotFound(%v) = false, want true", err)
	}
	apiErr, ok := errors.AsType[*shared.APIError](err)
	if !ok || apiErr.StatusCode != http.StatusNotFound {
		t.Errorf("error = %v, want *shared.APIError with status 404", err)
	}
}

func TestDo_KeylessVerify(t *testing.T) {
	client, server := doFakeClient(t, map[string]fakeserver.Route{
		"POST " + doVerifyPath: {Status: http.StatusOK},
	})
	if err := client.Do(t.Context(), http.MethodPost, doVerifyPath, nil, "", nil); err != nil {
		t.Fatalf("Do: %v", err)
	}
	recorded := server.Recorded()
	if len(recorded) != 1 {
		t.Fatalf("recorded %d requests, want 1", len(recorded))
	}
	if _, ok := recorded[0].Header["Idempotency-Key"]; ok {
		t.Error("verify POST carries an Idempotency-Key header")
	}
	if len(recorded[0].Body) != 0 {
		t.Errorf("body = %q, want empty", recorded[0].Body)
	}
}

func TestDo_KeyedBodilessPost(t *testing.T) {
	client, server := doFakeClient(t, map[string]fakeserver.Route{
		"POST /customers/c/wallets/w/x": {Status: http.StatusOK, ExpectEmptyBody: true},
	})
	if err := client.Do(t.Context(), http.MethodPost, "/customers/c/wallets/w/x", nil, "k1", nil); err != nil {
		t.Fatalf("Do: %v", err)
	}
	recorded := server.Recorded()
	if len(recorded) != 1 {
		t.Fatalf("recorded %d requests, want 1", len(recorded))
	}
	if got := recorded[0].Header.Get("Idempotency-Key"); got != "k1" {
		t.Errorf("Idempotency-Key = %q, want k1", got)
	}
	if len(recorded[0].Body) != 0 {
		t.Errorf("body = %q, want empty", recorded[0].Body)
	}
}

func TestDo_NoKeyGeneration(t *testing.T) {
	client, server := doFakeClient(t, map[string]fakeserver.Route{
		"POST /transfers": {Status: http.StatusCreated},
	})
	for range 2 {
		if err := client.Do(t.Context(), http.MethodPost, "/transfers", map[string]any{"a": 1}, "k1", nil); err != nil {
			t.Fatalf("Do: %v", err)
		}
	}
	recorded := server.Recorded()
	if len(recorded) != 2 {
		t.Fatalf("recorded %d requests, want 2", len(recorded))
	}
	for _, request := range recorded {
		if got := request.Header.Get("Idempotency-Key"); got != "k1" {
			t.Errorf("Idempotency-Key = %q, want k1", got)
		}
		if string(request.Body) != `{"a":1}` {
			t.Errorf("body = %s, want {\"a\":1}", request.Body)
		}
	}
}

func TestDo_NoRetry(t *testing.T) {
	calls := 0
	double := roundTripFunc(func(*http.Request) (*http.Response, error) {
		calls++
		return nil, errors.New("connection reset")
	})
	client, err := New("sk-test-do", WithSandbox(), WithHTTPClient(&http.Client{Transport: double}))
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	if err := client.Do(t.Context(), http.MethodPost, "/transfers", map[string]any{"a": 1}, "k1", nil); err == nil {
		t.Fatal("error = nil, want the transport error")
	}
	if calls != 1 {
		t.Errorf("calls = %d, want 1", calls)
	}
}
