package customers

import (
	"fmt"
	"io"
	"log/slog"
)

// What fmt prints for a CreateBusinessParams and a BusinessAssociatedPerson.
const (
	redactedCreateBusinessParams     = "customers.CreateBusinessParams{[REDACTED]}"
	redactedBusinessAssociatedPerson = "customers.BusinessAssociatedPerson{[REDACTED]}"
)

// Format writes customers.CreateBusinessParams{[REDACTED]} for every verb and
// flag, so no verb can show any field.
func (p CreateBusinessParams) Format(state fmt.State, _ rune) {
	// fmt.State offers no way to report a write error from Format.
	_, _ = io.WriteString(state, redactedCreateBusinessParams)
}

// String returns customers.CreateBusinessParams{[REDACTED]}. It never shows
// any field.
func (p CreateBusinessParams) String() string {
	return redactedCreateBusinessParams
}

// LogValue returns [REDACTED] so slog never shows any field.
func (p CreateBusinessParams) LogValue() slog.Value {
	return slog.StringValue("[REDACTED]")
}

// Format writes customers.BusinessAssociatedPerson{[REDACTED]} for every verb
// and flag, so no verb can show any field.
func (p BusinessAssociatedPerson) Format(state fmt.State, _ rune) {
	// fmt.State offers no way to report a write error from Format.
	_, _ = io.WriteString(state, redactedBusinessAssociatedPerson)
}

// String returns customers.BusinessAssociatedPerson{[REDACTED]}. It never
// shows any field.
func (p BusinessAssociatedPerson) String() string {
	return redactedBusinessAssociatedPerson
}

// LogValue returns [REDACTED] so slog never shows any field.
func (p BusinessAssociatedPerson) LogValue() slog.Value {
	return slog.StringValue("[REDACTED]")
}
