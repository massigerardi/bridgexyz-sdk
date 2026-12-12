package transport

import (
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/massigerardi/bridgexyz-sdk/shared"
)

// roundTripFunc lets a plain function serve as the http.RoundTripper of an
// injected client, so tests never open a socket.
type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(request *http.Request) (*http.Response, error) {
	return f(request)
}

// failingReader is a response body whose every Read fails.
type failingReader struct{}

func (failingReader) Read([]byte) (int, error) {
	return 0, io.ErrUnexpectedEOF
}

// sendWith calls Get /exchange_rates through a Client whose transport answers
// with status and body.
func sendWith(t *testing.T, status int, body io.Reader) error {
	t.Helper()
	double := roundTripFunc(func(request *http.Request) (*http.Response, error) {
		return &http.Response{
			StatusCode: status,
			Header:     http.Header{"X-Request-Id": {"req_1"}},
			Body:       io.NopCloser(body),
			Request:    request,
		}, nil
	})
	client, err := New("sk-test-fake", true, &http.Client{Transport: double})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	var out struct {
		MidmarketRate string `json:"midmarket_rate"`
	}
	return client.Get(t.Context(), "/exchange_rates", nil, &out)
}

func TestSendAPIError(t *testing.T) {
	err := sendWith(t, http.StatusNotFound, strings.NewReader(`{"code":"not_found","message":"MSG-SENTINEL"}`))
	apiErr, ok := errors.AsType[*shared.APIError](err)
	if !ok {
		t.Fatalf("error %v is not *shared.APIError", err)
	}
	if apiErr.StatusCode != http.StatusNotFound || apiErr.Code != "not_found" || apiErr.RequestID != "req_1" {
		t.Errorf("APIError = %#v, want 404 not_found req_1", apiErr)
	}
	if apiErr.Method != http.MethodGet || apiErr.Path != "/exchange_rates" {
		t.Errorf("request = %s %s, want GET /exchange_rates", apiErr.Method, apiErr.Path)
	}
}

func TestSendUnreadableResponse(t *testing.T) {
	tests := []struct {
		name   string
		status int
		body   io.Reader
	}{
		{"undecodable 200", http.StatusOK, strings.NewReader(`{"midmarket_rate":`)},
		{"unreadable 200", http.StatusOK, failingReader{}},
		{"unreadable 503", http.StatusServiceUnavailable, failingReader{}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			err := sendWith(t, test.status, test.body)
			unreadable, ok := errors.AsType[*shared.UnreadableResponseError](err)
			if !ok {
				t.Fatalf("error %v is not *shared.UnreadableResponseError", err)
			}
			if unreadable.StatusCode != test.status {
				t.Errorf("StatusCode = %d, want %d", unreadable.StatusCode, test.status)
			}
		})
	}
}

func TestSendUnreadableRejectedResponse(t *testing.T) {
	err := sendWith(t, http.StatusNotFound, failingReader{})
	if err == nil {
		t.Fatal("error = nil, want a read error")
	}
	if _, ok := errors.AsType[*shared.UnreadableResponseError](err); ok {
		t.Errorf("error %v is an UnreadableResponseError, want a plain read error", err)
	}
	if !errors.Is(err, io.ErrUnexpectedEOF) {
		t.Errorf("error %v does not wrap io.ErrUnexpectedEOF", err)
	}
}
