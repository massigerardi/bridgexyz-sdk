package shared

import (
	"fmt"
	"io"
	"log/slog"
)

// What fmt prints for each identity input.
const (
	redactedIdentifyingInformation = "shared.IdentifyingInformation{" + redacted + "}"
	redactedDocument               = "shared.Document{" + redacted + "}"
	redactedPlaceOfBirth           = "shared.PlaceOfBirth{" + redacted + "}"
)

// Format writes shared.IdentifyingInformation{[REDACTED]} for every verb and
// flag.
func (i IdentifyingInformation) Format(state fmt.State, _ rune) {
	// fmt.State offers no way to report a write error from Format.
	_, _ = io.WriteString(state, redactedIdentifyingInformation)
}

// String returns shared.IdentifyingInformation{[REDACTED]}.
func (i IdentifyingInformation) String() string {
	return redactedIdentifyingInformation
}

// LogValue returns [REDACTED] so slog never prints the identifying
// information.
func (i IdentifyingInformation) LogValue() slog.Value {
	return slog.StringValue(redacted)
}

// Format writes shared.Document{[REDACTED]} for every verb and flag.
func (d Document) Format(state fmt.State, _ rune) {
	// fmt.State offers no way to report a write error from Format.
	_, _ = io.WriteString(state, redactedDocument)
}

// String returns shared.Document{[REDACTED]}.
func (d Document) String() string {
	return redactedDocument
}

// LogValue returns [REDACTED] so slog never prints the document.
func (d Document) LogValue() slog.Value {
	return slog.StringValue(redacted)
}

// Format writes shared.PlaceOfBirth{[REDACTED]} for every verb and flag.
func (p PlaceOfBirth) Format(state fmt.State, _ rune) {
	// fmt.State offers no way to report a write error from Format.
	_, _ = io.WriteString(state, redactedPlaceOfBirth)
}

// String returns shared.PlaceOfBirth{[REDACTED]}.
func (p PlaceOfBirth) String() string {
	return redactedPlaceOfBirth
}

// LogValue returns [REDACTED] so slog never prints the place of birth.
func (p PlaceOfBirth) LogValue() slog.Value {
	return slog.StringValue(redacted)
}
