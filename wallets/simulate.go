package wallets

import (
	"context"
	"strings"

	"github.com/massigerardi/bridgexyz-sdk/internal/request"
	"github.com/massigerardi/bridgexyz-sdk/shared"
)

// segmentSimulateDeposit is the path segment after a wallet id.
const segmentSimulateDeposit = "simulate_deposit"

// SimulateDepositParams is the body of SimulateDeposit, exactly
// {"amount":"<amount>","currency":"<currency>"}.
type SimulateDepositParams struct {
	// Amount is the amount to credit. It is sent with the caller's scale, so
	// 100.00 stays "100.00".
	Amount shared.Amount `json:"amount"`
	// Currency is the token to credit, such as shared.CurrencyUSDC. A value
	// the SDK does not name is sent unchanged.
	Currency shared.Currency `json:"currency"`
}

// Validate returns a *shared.ValidationError with Field "amount" for an
// amount that is not positive, or with Field "currency" for a blank
// currency, and nil otherwise. Unknown currencies pass and are left to
// Bridge. It runs before any I/O.
func (p SimulateDepositParams) Validate() error {
	if !p.Amount.IsPositive() {
		return &shared.ValidationError{Field: "amount", Message: "must be positive"}
	}
	if strings.TrimSpace(string(p.Currency)) == "" {
		return &shared.ValidationError{Field: "currency", Message: "is required"}
	}
	return nil
}

// SimulateDeposit credits the wallet walletID of the customer customerID
// with params.Amount of params.Currency on the sandbox host and returns the
// wallet. It sends one POST with key as its Idempotency-Key, unchanged, and
// params as the body.
//
// The method is sandbox only: a live client refuses it with
// shared.ErrSandboxOnly before any request (CD-26). The route is
// undocumented by Bridge, so its request and response shapes come from what
// was observed in sandbox on 2026-11-03 and 2026-12-05 (CD-2, CD-57). The
// returned wallet already shows the credited balance, as observed in sandbox
// on 2026-12-05.
//
// A blank or malformed customerID or walletID, or params that fail Validate,
// return *shared.ValidationError before any request. The method sends one
// request and never waits or retries, and the SDK never generates a key.
func (s *Service) SimulateDeposit(ctx context.Context, customerID, walletID string, params SimulateDepositParams, key shared.IdempotencyKey) (*Wallet, error) {
	escapedCustomerID, err := request.PathSegment("customer_id", customerID)
	if err != nil {
		return nil, err
	}
	escapedWalletID, err := request.PathSegment("wallet_id", walletID)
	if err != nil {
		return nil, err
	}
	if err := params.Validate(); err != nil {
		return nil, err
	}
	var wallet Wallet
	path := request.Path(pathCustomers, escapedCustomerID, segmentWallets, escapedWalletID, segmentSimulateDeposit)
	if err := s.client.Post(ctx, path, key, params, &wallet); err != nil {
		return nil, err
	}
	return &wallet, nil
}
