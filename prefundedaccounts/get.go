package prefundedaccounts

import (
	"context"

	"github.com/massigerardi/bridgexyz-sdk/internal/request"
)

// Get reads the prefunded account prefundedAccountID through
// GET /prefunded_accounts/{prefundedAccountID}. It sends a GET with no query,
// no body and no Idempotency-Key.
//
// The returned account prints only its id and currency. Its RawJSON() holds
// the unredacted response, including the name and balance; do not log it.
//
// A blank id, ".", ".." or an id containing "/" returns
// *shared.ValidationError for prefunded_account_id before any request.
//
// The list was empty, observed in sandbox on 2026-12-07, so no account could
// be read (CD-96). A made-up id was
// refused with 400 not_found, not the spec's 404, so shared.IsNotFound is
// false for it, observed in sandbox on 2026-12-07 (CD-97).
func (s *Service) Get(ctx context.Context, prefundedAccountID string) (*PrefundedAccount, error) {
	segment, err := request.PathSegment("prefunded_account_id", prefundedAccountID)
	if err != nil {
		return nil, err
	}
	var account PrefundedAccount
	if err := s.client.Get(ctx, request.Path(pathPrefundedAccounts, segment), nil, &account); err != nil {
		return nil, err
	}
	return &account, nil
}
