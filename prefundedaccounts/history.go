package prefundedaccounts

import (
	"context"
	"iter"
	"net/url"

	"github.com/massigerardi/bridgexyz-sdk/internal/pagination"
	"github.com/massigerardi/bridgexyz-sdk/internal/request"
	"github.com/massigerardi/bridgexyz-sdk/shared"
)

// segmentHistory is the last segment of
// /prefunded_accounts/{prefundedAccountID}/history.
const segmentHistory = "history"

// HistoryListParams are the query parameters of a prefunded account history
// list. Unset fields are not sent. StartingAfter and EndingBefore take an
// event's ID; Bridge orders the history newest first. The route takes no
// filter.
type HistoryListParams struct {
	shared.CursorParams
}

// ListHistory returns one page of the funding history of the prefunded
// account prefundedAccountID: its fundings and refunded transfers. Items keep
// Bridge's order, newest first, and Count is the page size, not a total
// (CD-25). It sends one GET with no body and no Idempotency-Key. The cursor
// is an event id. Items log only their safe fields through Event.LogValue and
// shared.Page.LogValue.
//
// The spec's 200 schema is a single PrefundedAccountHistory object, but its
// example is {count, data}, so ListHistory decodes {count, data} (CD-8).
// No prefunded account existed, and an unknown id was refused with 400
// not_found, observed in sandbox on 2026-12-07, so the item shape is
// verified only against the spec example (CD-98).
//
// A blank or malformed prefundedAccountID, or params that fail Validate,
// return *shared.ValidationError before any request. Use AllHistory to
// iterate every page.
func (s *Service) ListHistory(ctx context.Context, prefundedAccountID string, params HistoryListParams) (*shared.Page[Event], error) {
	escapedID, err := request.PathSegment("prefunded_account_id", prefundedAccountID)
	if err != nil {
		return nil, err
	}
	return s.listHistory(ctx, request.Path(pathPrefundedAccounts, escapedID, segmentHistory), params)
}

// AllHistory returns an iterator over the whole funding history of the
// prefunded account prefundedAccountID, fetched one page at a time with
// ListHistory: one GET per page, with no Idempotency-Key. Items keep
// Bridge's order, newest first, and each range starts again from the first
// page. Items log only their safe fields.
//
// AllHistory sends params.Limit on every page, or limit 100 when Limit is 0.
// From the second page on it sets starting_after itself, to the event id of
// the last item (CD-98). It stops after a page shorter than the limit, and
// yields shared.ErrCursorStalled once when the next cursor is empty or was
// already used.
//
// A blank or malformed prefundedAccountID, or params that fail Validate or
// set StartingAfter or EndingBefore, yield one *shared.ValidationError before
// any request. Use ListHistory to page manually.
func (s *Service) AllHistory(ctx context.Context, prefundedAccountID string, params HistoryListParams) iter.Seq2[Event, error] {
	escapedID, err := request.PathSegment("prefunded_account_id", prefundedAccountID)
	if err != nil {
		return pagination.Fail[Event](err)
	}
	if err := params.Validate(); err != nil {
		return pagination.Fail[Event](err)
	}
	const cursorRefusal = "is set by AllHistory; use ListHistory to page manually"
	if params.StartingAfter != "" {
		return pagination.Fail[Event](&shared.ValidationError{Field: "starting_after", Message: cursorRefusal})
	}
	if params.EndingBefore != "" {
		return pagination.Fail[Event](&shared.ValidationError{Field: "ending_before", Message: cursorRefusal})
	}
	path := request.Path(pathPrefundedAccounts, escapedID, segmentHistory)
	fetch := func(ctx context.Context, cursor shared.CursorParams) (*shared.Page[Event], error) {
		pageParams := params
		pageParams.CursorParams = cursor
		return s.listHistory(ctx, path, pageParams)
	}
	return pagination.All(ctx, params.Limit, fetch, func(event Event) string { return event.ID })
}

// listHistory sends one GET to the escaped history path with the cursor
// params of params.
func (s *Service) listHistory(ctx context.Context, path string, params HistoryListParams) (*shared.Page[Event], error) {
	if err := params.Validate(); err != nil {
		return nil, err
	}
	query := url.Values{}
	request.SetCursorParams(query, params.CursorParams)
	var page shared.Page[Event]
	if err := s.client.Get(ctx, path, query, &page); err != nil {
		return nil, err
	}
	return &page, nil
}
