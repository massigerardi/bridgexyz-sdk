package wallets

import (
	"context"
	"strings"

	"github.com/massigerardi/bridgexyz-sdk/internal/request"
	"github.com/massigerardi/bridgexyz-sdk/shared"
)

// CreateParams is the body of Create. It covers the spec schema
// CreateBridgeWallet, whose only field is Chain, so the body is exactly
// {"chain":"<value>"}.
type CreateParams struct {
	// Chain is the chain to create the wallet on. The spec schema
	// BridgeWalletChain lists arbitrum, base, ethereum, linea, monad,
	// optimism, polygon, solana, stellar, tempo, tron and xdc, all named by
	// the shared.Chain constants. A value the SDK does not name is sent
	// unchanged.
	Chain shared.Chain `json:"chain"`
}

// Validate returns a *shared.ValidationError with Field "chain" for a blank
// Chain, and nil otherwise. Unknown chains pass and are left to Bridge. It
// runs before any I/O.
func (p CreateParams) Validate() error {
	if strings.TrimSpace(string(p.Chain)) == "" {
		return &shared.ValidationError{Field: "chain", Message: "is required"}
	}
	return nil
}

// Create creates a custodial wallet for the customer customerID on
// params.Chain and returns it. It sends one POST with key as its
// Idempotency-Key, unchanged, and params as the body.
//
// A blank or malformed customerID, or params that fail Validate, return
// *shared.ValidationError before any request. Bridge answers 201; any 2xx is
// success (CD-9). The response carries customer_id, name, tags and balances
// although the spec's create response does not (CD-56). The SDK never
// generates a key and never retries: retry a failed or interrupted create
// with the same key and the same params.
func (s *Service) Create(ctx context.Context, customerID string, params CreateParams, key shared.IdempotencyKey) (*Wallet, error) {
	escapedCustomerID, err := request.PathSegment("customer_id", customerID)
	if err != nil {
		return nil, err
	}
	if err := params.Validate(); err != nil {
		return nil, err
	}
	var wallet Wallet
	path := request.Path(pathCustomers, escapedCustomerID, segmentWallets)
	if err := s.client.Post(ctx, path, key, params, &wallet); err != nil {
		return nil, err
	}
	return &wallet, nil
}
