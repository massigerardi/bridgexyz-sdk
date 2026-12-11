package webhooks

import "github.com/massigerardi/bridge-sdk/shared"

// Endpoint is a webhook endpoint: the URL Bridge sends events to and the key
// that signs them. It covers the spec schema Webhook. RawJSON returns the
// exact response bytes.
type Endpoint struct {
	shared.Raw
	// ID is the id of the endpoint, such as "wep_123".
	ID string `json:"id"`
	// URL is the URL Bridge sends events to.
	URL string `json:"url"`
	// Status is the endpoint's status. Only active endpoints receive events
	// automatically.
	Status Status `json:"status"`
	// PublicKey is the PEM public key that verifies the endpoint's events.
	// Pass it to webhook.ParsePublicKey to build a webhook.Verifier. It may
	// hold literal \n escapes instead of newlines, which ParsePublicKey
	// accepts.
	PublicKey string `json:"public_key"`
	// EventCategories lists the event categories the endpoint receives.
	EventCategories []EventCategory `json:"event_categories"`
}
