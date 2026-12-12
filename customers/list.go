package customers

import (
	"context"
	"iter"
	"net/url"

	"github.com/massigerardi/bridgexyz-sdk/internal/pagination"
	"github.com/massigerardi/bridgexyz-sdk/internal/request"
	"github.com/massigerardi/bridgexyz-sdk/shared"
)

// ListParams are the query parameters of a customer list. Unset fields are
// not sent.
//
// String, Format and LogValue print customers.ListParams{[REDACTED]}, so the
// email never prints.
type ListParams struct {
	shared.CursorParams
	// Email filters the list to the customers with exactly this email
	// address. It travels in the query, which the SDK strips from error text.
	Email string
}

// List returns one page of customers, filtered by params. Items keep Bridge's
// order, newest first, and Count is the page size, not a total (CD-25). It
// sends one GET with no Idempotency-Key.
//
// Params that fail Validate return *shared.ValidationError before any
// request. Use All to iterate every page.
func (s *Service) List(ctx context.Context, params ListParams) (*shared.Page[Customer], error) {
	if err := params.Validate(); err != nil {
		return nil, err
	}
	query := url.Values{}
	request.SetCursorParams(query, params.CursorParams)
	request.SetString(query, "email", params.Email)
	var page shared.Page[Customer]
	if err := s.client.Get(ctx, pathCustomers, query, &page); err != nil {
		return nil, err
	}
	return &page, nil
}

// All returns an iterator over every customer that matches params, fetched
// one page at a time with List. Each range starts again from the first page.
//
// All sends params.Limit on every page, or limit 100 when Limit is 0, and
// sets starting_after itself from the second page on. It stops after a page
// shorter than the limit, and yields shared.ErrCursorStalled once when the
// next cursor is empty or was already used.
//
// Params that fail Validate, or that set StartingAfter or EndingBefore,
// yield one *shared.ValidationError before any request. Use List to page
// manually.
func (s *Service) All(ctx context.Context, params ListParams) iter.Seq2[Customer, error] {
	if err := params.Validate(); err != nil {
		return pagination.Fail[Customer](err)
	}
	if params.StartingAfter != "" {
		return pagination.Fail[Customer](&shared.ValidationError{Field: "starting_after", Message: "is set by All; use List to page manually"})
	}
	if params.EndingBefore != "" {
		return pagination.Fail[Customer](&shared.ValidationError{Field: "ending_before", Message: "is set by All; use List to page manually"})
	}
	fetch := func(ctx context.Context, cursor shared.CursorParams) (*shared.Page[Customer], error) {
		pageParams := params
		pageParams.CursorParams = cursor
		return s.List(ctx, pageParams)
	}
	return pagination.All(ctx, params.Limit, fetch, func(customer Customer) string { return customer.ID })
}
