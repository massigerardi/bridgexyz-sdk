package liquidationaddresses

import (
	"context"

	"github.com/massigerardi/bridgexyz-sdk/internal/request"
)

// Get reads the liquidation address liquidationAddressID of the customer
// customerID through
// GET /customers/{customerID}/liquidation_addresses/{liquidationAddressID}.
// It sends a GET with no query, no body and no Idempotency-Key.
//
// The returned address carries its deposit address, destination and state.
// It prints only its id, customer id, state, chain, currency, destination
// payment rail and destination currency. Its RawJSON() holds the unredacted
// response, including the deposit address and the payout references; do not
// log it.
//
// A blank id, ".", ".." or an id containing "/" returns
// *shared.ValidationError before any request: for customer_id first, then for
// liquidation_address_id.
func (s *Service) Get(ctx context.Context, customerID, liquidationAddressID string) (*LiquidationAddress, error) {
	customerSegment, err := request.PathSegment("customer_id", customerID)
	if err != nil {
		return nil, err
	}
	addressSegment, err := request.PathSegment("liquidation_address_id", liquidationAddressID)
	if err != nil {
		return nil, err
	}
	var address LiquidationAddress
	if err := s.client.Get(ctx, request.Path(pathCustomers, customerSegment, segmentLiquidationAddresses, addressSegment), nil, &address); err != nil {
		return nil, err
	}
	return &address, nil
}
