package webhooks

import (
	"context"

	"github.com/massigerardi/bridgexyz-sdk/internal/request"
)

// Delete deletes the webhook endpoint webhookID through
// DELETE /webhooks/{webhookID} and returns the deleted endpoint. It sends one
// DELETE with no Idempotency-Key and no body, never retries and never polls.
//
// A blank webhookID, ".", ".." or an id containing "/" returns
// *shared.ValidationError for webhook_id before any request. Any 2xx is
// success (CD-9); a status of 300 or above returns *shared.APIError.
//
// Bridge answers with the deleted endpoint, whose Status is StatusDeleted,
// and the endpoint then no longer appears in List. Delete is the only way to
// delete an endpoint: Update cannot set status deleted (CD-101).
//
// Observed in sandbox on 2026-12-11 (CD-102): Bridge answered 200 with the
// endpoint's id, URL, public key and categories unchanged and status
// deleted, the endpoint was then absent from List, and deleting it again
// answered 404 not_found, for which shared.IsNotFound is true.
func (s *Service) Delete(ctx context.Context, webhookID string) (*Endpoint, error) {
	segment, err := request.PathSegment("webhook_id", webhookID)
	if err != nil {
		return nil, err
	}
	var endpoint Endpoint
	if err := s.client.Delete(ctx, request.Path(pathWebhooks, segment), &endpoint); err != nil {
		return nil, err
	}
	return &endpoint, nil
}
