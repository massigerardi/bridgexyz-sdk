package kyclinks

import (
	"context"
	"iter"
	"net/url"

	"github.com/massigerardi/bridgexyz-sdk/internal/pagination"
	"github.com/massigerardi/bridgexyz-sdk/internal/request"
	"github.com/massigerardi/bridgexyz-sdk/shared"
)

// ListParams are the query parameters of a KYC link list. Unset fields are
// not sent. StartingAfter and EndingBefore take a link's CustomerID, not its
// ID (CD-44).
//
// String, GoString, Format and LogValue print kyclinks.ListParams{[REDACTED]},
// so the email never prints.
type ListParams struct {
	shared.CursorParams
	// CustomerID filters the list to the KYC links of this customer.
	CustomerID string
	// Email filters the list to the KYC links with exactly this email
	// address. It travels in the query, which the SDK strips from error text.
	Email string
}

// List returns one page of KYC links, filtered by params. Items keep Bridge's
// order, and Count is the page size, not a total (CD-25). It sends one GET
// with no Idempotency-Key.
//
// Params that fail Validate return *shared.ValidationError before any
// request. Use All to iterate every page.
func (s *Service) List(ctx context.Context, params ListParams) (*shared.Page[KYCLink], error) {
	if err := params.Validate(); err != nil {
		return nil, err
	}
	query := url.Values{}
	request.SetCursorParams(query, params.CursorParams)
	request.SetString(query, "customer_id", params.CustomerID)
	request.SetString(query, "email", params.Email)
	var page shared.Page[KYCLink]
	if err := s.client.Get(ctx, pathKYCLinks, query, &page); err != nil {
		return nil, err
	}
	return &page, nil
}

// All returns an iterator over every KYC link that matches params, fetched
// one page at a time with List. Each range starts again from the first page.
//
// All sends params.Limit on every page, or limit 100 when Limit is 0, keeps
// both filters, and sets starting_after itself from the second page on, to
// the customer id of the last item: Bridge refuses a link id there with 400
// invalid_parameters (CD-44). It stops after a page shorter than the limit,
// and yields shared.ErrCursorStalled once when the next cursor is empty or
// was already used.
//
// Params that fail Validate, or that set StartingAfter or EndingBefore,
// yield one *shared.ValidationError before any request. Use List to page
// manually.
func (s *Service) All(ctx context.Context, params ListParams) iter.Seq2[KYCLink, error] {
	if err := params.Validate(); err != nil {
		return pagination.Fail[KYCLink](err)
	}
	if params.StartingAfter != "" {
		return pagination.Fail[KYCLink](&shared.ValidationError{Field: "starting_after", Message: "is set by All; use List to page manually"})
	}
	if params.EndingBefore != "" {
		return pagination.Fail[KYCLink](&shared.ValidationError{Field: "ending_before", Message: "is set by All; use List to page manually"})
	}
	fetch := func(ctx context.Context, cursor shared.CursorParams) (*shared.Page[KYCLink], error) {
		pageParams := params
		pageParams.CursorParams = cursor
		return s.List(ctx, pageParams)
	}
	return pagination.All(ctx, params.Limit, fetch, func(link KYCLink) string { return link.CustomerID })
}
