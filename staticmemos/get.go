package staticmemos

import (
	"context"

	"github.com/massigerardi/bridge-sdk/internal/request"
)

// Get reads the static memo staticMemoID of the customer customerID through
// GET /customers/{customerID}/static_memos/{staticMemoID}. It sends a GET with
// no query, no body and no Idempotency-Key.
//
// The returned memo carries its customer id and status, which the spec omits
// and the sandbox sends, observed in sandbox on 2026-12-06 (CD-72), plus its
// deposit instructions and destination. It prints only its id, customer id,
// status, currencies and payment rails. Its RawJSON() holds the unredacted
// response, including the deposit message, the bank details and the
// destination address; do not log it.
//
// A blank id, ".", ".." or an id containing "/" returns
// *shared.ValidationError before any request: for customer_id first, then for
// static_memo_id.
func (s *Service) Get(ctx context.Context, customerID, staticMemoID string) (*StaticMemo, error) {
	customerSegment, err := request.PathSegment("customer_id", customerID)
	if err != nil {
		return nil, err
	}
	memoSegment, err := request.PathSegment("static_memo_id", staticMemoID)
	if err != nil {
		return nil, err
	}
	var memo StaticMemo
	if err := s.client.Get(ctx, request.Path(pathCustomers, customerSegment, segmentStaticMemos, memoSegment), nil, &memo); err != nil {
		return nil, err
	}
	return &memo, nil
}
