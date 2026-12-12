package virtualaccounts

import (
	"context"

	"github.com/massigerardi/bridgexyz-sdk/internal/request"
)

// Get reads the virtual account virtualAccountID of the customer customerID
// through GET /customers/{customerID}/virtual_accounts/{virtualAccountID}. It
// sends a GET with no query, no body and no Idempotency-Key.
//
// The returned account carries its status, deposit instructions and
// destination. It prints only its id, customer id, status, currencies and
// payment rails (D-05). Its RawJSON() holds the unredacted response,
// including the deposit instructions and the destination address; do not log
// it.
//
// A blank id, ".", ".." or an id containing "/" returns
// *shared.ValidationError before any request: for customer_id first, then for
// virtual_account_id.
func (s *Service) Get(ctx context.Context, customerID, virtualAccountID string) (*VirtualAccount, error) {
	customerSegment, err := request.PathSegment("customer_id", customerID)
	if err != nil {
		return nil, err
	}
	virtualAccountSegment, err := request.PathSegment("virtual_account_id", virtualAccountID)
	if err != nil {
		return nil, err
	}
	var account VirtualAccount
	if err := s.client.Get(ctx, request.Path(pathCustomers, customerSegment, segmentVirtualAccounts, virtualAccountSegment), nil, &account); err != nil {
		return nil, err
	}
	return &account, nil
}
