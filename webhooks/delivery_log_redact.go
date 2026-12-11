package webhooks

import (
	"fmt"
	"io"
	"log/slog"
	"strconv"
)

// deliveryLogTimeLayout prints a DeliveryLog's CreatedAt in UTC with
// milliseconds.
const deliveryLogTimeLayout = "2006-01-02T15:04:05.000Z07:00"

// String returns webhooks.DeliveryLog{EventID: ..., StatusCode: ...,
// CreatedAt: ...}, with CreatedAt in UTC with milliseconds. It never shows
// ResponseBody or the raw bytes.
func (l DeliveryLog) String() string {
	return "webhooks.DeliveryLog{EventID: " + l.EventID +
		", StatusCode: " + strconv.Itoa(l.StatusCode) +
		", CreatedAt: " + l.createdAt() + "}"
}

// GoString returns String, so %#v never shows ResponseBody or the raw bytes.
func (l DeliveryLog) GoString() string {
	return l.String()
}

// Format writes String for every verb and flag, so no verb can show
// ResponseBody or the raw bytes.
func (l DeliveryLog) Format(state fmt.State, _ rune) {
	// fmt.State offers no way to report a write error from Format.
	_, _ = io.WriteString(state, l.String())
}

// LogValue returns a slog group of event_id, status_code and created_at. It
// never shows ResponseBody or the raw bytes.
func (l DeliveryLog) LogValue() slog.Value {
	return slog.GroupValue(
		slog.String("event_id", l.EventID),
		slog.Int("status_code", l.StatusCode),
		slog.String("created_at", l.createdAt()),
	)
}

// createdAt returns CreatedAt in UTC with milliseconds.
func (l DeliveryLog) createdAt() string {
	return l.CreatedAt.UTC().Format(deliveryLogTimeLayout)
}
