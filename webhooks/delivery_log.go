package webhooks

import "github.com/massigerardi/bridgexyz-sdk/shared"

// DeliveryLog is one delivery of an event to a webhook endpoint. It covers
// the spec schema WebhookEventDeliveryLog.
//
// String, GoString, Format and LogValue show only EventID, StatusCode and
// CreatedAt, never ResponseBody or the raw bytes. RawJSON returns the
// unredacted element; do not log it.
type DeliveryLog struct {
	shared.Raw
	// StatusCode is the HTTP status the endpoint answered the delivery with.
	StatusCode int `json:"status"`
	// EventID is the id of the delivered event, the ID of an Event.
	EventID string `json:"event_id"`
	// ResponseBody is the body the endpoint answered with, such as
	// {"message":"OK"}. It can echo the event payload, so it is never
	// printed.
	ResponseBody string `json:"response_body"`
	// CreatedAt is when Bridge made the delivery.
	CreatedAt shared.Timestamp `json:"created_at"`
}
