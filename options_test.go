package bridge

import (
	"errors"
	"io"
	"net/http"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/massigerardi/bridgexyz-sdk/internal/transport"
	"github.com/massigerardi/bridgexyz-sdk/shared"
)

func TestNew_Guard(t *testing.T) {
	tests := []struct {
		name    string
		apiKey  string
		opts    []Option
		wantErr error
	}{
		{"empty key on sandbox", "", []Option{WithSandbox()}, shared.ErrAPIKeyRequired},
		{"blank key on sandbox", "   ", []Option{WithSandbox()}, shared.ErrAPIKeyRequired},
		{"sandbox key on live", "sk-test-x", nil, shared.ErrKeyHostMismatch},
		{"live key on sandbox", "sk-live-x", []Option{WithSandbox()}, shared.ErrKeyHostMismatch},
		{"sandbox key on sandbox", "sk-test-x", []Option{WithSandbox()}, nil},
		{"live key on live", "sk-live-x", nil, nil},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			calls := 0
			double := roundTripFunc(func(*http.Request) (*http.Response, error) {
				calls++
				return nil, errors.New("unexpected request")
			})
			opts := append(test.opts, WithHTTPClient(&http.Client{Transport: double}))
			client, err := New(test.apiKey, opts...)
			if calls != 0 {
				t.Errorf("calls = %d, want 0", calls)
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
		})
	}
}

func TestWithHTTPClient_NotMutated(t *testing.T) {
	callerRedirectCalled := false
	ownCheckRedirect := func(*http.Request, []*http.Request) error {
		callerRedirectCalled = true
		return nil
	}
	plain := &http.Client{}
	withOwn := &http.Client{CheckRedirect: ownCheckRedirect}

	for _, caller := range []*http.Client{plain, withOwn} {
		if _, err := New("sk-test-x", WithSandbox(), WithHTTPClient(caller)); err != nil {
			t.Fatalf("New: %v", err)
		}
	}
	if plain.CheckRedirect != nil {
		t.Error("caller client without CheckRedirect now has one")
	}
	if withOwn.CheckRedirect == nil {
		t.Fatal("caller client lost its own CheckRedirect")
	}
	if err := withOwn.CheckRedirect(nil, nil); err != nil || !callerRedirectCalled {
		t.Error("caller client's CheckRedirect is no longer its own func")
	}
}

func TestNew_DefaultTimeout(t *testing.T) {
	client, err := New("sk-test-x", WithSandbox())
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	httpClient := reflect.ValueOf(client.http).Elem().FieldByName("http").Elem()
	if got := time.Duration(httpClient.FieldByName("Timeout").Int()); got != 30*time.Second {
		t.Errorf("Timeout = %v, want 30s", got)
	}
}

func TestNew_NilHTTPClient(t *testing.T) {
	client, err := New("sk-test-x", WithSandbox(), WithHTTPClient(nil))
	if err == nil || client != nil {
		t.Fatalf("New = %v, %v, want a nil client and an error", client, err)
	}
}

func TestVersion(t *testing.T) {
	if Version != transport.Version {
		t.Errorf("Version = %q, want transport.Version %q", Version, transport.Version)
	}
	var userAgent string
	double := roundTripFunc(func(request *http.Request) (*http.Response, error) {
		userAgent = request.Header.Get("User-Agent")
		return &http.Response{StatusCode: http.StatusNotFound, Body: io.NopCloser(strings.NewReader(`{}`)), Request: request}, nil
	})
	client, err := New("sk-test-x", WithSandbox(), WithHTTPClient(&http.Client{Transport: double}))
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	if _, err := client.ExchangeRates.Get(t.Context(), shared.CurrencyUSD, shared.CurrencyMXN); err == nil {
		t.Fatal("error = nil, want the 404 APIError")
	}
	if want := "bridge-sdk-go/" + Version; userAgent != want {
		t.Errorf("User-Agent = %q, want %q", userAgent, want)
	}
}
