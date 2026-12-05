package externalaccounts

import (
	"context"

	"github.com/massigerardi/bridge-sdk/internal/request"
)

// segmentVerify is the path segment of the verify action.
const segmentVerify = "verify"

// Verify starts an account name check on the external account
// externalAccountID of the customer customerID through POST
// /customers/{customerID}/external_accounts/{externalAccountID}/verify and
// returns Bridge's answer as an ExternalAccount. The check compares the
// account owner name with the holder the receiving bank knows. Name checks
// are supported for iban, gb, pix, clabe, bre_b and co_bank_transfer accounts
// only.
//
// The call sends no Idempotency-Key and no body, by construction: it takes no
// key, and Bridge refuses one on this route (CD-1). It sends one request and
// never retries.
//
// Only AccountType and AccountVerification are guaranteed on the result. The
// spec documents only those two fields, and the sandbox answered with only
// those two on 2026-12-05, so the other fields, ID included, are usually
// zero. An answer that carries the whole account decodes in full (CD-55).
//
// A 409 means a check is already running on the account; shared.IsConflict
// reports it. Bridge's other errors return as *shared.APIError.
//
// A blank id, ".", ".." or an id containing "/" returns
// *shared.ValidationError before any request: for customer_id first, then for
// external_account_id.
//
// The check completes asynchronously: poll the account's AccountVerification
// until its CompletedAt is set.
func (s *Service) Verify(ctx context.Context, customerID, externalAccountID string) (*ExternalAccount, error) {
	customer, err := request.PathSegment("customer_id", customerID)
	if err != nil {
		return nil, err
	}
	accountSegment, err := request.PathSegment("external_account_id", externalAccountID)
	if err != nil {
		return nil, err
	}
	var account ExternalAccount
	if err := s.client.PostKeyless(ctx, request.Path(pathCustomers, customer, segmentExternalAccounts, accountSegment, segmentVerify), &account); err != nil {
		return nil, err
	}
	return &account, nil
}
