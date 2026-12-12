package virtualaccounts

import (
	"context"
	"iter"
	"net/url"

	"github.com/massigerardi/bridgexyz-sdk/internal/pagination"
	"github.com/massigerardi/bridgexyz-sdk/internal/request"
	"github.com/massigerardi/bridgexyz-sdk/shared"
)

// pathVirtualAccounts is the path of the list across customers.
const pathVirtualAccounts = "/virtual_accounts"

// ListParams are the query parameters of a virtual account list. Unset
// fields are not sent. StartingAfter and EndingBefore take a virtual
// account's ID; Bridge orders the list newest first.
type ListParams struct {
	shared.CursorParams
	// Status keeps only the accounts with this activation status. It is sent
	// only when non-empty. It is an open enum: an unknown value is sent
	// unchanged and Bridge decides.
	Status shared.VirtualAccountActivationStatus
}

// List returns one page of the virtual accounts of the customer customerID.
// Items keep Bridge's order, newest first, and Count is the page size, not a
// total (CD-25). It sends one GET with no Idempotency-Key. Bridge also sends
// an undocumented pagination_token key, which the SDK ignores (CD-64). Items
// log only their D-05 fields through VirtualAccount.LogValue and
// shared.Page.LogValue (D-08).
//
// A blank or malformed customerID, or params that fail Validate, return
// *shared.ValidationError before any request. Use All to iterate every page.
func (s *Service) List(ctx context.Context, customerID string, params ListParams) (*shared.Page[VirtualAccount], error) {
	escapedCustomerID, err := request.PathSegment("customer_id", customerID)
	if err != nil {
		return nil, err
	}
	return s.list(ctx, request.Path(pathCustomers, escapedCustomerID, segmentVirtualAccounts), params)
}

// All returns an iterator over every virtual account of the customer
// customerID, fetched one page at a time with List: one GET per page, with no
// Idempotency-Key. Items keep Bridge's order, newest first, and each range
// starts again from the first page.
//
// All sends params.Limit and params.Status on every page, or limit 100 when
// Limit is 0, and sets starting_after itself from the second page on, to the
// id of the last item (CD-64). It stops after a page shorter than the limit,
// and yields shared.ErrCursorStalled once when the next cursor is empty or
// was already used.
//
// A blank or malformed customerID, or params that fail Validate or set
// StartingAfter or EndingBefore, yield one *shared.ValidationError before any
// request. Use List to page manually.
func (s *Service) All(ctx context.Context, customerID string, params ListParams) iter.Seq2[VirtualAccount, error] {
	escapedCustomerID, err := request.PathSegment("customer_id", customerID)
	if err != nil {
		return pagination.Fail[VirtualAccount](err)
	}
	path := request.Path(pathCustomers, escapedCustomerID, segmentVirtualAccounts)
	return s.all(ctx, path, params, "is set by All; use List to page manually")
}

// ListAcrossCustomers returns one page of the virtual accounts of every
// customer. Items keep Bridge's order, newest first, and Count is the page
// size, not a total (CD-25). It sends one GET with no Idempotency-Key. Bridge
// also sends an undocumented pagination_token key, which the SDK ignores
// (CD-64). Items log only their D-05 fields through VirtualAccount.LogValue
// and shared.Page.LogValue (D-08).
//
// Params that fail Validate return *shared.ValidationError before any
// request. Use AllAcrossCustomers to iterate every page.
func (s *Service) ListAcrossCustomers(ctx context.Context, params ListParams) (*shared.Page[VirtualAccount], error) {
	return s.list(ctx, pathVirtualAccounts, params)
}

// AllAcrossCustomers returns an iterator over the virtual accounts of every
// customer, fetched one page at a time with ListAcrossCustomers: one GET per
// page, with no Idempotency-Key. Items keep Bridge's order, newest first, and
// each range starts again from the first page.
//
// AllAcrossCustomers sends params.Limit and params.Status on every page, or
// limit 100 when Limit is 0, and sets starting_after itself from the second
// page on, to the id of the last item. It stops after a page shorter than the
// limit, and yields shared.ErrCursorStalled once when the next cursor is
// empty or was already used, so a cursor Bridge ignores ends the range
// instead of looping (CD-64).
//
// Params that fail Validate, or that set StartingAfter or EndingBefore,
// yield one *shared.ValidationError before any request. Use
// ListAcrossCustomers to page manually.
func (s *Service) AllAcrossCustomers(ctx context.Context, params ListParams) iter.Seq2[VirtualAccount, error] {
	return s.all(ctx, pathVirtualAccounts, params, "is set by AllAcrossCustomers; use ListAcrossCustomers to page manually")
}

// list sends one GET to the escaped list path with the cursor params and
// status of params.
func (s *Service) list(ctx context.Context, path string, params ListParams) (*shared.Page[VirtualAccount], error) {
	if err := params.Validate(); err != nil {
		return nil, err
	}
	query := url.Values{}
	request.SetCursorParams(query, params.CursorParams)
	request.SetString(query, "status", string(params.Status))
	var page shared.Page[VirtualAccount]
	if err := s.client.Get(ctx, path, query, &page); err != nil {
		return nil, err
	}
	return &page, nil
}

// all iterates the escaped list path with list, refusing invalid params and
// caller-set cursors with cursorRefusal as the message. Every page keeps
// params.Status.
func (s *Service) all(ctx context.Context, path string, params ListParams, cursorRefusal string) iter.Seq2[VirtualAccount, error] {
	if err := params.Validate(); err != nil {
		return pagination.Fail[VirtualAccount](err)
	}
	if params.StartingAfter != "" {
		return pagination.Fail[VirtualAccount](&shared.ValidationError{Field: "starting_after", Message: cursorRefusal})
	}
	if params.EndingBefore != "" {
		return pagination.Fail[VirtualAccount](&shared.ValidationError{Field: "ending_before", Message: cursorRefusal})
	}
	fetch := func(ctx context.Context, cursor shared.CursorParams) (*shared.Page[VirtualAccount], error) {
		pageParams := params
		pageParams.CursorParams = cursor
		return s.list(ctx, path, pageParams)
	}
	return pagination.All(ctx, params.Limit, fetch, func(account VirtualAccount) string { return account.ID })
}
