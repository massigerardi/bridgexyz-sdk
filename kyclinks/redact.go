package kyclinks

import (
	"fmt"
	"io"
	"log/slog"
)

// What fmt and slog print for the types that never show their contents.
const (
	redactedCreateParams    = "kyclinks.CreateParams{[REDACTED]}"
	redactedRejectionReason = "kyclinks.RejectionReason{[REDACTED]}"
	redactedListParams      = "kyclinks.ListParams{[REDACTED]}"
)

// String returns kyclinks.KYCLink{ID: ..., CustomerID: ..., Type: ...,
// KYCStatus: ..., TosStatus: ...}. It never shows the name, email, URLs,
// rejection reasons or raw bytes.
func (l KYCLink) String() string {
	return "kyclinks.KYCLink{ID: " + l.ID +
		", CustomerID: " + l.CustomerID +
		", Type: " + string(l.Type) +
		", KYCStatus: " + string(l.KYCStatus) +
		", TosStatus: " + string(l.TosStatus) + "}"
}

// GoString returns String, so %#v never shows the name, email, URLs,
// rejection reasons or raw bytes.
func (l KYCLink) GoString() string {
	return l.String()
}

// Format writes GoString for %#v and String for every other verb and flag, so
// no verb can show the name, email, URLs, rejection reasons or raw bytes.
func (l KYCLink) Format(state fmt.State, verb rune) {
	text := l.String()
	if verb == 'v' && state.Flag('#') {
		text = l.GoString()
	}
	// fmt.State offers no way to report a write error from Format.
	_, _ = io.WriteString(state, text)
}

// LogValue returns a slog group of id, customer_id, type, kyc_status and
// tos_status. It never shows the name, email, URLs, rejection reasons or raw
// bytes.
func (l KYCLink) LogValue() slog.Value {
	return slog.GroupValue(
		slog.String("id", l.ID),
		slog.String("customer_id", l.CustomerID),
		slog.String("type", string(l.Type)),
		slog.String("kyc_status", string(l.KYCStatus)),
		slog.String("tos_status", string(l.TosStatus)),
	)
}

// String returns kyclinks.CreateParams{[REDACTED]}.
func (p CreateParams) String() string {
	return redactedCreateParams
}

// GoString returns kyclinks.CreateParams{[REDACTED]}.
func (p CreateParams) GoString() string {
	return redactedCreateParams
}

// Format writes kyclinks.CreateParams{[REDACTED]} for every verb and flag.
func (p CreateParams) Format(state fmt.State, _ rune) {
	// fmt.State offers no way to report a write error from Format.
	_, _ = io.WriteString(state, redactedCreateParams)
}

// LogValue returns kyclinks.CreateParams{[REDACTED]} so slog never prints the
// params.
func (p CreateParams) LogValue() slog.Value {
	return slog.StringValue(redactedCreateParams)
}

// String returns kyclinks.RejectionReason{[REDACTED]}.
func (r RejectionReason) String() string {
	return redactedRejectionReason
}

// GoString returns kyclinks.RejectionReason{[REDACTED]}.
func (r RejectionReason) GoString() string {
	return redactedRejectionReason
}

// Format writes kyclinks.RejectionReason{[REDACTED]} for every verb and flag.
func (r RejectionReason) Format(state fmt.State, _ rune) {
	// fmt.State offers no way to report a write error from Format.
	_, _ = io.WriteString(state, redactedRejectionReason)
}

// LogValue returns kyclinks.RejectionReason{[REDACTED]} so slog never prints
// the reason.
func (r RejectionReason) LogValue() slog.Value {
	return slog.StringValue(redactedRejectionReason)
}

// String returns kyclinks.ListParams{[REDACTED]}. It never shows any field.
func (p ListParams) String() string {
	return redactedListParams
}

// GoString returns kyclinks.ListParams{[REDACTED]}.
func (p ListParams) GoString() string {
	return redactedListParams
}

// Format writes kyclinks.ListParams{[REDACTED]} for every verb and flag, so
// no verb can show the email.
func (p ListParams) Format(state fmt.State, _ rune) {
	// fmt.State offers no way to report a write error from Format.
	_, _ = io.WriteString(state, redactedListParams)
}

// LogValue returns kyclinks.ListParams{[REDACTED]} so slog never shows any
// field.
func (p ListParams) LogValue() slog.Value {
	return slog.StringValue(redactedListParams)
}
