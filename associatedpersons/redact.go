package associatedpersons

import (
	"fmt"
	"io"
	"log/slog"
	"strconv"
)

// What fmt and slog print for a CreateParams.
const (
	redacted             = "[REDACTED]"
	redactedCreateParams = "associatedpersons.CreateParams{" + redacted + "}"
)

// String returns associatedpersons.AssociatedPerson{ID: ..., HasOwnership:
// ..., HasControl: ..., IsSigner: ...}, where each flag prints true, false or
// unset. It never shows personal data or the raw bytes.
func (a AssociatedPerson) String() string {
	return "associatedpersons.AssociatedPerson{ID: " + a.ID +
		", HasOwnership: " + flagText(a.HasOwnership) +
		", HasControl: " + flagText(a.HasControl) +
		", IsSigner: " + flagText(a.IsSigner) + "}"
}

// GoString returns String, so %#v never shows personal data or the raw bytes.
func (a AssociatedPerson) GoString() string {
	return a.String()
}

// Format writes GoString for %#v and String for every other verb and flag, so
// no verb can show personal data or the raw bytes.
func (a AssociatedPerson) Format(state fmt.State, verb rune) {
	text := a.String()
	if verb == 'v' && state.Flag('#') {
		text = a.GoString()
	}
	// fmt.State offers no way to report a write error from Format.
	_, _ = io.WriteString(state, text)
}

// LogValue returns a slog group of id, has_ownership, has_control and
// is_signer, each flag as true, false or unset. It never shows personal data
// or the raw bytes.
func (a AssociatedPerson) LogValue() slog.Value {
	return slog.GroupValue(
		slog.String("id", a.ID),
		slog.String("has_ownership", flagText(a.HasOwnership)),
		slog.String("has_control", flagText(a.HasControl)),
		slog.String("is_signer", flagText(a.IsSigner)),
	)
}

// flagText returns "unset" for nil and "true" or "false" otherwise.
func flagText(flag *bool) string {
	if flag == nil {
		return "unset"
	}
	return strconv.FormatBool(*flag)
}

// Format writes associatedpersons.CreateParams{[REDACTED]} for every verb and
// flag.
func (p CreateParams) Format(state fmt.State, _ rune) {
	// fmt.State offers no way to report a write error from Format.
	_, _ = io.WriteString(state, redactedCreateParams)
}

// String returns associatedpersons.CreateParams{[REDACTED]}.
func (p CreateParams) String() string {
	return redactedCreateParams
}

// LogValue returns [REDACTED] so slog never prints the params.
func (p CreateParams) LogValue() slog.Value {
	return slog.StringValue(redacted)
}
