package liquidationaddresses

import (
	"context"

	"github.com/massigerardi/bridgexyz-sdk/internal/request"
	"github.com/massigerardi/bridgexyz-sdk/shared"
)

// segmentExecute is the path segment of the drain execute action.
const segmentExecute = "execute"

// ExecuteDrain force-executes the stuck USDT-to-USD trade of the drain
// drainID of the liquidation address liquidationAddressID of the customer
// customerID at the current market rate, through POST
// /customers/{customerID}/liquidation_addresses/{liquidationAddressID}/drains/{drainID}/execute,
// and returns the drain Bridge sends back. The drain must have a pending
// trade, that is, appear in GET /liquidation_addresses/drains/pending. After
// execution the drain continues processing at the executed market rate.
//
// It sends one bodiless POST with key as its Idempotency-Key, unchanged,
// never retries and never polls: read the drain again to see a later state.
// The SDK never generates a key and does not check the drain's state or
// pending trade locally.
//
// Before any request, a blank id, ".", ".." or an id containing "/" returns
// *shared.ValidationError: for customer_id first, then for
// liquidation_address_id, then for drain_id. A blank key then returns
// shared.ErrIdempotencyKeyRequired. Any 2xx is success (CD-9); a status of
// 300 or above, including Bridge's refusal of a drain with no pending trade,
// returns *shared.APIError.
//
// The returned drain never prints its amount, addresses, tx hashes or
// receipt. Its RawJSON() is the unredacted response and must not be logged.
//
// ExecuteDrain with a made-up drain id on an existing address was refused
// with 400 not_found, so shared.IsNotFound is false for it, while an unknown
// address was refused with 404 not_found, observed in sandbox on 2026-12-07.
// No drain was produced, observed in sandbox on 2026-12-07 (CD-89), so the
// 200 path is unverified (CD-93).
func (s *Service) ExecuteDrain(ctx context.Context, customerID, liquidationAddressID, drainID string, key shared.IdempotencyKey) (*Drain, error) {
	drains, err := drainsPath(customerID, liquidationAddressID)
	if err != nil {
		return nil, err
	}
	drainSegment, err := request.PathSegment("drain_id", drainID)
	if err != nil {
		return nil, err
	}
	var drain Drain
	if err := s.client.PostBodiless(ctx, request.Path(drains, drainSegment, segmentExecute), key, &drain); err != nil {
		return nil, err
	}
	return &drain, nil
}
