package transport

import (
	"bytes"
	"context"
	"errors"
	"io"
	"net/http"
	"net/url"
	"strings"
	"testing"

	"github.com/massigerardi/bridgexyz-sdk/shared"
)

func TestSend_Headers(t *testing.T) {
	const apiKey = "sk-test-headers"
	var recorded *http.Request
	double := roundTripFunc(func(request *http.Request) (*http.Response, error) {
		recorded = request
		return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader(`{}`)), Request: request}, nil
	})
	client, err := New(apiKey, true, &http.Client{Transport: double})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	if err := client.Get(t.Context(), "/exchange_rates", nil, nil); err != nil {
		t.Fatalf("Get: %v", err)
	}
	if recorded.Header.Get("Api-Key") != apiKey {
		t.Error("Api-Key header does not carry the API key")
	}
	for _, name := range []string{"Accept", "Content-Type"} {
		if got := recorded.Header.Get(name); got != "application/json" {
			t.Errorf("%s = %q, want application/json", name, got)
		}
	}
	if got, want := recorded.Header.Get("User-Agent"), "bridge-sdk-go/"+Version; got != want {
		t.Errorf("User-Agent = %q, want %q", got, want)
	}
}

func TestSend_Redirect(t *testing.T) {
	followRedirect := func(*http.Request, []*http.Request) error { return nil }
	tests := []struct {
		name          string
		status        int
		checkRedirect func(*http.Request, []*http.Request) error
	}{
		{"302 default copy", http.StatusFound, nil},
		{"302 caller follows redirects", http.StatusFound, followRedirect},
		{"307 default copy", http.StatusTemporaryRedirect, nil},
		{"307 caller follows redirects", http.StatusTemporaryRedirect, followRedirect},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			var hosts []string
			double := roundTripFunc(func(request *http.Request) (*http.Response, error) {
				hosts = append(hosts, request.URL.Host)
				return &http.Response{
					StatusCode: test.status,
					Header:     http.Header{"Location": {"https://evil.example/x"}},
					Body:       io.NopCloser(strings.NewReader("")),
					Request:    request,
				}, nil
			})
			client, err := New("sk-test-x", true, &http.Client{Transport: double, CheckRedirect: test.checkRedirect})
			if err != nil {
				t.Fatalf("New: %v", err)
			}
			err = client.Get(t.Context(), "/exchange_rates", nil, nil)
			if len(hosts) != 1 {
				t.Fatalf("calls = %d (%v), want 1", len(hosts), hosts)
			}
			if hosts[0] != "api.sandbox.bridge.xyz" {
				t.Errorf("host = %s, want api.sandbox.bridge.xyz", hosts[0])
			}
			apiErr, ok := errors.AsType[*shared.APIError](err)
			if !ok {
				t.Fatalf("error %v is not *shared.APIError", err)
			}
			if apiErr.StatusCode != test.status {
				t.Errorf("StatusCode = %d, want %d", apiErr.StatusCode, test.status)
			}
		})
	}
}

// paddedJSON returns a JSON object padded with trailing spaces to size bytes.
func paddedJSON(size int) io.Reader {
	const object = `{"midmarket_rate":"20.00025"}`
	return io.MultiReader(strings.NewReader(object), bytes.NewReader(bytes.Repeat([]byte(" "), size-len(object))))
}

func TestSend_ResponseCap(t *testing.T) {
	t.Run("exactly 10 MiB decodes", func(t *testing.T) {
		if err := sendWith(t, http.StatusOK, paddedJSON(10485760)); err != nil {
			t.Fatalf("error = %v, want nil", err)
		}
	})
	t.Run("one byte over on 200", func(t *testing.T) {
		err := sendWith(t, http.StatusOK, paddedJSON(10485761))
		if !errors.Is(err, shared.ErrResponseTooLarge) {
			t.Fatalf("error = %v, want ErrResponseTooLarge", err)
		}
		unreadable, ok := errors.AsType[*shared.UnreadableResponseError](err)
		if !ok {
			t.Fatalf("error %v is not *shared.UnreadableResponseError", err)
		}
		if unreadable.StatusCode != http.StatusOK {
			t.Errorf("StatusCode = %d, want 200", unreadable.StatusCode)
		}
		if !strings.Contains(err.Error(), "GET /exchange_rates") {
			t.Errorf("error %q does not name GET /exchange_rates", err.Error())
		}
	})
	t.Run("oversized 404", func(t *testing.T) {
		err := sendWith(t, http.StatusNotFound, paddedJSON(10485761))
		if !errors.Is(err, shared.ErrResponseTooLarge) {
			t.Fatalf("error = %v, want ErrResponseTooLarge", err)
		}
	})
}

func TestSend_TransportError(t *testing.T) {
	double := roundTripFunc(func(*http.Request) (*http.Response, error) {
		return nil, context.DeadlineExceeded
	})
	client, err := New("sk-test-x", true, &http.Client{Transport: double})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	err = client.Get(t.Context(), "/exchange_rates", url.Values{"from": {"usd"}, "to": {"mxn"}}, nil)
	if err == nil {
		t.Fatal("error = nil, want a transport error")
	}
	if text := err.Error(); strings.Contains(text, "?") || strings.Contains(text, "from=") {
		t.Errorf("error %q echoes the query", text)
	}
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Errorf("error %v does not wrap context.DeadlineExceeded", err)
	}
	if _, ok := errors.AsType[*url.Error](err); !ok {
		t.Errorf("error %v does not wrap *url.Error", err)
	}
}
