package webhooks

import (
	"context"
	"strings"

	"github.com/massigerardi/bridgexyz-sdk/internal/request"
	"github.com/massigerardi/bridgexyz-sdk/shared"
)

// SendParams is the body of Send. It covers the spec schema
// SendWebhookPayload.
type SendParams struct {
	// EventID is the id of the event to redeliver, the Event.ID that
	// ListUpcomingEvents returns.
	EventID string `json:"event_id"`
}

// Validate returns a *shared.ValidationError with Field "event_id" when
// EventID is blank or whitespace only, and nil otherwise. The error never
// contains the event id. It runs before any I/O.
func (p SendParams) Validate() error {
	if strings.TrimSpace(p.EventID) == "" {
		return &shared.ValidationError{Field: "event_id", Message: "is required"}
	}
	return nil
}

// SendResult is Bridge's answer to Send.
type SendResult struct {
	shared.Raw
	// Message is Bridge's status text. It says the request was received, not
	// that the event was delivered.
	Message string `json:"message"`
}

// Send redelivers the event params.EventID to the webhook endpoint
// webhookID, through POST /webhooks/{webhookID}/send. It sends one POST
// with key as its Idempotency-Key, unchanged, params as the body and no
// query, never retries and never polls. The route works for active and
// disabled endpoints and does not affect the endpoint's other queued events.
// A 200 does not guarantee delivery: read ListLogs for the outcome.
//
// A blank webhookID, ".", ".." or an id containing "/" returns
// *shared.ValidationError for webhook_id, and params that fail Validate
// return *shared.ValidationError for event_id, before any request. Bridge
// answers 200; any 2xx is success (CD-9). A status of 300 or above returns
// *shared.APIError.
//
// The route needs a key, as the spec declares: observed in sandbox on
// 2026-12-12 (CD-104), a request with a key answered 200 with only a message
// key, and the same request without one was refused with 422. An unknown,
// blank or missing event id was refused with 400 invalid_parameters. The SDK
// never generates a key: retry with the same key and the same params.
func (s *Service) Send(ctx context.Context, webhookID string, params SendParams, key shared.IdempotencyKey) (*SendResult, error) {
	segment, err := request.PathSegment("webhook_id", webhookID)
	if err != nil {
		return nil, err
	}
	if err := params.Validate(); err != nil {
		return nil, err
	}
	var result SendResult
	if err := s.client.Post(ctx, request.Path(pathWebhooks, segment, segmentSend), key, params, &result); err != nil {
		return nil, err
	}
	return &result, nil
}
