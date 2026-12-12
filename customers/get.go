package customers

import (
	"context"

	"github.com/massigerardi/bridgexyz-sdk/internal/request"
)

// Get returns the customer customerID with its status, endorsements and
// their requirements. It sends one GET with no query and no Idempotency-Key.
//
// Only StatusActive means the customer is approved; every other status,
// including one Bridge will not change again, means it is not. A blank
// customerID, ".", ".." or an id containing "/" returns
// *shared.ValidationError before any request.
func (s *Service) Get(ctx context.Context, customerID string) (*Customer, error) {
	segment, err := request.PathSegment("customer_id", customerID)
	if err != nil {
		return nil, err
	}
	var customer Customer
	if err := s.client.Get(ctx, request.Path(pathCustomers, segment), nil, &customer); err != nil {
		return nil, err
	}
	return &customer, nil
}
