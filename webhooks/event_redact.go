package webhooks

import (
	"fmt"
	"io"
	"log/slog"
)

// String returns webhooks.Event{ID: ..., Category: ..., Type: ...,
// ObjectID: ..., ObjectStatus: ...}. It never shows Object, ObjectChanges,
// DeveloperID or the raw bytes.
func (e Event) String() string {
	return "webhooks.Event{ID: " + e.ID +
		", Category: " + string(e.Category) +
		", Type: " + e.Type +
		", ObjectID: " + e.ObjectID +
		", ObjectStatus: " + e.ObjectStatus + "}"
}

// GoString returns String, so %#v never shows Object, ObjectChanges,
// DeveloperID or the raw bytes.
func (e Event) GoString() string {
	return e.String()
}

// Format writes String for every verb and flag, so no verb can show Object,
// ObjectChanges, DeveloperID or the raw bytes.
func (e Event) Format(state fmt.State, _ rune) {
	// fmt.State offers no way to report a write error from Format.
	_, _ = io.WriteString(state, e.String())
}

// LogValue returns a slog group of id, category, type, object_id and
// object_status. It never shows Object, ObjectChanges, DeveloperID or the raw
// bytes.
func (e Event) LogValue() slog.Value {
	return slog.GroupValue(
		slog.String("id", e.ID),
		slog.String("category", string(e.Category)),
		slog.String("type", e.Type),
		slog.String("object_id", e.ObjectID),
		slog.String("object_status", e.ObjectStatus),
	)
}
