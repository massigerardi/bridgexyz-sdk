package webhooks

import (
	"context"

	"github.com/massigerardi/bridgexyz-sdk/shared"
)

// List returns the developer's webhook endpoints. It sends one GET with no
// query and no Idempotency-Key. Bridge returns the whole list in one
// response, with no cursor, so there is no All. Items keep Bridge's order.
// Bridge has no route to get a single endpoint, so find one by ID in the
// list.
//
// The spec says the list holds active and disabled endpoints. Observed in
// sandbox on 2026-12-11, the envelope was {data} with no count, a just-created
// disabled endpoint was listed, and an endpoint was gone from the list once
// deleted (CD-100). Count is 0 when Bridge omits count.
func (s *Service) List(ctx context.Context) (*shared.Page[Endpoint], error) {
	var page shared.Page[Endpoint]
	if err := s.client.Get(ctx, pathWebhooks, nil, &page); err != nil {
		return nil, err
	}
	return &page, nil
}
