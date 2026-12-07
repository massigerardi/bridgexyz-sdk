package prefundedaccounts

import (
	"context"

	"github.com/massigerardi/bridge-sdk/shared"
)

// List returns the developer's prefunded accounts. It sends one GET with no
// query and no Idempotency-Key. Bridge returns the whole list in one
// response, with no cursor, so there is no All. Items keep Bridge's order.
//
// The spec's envelope is {data}, and the sandbox also sent {data} with no
// count, observed in sandbox on 2026-12-07 with an empty list (CD-96). Count
// is 0 when Bridge omits count. Each item's RawJSON() holds the unredacted
// response, including the name and balance; do not log it.
func (s *Service) List(ctx context.Context) (*shared.Page[PrefundedAccount], error) {
	var page shared.Page[PrefundedAccount]
	if err := s.client.Get(ctx, pathPrefundedAccounts, nil, &page); err != nil {
		return nil, err
	}
	return &page, nil
}
