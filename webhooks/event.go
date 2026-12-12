package webhooks

import (
	"encoding/json"

	"github.com/massigerardi/bridgexyz-sdk/shared"
)

// Event is a webhook event Bridge has created for the developer. It covers
// the spec schema WebhookEvent, the event shape shared by the upcoming events
// of an endpoint (GET /webhooks/{webhookID}/events) and the account-wide
// events list (GET /webhook_events). ID is the id that
// POST /webhooks/{webhookID}/send redelivers.
//
// String, GoString, Format and LogValue show only ID, Category, Type,
// ObjectID and ObjectStatus, never Object, ObjectChanges, DeveloperID or the
// raw bytes. RawJSON returns the unredacted element; do not log it.
type Event struct {
	shared.Raw
	// APIVersion is the API version the event was rendered with, such as "v0".
	APIVersion string `json:"api_version"`
	// ID is the event id, such as "wh_tmneA3b1rTv1q4gkvmPU53n". It is the
	// same on every delivery of one event.
	ID string `json:"event_id"`
	// DeveloperID is the id of the developer the event belongs to. It is
	// never printed.
	DeveloperID string `json:"event_developer_id"`
	// Sequence is the event's sequence number. null or absent decodes to 0.
	Sequence int64 `json:"event_sequence"`
	// Category is the event category.
	Category EventCategory `json:"event_category"`
	// Type is the raw event type, category-prefixed in practice, such as
	// "transfer.deleted" (CD-7).
	Type string `json:"event_type"`
	// ObjectID is the id of the object the event is about.
	ObjectID string `json:"event_object_id"`
	// ObjectStatus is the object's status, an open set. null decodes to "".
	ObjectStatus string `json:"event_object_status"`
	// Object is the raw JSON of the object the event is about. It is never
	// printed.
	Object json.RawMessage `json:"event_object"`
	// ObjectChanges is the raw JSON of the fields that changed. It is never
	// printed.
	ObjectChanges json.RawMessage `json:"event_object_changes"`
	// CreatedAt is when Bridge created the event.
	CreatedAt shared.Timestamp `json:"event_created_at"`
}
