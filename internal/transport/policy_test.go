package transport

import (
	"errors"
	"net/http"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/massigerardi/bridgexyz-sdk/shared"
)

const verifyPath = "/customers/c/external_accounts/e/verify"

func TestPolicy(t *testing.T) {
	body := map[string]string{"a": "b"}
	tests := []struct {
		name      string
		request   Request
		wantErr   error
		wantField string
	}{
		{"POST empty key", Request{Method: http.MethodPost, Path: "/transfers", Body: body}, shared.ErrIdempotencyKeyRequired, ""},
		{"POST blank key", Request{Method: http.MethodPost, Path: "/transfers", Body: body, IdempotencyKey: "   "}, shared.ErrIdempotencyKeyRequired, ""},
		{"POST CRLF key", Request{Method: http.MethodPost, Path: "/transfers", Body: body, IdempotencyKey: "k\r\nX-Evil: 1"}, shared.ErrIdempotencyKeyRequired, ""},
		{"POST NUL key", Request{Method: http.MethodPost, Path: "/transfers", Body: body, IdempotencyKey: "k\x00"}, shared.ErrIdempotencyKeyRequired, ""},
		{"POST keyed with body", Request{Method: http.MethodPost, Path: "/transfers", Body: body, IdempotencyKey: "k1"}, nil, ""},
		{"POST keyed bodiless", Request{Method: http.MethodPost, Path: "/customers/c/external_accounts/e/deactivate", IdempotencyKey: "k1"}, nil, ""},
		{"verify with key", Request{Method: http.MethodPost, Path: verifyPath, IdempotencyKey: "k1"}, shared.ErrIdempotencyKeyNotAllowed, ""},
		{"verify with blank key", Request{Method: http.MethodPost, Path: verifyPath, IdempotencyKey: " "}, shared.ErrIdempotencyKeyNotAllowed, ""},
		{"verify with body", Request{Method: http.MethodPost, Path: verifyPath, Body: body}, shared.ErrBodyNotAllowed, ""},
		{"verify with key and body", Request{Method: http.MethodPost, Path: verifyPath, Body: body, IdempotencyKey: "k1"}, shared.ErrIdempotencyKeyNotAllowed, ""},
		{"verify keyless bodiless", Request{Method: http.MethodPost, Path: verifyPath}, nil, ""},
		{"verify extra segment", Request{Method: http.MethodPost, Path: verifyPath + "/x"}, shared.ErrIdempotencyKeyRequired, ""},
		{"verify suffix", Request{Method: http.MethodPost, Path: verifyPath + "2"}, shared.ErrIdempotencyKeyRequired, ""},
		{"verify escaped slash in id", Request{Method: http.MethodPost, Path: "/customers/a%2Fb/external_accounts/e/verify"}, shared.ErrIdempotencyKeyRequired, ""},
		{"GET with key", Request{Method: http.MethodGet, Path: "/exchange_rates", IdempotencyKey: "k1"}, shared.ErrIdempotencyKeyNotAllowed, ""},
		{"GET with blank key", Request{Method: http.MethodGet, Path: "/exchange_rates", IdempotencyKey: " "}, shared.ErrIdempotencyKeyNotAllowed, ""},
		{"PUT with key", Request{Method: http.MethodPut, Path: "/customers/c", Body: body, IdempotencyKey: "k1"}, shared.ErrIdempotencyKeyNotAllowed, ""},
		{"DELETE with key", Request{Method: http.MethodDelete, Path: "/customers/c", IdempotencyKey: "k1"}, shared.ErrIdempotencyKeyNotAllowed, ""},
		{"GET with body", Request{Method: http.MethodGet, Path: "/exchange_rates", Body: body}, shared.ErrBodyNotAllowed, ""},
		{"DELETE with body", Request{Method: http.MethodDelete, Path: "/customers/c", Body: body}, shared.ErrBodyNotAllowed, ""},
		{"GET", Request{Method: http.MethodGet, Path: "/exchange_rates"}, nil, ""},
		{"PUT with body", Request{Method: http.MethodPut, Path: "/customers/c", Body: body}, nil, ""},
		{"DELETE", Request{Method: http.MethodDelete, Path: "/customers/c"}, nil, ""},
		{"PATCH", Request{Method: http.MethodPatch, Path: "/customers/c"}, nil, "method"},
		{"lower-case get", Request{Method: "get", Path: "/exchange_rates"}, nil, "method"},
		{"empty method", Request{Path: "/exchange_rates"}, nil, "method"},
		{"PATCH with key and body", Request{Method: http.MethodPatch, Path: "/customers/c", Body: body, IdempotencyKey: "k1"}, nil, "method"},
		{"POST dot-dot path with empty key", Request{Method: http.MethodPost, Path: "/a/..", Body: body}, nil, "path"},
		{"GET dot-dot path with body", Request{Method: http.MethodGet, Path: "/a/..", Body: body}, nil, "path"},
		{"bad method on dot-dot path", Request{Method: "get", Path: "/a/.."}, nil, "path"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			var calls atomic.Int64
			client, err := New("sk-test-x", true, countingClient(&calls))
			if err != nil {
				t.Fatalf("New: %v", err)
			}
			err = client.Send(t.Context(), test.request, nil)
			switch {
			case test.wantField != "":
				validation, ok := errors.AsType[*shared.ValidationError](err)
				if !ok || validation.Field != test.wantField {
					t.Fatalf("error = %v, want a ValidationError for %s", err, test.wantField)
				}
			case test.wantErr != nil:
				if !errors.Is(err, test.wantErr) {
					t.Fatalf("error = %v, want %v", err, test.wantErr)
				}
			case err != nil:
				t.Fatalf("error = %v, want nil", err)
			}
			wantCalls := int64(0)
			if err == nil {
				wantCalls = 1
			}
			if calls.Load() != wantCalls {
				t.Errorf("calls = %d, want %d", calls.Load(), wantCalls)
			}
			for _, secret := range []string{"k\r\nX-Evil", "k1"} {
				if err != nil && strings.Contains(err.Error(), secret) {
					t.Errorf("error %q echoes the key", err.Error())
				}
			}
			if test.request.Method != "" && err != nil && test.wantField == "method" && strings.Contains(err.Error(), test.request.Method) {
				t.Errorf("error %q echoes the method", err.Error())
			}
		})
	}
}

func TestCheckPath(t *testing.T) {
	refused := []string{
		"", "x", "/", "/a//b", "/a/", "/a?b", "/a#b", "/a\\b", "/a b", "/a\x01",
		"/a/.", "/a/..", "/a/%2e%2e", "/a/%2E", "/a/%zz",
		"/a/%0A", "/a/%0d%0a", "/a/%00", "/a/x%7F",
	}
	for _, path := range refused {
		t.Run("refuses "+path, func(t *testing.T) {
			err := checkPath(path)
			validation, ok := errors.AsType[*shared.ValidationError](err)
			if !ok || validation.Field != "path" {
				t.Fatalf("error = %v, want a ValidationError for path", err)
			}
			if path != "" && strings.Contains(err.Error(), path) {
				t.Errorf("error %q contains the path", err.Error())
			}
		})
	}
	for _, path := range []string{"/customers/cus_1/wallets", "/customers/a%2Fb", "/a/b%20c"} {
		t.Run("accepts "+path, func(t *testing.T) {
			if err := checkPath(path); err != nil {
				t.Errorf("error = %v, want nil", err)
			}
		})
	}
}
