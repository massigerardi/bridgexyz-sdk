package transport

import (
	"errors"
	"net/http"
	"net/url"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/massigerardi/bridgexyz-sdk/shared"
)

// simulatePaths are escaped paths whose simulate_ segment a live client must
// refuse.
var simulatePaths = []string{
	"/customers/c/simulate_kyc_approval",
	"/customers/c/wallets/w/SIMULATE_DEPOSIT",
	"/customers/c/Simulate_kyc_approval",
	"/customers/c/wallets/w/%73imulate_deposit",
	"/customers/c/wallets/w/simulate%5Fdeposit",
	"/customers/c/wallets/w/%53IMULATE%5Fdeposit",
	"/customers/a%2Fsimulate_x",
	"/simulate_x",
}

// newCountingClient builds a sandbox or live Client that counts its HTTP calls.
func newCountingClient(t *testing.T, sandbox bool, calls *atomic.Int64) *Client {
	t.Helper()
	apiKey := "sk-live-x"
	if sandbox {
		apiKey = "sk-test-x"
	}
	client, err := New(apiKey, sandbox, countingClient(calls))
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	return client
}

func TestSimulate(t *testing.T) {
	for _, path := range simulatePaths {
		for _, sandbox := range []bool{false, true} {
			name := "live refuses " + path
			if sandbox {
				name = "sandbox allows " + path
			}
			t.Run(name, func(t *testing.T) {
				var calls, marshals atomic.Int64
				client := newCountingClient(t, sandbox, &calls)
				request := Request{Method: http.MethodPost, Path: path, Body: countingBody{&marshals}, IdempotencyKey: "k1"}
				err := client.Send(t.Context(), request, nil)
				wantCalls := int64(1)
				if sandbox {
					if err != nil {
						t.Fatalf("error = %v, want nil", err)
					}
				} else {
					if !errors.Is(err, shared.ErrSandboxOnly) {
						t.Fatalf("error = %v, want ErrSandboxOnly", err)
					}
					if err != shared.ErrSandboxOnly { //nolint:errorlint // the refusal must be the bare sentinel
						t.Errorf("error = %v, want the bare ErrSandboxOnly sentinel", err)
					}
					wantCalls = 0
				}
				if calls.Load() != wantCalls || marshals.Load() != wantCalls {
					t.Errorf("calls = %d, marshals = %d, want %d and %d", calls.Load(), marshals.Load(), wantCalls, wantCalls)
				}
			})
		}
	}
}

func TestSimulate_LookAlikes(t *testing.T) {
	body := map[string]string{"a": "b"}
	tests := []struct {
		name    string
		request Request
	}{
		{"no underscore", Request{Method: http.MethodPost, Path: "/customers/simulatex", Body: body, IdempotencyKey: "k1"}},
		{"bare simulate", Request{Method: http.MethodPost, Path: "/customers/c/simulate", Body: body, IdempotencyKey: "k1"}},
		{"simulate_ inside a segment", Request{Method: http.MethodPost, Path: "/customers/c/my_simulate_x", Body: body, IdempotencyKey: "k1"}},
		{"simulate_ in the query", Request{Method: http.MethodGet, Path: "/exchange_rates", Query: url.Values{"from": {"simulate_x"}}}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			var calls atomic.Int64
			client := newCountingClient(t, false, &calls)
			if err := client.Send(t.Context(), test.request, nil); err != nil {
				t.Fatalf("error = %v, want nil", err)
			}
			if calls.Load() != 1 {
				t.Errorf("calls = %d, want 1", calls.Load())
			}
		})
	}
}

func TestSimulate_Verbs(t *testing.T) {
	const path = "/customers/c/wallets/w/simulate_deposit"
	body := map[string]string{"a": "b"}
	verbs := map[string]func(*Client, *testing.T) error{
		"Get":          func(c *Client, t *testing.T) error { return c.Get(t.Context(), path, nil, nil) },
		"Post":         func(c *Client, t *testing.T) error { return c.Post(t.Context(), path, "k1", body, nil) },
		"PostBodiless": func(c *Client, t *testing.T) error { return c.PostBodiless(t.Context(), path, "k1", nil) },
		"PostKeyless":  func(c *Client, t *testing.T) error { return c.PostKeyless(t.Context(), path, nil) },
		"Put":          func(c *Client, t *testing.T) error { return c.Put(t.Context(), path, body, nil) },
		"Delete":       func(c *Client, t *testing.T) error { return c.Delete(t.Context(), path, nil) },
	}
	for name, call := range verbs {
		t.Run(name, func(t *testing.T) {
			var calls atomic.Int64
			client := newCountingClient(t, false, &calls)
			if err := call(client, t); !errors.Is(err, shared.ErrSandboxOnly) {
				t.Fatalf("error = %v, want ErrSandboxOnly", err)
			}
			if calls.Load() != 0 {
				t.Errorf("calls = %d, want 0", calls.Load())
			}
		})
	}
}

func TestSimulate_Order(t *testing.T) {
	body := map[string]string{"a": "b"}
	tests := []struct {
		name      string
		request   Request
		wantErr   error
		wantField string
	}{
		{"simulate before idempotency", Request{Method: http.MethodPost, Path: "/customers/c/simulate_kyc_approval", Body: body}, shared.ErrSandboxOnly, ""},
		{"body rules before simulate", Request{Method: http.MethodGet, Path: "/customers/c/simulate_x", Body: body}, shared.ErrBodyNotAllowed, ""},
		{"method allowlist before simulate", Request{Method: http.MethodPatch, Path: "/customers/c/simulate_x"}, nil, "method"},
		{"path check before simulate", Request{Method: http.MethodGet, Path: "/customers/c/simulate_x/.."}, nil, "path"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			var calls atomic.Int64
			client := newCountingClient(t, false, &calls)
			err := client.Send(t.Context(), test.request, nil)
			if test.wantField != "" {
				validation, ok := errors.AsType[*shared.ValidationError](err)
				if !ok || validation.Field != test.wantField {
					t.Fatalf("error = %v, want a ValidationError for %s", err, test.wantField)
				}
			} else if !errors.Is(err, test.wantErr) {
				t.Fatalf("error = %v, want %v", err, test.wantErr)
			}
			if strings.Contains(err.Error(), "simulate_") {
				t.Errorf("error %q echoes the path", err.Error())
			}
			if calls.Load() != 0 {
				t.Errorf("calls = %d, want 0", calls.Load())
			}
		})
	}
}

func TestHasSimulateSegment(t *testing.T) {
	tests := map[string]bool{
		"/a/%zz":                   true,
		"/customers/cus_1/wallets": false,
	}
	for path, want := range tests {
		if got := hasSimulateSegment(path); got != want {
			t.Errorf("hasSimulateSegment(%q) = %v, want %v", path, got, want)
		}
	}
}
