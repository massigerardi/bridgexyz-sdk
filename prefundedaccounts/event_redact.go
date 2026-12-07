package prefundedaccounts

import (
	"fmt"
	"io"
	"log/slog"
)

// eventTimeLayout is how an Event prints CreatedAt: UTC with milliseconds,
// such as 2026-11-09T18:21:30.144Z.
const eventTimeLayout = "2006-01-02T15:04:05.000Z07:00"

// String returns prefundedaccounts.Event{ID: ..., Type: ..., Currency: ...,
// CreatedAt: ...}, with CreatedAt in UTC with milliseconds. It never shows
// the amount, available balance, name, deposit id, withdrawal id or raw
// bytes.
func (e Event) String() string {
	return "prefundedaccounts.Event{ID: " + e.ID +
		", Type: " + string(e.Type) +
		", Currency: " + string(e.Currency) +
		", CreatedAt: " + e.createdAt() + "}"
}

// GoString returns String, so %#v never shows the amount, available balance,
// name, deposit id, withdrawal id or raw bytes.
func (e Event) GoString() string {
	return e.String()
}

// Format writes String for every verb and flag, so no verb can show the
// amount, available balance, name, deposit id, withdrawal id or raw bytes.
func (e Event) Format(state fmt.State, _ rune) {
	// fmt.State offers no way to report a write error from Format.
	_, _ = io.WriteString(state, e.String())
}

// LogValue returns a slog group of id, type, currency and created_at. It
// never shows the amount, available balance, name, deposit id, withdrawal id
// or raw bytes.
func (e Event) LogValue() slog.Value {
	return slog.GroupValue(
		slog.String("id", e.ID),
		slog.String("type", string(e.Type)),
		slog.String("currency", string(e.Currency)),
		slog.String("created_at", e.createdAt()),
	)
}

// createdAt returns CreatedAt in UTC with milliseconds.
func (e Event) createdAt() string {
	return e.CreatedAt.UTC().Format(eventTimeLayout)
}
