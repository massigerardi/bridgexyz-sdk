package webhooks

import (
	"context"

	"github.com/massigerardi/bridgexyz-sdk/internal/request"
	"github.com/massigerardi/bridgexyz-sdk/shared"
)

// ListLogs returns the most recent deliveries to the webhook endpoint
// webhookID, through GET /webhooks/{webhookID}/logs. It sends one GET with no
// query, no body and no Idempotency-Key, never retries and never polls. Items
// keep Bridge's order. There is no cursor, so there is no All. Count is 0
// when Bridge omits count, as the spec's empty example does, so use
// len(Data).
//
// A blank webhookID, ".", ".." or an id containing "/" returns
// *shared.ValidationError for webhook_id before any request. A status of 300
// or above returns *shared.APIError.
//
// Observed in sandbox on 2026-12-11 (CD-103): the envelope was {data} with
// no count even when it held deliveries, although the spec requires count,
// an active endpoint listed its 10 newest deliveries newest first, a
// just-created disabled endpoint listed none, and an endpoint that was
// deleted answered 404 not_found, for which shared.IsNotFound is true.
func (s *Service) ListLogs(ctx context.Context, webhookID string) (*shared.Page[DeliveryLog], error) {
	segment, err := request.PathSegment("webhook_id", webhookID)
	if err != nil {
		return nil, err
	}
	var page shared.Page[DeliveryLog]
	if err := s.client.Get(ctx, request.Path(pathWebhooks, segment, segmentLogs), nil, &page); err != nil {
		return nil, err
	}
	return &page, nil
}
