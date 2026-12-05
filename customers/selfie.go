package customers

import (
	"fmt"
	"io"
	"log/slog"
)

// redactedLivenessSelfie is what fmt prints for a LivenessSelfie.
const redactedLivenessSelfie = "customers.LivenessSelfie{[REDACTED]}"

// LivenessSelfie is a selfie for Bridge's liveness check.
//
// A LivenessSelfie is PII: every fmt verb prints
// customers.LivenessSelfie{[REDACTED]} and slog prints [REDACTED].
type LivenessSelfie struct {
	// Image is the selfie as a base64 data URI, such as
	// "data:image/png;base64,...". Bridge requires it.
	Image string `json:"image"`
}

// Format writes customers.LivenessSelfie{[REDACTED]} for every verb and flag,
// so no verb can show the image.
func (s LivenessSelfie) Format(state fmt.State, _ rune) {
	// fmt.State offers no way to report a write error from Format.
	_, _ = io.WriteString(state, redactedLivenessSelfie)
}

// String returns customers.LivenessSelfie{[REDACTED]}. It never shows the
// image.
func (s LivenessSelfie) String() string {
	return redactedLivenessSelfie
}

// LogValue returns [REDACTED] so slog never shows the image.
func (s LivenessSelfie) LogValue() slog.Value {
	return slog.StringValue("[REDACTED]")
}
