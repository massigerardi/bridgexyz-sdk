package externalaccounts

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

// Deactivate deactivates the external account externalAccountID of the
// customer customerID through POST
// /customers/{customerID}/external_accounts/{externalAccountID}/deactivate and
// returns the account Bridge sends back. It sends one bodiless POST with key
// as its Idempotency-Key, unchanged, and never retries. The SDK never
// generates a key. A deactivated account is kept, but it cannot be used for
// payouts until it is reactivated with Reactivate. Bridge's errors return as
// *shared.APIError.
//
// A blank id, ".", ".." or an id containing "/" returns
// *shared.ValidationError before any request: for customer_id first, then for
// external_account_id.
//
// Behaviour observed in sandbox on 2026-12-05: the route answered 200 with
// Active false and DeactivationReason DeactivationReasonRequestedByDeveloper,
// and a repeated deactivate answered 200 with the same inactive account
// (CD-54).
func (s *Service) Deactivate(ctx context.Context, customerID, externalAccountID string, key shared.IdempotencyKey) (*ExternalAccount, error) {
	return s.action(ctx, customerID, externalAccountID, segmentDeactivate, key)
}

// Reactivate reactivates the deactivated external account externalAccountID
// of the customer customerID through POST
// /customers/{customerID}/external_accounts/{externalAccountID}/reactivate
// and returns the account Bridge sends back. It sends one bodiless POST with
// key as its Idempotency-Key, unchanged, and never retries. The SDK never
// generates a key. A reactivated account can be used for payouts again.
// Reactivating an account that is already active answers 400, returned as
// *shared.APIError like any other Bridge error.
//
// A blank id, ".", ".." or an id containing "/" returns
// *shared.ValidationError before any request: for customer_id first, then for
// external_account_id.
//
// Behaviour observed in sandbox on 2026-12-05: the route answered 200 with
// Active true and an empty DeactivationReason, and a repeated reactivate
// answered 400 invalid_parameters on status (CD-54).
func (s *Service) Reactivate(ctx context.Context, customerID, externalAccountID string, key shared.IdempotencyKey) (*ExternalAccount, error) {
	return s.action(ctx, customerID, externalAccountID, segmentReactivate, key)
}

// action sends the bodiless keyed POST to the action route segment of the
// external account externalAccountID of the customer customerID.
func (s *Service) action(ctx context.Context, customerID, externalAccountID, segment string, key shared.IdempotencyKey) (*ExternalAccount, error) {
	customer, err := request.PathSegment("customer_id", customerID)
	if err != nil {
		return nil, err
	}
	accountSegment, err := request.PathSegment("external_account_id", externalAccountID)
	if err != nil {
		return nil, err
	}
	var account ExternalAccount
	if err := s.client.PostBodiless(ctx, request.Path(pathCustomers, customer, segmentExternalAccounts, accountSegment, segment), key, &account); err != nil {
		return nil, err
	}
	return &account, nil
}
