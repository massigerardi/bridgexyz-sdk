package transport

import (
	"bytes"
	"errors"
	"io"
	"net/http"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/massigerardi/bridgexyz-sdk/shared"
)

// sentRequest is what the recording double saw of one request.
type sentRequest struct {
	method        string
	path          string
	header        http.Header
	body          []byte
	contentLength int64
	hasGetBody    bool
}

// recordingClient returns a Client whose transport appends every request it
// receives to sent and answers 200 with an empty JSON object.
func recordingClient(t *testing.T, sent *[]sentRequest) *Client {
	t.Helper()
	double := roundTripFunc(func(request *http.Request) (*http.Response, error) {
		body, err := io.ReadAll(request.Body)
		if err != nil {
			return nil, err
		}
		*sent = append(*sent, sentRequest{
			method:        request.Method,
			path:          request.URL.Path,
			header:        request.Header,
			body:          body,
			contentLength: request.ContentLength,
			hasGetBody:    request.GetBody != nil,
		})
		return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader(`{}`)), Request: request}, nil
	})
	client, err := New("sk-test-x", true, &http.Client{Transport: double})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	return client
}

func TestVerbs(t *testing.T) {
	type out struct{}
	tests := []struct {
		name       string
		call       func(*Client) error
		wantMethod string
		wantPath   string
		wantKey    string
		wantBody   string
	}{
		{"Get", func(c *Client) error { return c.Get(t.Context(), "/exchange_rates", nil, &out{}) }, http.MethodGet, "/v0/exchange_rates", "", ""},
		{"Post", func(c *Client) error {
			return c.Post(t.Context(), "/transfers", "k1", map[string]string{"a": "b"}, &out{})
		}, http.MethodPost, "/v0/transfers", "k1", `{"a":"b"}`},
		{"PostBodiless", func(c *Client) error {
			return c.PostBodiless(t.Context(), "/customers/c/external_accounts/e/deactivate", "k1", &out{})
		}, http.MethodPost, "/v0/customers/c/external_accounts/e/deactivate", "k1", ""},
		{"PostKeyless", func(c *Client) error { return c.PostKeyless(t.Context(), verifyPath, &out{}) }, http.MethodPost, "/v0" + verifyPath, "", ""},
		{"Put", func(c *Client) error {
			return c.Put(t.Context(), "/customers/c", map[string]string{"a": "b"}, &out{})
		}, http.MethodPut, "/v0/customers/c", "", `{"a":"b"}`},
		{"Delete", func(c *Client) error { return c.Delete(t.Context(), "/customers/c", &out{}) }, http.MethodDelete, "/v0/customers/c", "", ""},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			var sent []sentRequest
			if err := test.call(recordingClient(t, &sent)); err != nil {
				t.Fatalf("%s: %v", test.name, err)
			}
			if len(sent) != 1 {
				t.Fatalf("calls = %d, want 1", len(sent))
			}
			request := sent[0]
			if request.method != test.wantMethod || request.path != test.wantPath {
				t.Errorf("request = %s %s, want %s %s", request.method, request.path, test.wantMethod, test.wantPath)
			}
			keys := request.header.Values("Idempotency-Key")
			if test.wantKey == "" && len(keys) != 0 {
				t.Errorf("Idempotency-Key = %q, want no header", keys)
			}
			if test.wantKey != "" && (len(keys) != 1 || keys[0] != test.wantKey) {
				t.Errorf("Idempotency-Key = %q, want [%s]", keys, test.wantKey)
			}
			if string(request.body) != test.wantBody {
				t.Errorf("body = %q, want %q", request.body, test.wantBody)
			}
			if request.contentLength != int64(len(test.wantBody)) {
				t.Errorf("ContentLength = %d, want %d", request.contentLength, len(test.wantBody))
			}
			if test.wantBody != "" && !request.hasGetBody {
				t.Error("GetBody is nil, want it set so net/http can replay the body")
			}
			if got := request.header.Get("Content-Type"); got != "application/json" {
				t.Errorf("Content-Type = %q, want application/json", got)
			}
		})
	}
}

func TestVerbs_PostNilBody(t *testing.T) {
	bodies := map[string]any{
		"nil":             nil,
		"nil pointer":     (*struct{})(nil),
		"nil map":         map[string]string(nil),
		"nil slice":       []string(nil),
		"nil any pointer": (*any)(nil),
	}
	for name, body := range bodies {
		t.Run(name, func(t *testing.T) {
			var calls atomic.Int64
			client, err := New("sk-test-x", true, countingClient(&calls))
			if err != nil {
				t.Fatalf("New: %v", err)
			}
			err = client.Post(t.Context(), "/transfers", "k1", body, nil)
			validation, ok := errors.AsType[*shared.ValidationError](err)
			if !ok || validation.Field != "body" {
				t.Fatalf("error = %v, want a ValidationError for body", err)
			}
			if calls.Load() != 0 {
				t.Errorf("calls = %d, want 0", calls.Load())
			}
		})
	}
}

func TestVerbs_SameKeySameBytes(t *testing.T) {
	type transfer struct {
		Amount     string `json:"amount"`
		OnBehalfOf string `json:"on_behalf_of"`
	}
	var sent []sentRequest
	client := recordingClient(t, &sent)
	body := transfer{Amount: "10.50", OnBehalfOf: "cus_1"}
	for range 2 {
		if err := client.Post(t.Context(), "/transfers", "k1", body, nil); err != nil {
			t.Fatalf("Post: %v", err)
		}
	}
	if len(sent) != 2 {
		t.Fatalf("calls = %d, want 2", len(sent))
	}
	if first, second := sent[0].header.Get("Idempotency-Key"), sent[1].header.Get("Idempotency-Key"); first != "k1" || second != "k1" {
		t.Errorf("Idempotency-Key = %q, %q, want k1 twice", first, second)
	}
	if !bytes.Equal(sent[0].body, sent[1].body) {
		t.Errorf("bodies differ: %q and %q", sent[0].body, sent[1].body)
	}
}
