package shared

import (
	"errors"
	"fmt"
	"strings"
	"testing"
)

func TestAPIErrorError(t *testing.T) {
	tests := []struct {
		name   string
		apiErr APIError
		want   string
	}{
		{
			name:   "all parts",
			apiErr: APIError{Method: "POST", Path: "/transfers", StatusCode: 400, Code: "invalid_parameters", RequestID: "req_abc", Fields: []string{"amount", "currency"}, Message: "MSG-SENTINEL"},
			want:   "bridge: POST /transfers: HTTP 400 invalid_parameters (request req_abc) fields=amount,currency",
		},
		{
			name:   "no code",
			apiErr: APIError{Method: "GET", Path: "/x", StatusCode: 502, RequestID: "req_1"},
			want:   "bridge: GET /x: HTTP 502 (request req_1)",
		},
		{
			name:   "no code and no request id",
			apiErr: APIError{Method: "GET", Path: "/x", StatusCode: 502},
			want:   "bridge: GET /x: HTTP 502",
		},
		{
			name:   "code with spaces",
			apiErr: APIError{Method: "POST", Path: "/transfers", StatusCode: 422, Code: "Bad Idempotency Key", RequestID: "req_1"},
			want:   "bridge: POST /transfers: HTTP 422 Bad Idempotency Key (request req_1)",
		},
		{
			name:   "zero value",
			apiErr: APIError{},
			want:   "bridge: : HTTP 0",
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := test.apiErr.Error(); got != test.want {
				t.Errorf("Error() = %q, want %q", got, test.want)
			}
		})
	}
}

func TestAPIErrorFormat(t *testing.T) {
	apiErr := APIError{Method: "POST", Path: "/transfers", StatusCode: 400, Code: "invalid_parameters", RequestID: "req_abc", Fields: []string{"amount"}}
	if got := fmt.Sprintf("%v", &apiErr); got != apiErr.Error() {
		t.Errorf("%%v = %q, want Error()", got)
	}
	want := `&shared.APIError{StatusCode: 400, Code: "invalid_parameters", Method: "POST", Path: "/transfers", RequestID: "req_abc", Fields: []string{"amount"}, RetryAfter: 0}`
	if got := fmt.Sprintf("%#v", apiErr); got != want {
		t.Errorf("%%#v = %s, want %s", got, want)
	}
}

func TestValidationError(t *testing.T) {
	err := &ValidationError{Field: "from", Message: "is required"}
	if got, want := err.Error(), "bridge: invalid from: is required"; got != want {
		t.Errorf("Error() = %q, want %q", got, want)
	}
}

func TestSentinels(t *testing.T) {
	sentinels := []error{
		ErrSandboxOnly,
		ErrIdempotencyKeyRequired,
		ErrIdempotencyKeyNotAllowed,
		ErrKeyHostMismatch,
		ErrAPIKeyRequired,
		ErrResponseTooLarge,
		ErrBodyNotAllowed,
	}
	for _, sentinel := range sentinels {
		if !errors.Is(fmt.Errorf("x: %w", sentinel), sentinel) {
			t.Errorf("errors.Is does not match wrapped %q", sentinel)
		}
		if strings.Contains(sentinel.Error(), "sk-") {
			t.Errorf("sentinel %q contains sk-", sentinel)
		}
		if !strings.HasPrefix(sentinel.Error(), "bridge: ") {
			t.Errorf("sentinel %q lacks the bridge: prefix", sentinel)
		}
	}
}
