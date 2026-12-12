package transfers

import (
	"context"

	"github.com/massigerardi/bridgexyz-sdk/internal/request"
)

// Delete cancels the awaiting_funds transfer transferID through DELETE
// /transfers/{transferID} and returns the transfer Bridge sends back. It
// sends one DELETE with no query, no body and no Idempotency-Key, never
// retries and never polls. The SDK does not check the state locally: Bridge
// refuses a transfer in another state, and that refusal, like any status of
// 300 or above, returns *shared.APIError; for a 404, shared.IsNotFound is
// true.
//
// Any 2xx is success. The spec documents no response body, and an empty 200
// body, as Blinx observed (CD-6), yields a transfer with zero fields and an
// empty RawJSON() (CD-82). A JSON body decodes as Get decodes it. The
// returned transfer's RawJSON() holds the unredacted response, including
// amounts, addresses and deposit instructions; do not log it.
//
// A blank id, ".", ".." or an id containing "/" returns
// *shared.ValidationError for transfer_id before any request.
//
// Behaviour observed in sandbox on 2026-12-06: the route answered 200 with
// the body {}, so the returned transfer has zero fields and RawJSON() is {}.
// A repeated delete also answered 200 with {}, and a following Get showed
// the state canceled (CD-82).
func (s *Service) Delete(ctx context.Context, transferID string) (*Transfer, error) {
	segment, err := request.PathSegment("transfer_id", transferID)
	if err != nil {
		return nil, err
	}
	var transfer Transfer
	if err := s.client.Delete(ctx, request.Path(pathTransfers, segment), &transfer); err != nil {
		return nil, err
	}
	return &transfer, nil
}
