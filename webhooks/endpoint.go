package webhooks

import "github.com/massigerardi/bridge-sdk/shared"

// Endpoint is a webhook endpoint: the URL Bridge sends events to and the key
// that signs them. It covers the spec schema Webhook. Bridge also sends
// created_at and updated_at, observed in sandbox on 2026-12-11 although the
// schema lacks them (CD-99); they are not modelled, so read them from RawJSON,
// which returns the exact response bytes.
type Endpoint struct {
	shared.Raw
	// ID is the id of the endpoint, such as "wep_123". Observed in sandbox on
	// 2026-12-11, ids are wep_ followed by mixed-case letters and digits, not
	// only the lowercase hex the spec's pattern allows (CD-99).
	ID string `json:"id"`
	// URL is the URL Bridge sends events to.
	URL string `json:"url"`
	// Status is the endpoint's status. Only active endpoints receive events
	// automatically.
	Status Status `json:"status"`
	// PublicKey is the PEM public key that verifies the endpoint's events.
	// Pass it to webhook.ParsePublicKey to build a webhook.Verifier. The
	// spec example holds literal \n escapes instead of newlines, while the
	// sandbox sent real newlines when observed on 2026-12-11 (CD-99);
	// ParsePublicKey accepts both.
	PublicKey string `json:"public_key"`
	// EventCategories lists the event categories the endpoint receives.
	// Bridge omits the key when none were set, observed in sandbox on
	// 2026-12-11, which decodes to nil (CD-99).
	EventCategories []EventCategory `json:"event_categories"`
}
