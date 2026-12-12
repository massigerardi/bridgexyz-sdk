package virtualaccounts

import (
	"context"
	"iter"
	"net/url"
	"time"

	"github.com/massigerardi/bridgexyz-sdk/internal/pagination"
	"github.com/massigerardi/bridgexyz-sdk/internal/request"
	"github.com/massigerardi/bridgexyz-sdk/shared"
)

// pathVirtualAccountHistory is the activity history of every customer's
// virtual accounts.
const pathVirtualAccountHistory = "/virtual_accounts/history"

// HistoryAcrossCustomersListParams are the query parameters of the activity
// history of every customer's virtual accounts. Unset fields are not sent.
// StartingAfter and EndingBefore take an event's ID; Bridge orders the
// history newest first.
//
// UpdatedAfter and UpdatedBefore are sent as Unix milliseconds
// (updated_after_ms, updated_before_ms), and only when non-zero. Bridge
// accepts at most one of starting_after, ending_before, updated_after_ms and
// updated_before_ms (CD-25, CD-69). Bridge's undocumented created_after_ms
// and created_before_ms are not modelled.
type HistoryAcrossCustomersListParams struct {
	shared.CursorParams
	HistoryFilters
	// UpdatedAfter keeps only the events updated after this time.
	UpdatedAfter time.Time
	// UpdatedBefore keeps only the events updated before this time.
	UpdatedBefore time.Time
}

// Validate returns a *shared.ValidationError when the cursor params are
// invalid, when more than one of StartingAfter, EndingBefore, UpdatedAfter
// and UpdatedBefore is set (field updated_after_ms, CD-69), or when the
// filters are invalid, checked in that order. It runs before any I/O.
func (p HistoryAcrossCustomersListParams) Validate() error {
	if err := p.CursorParams.Validate(); err != nil {
		return err
	}
	set := 0
	for _, isSet := range []bool{p.StartingAfter != "", p.EndingBefore != "", !p.UpdatedAfter.IsZero(), !p.UpdatedBefore.IsZero()} {
		if isSet {
			set++
		}
	}
	if set > 1 {
		return &shared.ValidationError{
			Field:   "updated_after_ms",
			Message: "Bridge accepts at most one of starting_after, ending_before, updated_after_ms and updated_before_ms",
		}
	}
	return p.HistoryFilters.Validate()
}

// ListHistoryAcrossCustomers returns one page of the activity history of
// every customer's virtual accounts: their deposits, payments, refunds and
// account changes. Items keep Bridge's order, newest first, and Count is the
// page size, not a total (CD-25). It sends one GET with no body and no
// Idempotency-Key. The cursor is an event id (CD-68, CD-69). Items log only
// their safe fields through Event.LogValue and shared.Page.LogValue (D-08).
//
// Params that fail Validate return *shared.ValidationError before any
// request. Use AllHistoryAcrossCustomers to iterate every page.
func (s *Service) ListHistoryAcrossCustomers(ctx context.Context, params HistoryAcrossCustomersListParams) (*shared.Page[Event], error) {
	if err := params.Validate(); err != nil {
		return nil, err
	}
	query := url.Values{}
	request.SetCursorParams(query, params.CursorParams)
	params.addTo(query)
	request.SetMillis(query, "updated_after_ms", params.UpdatedAfter)
	request.SetMillis(query, "updated_before_ms", params.UpdatedBefore)
	var page shared.Page[Event]
	if err := s.client.Get(ctx, pathVirtualAccountHistory, query, &page); err != nil {
		return nil, err
	}
	return &page, nil
}

// AllHistoryAcrossCustomers returns an iterator over the whole activity
// history of every customer's virtual accounts, fetched one page at a time
// with ListHistoryAcrossCustomers: one GET per page, with no
// Idempotency-Key. Items keep Bridge's order, newest first, and each range
// starts again from the first page. Items log only their safe fields (D-08).
//
// AllHistoryAcrossCustomers sends params.Limit on every page, or limit 100
// when Limit is 0, and the same filters on every page. From the second page
// on it sets starting_after itself, to the event id of the last item (CD-68).
// It stops after a page shorter than the limit, and yields
// shared.ErrCursorStalled once when the next cursor is empty or was already
// used.
//
// Params that fail Validate, set StartingAfter or EndingBefore, or set
// UpdatedAfter or UpdatedBefore yield one *shared.ValidationError before any
// request: Bridge refuses a time filter alongside the cursor this iterator
// sets (CD-69). Use ListHistoryAcrossCustomers to page manually or to filter
// by update time.
func (s *Service) AllHistoryAcrossCustomers(ctx context.Context, params HistoryAcrossCustomersListParams) iter.Seq2[Event, error] {
	if err := params.Validate(); err != nil {
		return pagination.Fail[Event](err)
	}
	const cursorRefusal = "is set by AllHistoryAcrossCustomers; use ListHistoryAcrossCustomers to page manually"
	if params.StartingAfter != "" {
		return pagination.Fail[Event](&shared.ValidationError{Field: "starting_after", Message: cursorRefusal})
	}
	if params.EndingBefore != "" {
		return pagination.Fail[Event](&shared.ValidationError{Field: "ending_before", Message: cursorRefusal})
	}
	const timeRefusal = "Bridge refuses time filters alongside the cursor AllHistoryAcrossCustomers sets; use ListHistoryAcrossCustomers"
	if !params.UpdatedAfter.IsZero() {
		return pagination.Fail[Event](&shared.ValidationError{Field: "updated_after_ms", Message: timeRefusal})
	}
	if !params.UpdatedBefore.IsZero() {
		return pagination.Fail[Event](&shared.ValidationError{Field: "updated_before_ms", Message: timeRefusal})
	}
	fetch := func(ctx context.Context, cursor shared.CursorParams) (*shared.Page[Event], error) {
		pageParams := params
		pageParams.CursorParams = cursor
		return s.ListHistoryAcrossCustomers(ctx, pageParams)
	}
	return pagination.All(ctx, params.Limit, fetch, func(event Event) string { return event.ID })
}
