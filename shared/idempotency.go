package shared

import (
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
// Every fmt verb and slog print [REDACTED]. Read the raw value with
// string(key).
type IdempotencyKey string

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
