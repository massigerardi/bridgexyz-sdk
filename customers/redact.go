package customers

import (
	"fmt"
	"io"
	"log/slog"
	"strconv"
	"strings"
)

// redactedCreateIndividualParams is what fmt prints for a
// CreateIndividualParams.
const redactedCreateIndividualParams = "customers.CreateIndividualParams{[REDACTED]}"

// redactedListParams is what fmt prints for a ListParams.
const redactedListParams = "customers.ListParams{[REDACTED]}"

// String returns customers.Customer{ID: ..., Type: ..., Status: ...,
// HasAcceptedTermsOfService: ..., Endorsements: [name:status ...]}. It never
// shows names, email, ClientReferenceID or the raw bytes.
func (c Customer) String() string {
	return "customers.Customer{ID: " + c.ID +
		", Type: " + string(c.Type) +
		", Status: " + string(c.Status) +
		", HasAcceptedTermsOfService: " + strconv.FormatBool(c.HasAcceptedTermsOfService) +
		", Endorsements: [" + strings.Join(c.endorsementPairs(), " ") + "]}"
}

// GoString returns String, so %#v never shows names, email,
// ClientReferenceID or the raw bytes.
func (c Customer) GoString() string {
	return c.String()
}

// Format writes GoString for %#v and String for every other verb and flag, so
// no verb can show names, email, ClientReferenceID or the raw bytes.
func (c Customer) Format(state fmt.State, verb rune) {
	text := c.String()
	if verb == 'v' && state.Flag('#') {
		text = c.GoString()
	}
	// fmt.State offers no way to report a write error from Format.
	_, _ = io.WriteString(state, text)
}

// LogValue returns a slog group of id, type, status,
// has_accepted_terms_of_service and endorsements (name:status pairs joined
// by ","). It never shows names, email, ClientReferenceID or the raw bytes.
func (c Customer) LogValue() slog.Value {
	return slog.GroupValue(
		slog.String("id", c.ID),
		slog.String("type", string(c.Type)),
		slog.String("status", string(c.Status)),
		slog.Bool("has_accepted_terms_of_service", c.HasAcceptedTermsOfService),
		slog.String("endorsements", strings.Join(c.endorsementPairs(), ",")),
	)
}

// endorsementPairs returns each endorsement as name:status, in order.
func (c Customer) endorsementPairs() []string {
	pairs := make([]string, 0, len(c.Endorsements))
	for _, endorsement := range c.Endorsements {
		pairs = append(pairs, string(endorsement.Name)+":"+string(endorsement.Status))
	}
	return pairs
}

// Format writes customers.CreateIndividualParams{[REDACTED]} for every verb
// and flag, so no verb can show any field.
func (p CreateIndividualParams) Format(state fmt.State, _ rune) {
	// fmt.State offers no way to report a write error from Format.
	_, _ = io.WriteString(state, redactedCreateIndividualParams)
}

// String returns customers.CreateIndividualParams{[REDACTED]}. It never shows
// any field.
func (p CreateIndividualParams) String() string {
	return redactedCreateIndividualParams
}

// LogValue returns [REDACTED] so slog never shows any field.
func (p CreateIndividualParams) LogValue() slog.Value {
	return slog.StringValue("[REDACTED]")
}

// Format writes customers.ListParams{[REDACTED]} for every verb and flag, so
// no verb can show the email.
func (p ListParams) Format(state fmt.State, _ rune) {
	// fmt.State offers no way to report a write error from Format.
	_, _ = io.WriteString(state, redactedListParams)
}

// String returns customers.ListParams{[REDACTED]}. It never shows any field.
func (p ListParams) String() string {
	return redactedListParams
}

// LogValue returns [REDACTED] so slog never shows any field.
func (p ListParams) LogValue() slog.Value {
	return slog.StringValue("[REDACTED]")
}
