package liquidationaddresses

import (
	"context"
	"iter"

	"github.com/massigerardi/bridgexyz-sdk/shared"
)

// pathDrainsAcrossCustomers is the path of the drain list across every
// liquidation address.
const pathDrainsAcrossCustomers = "/liquidation_addresses/drains"

// ListDrainsAcrossCustomers returns one page of the drains of every
// liquidation address of every customer, through
// GET /liquidation_addresses/drains. Items keep Bridge's order, newest
// first, and Count is the page size, not a total (CD-25). It sends one GET
// with no body and no Idempotency-Key, with the same query parameters as
// ListDrains. Items never print their amount, addresses, tx hashes or
// receipt.
//
// The {count, data} envelope was observed in sandbox on 2026-12-07, where
// the list was empty, so the item shape is spec-derived (CD-89, CD-91).
//
// Params that fail Validate return *shared.ValidationError before any
// request. Use AllDrainsAcrossCustomers to iterate every page.
func (s *Service) ListDrainsAcrossCustomers(ctx context.Context, params DrainListParams) (*shared.Page[Drain], error) {
	return s.listDrains(ctx, pathDrainsAcrossCustomers, params)
}

// AllDrainsAcrossCustomers returns an iterator over the drains of every
// liquidation address of every customer, fetched one page at a time with
// ListDrainsAcrossCustomers: one GET per page, with no Idempotency-Key.
// Items keep Bridge's order, newest first, and each range starts again from
// the first page.
//
// AllDrainsAcrossCustomers sends params.Limit on every page, or limit 100
// when Limit is 0, and the same TxHash and DrainID on every page. From the
// second page on it sets starting_after itself, to the id of the last drain.
// It stops after a page shorter than the limit, and yields
// shared.ErrCursorStalled once when the next cursor is empty or was already
// used.
//
// Params that fail Validate, set StartingAfter or EndingBefore, or set
// UpdatedAfter or UpdatedBefore yield one *shared.ValidationError before any
// request: the SDK refuses a time filter alongside the cursor this iterator
// sets from the second page on (CD-25, CD-89, CD-91). Use
// ListDrainsAcrossCustomers to page manually or to filter by update time.
func (s *Service) AllDrainsAcrossCustomers(ctx context.Context, params DrainListParams) iter.Seq2[Drain, error] {
	return s.allDrains(ctx, pathDrainsAcrossCustomers, params, "AllDrainsAcrossCustomers", "ListDrainsAcrossCustomers")
}
