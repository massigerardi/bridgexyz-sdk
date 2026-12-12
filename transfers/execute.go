package transfers

import (
	"context"

	"github.com/massigerardi/bridgexyz-sdk/internal/request"
	"github.com/massigerardi/bridgexyz-sdk/shared"
)

// segmentExecute is the path segment of the execute action.
const segmentExecute = "execute"

// Execute force-executes the stuck USDT-to-USD trade of the transfer
// transferID at the current market rate through POST
// /transfers/{transferID}/execute, and returns the transfer Bridge sends
// back. The transfer must have a pending trade, that is, appear in GET
// /transfers/pending. After execution the transfer continues processing at
// the executed market rate.
//
// It sends one bodiless POST with key as its Idempotency-Key, unchanged,
// never retries and never polls: read the transfer again to see a later
// state. The SDK never generates a key and does not check the transfer's
// state or pending trade locally.
//
// Before any request, a blank transferID, ".", ".." or an id containing "/"
// returns *shared.ValidationError for transfer_id, and a blank key returns
// shared.ErrIdempotencyKeyRequired. Any 2xx is success (CD-9); a status of
// 300 or above, including Bridge's refusal of a transfer with no pending
// trade, returns *shared.APIError.
//
// Execute on an awaiting_funds wire onramp, which has no pending trade, was
// refused with 400 invalid_parameters and no field names, observed in
// sandbox on 2026-12-06. No pending trade could be produced, observed in
// sandbox on 2026-12-06, so the 200 path is unverified (CD-84).
func (s *Service) Execute(ctx context.Context, transferID string, key shared.IdempotencyKey) (*Transfer, error) {
	segment, err := request.PathSegment("transfer_id", transferID)
	if err != nil {
		return nil, err
	}
	var transfer Transfer
	if err := s.client.PostBodiless(ctx, request.Path(pathTransfers, segment, segmentExecute), key, &transfer); err != nil {
		return nil, err
	}
	return &transfer, nil
}
