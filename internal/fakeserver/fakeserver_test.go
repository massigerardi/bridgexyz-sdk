package fakeserver_test

import (
	"bytes"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync"
	"testing"

	"github.com/massigerardi/bridgexyz-sdk/internal/fakeserver"
	"github.com/massigerardi/bridgexyz-sdk/internal/transport"
)

// reportCapture is a testing.TB whose Errorf collects reports instead of
// failing the test, so the rule cases can assert what was reported. Its
// Errorf also serves as the report func of NewHandler.
type reportCapture struct {
	testing.TB
	mu      sync.Mutex
	reports []string
}

func (c *reportCapture) Errorf(format string, args ...any) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.reports = append(c.reports, fmt.Sprintf(format, args...))
}

func (c *reportCapture) collected() []string {
	c.mu.Lock()
	defer c.mu.Unlock()
	return append([]string(nil), c.reports...)
}

// ruleRoutes are the routes the rule cases are served from.
var ruleRoutes = map[string]fakeserver.Route{
	"GET /exchange_rates":                          {Status: http.StatusOK},
	"POST /transfers":                              {Status: http.StatusCreated},
	"PUT /customers/c":                             {Status: http.StatusOK},
	"DELETE /customers/c":                          {Status: http.StatusOK},
	"POST /customers/c/external_accounts/e/verify": {Status: http.StatusOK},
	"POST /customers/c/virtual_accounts/v/deactivate": {
		Status: http.StatusOK, ExpectEmptyBody: true,
	},
	"GET /missing_fixture": {Status: http.StatusOK, Fixture: "fakeserver/does-not-exist.json"},
}

// compliantRequest builds a server-side request for /v0 plus path that
// follows every rule: the fake API key, an SDK User-Agent, JSON Content-Type
// and Accept, and an Idempotency-Key when key is non-empty.
func compliantRequest(method, path, key, body string) *http.Request {
	request := httptest.NewRequest(method, "/v0"+path, strings.NewReader(body))
	request.Header.Set("Api-Key", fakeserver.APIKey)
	request.Header.Set("User-Agent", "bridge-sdk-go/test")
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("Accept", "application/json")
	if key != "" {
		request.Header.Set("Idempotency-Key", key)
	}
	return request
}

func TestFakeServerCompliantRequests(t *testing.T) {
	tests := []struct {
		name, method, path, key, body string
	}{
		{"GET", http.MethodGet, "/exchange_rates?from=usd&to=mxn", "", ""},
		{"keyed POST with body", http.MethodPost, "/transfers", "key-1", `{"amount":"10.00"}`},
		{"PUT", http.MethodPut, "/customers/c", "", `{"first_name":"X1"}`},
		{"DELETE", http.MethodDelete, "/customers/c", "", ""},
		{"keyless POST", http.MethodPost, "/customers/c/external_accounts/e/verify", "", ""},
		{"keyed bodiless POST", http.MethodPost, "/customers/c/virtual_accounts/v/deactivate", "key-1", ""},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			capture := &reportCapture{TB: t}
			handler := fakeserver.NewHandler(capture.Errorf, ruleRoutes)
			recorder := httptest.NewRecorder()
			handler.ServeHTTP(recorder, compliantRequest(test.method, test.path, test.key, test.body))
			if reports := capture.collected(); len(reports) != 0 {
				t.Errorf("reports = %q, want none", reports)
			}
			if recorder.Code >= 300 {
				t.Errorf("status = %d, want 2xx", recorder.Code)
			}
		})
	}
}

func TestFakeServerReportsRuleViolations(t *testing.T) {
	tests := []struct {
		name, method, path, key, body string
		mutate                        func(http.Header)
		wantReport                    string
		wantStatus                    int
	}{
		{"missing Api-Key", http.MethodGet, "/exchange_rates", "", "", func(h http.Header) { h.Del("Api-Key") }, "Api-Key", http.StatusOK},
		{"other Api-Key", http.MethodGet, "/exchange_rates", "", "", func(h http.Header) { h.Set("Api-Key", "sk-test-other") }, "Api-Key", http.StatusOK},
		{"foreign User-Agent", http.MethodGet, "/exchange_rates", "", "", func(h http.Header) { h.Set("User-Agent", "curl/8") }, "User-Agent", http.StatusOK},
		{"GET without Content-Type", http.MethodGet, "/exchange_rates", "", "", func(h http.Header) { h.Del("Content-Type") }, "Content-Type", http.StatusOK},
		{"missing Accept", http.MethodGet, "/exchange_rates", "", "", func(h http.Header) { h.Del("Accept") }, "Accept", http.StatusOK},
		{"POST without Idempotency-Key", http.MethodPost, "/transfers", "", `{}`, nil, "lacks a non-blank Idempotency-Key", http.StatusCreated},
		{"GET with Idempotency-Key", http.MethodGet, "/exchange_rates", "key-1", "", nil, "must not send", http.StatusOK},
		{"PUT with Idempotency-Key", http.MethodPut, "/customers/c", "key-1", `{}`, nil, "must not send", http.StatusOK},
		{"DELETE with Idempotency-Key", http.MethodDelete, "/customers/c", "key-1", "", nil, "must not send", http.StatusOK},
		{"keyless POST with Idempotency-Key", http.MethodPost, "/customers/c/external_accounts/e/verify", "key-1", "", nil, "must not send", http.StatusOK},
		{"keyless POST with body", http.MethodPost, "/customers/c/external_accounts/e/verify", "", `{}`, nil, "body", http.StatusOK},
		{"body on ExpectEmptyBody route", http.MethodPost, "/customers/c/virtual_accounts/v/deactivate", "key-1", `{}`, nil, "body", http.StatusOK},
		{"unknown route", http.MethodGet, "/unknown", "", "", nil, "no route", http.StatusNotFound},
		{"missing fixture", http.MethodGet, "/missing_fixture", "", "", nil, "read fixture", http.StatusInternalServerError},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			capture := &reportCapture{TB: t}
			handler := fakeserver.NewHandler(capture.Errorf, ruleRoutes)
			request := compliantRequest(test.method, test.path, test.key, test.body)
			if test.mutate != nil {
				test.mutate(request.Header)
			}
			recorder := httptest.NewRecorder()
			handler.ServeHTTP(recorder, request)
			reports := capture.collected()
			if len(reports) != 1 || !strings.Contains(reports[0], test.wantReport) {
				t.Errorf("reports = %q, want exactly one containing %q", reports, test.wantReport)
			}
			if recorder.Code != test.wantStatus {
				t.Errorf("status = %d, want %d", recorder.Code, test.wantStatus)
			}
			if test.wantStatus >= 400 && recorder.Body.String() != "{}" {
				t.Errorf("body = %q, want {}", recorder.Body.String())
			}
		})
	}
}

func TestFakeServerServesRouteHeadersAndStatus(t *testing.T) {
	capture := &reportCapture{TB: t}
	handler := fakeserver.NewHandler(capture.Errorf, map[string]fakeserver.Route{
		"GET /probe": {Status: http.StatusTooManyRequests, Header: http.Header{"X-Request-Id": {"req_X1"}, "Retry-After": {"2"}}},
	})
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, compliantRequest(http.MethodGet, "/probe", "", ""))
	if reports := capture.collected(); len(reports) != 0 {
		t.Errorf("reports = %q, want none", reports)
	}
	if recorder.Code != http.StatusTooManyRequests {
		t.Errorf("status = %d, want 429", recorder.Code)
	}
	if got := recorder.Header().Get("X-Request-Id"); got != "req_X1" {
		t.Errorf("X-Request-Id = %q, want req_X1", got)
	}
	if got := recorder.Header().Get("Retry-After"); got != "2" {
		t.Errorf("Retry-After = %q, want 2", got)
	}
	if recorder.Body.Len() != 0 {
		t.Errorf("body = %q, want empty for an empty Fixture", recorder.Body.String())
	}
}

func TestFakeServerThroughTransport(t *testing.T) {
	server := fakeserver.New(t, map[string]fakeserver.Route{"GET /exchange_rates": {Status: http.StatusOK}})
	client, err := transport.New(fakeserver.APIKey, true, server.HTTPClient())
	if err != nil {
		t.Fatalf("transport.New: %v", err)
	}
	query := url.Values{"from": {"usd"}, "to": {"mxn"}}
	if err := client.Get(t.Context(), "/exchange_rates", query, nil); err != nil {
		t.Fatalf("Get: %v", err)
	}
	recorded := server.Recorded()
	if len(recorded) != 1 {
		t.Fatalf("recorded %d requests, want 1", len(recorded))
	}
	if recorded[0].Method != http.MethodGet || recorded[0].Path != "/exchange_rates" || recorded[0].RawQuery != "from=usd&to=mxn" {
		t.Errorf("recorded = %s %s ? %s, want GET /exchange_rates ? from=usd&to=mxn", recorded[0].Method, recorded[0].Path, recorded[0].RawQuery)
	}
	if len(recorded[0].Body) != 0 {
		t.Errorf("recorded body = %q, want empty", recorded[0].Body)
	}
}

func TestFakeServerRefusesForeignTargets(t *testing.T) {
	tests := []struct {
		name, target, wantReport string
	}{
		{"live host", "https://api.bridge.xyz/v0/exchange_rates", "host"},
		{"http scheme", "http://api.sandbox.bridge.xyz/v0/exchange_rates", "scheme"},
		{"path without /v0/", "https://api.sandbox.bridge.xyz/exchange_rates", "path"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			capture := &reportCapture{TB: t}
			server := fakeserver.New(capture, map[string]fakeserver.Route{"GET /exchange_rates": {Status: http.StatusOK}})
			request, err := http.NewRequestWithContext(t.Context(), http.MethodGet, test.target, http.NoBody)
			if err != nil {
				t.Fatal(err)
			}
			response, err := server.HTTPClient().Do(request)
			if err == nil {
				response.Body.Close()
				t.Fatal("Do returned no error, want a refusal")
			}
			if reports := capture.collected(); len(reports) != 1 || !strings.Contains(reports[0], test.wantReport) {
				t.Errorf("reports = %q, want exactly one containing %q", reports, test.wantReport)
			}
			if recorded := server.Recorded(); len(recorded) != 0 {
				t.Errorf("recorded %d requests, want none", len(recorded))
			}
		})
	}
}

func TestFakeServerKeepsCallerRequest(t *testing.T) {
	server := fakeserver.New(t, map[string]fakeserver.Route{"POST /transfers": {Status: http.StatusCreated}})
	const target = "https://api.sandbox.bridge.xyz/v0/transfers?dry_run=true"
	request, err := http.NewRequestWithContext(t.Context(), http.MethodPost, target, bytes.NewReader([]byte(`{}`)))
	if err != nil {
		t.Fatal(err)
	}
	request.Header = compliantRequest(http.MethodPost, "/transfers", "key-1", "").Header
	response, err := server.HTTPClient().Do(request)
	if err != nil {
		t.Fatalf("Do: %v", err)
	}
	defer response.Body.Close()
	if _, err := io.Copy(io.Discard, response.Body); err != nil {
		t.Fatal(err)
	}
	if response.StatusCode != http.StatusCreated {
		t.Errorf("status = %d, want 201", response.StatusCode)
	}
	if request.URL.String() != target || request.Host != "api.sandbox.bridge.xyz" {
		t.Errorf("caller request = %s (Host %s), want %s unchanged", request.URL, request.Host, target)
	}
	if recorded := server.Recorded(); len(recorded) != 1 || string(recorded[0].Body) != `{}` {
		t.Errorf("recorded = %+v, want one request with body {}", recorded)
	}
}

func TestFakeServerHandlerOnlyClientRefuses(t *testing.T) {
	capture := &reportCapture{TB: t}
	server := fakeserver.NewHandler(capture.Errorf, map[string]fakeserver.Route{"GET /exchange_rates": {Status: http.StatusOK}})
	request, err := http.NewRequestWithContext(t.Context(), http.MethodGet, "https://api.sandbox.bridge.xyz/v0/exchange_rates", http.NoBody)
	if err != nil {
		t.Fatal(err)
	}
	response, err := server.HTTPClient().Do(request)
	if err == nil {
		response.Body.Close()
		t.Fatal("Do returned no error, want a refusal from a Server without a listener")
	}
	if reports := capture.collected(); len(reports) != 1 {
		t.Errorf("reports = %q, want exactly one", reports)
	}
}

func TestFakeServerConcurrentRequests(t *testing.T) {
	server := fakeserver.New(t, map[string]fakeserver.Route{"GET /exchange_rates": {Status: http.StatusOK}})
	client, err := transport.New(fakeserver.APIKey, true, server.HTTPClient())
	if err != nil {
		t.Fatalf("transport.New: %v", err)
	}
	const requests = 20
	var group sync.WaitGroup
	for range requests {
		group.Go(func() {
			if err := client.Get(t.Context(), "/exchange_rates", nil, nil); err != nil {
				t.Errorf("Get: %v", err)
			}
		})
	}
	group.Wait()
	if recorded := server.Recorded(); len(recorded) != requests {
		t.Errorf("recorded %d requests, want %d", len(recorded), requests)
	}
}
