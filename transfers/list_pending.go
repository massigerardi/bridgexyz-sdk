package transfers

import (
	"context"
	"iter"

	"github.com/massigerardi/bridgexyz-sdk/shared"
)

// pathTransfersPending is the path of the list of transfers with pending
// trades.
const pathTransfersPending = "/transfers/pending"

// ListPendingParams are the query parameters of the list of transfers with
// pending trades. Unset fields are not sent. StartingAfter and EndingBefore
// take a transfer's ID; Bridge orders the list newest first. Bridge documents
// no filter on this route (CD-81).
type ListPendingParams struct{ shared.CursorParams }

// ListPending returns one page of the transfers with a pending trade: a
// stuck USDT-to-USD trade awaiting execution, which Bridge lets a developer
// force-execute with POST /transfers/{transferID}/execute. Items keep
// Bridge's order, newest first, and Count is the page size, not a total
// (CD-25). It sends one GET to /transfers/pending with no body and no
// Idempotency-Key. Items log only their safe fields through
// Transfer.LogValue and shared.Page.LogValue.
//
// Params that fail Validate return *shared.ValidationError before any
// request (CD-81). Use AllPending to iterate every page.
func (s *Service) ListPending(ctx context.Context, params ListPendingParams) (*shared.Page[Transfer], error) {
	return s.list(ctx, pathTransfersPending, ListParams{CursorParams: params.CursorParams})
}

// AllPending returns an iterator over every transfer with a pending trade,
// fetched one page at a time with ListPending: one GET per page, with no
// Idempotency-Key. Items keep Bridge's order, newest first, and each range
// starts again from the first page. Items log only their safe fields.
//
// AllPending sends params.Limit on every page, or limit 100 when Limit is 0.
// From the second page on it sets starting_after itself, to the id of the
// last transfer. It stops after a page shorter than the limit, and yields
// shared.ErrCursorStalled once when the next cursor is empty or was already
// used.
//
// Params that fail Validate, or set StartingAfter or EndingBefore, yield one
// *shared.ValidationError before any request (CD-25, CD-81). Use ListPending
// to page manually.
func (s *Service) AllPending(ctx context.Context, params ListPendingParams) iter.Seq2[Transfer, error] {
	return s.all(ctx, pathTransfersPending, ListParams{CursorParams: params.CursorParams})
}
