package associatedpersons

import (
	"context"

	"github.com/massigerardi/bridgexyz-sdk/internal/request"
	"github.com/massigerardi/bridgexyz-sdk/shared"
)

// List returns the associated persons of the business customer customerID.
// It sends one GET with no query and no Idempotency-Key. Bridge returns the
// customer's whole list in one response, with no cursor, so there is no All.
// Items keep Bridge's order.
//
// The spec's envelope is {data}; count arrived too, observed in sandbox on
// 2026-12-05 (CD-41). Count
// is 0 when Bridge omits it. Each item's RawJSON() holds the unredacted
// response, including names and emails; do not log it.
//
// A blank customerID, ".", ".." or an id containing "/" returns
// *shared.ValidationError for customer_id before any request.
func (s *Service) List(ctx context.Context, customerID string) (*shared.Page[AssociatedPerson], error) {
	segment, err := request.PathSegment("customer_id", customerID)
	if err != nil {
		return nil, err
	}
	var page shared.Page[AssociatedPerson]
	if err := s.client.Get(ctx, request.Path(pathCustomers, segment, pathAssociatedPersons), nil, &page); err != nil {
		return nil, err
	}
	return &page, nil
}
