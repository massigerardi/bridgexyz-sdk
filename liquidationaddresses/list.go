package liquidationaddresses

import (
	"context"
	"iter"
	"net/url"

	"github.com/massigerardi/bridgexyz-sdk/internal/pagination"
	"github.com/massigerardi/bridgexyz-sdk/internal/request"
	"github.com/massigerardi/bridgexyz-sdk/shared"
)

// pathLiquidationAddressesList is the path of the list across customers.
const pathLiquidationAddressesList = "/liquidation_addresses"

// ListParams are the query parameters of a liquidation address list. Unset
// fields are not sent. StartingAfter and EndingBefore take a liquidation
// address's ID; Bridge orders the list newest first.
type ListParams struct {
	shared.CursorParams
}

// List returns one page of the liquidation addresses of the customer
// customerID. Items keep Bridge's order, newest first, and Count is the page
// size, not a total (CD-25). It sends one GET with no Idempotency-Key. Items
// never print their addresses, references or fees.
//
// A blank or malformed customerID, or params that fail Validate, return
// *shared.ValidationError before any request. Use All to iterate every page.
func (s *Service) List(ctx context.Context, customerID string, params ListParams) (*shared.Page[LiquidationAddress], error) {
	escapedCustomerID, err := request.PathSegment("customer_id", customerID)
	if err != nil {
		return nil, err
	}
	return s.list(ctx, request.Path(pathCustomers, escapedCustomerID, segmentLiquidationAddresses), params)
}

// All returns an iterator over every liquidation address of the customer
// customerID, fetched one page at a time with List: one GET per page, with no
// Idempotency-Key. Items keep Bridge's order, and each range starts again
// from the first page.
//
// All sends params.Limit on every page, or limit 100 when Limit is 0, and
// sets starting_after itself from the second page on, to the liquidation
// address id of the last item (CD-86). It stops after a page shorter than the
// limit, and yields shared.ErrCursorStalled once when the next cursor is
// empty or was already used.
//
// A blank or malformed customerID, or params that fail Validate or set
// StartingAfter or EndingBefore, yield one *shared.ValidationError before any
// request. Use List to page manually.
func (s *Service) All(ctx context.Context, customerID string, params ListParams) iter.Seq2[LiquidationAddress, error] {
	escapedCustomerID, err := request.PathSegment("customer_id", customerID)
	if err != nil {
		return pagination.Fail[LiquidationAddress](err)
	}
	path := request.Path(pathCustomers, escapedCustomerID, segmentLiquidationAddresses)
	return s.all(ctx, path, params, "is set by All; use List to page manually")
}

// ListAcrossCustomers returns one page of the liquidation addresses of every
// customer. Items keep Bridge's order, newest first, and Count is the page
// size, not a total (CD-25). It sends one GET with no Idempotency-Key. Items
// never print their addresses, references or fees.
//
// Params that fail Validate return *shared.ValidationError before any
// request. Use AllAcrossCustomers to iterate every page.
func (s *Service) ListAcrossCustomers(ctx context.Context, params ListParams) (*shared.Page[LiquidationAddress], error) {
	return s.list(ctx, pathLiquidationAddressesList, params)
}

// AllAcrossCustomers returns an iterator over the liquidation addresses of
// every customer, fetched one page at a time with ListAcrossCustomers: one
// GET per page, with no Idempotency-Key. Items keep Bridge's order, and each
// range starts again from the first page.
//
// AllAcrossCustomers sends params.Limit on every page, or limit 100 when
// Limit is 0, and sets starting_after itself from the second page on, to the
// liquidation address id of the last item. It stops after a page shorter
// than the limit, and yields shared.ErrCursorStalled once when the next
// cursor is empty or was already used, so a cursor Bridge ignores ends the
// range instead of looping (CD-86).
//
// Params that fail Validate, or that set StartingAfter or EndingBefore,
// yield one *shared.ValidationError before any request. Use
// ListAcrossCustomers to page manually.
func (s *Service) AllAcrossCustomers(ctx context.Context, params ListParams) iter.Seq2[LiquidationAddress, error] {
	return s.all(ctx, pathLiquidationAddressesList, params, "is set by AllAcrossCustomers; use ListAcrossCustomers to page manually")
}

// list sends one GET to the escaped list path with the cursor params of
// params.
func (s *Service) list(ctx context.Context, path string, params ListParams) (*shared.Page[LiquidationAddress], error) {
	if err := params.Validate(); err != nil {
		return nil, err
	}
	query := url.Values{}
	request.SetCursorParams(query, params.CursorParams)
	var page shared.Page[LiquidationAddress]
	if err := s.client.Get(ctx, path, query, &page); err != nil {
		return nil, err
	}
	return &page, nil
}

// all iterates the escaped list path with list, refusing invalid params and
// caller-set cursors with cursorRefusal as the message.
func (s *Service) all(ctx context.Context, path string, params ListParams, cursorRefusal string) iter.Seq2[LiquidationAddress, error] {
	if err := params.Validate(); err != nil {
		return pagination.Fail[LiquidationAddress](err)
	}
	if params.StartingAfter != "" {
		return pagination.Fail[LiquidationAddress](&shared.ValidationError{Field: "starting_after", Message: cursorRefusal})
	}
	if params.EndingBefore != "" {
		return pagination.Fail[LiquidationAddress](&shared.ValidationError{Field: "ending_before", Message: cursorRefusal})
	}
	fetch := func(ctx context.Context, cursor shared.CursorParams) (*shared.Page[LiquidationAddress], error) {
		pageParams := params
		pageParams.CursorParams = cursor
		return s.list(ctx, path, pageParams)
	}
	return pagination.All(ctx, params.Limit, fetch, func(address LiquidationAddress) string { return address.ID })
}
