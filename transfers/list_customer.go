package transfers

import (
	"context"
	"iter"

	"github.com/massigerardi/bridgexyz-sdk/internal/pagination"
	"github.com/massigerardi/bridgexyz-sdk/internal/request"
	"github.com/massigerardi/bridgexyz-sdk/shared"
)

const (
	// pathCustomers is the base path of the customer-scoped transfer list.
	pathCustomers = "/customers"
	// segmentTransfers is the path segment after a customer id.
	segmentTransfers = "transfers"
)

// ListForCustomer returns one page of the transfers of the customer
// customerID, with the same filters as List. Items keep Bridge's order,
// newest first, and Count is the page size, not a total (CD-25). It sends one
// GET to /customers/{customerID}/transfers with no body and no
// Idempotency-Key. Items log only their safe fields.
//
// Bridge does not document template_id on this route; TemplateID is sent as
// given (CD-78). A blank or malformed customerID, or params that fail
// Validate, return *shared.ValidationError before any request. Use
// AllForCustomer to iterate every page.
func (s *Service) ListForCustomer(ctx context.Context, customerID string, params ListParams) (*shared.Page[Transfer], error) {
	escapedCustomerID, err := request.PathSegment("customer_id", customerID)
	if err != nil {
		return nil, err
	}
	return s.list(ctx, request.Path(pathCustomers, escapedCustomerID, segmentTransfers), params)
}

// AllForCustomer returns an iterator over every transfer of the customer
// customerID, fetched one page at a time with ListForCustomer: one GET per
// page, with no Idempotency-Key. Items keep Bridge's order, newest first, and
// each range starts again from the first page. Items log only their safe
// fields.
//
// AllForCustomer sends params.Limit on every page, or limit 100 when Limit
// is 0, and the same TxHash, State and TemplateID on every page. From the
// second page on it sets starting_after itself, to the id of the last
// transfer. It stops after a page shorter than the limit, and yields
// shared.ErrCursorStalled once when the next cursor is empty or was already
// used. Bridge does not document template_id on this route (CD-78).
//
// A blank or malformed customerID, or params that fail Validate, set
// StartingAfter or EndingBefore, or set UpdatedAfter or UpdatedBefore, yield
// one *shared.ValidationError before any request: Bridge answers 400 to a
// time filter alongside the cursor this iterator sets from the second page
// on (CD-25, CD-77). Use ListForCustomer to page manually or to filter by
// update time.
func (s *Service) AllForCustomer(ctx context.Context, customerID string, params ListParams) iter.Seq2[Transfer, error] {
	escapedCustomerID, err := request.PathSegment("customer_id", customerID)
	if err != nil {
		return pagination.Fail[Transfer](err)
	}
	return s.all(ctx, request.Path(pathCustomers, escapedCustomerID, segmentTransfers), params)
}
