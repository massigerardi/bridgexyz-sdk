package transport

import (
	"bytes"
	"errors"
	"net/http"
	"os"
	"slices"
	"testing"
	"time"

	"github.com/massigerardi/bridgexyz-sdk/internal/fakeserver"
	"github.com/massigerardi/bridgexyz-sdk/internal/testkit"
	"github.com/massigerardi/bridgexyz-sdk/shared"
)

// fixtureCase is one error fixture under testdata/errors/, the status it is
// served with and the checks its decoded *shared.APIError must pass.
type fixtureCase struct {
	name   string
	status int
	check  func(t *testing.T, err error, apiErr *shared.APIError)
}

var fixtureCases = []fixtureCase{
	{"400_invalid_parameters_key_object.json", http.StatusBadRequest, func(t *testing.T, err error, apiErr *shared.APIError) {
		fixtureExpect(t, apiErr.Code == "invalid_parameters", "Code = %q, want invalid_parameters", apiErr.Code)
		fixtureExpect(t, slices.Equal(apiErr.Fields, []string{"destination.amount"}), "Fields = %q, want [destination.amount]", apiErr.Fields)
		fixtureExpect(t, apiErr.FieldReasons != nil, "FieldReasons is nil, want the object form's reasons")
		fixtureExpect(t, shared.IsValidation(err), "IsValidation = false")
	}},
	{"400_invalid_parameters_key_string.json", http.StatusBadRequest, func(t *testing.T, err error, apiErr *shared.APIError) {
		fixtureExpect(t, slices.Equal(apiErr.Fields, []string{"amount", "currency"}), "Fields = %q, want [amount currency]", apiErr.Fields)
		fixtureExpect(t, apiErr.FieldReasons == nil, "FieldReasons = %v, want nil", apiErr.FieldReasons)
		fixtureExpect(t, shared.IsValidation(err), "IsValidation = false")
	}},
	{"401_not_allowed.json", http.StatusUnauthorized, func(t *testing.T, err error, apiErr *shared.APIError) {
		fixtureExpect(t, shared.IsUnauthorized(err), "IsUnauthorized = false")
		fixtureExpect(t, apiErr.Code == "not_allowed", "Code = %q, want not_allowed", apiErr.Code)
	}},
	{"403_developer_limits_exceeded.json", http.StatusForbidden, func(t *testing.T, err error, _ *shared.APIError) {
		fixtureExpect(t, shared.IsDeveloperLimitsExceeded(err), "IsDeveloperLimitsExceeded = false")
		fixtureExpect(t, shared.IsForbidden(err), "IsForbidden = false")
	}},
	{"404_not_found.json", http.StatusNotFound, func(t *testing.T, err error, _ *shared.APIError) {
		fixtureExpect(t, shared.IsNotFound(err), "IsNotFound = false")
	}},
	{"409_resource_state_conflict.json", http.StatusConflict, func(t *testing.T, err error, apiErr *shared.APIError) {
		fixtureExpect(t, shared.IsConflict(err), "IsConflict = false")
		fixtureExpect(t, apiErr.Code == "resource_state_conflict", "Code = %q, want resource_state_conflict", apiErr.Code)
	}},
	{"422_bad_idempotency_key.json", http.StatusUnprocessableEntity, func(t *testing.T, err error, apiErr *shared.APIError) {
		fixtureExpect(t, shared.IsIdempotencyConflict(err), "IsIdempotencyConflict = false")
		fixtureExpect(t, apiErr.Code == "Bad Idempotency Key", "Code = %q, want Bad Idempotency Key", apiErr.Code)
	}},
	{"429_rate_limited.json", http.StatusTooManyRequests, func(t *testing.T, err error, apiErr *shared.APIError) {
		fixtureExpect(t, shared.IsRateLimited(err), "IsRateLimited = false")
		fixtureExpect(t, apiErr.RetryAfter == 2*time.Second, "RetryAfter = %v, want 2s", apiErr.RetryAfter)
	}},
	{"500_unexpected.json", http.StatusInternalServerError, func(t *testing.T, err error, apiErr *shared.APIError) {
		fixtureExpect(t, shared.IsServerError(err), "IsServerError = false")
		fixtureExpect(t, apiErr.Code == "unexpected", "Code = %q, want unexpected", apiErr.Code)
	}},
	{"500_empty.json", http.StatusInternalServerError, func(t *testing.T, err error, apiErr *shared.APIError) {
		fixtureExpect(t, shared.IsServerError(err), "IsServerError = false")
		fixtureExpect(t, apiErr.Code == "", "Code = %q, want empty", apiErr.Code)
	}},
}

// TestErrorFixtures serves each testdata/errors/ fixture through the fake
// server and checks the *shared.APIError the transport decodes from it. It
// asserts fields and predicates, never error text.
func TestErrorFixtures(t *testing.T) {
	for _, test := range fixtureCases {
		t.Run(test.name, func(t *testing.T) {
			header := http.Header{"X-Request-Id": {"req_X1"}}
			if test.status == http.StatusTooManyRequests {
				header.Set("Retry-After", "2")
			}
			server := fakeserver.New(t, map[string]fakeserver.Route{
				"GET /probe": {Status: test.status, Fixture: "errors/" + test.name, Header: header},
			})
			client, err := New(fakeserver.APIKey, true, server.HTTPClient())
			if err != nil {
				t.Fatalf("New: %v", err)
			}
			want, err := os.ReadFile(testkit.Path(t, "testdata", "errors", test.name))
			if err != nil {
				t.Fatal(err)
			}
			err = client.Get(t.Context(), "/probe", nil, nil)
			apiErr, ok := errors.AsType[*shared.APIError](err)
			if !ok {
				t.Fatalf("error %v is not *shared.APIError", err)
			}
			fixtureExpect(t, apiErr.StatusCode == test.status, "StatusCode = %d, want %d", apiErr.StatusCode, test.status)
			fixtureExpect(t, bytes.Equal(apiErr.RawBody, want), "RawBody differs from the fixture file")
			fixtureExpect(t, apiErr.RequestID == "req_X1", "RequestID = %q, want req_X1", apiErr.RequestID)
			test.check(t, err, apiErr)
		})
	}
}

// fixtureExpect reports format with args when ok is false.
func fixtureExpect(t *testing.T, ok bool, format string, args ...any) {
	t.Helper()
	if !ok {
		t.Errorf(format, args...)
	}
}
