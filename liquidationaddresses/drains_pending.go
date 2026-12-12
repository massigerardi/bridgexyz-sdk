package liquidationaddresses

import (
	"context"
	"iter"
	"time"

	"github.com/massigerardi/bridgexyz-sdk/shared"
)

// pathPendingDrains is the path of the list of drains with pending trades.
const pathPendingDrains = "/liquidation_addresses/drains/pending"

// DrainListPendingParams are the query parameters of the list of drains with
// pending trades. Unset fields are not sent. StartingAfter and EndingBefore
// take a drain's ID; Bridge orders the list newest first. Bridge documents
// no tx_hash or drain_id filter on this route, so these params carry none
// (CD-91).
//
// UpdatedAfter and UpdatedBefore are sent as Unix milliseconds
// (updated_after_ms, updated_before_ms), and only when non-zero. The SDK
// accepts at most one of starting_after, ending_before, updated_after_ms and
// updated_before_ms (CD-25, CD-89, CD-91): Bridge answered 400 to
// updated_after_ms with updated_before_ms, observed in sandbox on 2026-12-07.
type DrainListPendingParams struct {
	shared.CursorParams
	// UpdatedAfter keeps only the drains updated after this time.
	UpdatedAfter time.Time
	// UpdatedBefore keeps only the drains updated before this time.
	UpdatedBefore time.Time
}

// Validate returns a *shared.ValidationError when the cursor params are
// invalid, or when more than one of StartingAfter, EndingBefore,
// UpdatedAfter and UpdatedBefore is set (field updated_after_ms, CD-25),
// with the rules of DrainListParams.Validate. It runs before any I/O.
func (p DrainListPendingParams) Validate() error {
	return p.drainListParams().Validate()
}

// drainListParams returns p as DrainListParams, with no TxHash or DrainID.
func (p DrainListPendingParams) drainListParams() DrainListParams {
	return DrainListParams{CursorParams: p.CursorParams, UpdatedAfter: p.UpdatedAfter, UpdatedBefore: p.UpdatedBefore}
}

// ListPendingDrains returns one page of the drains with a pending trade: a
// stuck USDT-to-USD trade awaiting execution, which Bridge lets a developer
// force-execute with POST
// /customers/{customerID}/liquidation_addresses/{liquidationAddressID}/drains/{drainID}/execute.
// Items keep Bridge's order, newest first, and Count is the page size, not a
// total (CD-25). It sends one GET to /liquidation_addresses/drains/pending
// with no body and no Idempotency-Key. Items never print their amount,
// addresses, tx hashes or receipt.
//
// The {count, data} envelope was observed in sandbox on 2026-12-07, where
// the list was empty, so the item shape is spec-derived (CD-89, CD-91).
//
// Params that fail Validate return *shared.ValidationError before any
// request. Use AllPendingDrains to iterate every page.
func (s *Service) ListPendingDrains(ctx context.Context, params DrainListPendingParams) (*shared.Page[Drain], error) {
	return s.listDrains(ctx, pathPendingDrains, params.drainListParams())
}

// AllPendingDrains returns an iterator over every drain with a pending
// trade, fetched one page at a time with ListPendingDrains: one GET per
// page, with no Idempotency-Key. Items keep Bridge's order, newest first,
// and each range starts again from the first page.
//
// AllPendingDrains sends params.Limit on every page, or limit 100 when Limit
// is 0. From the second page on it sets starting_after itself, to the id of
// the last drain. It stops after a page shorter than the limit, and yields
// shared.ErrCursorStalled once when the next cursor is empty or was already
// used.
//
// Params that fail Validate, set StartingAfter or EndingBefore, or set
// UpdatedAfter or UpdatedBefore yield one *shared.ValidationError before any
// request: the SDK refuses a time filter alongside the cursor this iterator
// sets from the second page on (CD-25, CD-89, CD-91). Use ListPendingDrains
// to page manually or to filter by update time.
func (s *Service) AllPendingDrains(ctx context.Context, params DrainListPendingParams) iter.Seq2[Drain, error] {
	return s.allDrains(ctx, pathPendingDrains, params.drainListParams(), "AllPendingDrains", "ListPendingDrains")
}
