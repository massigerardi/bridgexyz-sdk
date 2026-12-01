package shared

import (
	"bytes"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"strconv"
	"strings"
	"testing"
	"time"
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

func TestAPIErrorNoLeaks(t *testing.T) {
	apiErr := APIError{
		StatusCode:   400,
		Code:         "invalid_parameters",
		Message:      "MSG-SENTINEL",
		Location:     "body",
		Fields:       []string{"amount"},
		FieldReasons: map[string]string{"amount": "REASON-SENTINEL"},
		RequestID:    "req_abc",
		RetryAfter:   2 * time.Second,
		Method:       "POST",
		Path:         "/transfers",
		RawBody:      []byte(`{"message":"BODY-SENTINEL"}`),
	}
	apiErrorLeaks(t, apiErr, "MSG-SENTINEL", "REASON-SENTINEL", "BODY-SENTINEL")
}

func TestAPIErrorLeakEncodings(t *testing.T) {
	raw := []byte("BODY-SENTINEL")
	for _, output := range []string{string(raw), hex.EncodeToString(raw), fmt.Sprintf("%d", raw)} {
		if !containsSentinel(output, "BODY-SENTINEL") {
			t.Errorf("containsSentinel(%q) = false, want true", output)
		}
	}
}

// apiErrorLeaks fails the test when any sentinel appears, as text, lowercase
// hex or space-separated decimal bytes, in the fmt output of apiErr or
// &apiErr under every verb, or in slog text and JSON output.
func apiErrorLeaks(t *testing.T, apiErr APIError, sentinels ...string) {
	t.Helper()
	var outputs []string
	for _, verb := range []string{"%v", "%+v", "%#v", "%s", "%q", "%x", "%d"} {
		outputs = append(outputs, fmt.Sprintf(verb, apiErr), fmt.Sprintf(verb, &apiErr))
	}
	handlers := []func(io.Writer) slog.Handler{
		func(writer io.Writer) slog.Handler { return slog.NewTextHandler(writer, nil) },
		func(writer io.Writer) slog.Handler { return slog.NewJSONHandler(writer, nil) },
	}
	for _, newHandler := range handlers {
		var buffer bytes.Buffer
		slog.New(newHandler(&buffer)).Info("failed", "value", apiErr, "pointer", &apiErr)
		outputs = append(outputs, buffer.String())
	}
	for _, output := range outputs {
		for _, sentinel := range sentinels {
			if containsSentinel(output, sentinel) {
				t.Errorf("output leaks %s: %s", sentinel, output)
			}
		}
	}
}

// containsSentinel reports whether output holds sentinel as text, as
// lowercase hex or as space-separated decimal bytes.
func containsSentinel(output, sentinel string) bool {
	decimals := make([]string, len(sentinel))
	for index := range len(sentinel) {
		decimals[index] = strconv.Itoa(int(sentinel[index]))
	}
	return strings.Contains(output, sentinel) ||
		strings.Contains(output, hex.EncodeToString([]byte(sentinel))) ||
		strings.Contains(output, strings.Join(decimals, " "))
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
