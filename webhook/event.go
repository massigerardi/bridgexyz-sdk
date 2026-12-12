package webhook

import (
	"encoding/json"
	"errors"
	"strings"

	"github.com/massigerardi/bridgexyz-sdk/shared"
)

// ErrInvalidEvent is returned by ConstructEvent when a verified body is not a
// JSON object or has no event id. Its message never contains the body.
var ErrInvalidEvent = errors.New("bridge: webhook event envelope is invalid")

// Event is a verified Bridge webhook delivery.
//
// Bridge may deliver the same event more than once, so deduplicate on ID.
// Treat Object as a hint and re-read the object through the API before acting
// on it. Formatting and logging an Event never show Object or ObjectChanges,
// but json.Marshal of an Event includes them, so never log its JSON.
type Event struct {
	// APIVersion is the API version the event was rendered with, such as "v0".
	APIVersion string `json:"api_version"`
	// ID is the event id. It is the same on every delivery of one event.
	ID string `json:"event_id"`
	// DeveloperID is the id of the developer the event belongs to.
	DeveloperID string `json:"event_developer_id"`
	// Sequence is the event's sequence number. null or absent decodes to 0.
	Sequence int64 `json:"event_sequence"`
	// Category is the event category, an open set.
	Category Category `json:"event_category"`
	// Type is the raw event type, category-prefixed in practice, such as
	// "transfer.updated.status_transitioned" (CD-7). Action strips the prefix.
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

// Action returns Type with the "<Category>." prefix stripped, for example
// "updated.status_transitioned" for a transfer event of type
// "transfer.updated.status_transitioned" (CD-7). It returns Type unchanged
// when Category is empty, when Type does not start with the prefix or when
// nothing follows it. A nil Event returns "".
func (e *Event) Action() string {
	if e == nil {
		return ""
	}
	if e.Category == "" {
		return e.Type
	}
	action, found := strings.CutPrefix(e.Type, string(e.Category)+".")
	if !found || action == "" {
		return e.Type
	}
	return action
}

// ConstructEvent verifies a delivery with Verify and only then decodes body
// into an Event. header is the value of the SignatureHeader request header and
// body is the exact raw request body.
//
// A verification failure returns Verify's error unchanged. A verified body
// that is not a JSON object or has no event_id returns ErrInvalidEvent.
// Unknown or empty categories and types are accepted. Match errors with
// errors.Is. The returned Event does not share memory with body.
//
// ConstructEvent reads no size limit, so callers outside Handler should cap
// the body at MaxBodyBytes first.
func (v *Verifier) ConstructEvent(header string, body []byte) (*Event, error) {
	if err := v.Verify(header, body); err != nil {
		return nil, err
	}
	var event Event
	// The decoder's error is dropped because its text can quote the body.
	if err := json.Unmarshal(body, &event); err != nil {
		return nil, ErrInvalidEvent
	}
	if event.ID == "" {
		return nil, ErrInvalidEvent
	}
	return &event, nil
}
