package staticmemos

import (
	"context"
	"iter"
	"net/url"
	"slices"

	"github.com/massigerardi/bridgexyz-sdk/internal/pagination"
	"github.com/massigerardi/bridgexyz-sdk/internal/request"
	"github.com/massigerardi/bridgexyz-sdk/shared"
)

// segmentHistory is the last segment of
// /customers/{customerID}/static_memos/{staticMemoID}/history.
const segmentHistory = "history"

// HistoryListParams are the query parameters of a static memo history list,
// shared by the per-memo and the all-customer history. Unset fields are not
// sent. StartingAfter and EndingBefore take an event's ID; Bridge orders the
// history newest first.
//
// DepositID and DepositIDs are exclusive. DepositIDs is sent as
// deposit_ids[] once per value, in caller order, with the brackets
// percent-encoded (CD-28, CD-95). EventType is sent unchanged, including
// values the spec's event_type filter does not list: the enum is open and
// Bridge decides. Bridge refused EventTypeRefunded as a filter with 400
// invalid_parameters, returned as *shared.APIError, observed in sandbox on
// 2026-12-07 (CD-95).
type HistoryListParams struct {
	shared.CursorParams
	// DepositID keeps only the events of this deposit.
	DepositID string
	// DepositIDs keeps only the events of these deposits. It cannot be
	// combined with DepositID, and no entry may be empty.
	DepositIDs []string
	// TxHash keeps only the events with this destination transaction hash.
	TxHash string
	// EventType keeps only the events of this type.
	EventType EventType
}

// Validate returns a *shared.ValidationError when the cursor params are
// invalid, then for deposit_ids when DepositID and DepositIDs are both set,
// or when a DepositIDs entry is empty. It does not check EventType, which is
// an open enum. It runs before any I/O.
func (p HistoryListParams) Validate() error {
	if err := p.CursorParams.Validate(); err != nil {
		return err
	}
	if p.DepositID != "" && len(p.DepositIDs) > 0 {
		return &shared.ValidationError{Field: "deposit_ids", Message: "cannot be combined with deposit_id"}
	}
	if slices.Contains(p.DepositIDs, "") {
		return &shared.ValidationError{Field: "deposit_ids", Message: "must not contain an empty id"}
	}
	return nil
}

// ListHistory returns one page of the activity history of the static memo
// staticMemoID of the customer customerID: its deposits, payments, refunds
// and memo changes. Items keep Bridge's order, newest first, and Count is
// the page size, not a total (CD-25). It sends one GET with no body and no
// Idempotency-Key. The cursor is an event id (CD-95). Items log only their
// safe fields through Event.LogValue and shared.Page.LogValue.
//
// A blank or malformed customerID or staticMemoID, or params that fail
// Validate, return *shared.ValidationError before any request. Use
// AllHistory to iterate every page.
func (s *Service) ListHistory(ctx context.Context, customerID, staticMemoID string, params HistoryListParams) (*shared.Page[Event], error) {
	path, err := historyPath(customerID, staticMemoID)
	if err != nil {
		return nil, err
	}
	return s.listHistory(ctx, path, params)
}

// AllHistory returns an iterator over the whole activity history of the
// static memo staticMemoID of the customer customerID, fetched one page at a
// time with ListHistory: one GET per page, with no Idempotency-Key. Items
// keep Bridge's order, newest first, and each range starts again from the
// first page. Items log only their safe fields.
//
// AllHistory sends params.Limit on every page, or limit 100 when Limit is 0,
// and the same filters on every page. From the second page on it sets
// starting_after itself, to the event id of the last item (CD-95). It stops
// after a page shorter than the limit, and yields shared.ErrCursorStalled
// once when the next cursor is empty or was already used.
//
// A blank or malformed customerID or staticMemoID, or params that fail
// Validate or set StartingAfter or EndingBefore, yield one
// *shared.ValidationError before any request. Use ListHistory to page
// manually.
func (s *Service) AllHistory(ctx context.Context, customerID, staticMemoID string, params HistoryListParams) iter.Seq2[Event, error] {
	path, err := historyPath(customerID, staticMemoID)
	if err != nil {
		return pagination.Fail[Event](err)
	}
	return s.allHistory(ctx, path, params, "is set by AllHistory; use ListHistory to page manually")
}

// historyPath checks customerID and staticMemoID and returns the escaped
// history path of the static memo.
func historyPath(customerID, staticMemoID string) (string, error) {
	escapedCustomerID, err := request.PathSegment("customer_id", customerID)
	if err != nil {
		return "", err
	}
	escapedStaticMemoID, err := request.PathSegment("static_memo_id", staticMemoID)
	if err != nil {
		return "", err
	}
	return request.Path(pathCustomers, escapedCustomerID, segmentStaticMemos, escapedStaticMemoID, segmentHistory), nil
}

// listHistory sends one GET to the escaped history path with the cursor
// params and filters of params.
func (s *Service) listHistory(ctx context.Context, path string, params HistoryListParams) (*shared.Page[Event], error) {
	if err := params.Validate(); err != nil {
		return nil, err
	}
	query := url.Values{}
	request.SetCursorParams(query, params.CursorParams)
	request.SetString(query, "deposit_id", params.DepositID)
	request.AddStrings(query, "deposit_ids[]", params.DepositIDs)
	request.SetString(query, "tx_hash", params.TxHash)
	request.SetString(query, "event_type", string(params.EventType))
	var page shared.Page[Event]
	if err := s.client.Get(ctx, path, query, &page); err != nil {
		return nil, err
	}
	return &page, nil
}

// allHistory iterates the escaped history path with listHistory, refusing
// invalid params and caller-set cursors with cursorRefusal as the message.
// Every page keeps the filters of params.
func (s *Service) allHistory(ctx context.Context, path string, params HistoryListParams, cursorRefusal string) iter.Seq2[Event, error] {
	if err := params.Validate(); err != nil {
		return pagination.Fail[Event](err)
	}
	if params.StartingAfter != "" {
		return pagination.Fail[Event](&shared.ValidationError{Field: "starting_after", Message: cursorRefusal})
	}
	if params.EndingBefore != "" {
		return pagination.Fail[Event](&shared.ValidationError{Field: "ending_before", Message: cursorRefusal})
	}
	fetch := func(ctx context.Context, cursor shared.CursorParams) (*shared.Page[Event], error) {
		pageParams := params
		pageParams.CursorParams = cursor
		return s.listHistory(ctx, path, pageParams)
	}
	return pagination.All(ctx, params.Limit, fetch, func(event Event) string { return event.ID })
}
