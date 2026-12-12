package externalaccounts

import (
	"context"

	"github.com/massigerardi/bridgexyz-sdk/internal/request"
)

// Delete deletes the external account externalAccountID of the customer
// customerID through DELETE
// /customers/{customerID}/external_accounts/{externalAccountID} and returns
// the account Bridge sends back. It sends one DELETE with no Idempotency-Key
// and no body, and never retries. Deleting an account Bridge no longer knows
// returns Bridge's error as *shared.APIError; for a 404, shared.IsNotFound is
// true.
//
// The returned account's RawJSON() holds the unredacted response, including
// owner names and address; do not log it.
//
// A blank id, ".", ".." or an id containing "/" returns
// *shared.ValidationError before any request: for customer_id first, then for
// external_account_id.
//
// Behaviour observed in sandbox on 2026-12-05: the route answered 200 with the
// account, with Active false and DeactivationReason
// DeactivationReasonDeletedByDeveloper (CD-53). A following Get answered 404,
// and a repeated delete answered 404. An empty 2xx body would leave a zero
// ExternalAccount with an empty RawJSON() (CD-6).
func (s *Service) Delete(ctx context.Context, customerID, externalAccountID string) (*ExternalAccount, error) {
	customer, err := request.PathSegment("customer_id", customerID)
	if err != nil {
		return nil, err
	}
	accountSegment, err := request.PathSegment("external_account_id", externalAccountID)
	if err != nil {
		return nil, err
	}
	var account ExternalAccount
	if err := s.client.Delete(ctx, request.Path(pathCustomers, customer, segmentExternalAccounts, accountSegment), &account); err != nil {
		return nil, err
	}
	return &account, nil
}
