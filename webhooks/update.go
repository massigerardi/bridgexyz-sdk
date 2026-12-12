package webhooks

import (
	"context"

	"github.com/massigerardi/bridgexyz-sdk/internal/request"
	"github.com/massigerardi/bridgexyz-sdk/shared"
)

// UpdateParams is a partial update of a webhook endpoint. It covers the spec
// schema PutWebhookPayload. Every field is optional and only the fields set
// are sent; fields left unset keep their stored values. At least one field
// must be set.
type UpdateParams struct {
	// URL is the new https URL Bridge sends events to. An empty URL is not
	// sent.
	URL string `json:"url,omitempty"`
	// Status is the new status, StatusActive or StatusDisabled. An empty
	// Status is not sent; any other value is sent unchanged.
	Status Status `json:"status,omitempty"`
	// EventCategories replaces the event categories the endpoint receives,
	// from the update onwards. A nil list is not sent and leaves the
	// categories unchanged; a non-nil empty list is sent as [], which the
	// spec allows and which was refused, observed in sandbox on 2026-12-11
	// (CD-101).
	EventCategories []EventCategory `json:"event_categories,omitzero"`
}

// Validate returns a *shared.ValidationError for the first problem, and nil
// otherwise. It refuses, in order, params with no field set as "params" and
// a URL that is set but blank or not an absolute https URL with a host as
// "url", with the same rules as CreateParams.Validate. Status and categories
// are never checked locally and are left to Bridge. The error never contains
// the URL. It runs before any I/O.
func (p UpdateParams) Validate() error {
	if p.URL == "" && p.Status == "" && p.EventCategories == nil {
		return &shared.ValidationError{Field: "params", Message: "must set at least one field"}
	}
	if p.URL != "" {
		return validateEndpointURL(p.URL)
	}
	return nil
}

// Update changes the webhook endpoint webhookID through
// PUT /webhooks/{webhookID} and returns the updated endpoint. It sends one
// PUT with no Idempotency-Key whose body holds only the fields set in params,
// never modifies params, never retries and never polls.
//
// A new endpoint starts disabled; Update with Status StatusActive enables
// it. Changed event categories apply only from the update onwards (spec). A
// nil EventCategories leaves the categories unchanged, and a non-nil empty
// one is sent as [], which the spec documents as clearing them.
//
// Before any request, a blank webhookID, ".", ".." or an id containing "/"
// returns *shared.ValidationError for webhook_id, and params that fail
// UpdateParams.Validate return its *shared.ValidationError. Any 2xx is
// success (CD-9); a status of 300 or above returns *shared.APIError.
//
// Observed in sandbox on 2026-12-11 (CD-101): Bridge answered 200, an
// example.com endpoint was activated, and URL, status and categories were
// echoed as sent. Bridge refused an empty category list with 400
// invalid_parameters on event_categories ("must be filled"), although the
// spec allows it, so an endpoint's categories could not be cleared. It
// also refused status deleted and unknown statuses with 400
// invalid_parameters, and accepted an empty body that UpdateParams.Validate
// refuses locally.
func (s *Service) Update(ctx context.Context, webhookID string, params UpdateParams) (*Endpoint, error) {
	segment, err := request.PathSegment("webhook_id", webhookID)
	if err != nil {
		return nil, err
	}
	if err := params.Validate(); err != nil {
		return nil, err
	}
	var endpoint Endpoint
	if err := s.client.Put(ctx, request.Path(pathWebhooks, segment), params, &endpoint); err != nil {
		return nil, err
	}
	return &endpoint, nil
}
