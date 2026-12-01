package shared

import (
	"errors"
	"fmt"
	"testing"
)

func TestIsPredicates(t *testing.T) {
	tests := []struct {
		name      string
		predicate func(error) bool
		match     error
	}{
		{"IsNotFound", IsNotFound, &APIError{StatusCode: 404}},
		{"IsUnauthorized", IsUnauthorized, &APIError{StatusCode: 401}},
		{"IsForbidden", IsForbidden, &APIError{StatusCode: 403}},
		{"IsConflict", IsConflict, &APIError{StatusCode: 409}},
		{"IsRateLimited", IsRateLimited, &APIError{StatusCode: 429}},
		{"IsValidation 400", IsValidation, &APIError{StatusCode: 400}},
		{"IsValidation 422", IsValidation, &APIError{StatusCode: 422}},
		{"IsValidation local", IsValidation, &ValidationError{Field: "from", Message: "is required"}},
		{"IsIdempotencyConflict", IsIdempotencyConflict, &APIError{StatusCode: 422, Code: "Bad Idempotency Key"}},
		{"IsDeveloperLimitsExceeded", IsDeveloperLimitsExceeded, &APIError{StatusCode: 403, Code: "developer_limits_exceeded"}},
		{"IsServerError 500", IsServerError, &APIError{StatusCode: 500}},
		{"IsServerError 599", IsServerError, &APIError{StatusCode: 599}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if !test.predicate(fmt.Errorf("wrap: %w", test.match)) {
				t.Errorf("%s(wrapped %v) = false, want true", test.name, test.match)
			}
			if test.predicate(nil) {
				t.Errorf("%s(nil) = true, want false", test.name)
			}
			if test.predicate(errors.New("x")) {
				t.Errorf("%s(errors.New) = true, want false", test.name)
			}
		})
	}
}

func TestIsPredicatesMismatch(t *testing.T) {
	tests := []struct {
		name      string
		predicate func(error) bool
		err       error
	}{
		{"IsServerError 499", IsServerError, &APIError{StatusCode: 499}},
		{"IsServerError 600", IsServerError, &APIError{StatusCode: 600}},
		{"IsIdempotencyConflict other code", IsIdempotencyConflict, &APIError{StatusCode: 422, Code: "Missing Idempotency Key"}},
		{"IsIdempotencyConflict 400", IsIdempotencyConflict, &APIError{StatusCode: 400, Code: "Bad Idempotency Key"}},
		{"IsDeveloperLimitsExceeded plain 403", IsDeveloperLimitsExceeded, &APIError{StatusCode: 403}},
		{"IsRateLimited on developer limits", IsRateLimited, &APIError{StatusCode: 403, Code: "developer_limits_exceeded"}},
		{"IsNotFound 400", IsNotFound, &APIError{StatusCode: 400}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if test.predicate(fmt.Errorf("wrap: %w", test.err)) {
				t.Errorf("%s(%v) = true, want false", test.name, test.err)
			}
		})
	}
}

func TestIsOverlaps(t *testing.T) {
	idempotency := fmt.Errorf("wrap: %w", &APIError{StatusCode: 422, Code: "Bad Idempotency Key"})
	if !IsValidation(idempotency) || !IsIdempotencyConflict(idempotency) {
		t.Error("422 Bad Idempotency Key: want both IsValidation and IsIdempotencyConflict")
	}
	limits := fmt.Errorf("wrap: %w", &APIError{StatusCode: 403, Code: "developer_limits_exceeded"})
	if !IsForbidden(limits) || !IsDeveloperLimitsExceeded(limits) {
		t.Error("403 developer_limits_exceeded: want both IsForbidden and IsDeveloperLimitsExceeded")
	}
}
