package virtualaccounts

import (
	"fmt"
	"io"
	"log/slog"
)

// eventTimeLayout is how an Event prints CreatedAt: UTC with milliseconds,
// such as 2026-11-09T18:21:30.144Z.
const eventTimeLayout = "2006-01-02T15:04:05.000Z07:00"

// What fmt and slog print for the nested parts of an Event.
const (
	redactedEventSource = "virtualaccounts.EventSource{[REDACTED]}"
	redactedRefund      = "virtualaccounts.Refund{[REDACTED]}"
)

// String returns virtualaccounts.Event{ID: ..., Type: ..., CustomerID: ...,
// VirtualAccountID: ..., Currency: ..., CreatedAt: ...}, with CreatedAt in
// UTC with milliseconds. It never shows the amounts, deposit id, transaction
// hash, source, receipt, refund or raw bytes.
func (e Event) String() string {
	return "virtualaccounts.Event{ID: " + e.ID +
		", Type: " + string(e.Type) +
		", CustomerID: " + e.CustomerID +
		", VirtualAccountID: " + e.VirtualAccountID +
		", Currency: " + string(e.Currency) +
		", CreatedAt: " + e.createdAt() + "}"
}

// GoString returns String, so %#v never shows the amounts, deposit id,
// transaction hash, source, receipt, refund or raw bytes.
func (e Event) GoString() string {
	return e.String()
}

// Format writes String for every verb and flag, so no verb can show the
// amounts, deposit id, transaction hash, source, receipt, refund or raw
// bytes.
func (e Event) Format(state fmt.State, _ rune) {
	// fmt.State offers no way to report a write error from Format.
	_, _ = io.WriteString(state, e.String())
}

// LogValue returns a slog group of id, type, customer_id,
// virtual_account_id, currency and created_at. It never shows the amounts,
// deposit id, transaction hash, source, receipt, refund or raw bytes.
func (e Event) LogValue() slog.Value {
	return slog.GroupValue(
		slog.String("id", e.ID),
		slog.String("type", string(e.Type)),
		slog.String("customer_id", e.CustomerID),
		slog.String("virtual_account_id", e.VirtualAccountID),
		slog.String("currency", string(e.Currency)),
		slog.String("created_at", e.createdAt()),
	)
}

// createdAt returns CreatedAt in UTC with milliseconds.
func (e Event) createdAt() string {
	return e.CreatedAt.UTC().Format(eventTimeLayout)
}

// String returns virtualaccounts.EventSource{[REDACTED]}.
func (s EventSource) String() string {
	return redactedEventSource
}

// GoString returns virtualaccounts.EventSource{[REDACTED]}.
func (s EventSource) GoString() string {
	return redactedEventSource
}

// Format writes virtualaccounts.EventSource{[REDACTED]} for every verb and
// flag.
func (s EventSource) Format(state fmt.State, _ rune) {
	// fmt.State offers no way to report a write error from Format.
	_, _ = io.WriteString(state, redactedEventSource)
}

// LogValue returns virtualaccounts.EventSource{[REDACTED]} so slog never
// prints the source.
func (s EventSource) LogValue() slog.Value {
	return slog.StringValue(redactedEventSource)
}

// String returns virtualaccounts.Refund{[REDACTED]}.
func (r Refund) String() string {
	return redactedRefund
}

// GoString returns virtualaccounts.Refund{[REDACTED]}.
func (r Refund) GoString() string {
	return redactedRefund
}

// Format writes virtualaccounts.Refund{[REDACTED]} for every verb and flag.
func (r Refund) Format(state fmt.State, _ rune) {
	// fmt.State offers no way to report a write error from Format.
	_, _ = io.WriteString(state, redactedRefund)
}

// LogValue returns virtualaccounts.Refund{[REDACTED]} so slog never prints
// the refund.
func (r Refund) LogValue() slog.Value {
	return slog.StringValue(redactedRefund)
}
