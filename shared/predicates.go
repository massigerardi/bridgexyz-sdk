package shared

import (
	"errors"
	"net/http"
	"slices"
)

// Bridge error codes matched by the predicates.
const (
	// codeBadIdempotencyKey is the error answered for a reused idempotency
	// key, observed in sandbox on 2026-10-27 (CD-14).
	codeBadIdempotencyKey = "Bad Idempotency Key"
	// codeDeveloperLimitsExceeded is Bridge's transaction-volume limit (CD-13).
	codeDeveloperLimitsExceeded = "developer_limits_exceeded"
)

// IsNotFound reports whether err contains an *APIError with status 404.
func IsNotFound(err error) bool {
	return hasStatus(err, http.StatusNotFound)
}

// IsUnauthorized reports whether err contains an *APIError with status 401.
func IsUnauthorized(err error) bool {
	return hasStatus(err, http.StatusUnauthorized)
}

// IsForbidden reports whether err contains an *APIError with status 403. It
// is also true for developer_limits_exceeded, so check
// IsDeveloperLimitsExceeded first.
func IsForbidden(err error) bool {
	return hasStatus(err, http.StatusForbidden)
}

// IsConflict reports whether err contains an *APIError with status 409.
func IsConflict(err error) bool {
	return hasStatus(err, http.StatusConflict)
}

// IsRateLimited reports whether err contains an *APIError with status 429.
// APIError.RetryAfter carries the Retry-After header; the SDK never retries.
func IsRateLimited(err error) bool {
	return hasStatus(err, http.StatusTooManyRequests)
}

// IsValidation reports whether err contains an *APIError with status 400 or
// 422, or a *ValidationError from a local check. It is also true for an
// idempotency conflict, so check IsIdempotencyConflict first.
func IsValidation(err error) bool {
	if _, ok := errors.AsType[*ValidationError](err); ok {
		return true
	}
	return hasStatus(err, http.StatusBadRequest, http.StatusUnprocessableEntity)
}

// IsIdempotencyConflict reports whether err contains an *APIError with status
// 422 and Code "Bad Idempotency Key": the idempotency key was already used on
// a request with a different body (CD-14). Bridge's docs also list the 400
// codes duplicate_record and not_truly_idempotent for this case; they are not
// matched until they are observed.
func IsIdempotencyConflict(err error) bool {
	return hasCode(err, http.StatusUnprocessableEntity, codeBadIdempotencyKey)
}

// IsDeveloperLimitsExceeded reports whether err contains an *APIError with
// status 403 and Code developer_limits_exceeded. This is Bridge's
// developer-level transaction-volume limit, not throttling, and retrying does
// not help (CD-13). Check it before IsForbidden.
func IsDeveloperLimitsExceeded(err error) bool {
	return hasCode(err, http.StatusForbidden, codeDeveloperLimitsExceeded)
}

// IsServerError reports whether err contains an *APIError with a status from
// 500 to 599.
func IsServerError(err error) bool {
	apiErr, ok := errors.AsType[*APIError](err)
	return ok && apiErr.StatusCode >= 500 && apiErr.StatusCode <= 599
}

// hasStatus reports whether err contains an *APIError with one of statuses.
func hasStatus(err error, statuses ...int) bool {
	apiErr, ok := errors.AsType[*APIError](err)
	return ok && slices.Contains(statuses, apiErr.StatusCode)
}

// hasCode reports whether err contains an *APIError with status and code.
func hasCode(err error, status int, code string) bool {
	apiErr, ok := errors.AsType[*APIError](err)
	return ok && apiErr.StatusCode == status && apiErr.Code == code
}
