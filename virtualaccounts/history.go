package virtualaccounts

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
// /customers/{customerID}/virtual_accounts/{virtualAccountID}/history.
const segmentHistory = "history"

// HistoryFilters are the event filters of a virtual account history, shared
// by the per-account and the all-customer history. Unset fields are not sent.
//
// DepositID and DepositIDs are exclusive. DepositIDs is sent as
// deposit_ids[] once per value, in caller order, with the brackets
// percent-encoded (CD-28, CD-68). EventType is sent unchanged, including
// values the spec's event_type filter does not list, such as
// funds_below_threshold: the enum is open and Bridge decides.
type HistoryFilters struct {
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

// Validate returns a *shared.ValidationError for deposit_ids when DepositID
// and DepositIDs are both set, or when a DepositIDs entry is empty. It does
// not check EventType, which is an open enum. It runs before any I/O.
func (f HistoryFilters) Validate() error {
	if f.DepositID != "" && len(f.DepositIDs) > 0 {
		return &shared.ValidationError{Field: "deposit_ids", Message: "cannot be combined with deposit_id"}
	}
	if slices.Contains(f.DepositIDs, "") {
		return &shared.ValidationError{Field: "deposit_ids", Message: "must not contain an empty id"}
	}
	return nil
}

// addTo sets the filters on query. Unset filters add nothing.
func (f HistoryFilters) addTo(query url.Values) {
	request.SetString(query, "deposit_id", f.DepositID)
	request.AddStrings(query, "deposit_ids[]", f.DepositIDs)
	request.SetString(query, "tx_hash", f.TxHash)
	request.SetString(query, "event_type", string(f.EventType))
}

// HistoryListParams are the query parameters of a virtual account history
// list. Unset fields are not sent. StartingAfter and EndingBefore take an
// event's ID; Bridge orders the history newest first.
type HistoryListParams struct {
	shared.CursorParams
	HistoryFilters
}

// Validate returns a *shared.ValidationError when the cursor params or the
// filters are invalid, checking the cursor params first. It runs before any
// I/O.
func (p HistoryListParams) Validate() error {
	if err := p.CursorParams.Validate(); err != nil {
		return err
	}
	return p.HistoryFilters.Validate()
}

// ListHistory returns one page of the activity history of the virtual
// account virtualAccountID of the customer customerID: its deposits,
// payments, refunds and account changes. Items keep Bridge's order, newest
// first, and Count is the page size, not a total (CD-25). It sends one GET
// with no body and no Idempotency-Key. The cursor is an event id (CD-68).
// Items log only their safe fields through Event.LogValue and
// shared.Page.LogValue (D-08).
//
// A blank or malformed customerID or virtualAccountID, or params that fail
// Validate, return *shared.ValidationError before any request. Use
// AllHistory to iterate every page.
func (s *Service) ListHistory(ctx context.Context, customerID, virtualAccountID string, params HistoryListParams) (*shared.Page[Event], error) {
	path, err := historyPath(customerID, virtualAccountID)
	if err != nil {
		return nil, err
	}
	return s.listHistory(ctx, path, params)
}

// AllHistory returns an iterator over the whole activity history of the
// virtual account virtualAccountID of the customer customerID, fetched one
// page at a time with ListHistory: one GET per page, with no
// Idempotency-Key. Items keep Bridge's order, newest first, and each range
// starts again from the first page. Items log only their safe fields (D-08).
//
// AllHistory sends params.Limit on every page, or limit 100 when Limit is 0,
// and the same filters on every page. From the second page on it sets
// starting_after itself, to the event id of the last item (CD-68). It stops
// after a page shorter than the limit, and yields shared.ErrCursorStalled
// once when the next cursor is empty or was already used.
//
// A blank or malformed customerID or virtualAccountID, or params that fail
// Validate or set StartingAfter or EndingBefore, yield one
// *shared.ValidationError before any request. Use ListHistory to page
// manually.
func (s *Service) AllHistory(ctx context.Context, customerID, virtualAccountID string, params HistoryListParams) iter.Seq2[Event, error] {
	path, err := historyPath(customerID, virtualAccountID)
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
	fetch := func(ctx context.Context, cursor shared.CursorParams) (*shared.Page[Event], error) {
		pageParams := params
		pageParams.CursorParams = cursor
		return s.listHistory(ctx, path, pageParams)
	}
	return pagination.All(ctx, params.Limit, fetch, func(event Event) string { return event.ID })
}

// historyPath checks customerID and virtualAccountID and returns the escaped
// history path of the virtual account.
func historyPath(customerID, virtualAccountID string) (string, error) {
	escapedCustomerID, err := request.PathSegment("customer_id", customerID)
	if err != nil {
		return "", err
	}
	escapedVirtualAccountID, err := request.PathSegment("virtual_account_id", virtualAccountID)
	if err != nil {
		return "", err
	}
	return request.Path(pathCustomers, escapedCustomerID, segmentVirtualAccounts, escapedVirtualAccountID, segmentHistory), nil
}

// listHistory sends one GET to the escaped history path with the cursor
// params and filters of params.
func (s *Service) listHistory(ctx context.Context, path string, params HistoryListParams) (*shared.Page[Event], error) {
	if err := params.Validate(); err != nil {
		return nil, err
	}
	query := url.Values{}
	request.SetCursorParams(query, params.CursorParams)
	params.addTo(query)
	var page shared.Page[Event]
	if err := s.client.Get(ctx, path, query, &page); err != nil {
		return nil, err
	}
	return &page, nil
}
