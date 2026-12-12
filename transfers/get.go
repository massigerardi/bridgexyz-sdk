package transfers

import (
	"context"

	"github.com/massigerardi/bridgexyz-sdk/internal/request"
)

// Get reads the transfer transferID through GET /transfers/{transferID},
// with its state, receipt and any source deposit instructions. It sends a GET
// with no query, no body and no Idempotency-Key, and never polls or retries:
// call it again to see a later state.
//
// SourceDepositInstructions is nil when the transfer needs no deposit, as
// from a Bridge wallet. The transfer prints only its redacted summary. Its
// RawJSON() holds the unredacted response, including amounts, addresses and
// deposit instructions; do not log it.
//
// A wallet-sourced transfer read right after create was in in_review,
// observed in sandbox on 2026-12-06, and later moves to payment_processed,
// observed in sandbox on 2026-11-01 (Blinx P59, CD-75).
//
// A blank id, ".", ".." or an id containing "/" returns
// *shared.ValidationError for transfer_id before any request. An unknown id
// returns the 404 as *shared.APIError, for which shared.IsNotFound is true.
func (s *Service) Get(ctx context.Context, transferID string) (*Transfer, error) {
	segment, err := request.PathSegment("transfer_id", transferID)
	if err != nil {
		return nil, err
	}
	var transfer Transfer
	if err := s.client.Get(ctx, request.Path(pathTransfers, segment), nil, &transfer); err != nil {
		return nil, err
	}
	return &transfer, nil
}
