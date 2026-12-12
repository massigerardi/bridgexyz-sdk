package customers

import (
	"context"

	"github.com/massigerardi/bridgexyz-sdk/internal/request"
)

// Delete deletes the customer customerID and returns the deleted customer. It
// sends one DELETE with no Idempotency-Key and no body, and never retries.
//
// A blank customerID, ".", ".." or an id containing "/" returns
// *shared.ValidationError before any request. Any 2xx is success (CD-9).
// Deleting a customer that is already gone returns Bridge's error as
// *shared.APIError; for a 404, shared.IsNotFound is true.
//
// Behaviour observed in sandbox on 2026-12-05: deleting a fresh individual
// answered 2xx with that customer (same id, status "not_started"), and a read
// of it afterwards answered 404.
func (s *Service) Delete(ctx context.Context, customerID string) (*Customer, error) {
	segment, err := request.PathSegment("customer_id", customerID)
	if err != nil {
		return nil, err
	}
	var customer Customer
	if err := s.client.Delete(ctx, request.Path(pathCustomers, segment), &customer); err != nil {
		return nil, err
	}
	return &customer, nil
}
