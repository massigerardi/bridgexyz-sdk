package externalaccounts

import (
	"context"

	"github.com/massigerardi/bridgexyz-sdk/internal/request"
)

// Get reads the external account externalAccountID of the customer
// customerID. It sends one GET with no query, no body and no
// Idempotency-Key.
//
// A blank customerID or externalAccountID, ".", ".." or an id containing "/"
// returns *shared.ValidationError before any request. Only the detail
// matching AccountType is set (see ExternalAccount). Active and
// DeactivationReason report whether the account can be used and, if not,
// why. The returned value never holds or prints a full account number.
func (s *Service) Get(ctx context.Context, customerID, externalAccountID string) (*ExternalAccount, error) {
	customer, err := request.PathSegment("customer_id", customerID)
	if err != nil {
		return nil, err
	}
	accountSegment, err := request.PathSegment("external_account_id", externalAccountID)
	if err != nil {
		return nil, err
	}
	var account ExternalAccount
	if err := s.client.Get(ctx, request.Path(pathCustomers, customer, segmentExternalAccounts, accountSegment), nil, &account); err != nil {
		return nil, err
	}
	return &account, nil
}
