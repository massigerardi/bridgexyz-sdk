package transport

import (
	"errors"
	"io"
	"net/http"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/massigerardi/bridgexyz-sdk/shared"
)

// countingClient returns an http.Client whose transport counts its calls and
// answers 200 with an empty JSON object.
func countingClient(calls *atomic.Int64) *http.Client {
	return &http.Client{Transport: roundTripFunc(func(request *http.Request) (*http.Response, error) {
		calls.Add(1)
		return &http.Response{
			StatusCode: http.StatusOK,
			Body:       io.NopCloser(strings.NewReader(`{}`)),
			Request:    request,
		}, nil
	})}
}

func TestNew_Guard(t *testing.T) {
	const keySuffix = "K3YSUFFIX"
	tests := []struct {
		name    string
		apiKey  string
		sandbox bool
		wantErr error
	}{
		{"empty key", "", true, shared.ErrAPIKeyRequired},
		{"blank key", "   ", true, shared.ErrAPIKeyRequired},
		{"blank key on live", "\t\n", false, shared.ErrAPIKeyRequired},
		{"sandbox key on live", "sk-test-" + keySuffix, false, shared.ErrKeyHostMismatch},
		{"live key on sandbox", "sk-live-" + keySuffix, true, shared.ErrKeyHostMismatch},
		{"untrimmed sandbox key", " sk-test-" + keySuffix, true, shared.ErrKeyHostMismatch},
		{"sandbox key on sandbox", "sk-test-" + keySuffix, true, nil},
		{"live key on live", "sk-live-" + keySuffix, false, nil},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			var calls atomic.Int64
			client, err := New(test.apiKey, test.sandbox, countingClient(&calls))
			if calls.Load() != 0 {
				t.Errorf("calls = %d, want 0", calls.Load())
			}
			if test.wantErr == nil {
				if err != nil || client == nil {
					t.Fatalf("New = %v, %v, want a client", client, err)
				}
				return
			}
			if !errors.Is(err, test.wantErr) {
				t.Fatalf("error = %v, want %v", err, test.wantErr)
			}
			if client != nil {
				t.Error("client is not nil on error")
			}
			for _, secret := range []string{"sk-test", "sk-live", keySuffix} {
				if strings.Contains(err.Error(), secret) {
					t.Errorf("error %q contains %q", err.Error(), secret)
				}
			}
		})
	}
}

func TestNew_GuardRunsBeforeNilCheck(t *testing.T) {
	if _, err := New(" ", true, nil); !errors.Is(err, shared.ErrAPIKeyRequired) {
		t.Errorf("blank key with nil client: error = %v, want ErrAPIKeyRequired", err)
	}
	if _, err := New("sk-live-x", true, nil); !errors.Is(err, shared.ErrKeyHostMismatch) {
		t.Errorf("mismatched key with nil client: error = %v, want ErrKeyHostMismatch", err)
	}
}

func TestNew_NilHTTPClient(t *testing.T) {
	client, err := New("sk-test-x", true, nil)
	if err == nil || client != nil {
		t.Fatalf("New = %v, %v, want a nil client and an error", client, err)
	}
	if got, want := err.Error(), "bridge: HTTP client must not be nil"; got != want {
		t.Errorf("error = %q, want %q", got, want)
	}
}

func TestNew_CopiesHTTPClient(t *testing.T) {
	callerRedirectCalled := false
	callerTransport := roundTripFunc(func(*http.Request) (*http.Response, error) { return nil, errors.New("unused") })
	tests := []struct {
		name   string
		caller *http.Client
	}{
		{"nil CheckRedirect", &http.Client{Transport: callerTransport, Timeout: time.Second}},
		{"own CheckRedirect", &http.Client{Transport: callerTransport, Timeout: time.Second, CheckRedirect: func(*http.Request, []*http.Request) error {
			callerRedirectCalled = true
			return nil
		}}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			hadCheckRedirect := test.caller.CheckRedirect != nil
			client, err := New("sk-test-x", true, test.caller)
			if err != nil {
				t.Fatalf("New: %v", err)
			}
			if client.http == test.caller {
				t.Fatal("client stores the caller's *http.Client instead of a copy")
			}
			if got := client.http.CheckRedirect(nil, nil); !errors.Is(got, http.ErrUseLastResponse) {
				t.Errorf("copy CheckRedirect = %v, want http.ErrUseLastResponse", got)
			}
			if client.http.Timeout != time.Second {
				t.Errorf("copy Timeout = %v, want the caller's 1s", client.http.Timeout)
			}
			if (test.caller.CheckRedirect != nil) != hadCheckRedirect {
				t.Fatal("caller's CheckRedirect was changed")
			}
			if hadCheckRedirect {
				callerRedirectCalled = false
				if err := test.caller.CheckRedirect(nil, nil); err != nil || !callerRedirectCalled {
					t.Error("caller's CheckRedirect is no longer its own func")
				}
			}
		})
	}
}

func TestClient_ConcurrentUse(t *testing.T) {
	var calls atomic.Int64
	client, err := New("sk-test-x", true, countingClient(&calls))
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	const goroutines = 20
	errs := make(chan error, goroutines)
	var group sync.WaitGroup
	for range goroutines {
		group.Go(func() {
			var out map[string]any
			errs <- client.Get(t.Context(), "/exchange_rates", nil, &out)
		})
	}
	group.Wait()
	close(errs)
	for err := range errs {
		if err != nil {
			t.Errorf("Get: %v", err)
		}
	}
	if calls.Load() != goroutines {
		t.Errorf("calls = %d, want %d", calls.Load(), goroutines)
	}
}
