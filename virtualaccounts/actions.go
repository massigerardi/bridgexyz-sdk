package virtualaccounts

import (
	"context"

	"github.com/massigerardi/bridgexyz-sdk/internal/request"
	"github.com/massigerardi/bridgexyz-sdk/shared"
)

const (
	// segmentDeactivate is the path segment of the deactivate action.
	segmentDeactivate = "deactivate"
	// segmentReactivate is the path segment of the reactivate action.
	segmentReactivate = "reactivate"
)

// Deactivate deactivates the virtual account virtualAccountID of the customer
// customerID through POST
// /customers/{customerID}/virtual_accounts/{virtualAccountID}/deactivate and
// returns the account Bridge sends back. It sends one bodiless POST with key
// as its Idempotency-Key, unchanged, and never retries. The SDK never
// generates a key. A deactivated account is kept, but it refuses deposits
// until it is reactivated with Reactivate (CD-3). Bridge's errors return as
// *shared.APIError.
//
// A blank id, ".", ".." or an id containing "/" returns
// *shared.ValidationError before any request: for customer_id first, then for
// virtual_account_id.
//
// Behaviour observed in sandbox on 2026-12-06: the route answered 200 with
// Status VirtualAccountActivationStatusDeactivated, and a repeated deactivate
// answered 200 with the same deactivated account (CD-66).
func (s *Service) Deactivate(ctx context.Context, customerID, virtualAccountID string, key shared.IdempotencyKey) (*VirtualAccount, error) {
	return s.action(ctx, customerID, virtualAccountID, segmentDeactivate, key)
}

// Reactivate reactivates the deactivated virtual account virtualAccountID of
// the customer customerID through POST
// /customers/{customerID}/virtual_accounts/{virtualAccountID}/reactivate and
// returns the account Bridge sends back. It sends one bodiless POST with key
// as its Idempotency-Key, unchanged, and never retries. The SDK never
// generates a key. A reactivated account accepts deposits again.
// Reactivating an account that is already active answers 400, returned as
// *shared.APIError like any other Bridge error.
//
// A blank id, ".", ".." or an id containing "/" returns
// *shared.ValidationError before any request: for customer_id first, then for
// virtual_account_id.
//
// Behaviour observed in sandbox on 2026-12-06: the route answered 200 with
// Status VirtualAccountActivationStatusActivated, and a repeated reactivate
// answered 400 invalid_parameters with no Fields (CD-66).
func (s *Service) Reactivate(ctx context.Context, customerID, virtualAccountID string, key shared.IdempotencyKey) (*VirtualAccount, error) {
	return s.action(ctx, customerID, virtualAccountID, segmentReactivate, key)
}

// action sends the bodiless keyed POST to the action route segment of the
// virtual account virtualAccountID of the customer customerID.
func (s *Service) action(ctx context.Context, customerID, virtualAccountID, segment string, key shared.IdempotencyKey) (*VirtualAccount, error) {
	customerSegment, err := request.PathSegment("customer_id", customerID)
	if err != nil {
		return nil, err
	}
	virtualAccountSegment, err := request.PathSegment("virtual_account_id", virtualAccountID)
	if err != nil {
		return nil, err
	}
	var account VirtualAccount
	if err := s.client.PostBodiless(ctx, request.Path(pathCustomers, customerSegment, segmentVirtualAccounts, virtualAccountSegment, segment), key, &account); err != nil {
		return nil, err
	}
	return &account, nil
}
