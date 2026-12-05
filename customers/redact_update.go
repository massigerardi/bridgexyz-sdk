package customers

import (
	"fmt"
	"io"
	"log/slog"
)

// What fmt prints for an UpdateIndividualParams and an UpdateBusinessParams.
const (
	redactedUpdateIndividualParams = "customers.UpdateIndividualParams{[REDACTED]}"
	redactedUpdateBusinessParams   = "customers.UpdateBusinessParams{[REDACTED]}"
)

// Format writes customers.UpdateIndividualParams{[REDACTED]} for every verb
// and flag, so no verb can show any field.
func (p UpdateIndividualParams) Format(state fmt.State, _ rune) {
	// fmt.State offers no way to report a write error from Format.
	_, _ = io.WriteString(state, redactedUpdateIndividualParams)
}

// String returns customers.UpdateIndividualParams{[REDACTED]}. It never shows
// any field.
func (p UpdateIndividualParams) String() string {
	return redactedUpdateIndividualParams
}

// LogValue returns [REDACTED] so slog never shows any field.
func (p UpdateIndividualParams) LogValue() slog.Value {
	return slog.StringValue("[REDACTED]")
}

// Format writes customers.UpdateBusinessParams{[REDACTED]} for every verb and
// flag, so no verb can show any field.
func (p UpdateBusinessParams) Format(state fmt.State, _ rune) {
	// fmt.State offers no way to report a write error from Format.
	_, _ = io.WriteString(state, redactedUpdateBusinessParams)
}

// String returns customers.UpdateBusinessParams{[REDACTED]}. It never shows
// any field.
func (p UpdateBusinessParams) String() string {
	return redactedUpdateBusinessParams
}

// LogValue returns [REDACTED] so slog never shows any field.
func (p UpdateBusinessParams) LogValue() slog.Value {
	return slog.StringValue("[REDACTED]")
}
