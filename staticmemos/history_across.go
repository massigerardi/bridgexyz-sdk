package staticmemos

import (
	"context"
	"iter"

	"github.com/massigerardi/bridgexyz-sdk/shared"
)

// pathStaticMemoHistory is the activity history of every customer's static
// memos.
const pathStaticMemoHistory = "/static_memos/history"

// ListHistoryAcrossCustomers returns one page of the activity history of
// every customer's static memos: their deposits, payments, refunds and memo
// changes. Items keep Bridge's order, newest first, and Count is the page
// size, not a total (CD-25). It sends one GET with no body and no
// Idempotency-Key. The cursor is an event id. The spec declares no time
// filters on this route, so none are modelled (CD-95). Items log only their
// safe fields through Event.LogValue and shared.Page.LogValue.
//
// Params that fail Validate return *shared.ValidationError before any
// request. Use AllHistoryAcrossCustomers to iterate every page.
func (s *Service) ListHistoryAcrossCustomers(ctx context.Context, params HistoryListParams) (*shared.Page[Event], error) {
	return s.listHistory(ctx, pathStaticMemoHistory, params)
}

// AllHistoryAcrossCustomers returns an iterator over the whole activity
// history of every customer's static memos, fetched one page at a time with
// ListHistoryAcrossCustomers: one GET per page, with no Idempotency-Key.
// Items keep Bridge's order, newest first, and each range starts again from
// the first page. Items log only their safe fields.
//
// AllHistoryAcrossCustomers sends params.Limit on every page, or limit 100
// when Limit is 0, and the same filters on every page. From the second page
// on it sets starting_after itself, to the event id of the last item
// (CD-95). It stops after a page shorter than the limit, and yields
// shared.ErrCursorStalled once when the next cursor is empty or was already
// used.
//
// Params that fail Validate, or that set StartingAfter or EndingBefore,
// yield one *shared.ValidationError before any request. Use
// ListHistoryAcrossCustomers to page manually.
func (s *Service) AllHistoryAcrossCustomers(ctx context.Context, params HistoryListParams) iter.Seq2[Event, error] {
	return s.allHistory(ctx, pathStaticMemoHistory, params,
		"is set by AllHistoryAcrossCustomers; use ListHistoryAcrossCustomers to page manually")
}
