package webhooks

import (
	"context"
	"net/url"
	"strings"

	"github.com/massigerardi/bridgexyz-sdk/shared"
)

// CreateParams is the body of Create. It covers the spec schema
// CreateWebhook.
type CreateParams struct {
	// URL is the https URL Bridge sends events to. Bridge requires a valid
	// X.509 certificate and a reachable host, but not a live URL; the SDK
	// checks only that it is an absolute https URL with a host.
	URL string `json:"url"`
	// EventEpoch is the starting point from which the endpoint receives
	// events, usually EventEpochWebhookCreation.
	EventEpoch EventEpoch `json:"event_epoch"`
	// EventCategories lists the event categories the endpoint receives. A
	// nil or empty list is omitted from the body.
	EventCategories []EventCategory `json:"event_categories,omitempty"`
}

// Validate returns a *shared.ValidationError with Field "url" when URL is
// blank or is not an absolute https URL with a host, with Field
// "event_epoch" when EventEpoch is blank, and nil otherwise. Unknown epochs
// and categories pass and are left to Bridge. The error never contains the
// URL. It runs before any I/O.
func (p CreateParams) Validate() error {
	if err := validateEndpointURL(p.URL); err != nil {
		return err
	}
	if strings.TrimSpace(string(p.EventEpoch)) == "" {
		return &shared.ValidationError{Field: "event_epoch", Message: "is required"}
	}
	return nil
}

// validateEndpointURL returns a *shared.ValidationError with Field "url"
// when endpointURL is blank or is not an absolute https URL with a host, and
// nil otherwise. The error never contains the URL.
func validateEndpointURL(endpointURL string) error {
	if strings.TrimSpace(endpointURL) == "" {
		return &shared.ValidationError{Field: "url", Message: "is required"}
	}
	parsed, err := url.Parse(endpointURL)
	if err != nil || parsed.Scheme != "https" || parsed.Hostname() == "" {
		return &shared.ValidationError{Field: "url", Message: "must be an absolute https URL with a host"}
	}
	return nil
}

// Create creates a webhook endpoint and returns it, with the PublicKey that
// verifies its events. It sends one POST with key as its Idempotency-Key,
// unchanged, and params as the body.
//
// Params that fail Validate return *shared.ValidationError before any
// request. Bridge answers 201; any 2xx is success (CD-9). A new endpoint
// starts disabled, as the spec says and as observed in sandbox on
// 2026-12-11, and receives no events until Update enables it. An account
// holds at most 5 endpoints (CD-99). The spec's description says the sandbox
// host delivers no events (CD-99). An unknown epoch passes Validate and was
// refused with 400 invalid_parameters on event_epoch, observed in sandbox on
// 2026-12-11 (CD-99). The SDK never generates a key and never retries: retry a
// failed or interrupted create with the same key and the same params.
func (s *Service) Create(ctx context.Context, params CreateParams, key shared.IdempotencyKey) (*Endpoint, error) {
	if err := params.Validate(); err != nil {
		return nil, err
	}
	var endpoint Endpoint
	if err := s.client.Post(ctx, pathWebhooks, key, params, &endpoint); err != nil {
		return nil, err
	}
	return &endpoint, nil
}
