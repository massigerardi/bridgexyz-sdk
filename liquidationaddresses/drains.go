package liquidationaddresses

import (
	"context"
	"iter"
	"net/url"
	"time"

	"github.com/massigerardi/bridgexyz-sdk/internal/pagination"
	"github.com/massigerardi/bridgexyz-sdk/internal/request"
	"github.com/massigerardi/bridgexyz-sdk/shared"
)

// segmentDrains is the path segment after a liquidation address id.
const segmentDrains = "drains"

// DrainListParams are the query parameters of a liquidation address's drain
// list. Unset fields are not sent. StartingAfter and EndingBefore take a
// drain's ID; Bridge orders drains newest first by creation time.
//
// UpdatedAfter and UpdatedBefore are sent as Unix milliseconds
// (updated_after_ms, updated_before_ms), and only when non-zero. The SDK
// accepts at most one of starting_after, ending_before, updated_after_ms and
// updated_before_ms (CD-25, CD-89): Bridge answered 400 to updated_after_ms
// with updated_before_ms, observed in sandbox on 2026-12-07.
type DrainListParams struct {
	shared.CursorParams
	// TxHash keeps only the drains with this transaction hash.
	TxHash string
	// DrainID keeps only the drain with this id.
	DrainID string
	// UpdatedAfter keeps only the drains updated after this time.
	UpdatedAfter time.Time
	// UpdatedBefore keeps only the drains updated before this time.
	UpdatedBefore time.Time
}

// Validate returns a *shared.ValidationError when the cursor params are
// invalid, or when more than one of StartingAfter, EndingBefore,
// UpdatedAfter and UpdatedBefore is set (field updated_after_ms, CD-25),
// checked in that order. TxHash and DrainID are not checked. It runs before
// any I/O.
func (p DrainListParams) Validate() error {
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
			Message: "the SDK sends at most one of starting_after, ending_before, updated_after_ms and updated_before_ms",
		}
	}
	return nil
}

// ListDrains returns one page of the drains of the liquidation address
// liquidationAddressID of the customer customerID, through
// GET /customers/{customerID}/liquidation_addresses/{liquidationAddressID}/drains.
// Items keep Bridge's order, newest first, and Count is the page size, not a
// total (CD-25). It sends one GET with no body and no Idempotency-Key. Items
// never print their amount, addresses, tx hashes or receipt.
//
// The spec's response schema is a single drain; the {count, data} envelope
// was observed in sandbox on 2026-12-07 (CD-8, CD-89).
//
// A blank id, ".", ".." or an id containing "/" returns
// *shared.ValidationError before any request: for customer_id first, then
// for liquidation_address_id. So do params that fail Validate. Use AllDrains
// to iterate every page.
func (s *Service) ListDrains(ctx context.Context, customerID, liquidationAddressID string, params DrainListParams) (*shared.Page[Drain], error) {
	path, err := drainsPath(customerID, liquidationAddressID)
	if err != nil {
		return nil, err
	}
	return s.listDrains(ctx, path, params)
}

// AllDrains returns an iterator over every drain of the liquidation address
// liquidationAddressID of the customer customerID, fetched one page at a
// time with ListDrains: one GET per page, with no Idempotency-Key. Items
// keep Bridge's order, newest first, and each range starts again from the
// first page.
//
// AllDrains sends params.Limit on every page, or limit 100 when Limit is 0,
// and the same TxHash and DrainID on every page. From the second page on it
// sets starting_after itself, to the id of the last drain. It stops after a
// page shorter than the limit, and yields shared.ErrCursorStalled once when
// the next cursor is empty or was already used.
//
// A bad path id, params that fail Validate, set StartingAfter or
// EndingBefore, or set UpdatedAfter or UpdatedBefore yield one
// *shared.ValidationError before any request: the SDK refuses a time filter
// alongside the cursor this iterator sets from the second page on (CD-25,
// CD-89). Use ListDrains to page manually or to filter by update time.
//
// The {count, data} envelope was observed in sandbox on 2026-12-07, although
// the spec's response schema is a single drain (CD-8, CD-89).
func (s *Service) AllDrains(ctx context.Context, customerID, liquidationAddressID string, params DrainListParams) iter.Seq2[Drain, error] {
	path, err := drainsPath(customerID, liquidationAddressID)
	if err != nil {
		return pagination.Fail[Drain](err)
	}
	return s.allDrains(ctx, path, params, "AllDrains", "ListDrains")
}

// allDrains iterates the escaped drain list path with listDrains, refusing
// invalid params, caller-set cursors and time filters with messages that
// name iteratorName and listName.
func (s *Service) allDrains(ctx context.Context, path string, params DrainListParams, iteratorName, listName string) iter.Seq2[Drain, error] {
	if err := params.Validate(); err != nil {
		return pagination.Fail[Drain](err)
	}
	cursorRefusal := "is set by " + iteratorName + "; use " + listName + " to page manually"
	if params.StartingAfter != "" {
		return pagination.Fail[Drain](&shared.ValidationError{Field: "starting_after", Message: cursorRefusal})
	}
	if params.EndingBefore != "" {
		return pagination.Fail[Drain](&shared.ValidationError{Field: "ending_before", Message: cursorRefusal})
	}
	timeRefusal := "the SDK refuses time filters alongside the cursor " + iteratorName + " sets; use " + listName
	if !params.UpdatedAfter.IsZero() {
		return pagination.Fail[Drain](&shared.ValidationError{Field: "updated_after_ms", Message: timeRefusal})
	}
	if !params.UpdatedBefore.IsZero() {
		return pagination.Fail[Drain](&shared.ValidationError{Field: "updated_before_ms", Message: timeRefusal})
	}
	fetch := func(ctx context.Context, cursor shared.CursorParams) (*shared.Page[Drain], error) {
		pageParams := params
		pageParams.CursorParams = cursor
		return s.listDrains(ctx, path, pageParams)
	}
	return pagination.All(ctx, params.Limit, fetch, func(drain Drain) string { return drain.ID })
}

// drainsPath checks customerID and then liquidationAddressID, and returns
// the escaped drain list path of the address.
func drainsPath(customerID, liquidationAddressID string) (string, error) {
	customerSegment, err := request.PathSegment("customer_id", customerID)
	if err != nil {
		return "", err
	}
	addressSegment, err := request.PathSegment("liquidation_address_id", liquidationAddressID)
	if err != nil {
		return "", err
	}
	return request.Path(pathCustomers, customerSegment, segmentLiquidationAddresses, addressSegment, segmentDrains), nil
}

// listDrains sends one GET to the escaped drain list path with the query of
// params.
func (s *Service) listDrains(ctx context.Context, path string, params DrainListParams) (*shared.Page[Drain], error) {
	if err := params.Validate(); err != nil {
		return nil, err
	}
	query := url.Values{}
	request.SetCursorParams(query, params.CursorParams)
	request.SetString(query, "tx_hash", params.TxHash)
	request.SetString(query, "drain_id", params.DrainID)
	request.SetMillis(query, "updated_after_ms", params.UpdatedAfter)
	request.SetMillis(query, "updated_before_ms", params.UpdatedBefore)
	var page shared.Page[Drain]
	if err := s.client.Get(ctx, path, query, &page); err != nil {
		return nil, err
	}
	return &page, nil
}
