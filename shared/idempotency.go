package shared

import (
	"errors"
	"fmt"
	"io"
	"log/slog"
	"strings"
	"unicode"
)

// redacted replaces a secret or PII value in every formatted or logged output.
const redacted = "[REDACTED]"

// IdempotencyKey is the Idempotency-Key header value of a POST request.
//
// The caller owns keys and derives each one deterministically from the
// business operation, so a retry of the same operation reuses the same key.
// The SDK never generates a key and never retries. Reusing a key with a
// different body gets 422 Bad Idempotency Key (IsIdempotencyConflict, CD-14).
// Bridge does not document how long it keeps keys, so do not rely on any
// retention window (CD-10).
//
// Every fmt verb and slog print [REDACTED]; json.Marshal refuses the key.
// Read the raw value with string(key).
type IdempotencyKey string

// errIdempotencyKeyMarshal is returned by IdempotencyKey.MarshalJSON. It never
// contains the key.
var errIdempotencyKeyMarshal = errors.New("bridge: an IdempotencyKey is not JSON-encoded; use string(key)")

// Valid reports whether the key is non-blank and holds no control characters
// such as CR, LF, NUL or tab. Refusing control characters is the defence
// against header injection. There is no length limit.
func (k IdempotencyKey) Valid() bool {
	if strings.TrimSpace(string(k)) == "" {
		return false
	}
	return !strings.ContainsFunc(string(k), unicode.IsControl)
}

// Format writes [REDACTED] for every verb and flag.
func (k IdempotencyKey) Format(state fmt.State, _ rune) {
	// fmt.State offers no way to report a write error from Format.
	_, _ = io.WriteString(state, redacted)
}

// LogValue returns [REDACTED] so slog never prints the key.
func (k IdempotencyKey) LogValue() slog.Value {
	return slog.StringValue(redacted)
}

// MarshalJSON always returns an error, so neither json.Marshal nor slog's
// JSON handler can write the key, and no JSON can persist a placeholder in its
// place. Encode string(key) instead.
func (k IdempotencyKey) MarshalJSON() ([]byte, error) {
	return nil, errIdempotencyKeyMarshal
}
