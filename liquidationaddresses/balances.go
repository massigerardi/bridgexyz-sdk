package liquidationaddresses

import (
	"context"

	"github.com/massigerardi/bridgexyz-sdk/internal/request"
	"github.com/massigerardi/bridgexyz-sdk/shared"
)

// segmentBalances is the path segment after a liquidation address id that
// names its balances.
const segmentBalances = "balances"

// Balance is the balance of a liquidation address, the spec schema Balance.
// It is modelled on the spec example, because the route was refused,
// observed in sandbox on 2026-12-07 (CD-90).
//
// String, GoString, Format and LogValue print only
// liquidationaddresses.Balance{[REDACTED]}, never the balances or raw bytes.
// RawJSON returns the unredacted response; do not log it.
//
// Deprecated: Bridge deprecates the balances route because most liquidation
// addresses no longer hold a balance. Read the address's drains through
// GET /customers/{customerID}/liquidation_addresses/{liquidationAddressID}/drains
// instead.
type Balance struct {
	shared.Raw
	// ActiveBalance is the money on the address that is not being processed.
	ActiveBalance shared.Amount `json:"active_balance"`
	// PendingBalance is the money on the address that is being processed.
	PendingBalance shared.Amount `json:"pending_balance"`
}

// GetBalances reads the balances of the liquidation address
// liquidationAddressID of the customer customerID through
// GET /customers/{customerID}/liquidation_addresses/{liquidationAddressID}/balances.
// It sends a GET with no query, no body and no Idempotency-Key, and never
// retries or polls.
//
// The route was refused with 401 not_allowed, for an existing and an unknown
// address alike, observed in sandbox on 2026-12-07, so the 200 path is
// unverified and Balance follows the spec example (CD-90).
//
// The returned Balance never prints its balances. Its RawJSON() holds the
// unredacted response; do not log it.
//
// A blank id, ".", ".." or an id containing "/" returns
// *shared.ValidationError before any request: for customer_id first, then for
// liquidation_address_id. A status of 300 or above returns *shared.APIError.
//
// Deprecated: Bridge deprecates the balances route because most liquidation
// addresses no longer hold a balance. Read the address's drains through
// GET /customers/{customerID}/liquidation_addresses/{liquidationAddressID}/drains
// instead.
func (s *Service) GetBalances(ctx context.Context, customerID, liquidationAddressID string) (*Balance, error) {
	customerSegment, err := request.PathSegment("customer_id", customerID)
	if err != nil {
		return nil, err
	}
	addressSegment, err := request.PathSegment("liquidation_address_id", liquidationAddressID)
	if err != nil {
		return nil, err
	}
	var balance Balance
	path := request.Path(pathCustomers, customerSegment, segmentLiquidationAddresses, addressSegment, segmentBalances)
	if err := s.client.Get(ctx, path, nil, &balance); err != nil {
		return nil, err
	}
	return &balance, nil
}
