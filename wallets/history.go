package wallets

import (
	"context"
	"iter"
	"net/url"
	"time"

	"github.com/massigerardi/bridgexyz-sdk/internal/pagination"
	"github.com/massigerardi/bridgexyz-sdk/internal/request"
	"github.com/massigerardi/bridgexyz-sdk/shared"
)

// segmentHistory is the last segment of /wallets/{walletID}/history.
const segmentHistory = "history"

// historyTimeLayout is how starting_time and ending_time are sent: UTC with
// milliseconds, such as 2026-11-09T18:21:30.144Z.
const historyTimeLayout = "2006-01-02T15:04:05.000Z07:00"

// HistoryListParams are the query parameters of a wallet history list. Unset
// fields are not sent: a zero StartingTime or EndingTime adds nothing.
// StartingAfter and EndingBefore take an event's ID; Bridge orders the
// history newest first.
//
// StartingTime is inclusive and EndingTime exclusive. Both are sent in UTC
// with milliseconds, and either can be combined with a cursor on this route
// (CD-60).
type HistoryListParams struct {
	shared.CursorParams
	// StartingTime keeps events created at or after it. The zero time is
	// not sent.
	StartingTime time.Time
	// EndingTime keeps events created before it. The zero time is not sent.
	EndingTime time.Time
}

// Validate returns a *shared.ValidationError when the cursor params are
// invalid, or for ending_time when both times are set and EndingTime is not
// after StartingTime, which Bridge refuses (CD-60). Either time alone passes.
// It runs before any I/O.
func (p HistoryListParams) Validate() error {
	if err := p.CursorParams.Validate(); err != nil {
		return err
	}
	if !p.StartingTime.IsZero() && !p.EndingTime.IsZero() && !p.EndingTime.After(p.StartingTime) {
		return &shared.ValidationError{Field: "ending_time", Message: "must be after starting_time"}
	}
	return nil
}

// ListHistory returns one page of the history of the wallet walletID: its
// deposits, withdrawals and returns. Items keep Bridge's order, newest
// first, and Count is the page size, not a total (CD-25). It sends one GET
// with no body and no Idempotency-Key. Amounts are decoded but never printed
// (D-07).
//
// The time window combines with a cursor on this route (CD-60). A blank or
// malformed walletID, or params that fail Validate, return
// *shared.ValidationError before any request. Use AllHistory to iterate
// every page.
func (s *Service) ListHistory(ctx context.Context, walletID string, params HistoryListParams) (*shared.Page[Event], error) {
	escapedWalletID, err := request.PathSegment("wallet_id", walletID)
	if err != nil {
		return nil, err
	}
	return s.listHistory(ctx, request.Path(pathWalletByID, escapedWalletID, segmentHistory), params)
}

// AllHistory returns an iterator over the whole history of the wallet
// walletID, fetched one page at a time with ListHistory: one GET per page,
// with no Idempotency-Key. Items keep Bridge's order, and each range starts
// again from the first page. Amounts are decoded but never printed (D-07).
//
// AllHistory sends params.Limit on every page, or limit 100 when Limit is 0,
// and the same StartingTime and EndingTime on every page, since the window
// combines with a cursor on this route (CD-60). From the second page on it
// sets starting_after itself, to the event id of the last item. It stops
// after a page shorter than the limit, and yields shared.ErrCursorStalled
// once when the next cursor is empty or was already used.
//
// A blank or malformed walletID, or params that fail Validate or set
// StartingAfter or EndingBefore, yield one *shared.ValidationError before
// any request. Use ListHistory to page manually.
func (s *Service) AllHistory(ctx context.Context, walletID string, params HistoryListParams) iter.Seq2[Event, error] {
	escapedWalletID, err := request.PathSegment("wallet_id", walletID)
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
	path := request.Path(pathWalletByID, escapedWalletID, segmentHistory)
	fetch := func(ctx context.Context, cursor shared.CursorParams) (*shared.Page[Event], error) {
		pageParams := params
		pageParams.CursorParams = cursor
		return s.listHistory(ctx, path, pageParams)
	}
	return pagination.All(ctx, params.Limit, fetch, func(event Event) string { return event.ID })
}

// listHistory sends one GET to the escaped history path with the cursor
// params and time window of params.
func (s *Service) listHistory(ctx context.Context, path string, params HistoryListParams) (*shared.Page[Event], error) {
	if err := params.Validate(); err != nil {
		return nil, err
	}
	query := url.Values{}
	request.SetCursorParams(query, params.CursorParams)
	setHistoryTime(query, "starting_time", params.StartingTime)
	setHistoryTime(query, "ending_time", params.EndingTime)
	var page shared.Page[Event]
	if err := s.client.Get(ctx, path, query, &page); err != nil {
		return nil, err
	}
	return &page, nil
}

// setHistoryTime sets key to value in UTC with milliseconds in query. The
// zero time adds nothing.
func setHistoryTime(query url.Values, key string, value time.Time) {
	if value.IsZero() {
		return
	}
	request.SetString(query, key, value.UTC().Format(historyTimeLayout))
}
