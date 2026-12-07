package staticmemos

import (
	"fmt"
	"io"
	"log/slog"
)

// eventTimeLayout is how an Event prints CreatedAt: UTC with milliseconds,
// such as 2026-11-09T18:21:30.144Z.
const eventTimeLayout = "2006-01-02T15:04:05.000Z07:00"

// redactedEventSource is what fmt and slog print for an EventSource.
const redactedEventSource = "staticmemos.EventSource{[REDACTED]}"

// String returns staticmemos.Event{ID: ..., Type: ..., CustomerID: ...,
// StaticMemoID: ..., Currency: ..., CreatedAt: ...}, with CreatedAt in UTC
// with milliseconds. It never shows the amounts, deposit id, transaction
// hash, deposit instructions, source or raw bytes.
func (e Event) String() string {
	return "staticmemos.Event{ID: " + e.ID +
		", Type: " + string(e.Type) +
		", CustomerID: " + e.CustomerID +
		", StaticMemoID: " + e.StaticMemoID +
		", Currency: " + string(e.Currency) +
		", CreatedAt: " + e.createdAt() + "}"
}

// GoString returns String, so %#v never shows the amounts, deposit id,
// transaction hash, deposit instructions, source or raw bytes.
func (e Event) GoString() string {
	return e.String()
}

// Format writes String for every verb and flag, so no verb can show the
// amounts, deposit id, transaction hash, deposit instructions, source or raw
// bytes.
func (e Event) Format(state fmt.State, _ rune) {
	// fmt.State offers no way to report a write error from Format.
	_, _ = io.WriteString(state, e.String())
}

// LogValue returns a slog group of id, type, customer_id, static_memo_id,
// currency and created_at. It never shows the amounts, deposit id,
// transaction hash, deposit instructions, source or raw bytes.
func (e Event) LogValue() slog.Value {
	return slog.GroupValue(
		slog.String("id", e.ID),
		slog.String("type", string(e.Type)),
		slog.String("customer_id", e.CustomerID),
		slog.String("static_memo_id", e.StaticMemoID),
		slog.String("currency", string(e.Currency)),
		slog.String("created_at", e.createdAt()),
	)
}

// createdAt returns CreatedAt in UTC with milliseconds.
func (e Event) createdAt() string {
	return e.CreatedAt.UTC().Format(eventTimeLayout)
}

// String returns staticmemos.EventSource{[REDACTED]}.
func (s EventSource) String() string {
	return redactedEventSource
}

// GoString returns staticmemos.EventSource{[REDACTED]}.
func (s EventSource) GoString() string {
	return redactedEventSource
}

// Format writes staticmemos.EventSource{[REDACTED]} for every verb and flag.
func (s EventSource) Format(state fmt.State, _ rune) {
	// fmt.State offers no way to report a write error from Format.
	_, _ = io.WriteString(state, redactedEventSource)
}

// LogValue returns staticmemos.EventSource{[REDACTED]} so slog never prints
// the source.
func (s EventSource) LogValue() slog.Value {
	return slog.StringValue(redactedEventSource)
}
