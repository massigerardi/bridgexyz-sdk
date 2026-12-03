package webhook

import (
	"fmt"
	"io"
	"log/slog"
)

// String returns webhook.Event{ID: ..., Category: ..., Type: ..., ObjectID:
// ..., ObjectStatus: ...}. It never shows Object or ObjectChanges.
func (e Event) String() string {
	return "webhook.Event{ID: " + e.ID +
		", Category: " + string(e.Category) +
		", Type: " + e.Type +
		", ObjectID: " + e.ObjectID +
		", ObjectStatus: " + e.ObjectStatus + "}"
}

// GoString returns String, so %#v never shows Object or ObjectChanges.
func (e Event) GoString() string {
	return e.String()
}

// Format writes GoString for %#v and String for every other verb and flag, so
// no verb can show Object or ObjectChanges.
func (e Event) Format(state fmt.State, verb rune) {
	text := e.String()
	if verb == 'v' && state.Flag('#') {
		text = e.GoString()
	}
	// fmt.State offers no way to report a write error from Format.
	_, _ = io.WriteString(state, text)
}

// LogValue returns a slog group of id, category, type, object_id and
// object_status. It never shows Object or ObjectChanges.
func (e Event) LogValue() slog.Value {
	return slog.GroupValue(
		slog.String("id", e.ID),
		slog.String("category", string(e.Category)),
		slog.String("type", e.Type),
		slog.String("object_id", e.ObjectID),
		slog.String("object_status", e.ObjectStatus),
	)
}
