package virtualaccounts

import (
	"context"
	"strings"

	"github.com/shopspring/decimal"

	"github.com/massigerardi/bridge-sdk/internal/request"
	"github.com/massigerardi/bridge-sdk/shared"
)

// maximumDeveloperFeePercent is the exclusive upper bound of
// developer_fee_percent.
var maximumDeveloperFeePercent = decimal.NewFromInt(100)

// Source is the fiat side of a virtual account: the currency its deposits
// arrive in. It covers the spec schema VirtualAccountSourceInput.
type Source struct {
	// Currency is the fiat currency the account accepts: usd, eur, mxn, brl,
	// cop or gbp (spec schema EuroInclusiveFiatCurrency). A value the SDK
	// does not name is sent unchanged.
	Currency shared.Currency `json:"currency"`
}

// Destination is where Bridge sends the funds a virtual account receives. It
// covers the spec schema VirtualAccountDestination.
//
// Set exactly one of Address, BridgeWalletID and PrefundedAccountID. A
// prefunded account uses PaymentRail prefunded and Currency usd. On a
// response Bridge echoes the wallet's address, not bridge_wallet_id, so
// BridgeWalletID is empty on a decoded account, observed in sandbox on
// 2026-12-05 (CD-62).
//
// Destination carries the destination address and memo. Every fmt verb
// prints virtualaccounts.Destination{[REDACTED]} and slog prints the same. Its
// JSON encoding is the request body and is not redacted.
type Destination struct {
	// Currency is the crypto currency Bridge delivers, such as usdc.
	Currency shared.Currency `json:"currency"`
	// PaymentRail is the chain Bridge delivers on, such as base, or
	// prefunded for a prefunded account.
	PaymentRail shared.PaymentRail `json:"payment_rail"`
	// Address is the crypto address that receives the funds.
	Address string `json:"address,omitempty"`
	// BlockchainMemo is the memo sent on chain. It is only allowed on chains
	// that support memos, such as Stellar.
	BlockchainMemo string `json:"blockchain_memo,omitempty"`
	// BridgeWalletID is the Bridge wallet that receives the funds. The
	// wallet's chain must match PaymentRail.
	BridgeWalletID string `json:"bridge_wallet_id,omitempty"`
	// PrefundedAccountID is the prefunded account that receives the funds.
	PrefundedAccountID string `json:"prefunded_account_id,omitempty"`
}

// CreateParams is the body of Create. It covers the spec schema
// CreateVirtualAccount except travel_rule_data, which the SDK does not model:
// send a body with travel_rule_data through Client.Do instead.
//
// CreateParams carries the destination address. Every fmt verb prints
// virtualaccounts.CreateParams{[REDACTED]} and slog prints the same. Its JSON
// encoding is the request body and is not redacted.
type CreateParams struct {
	// Source is the fiat currency the account accepts.
	Source Source `json:"source"`
	// Destination is where Bridge sends the funds.
	Destination Destination `json:"destination"`
	// DeveloperFeePercent is the optional developer fee as a base 100
	// percentage, so 10.2% is 10.2. It must be at least 0 and below 100, and
	// cannot be combined with FeeConfig.
	DeveloperFeePercent *shared.Amount `json:"developer_fee_percent,omitempty"`
	// FeeConfig is the optional per-rail developer fee configuration,
	// available by request only. It cannot be combined with
	// DeveloperFeePercent.
	FeeConfig *FeeConfig `json:"fee_config,omitempty"`
}

// Validate returns a *shared.ValidationError for the first structural problem
// in p, and nil otherwise. It checks, in order: a blank source.currency,
// destination.currency or destination.payment_rail; a destination that sets
// none or more than one of address, bridge_wallet_id and
// prefunded_account_id; a developer_fee_percent below 0 or at least 100;
// fee_config set together with developer_fee_percent; and a fee_config that
// fails FeeConfig.Validate. Unknown currencies and rails pass and are left to
// Bridge, as is the prefunded rail and currency pairing. It runs before any
// I/O.
func (p CreateParams) Validate() error {
	required := []struct{ field, value string }{
		{"source.currency", string(p.Source.Currency)},
		{"destination.currency", string(p.Destination.Currency)},
		{"destination.payment_rail", string(p.Destination.PaymentRail)},
	}
	for _, check := range required {
		if strings.TrimSpace(check.value) == "" {
			return &shared.ValidationError{Field: check.field, Message: "is required"}
		}
	}
	if p.Destination.targetCount() != 1 {
		return &shared.ValidationError{Field: "destination", Message: "must set exactly one of address, bridge_wallet_id and prefunded_account_id"}
	}
	if fee := p.DeveloperFeePercent; fee != nil && (fee.IsNegative() || fee.GreaterThanOrEqual(maximumDeveloperFeePercent)) {
		return &shared.ValidationError{Field: "developer_fee_percent", Message: "must be at least 0 and below 100"}
	}
	if p.FeeConfig == nil {
		return nil
	}
	if p.DeveloperFeePercent != nil {
		return &shared.ValidationError{Field: "fee_config", Message: "cannot be combined with developer_fee_percent"}
	}
	return p.FeeConfig.Validate()
}

// targetCount returns how many of Address, BridgeWalletID and
// PrefundedAccountID are set.
func (d Destination) targetCount() int {
	count := 0
	for _, target := range []string{d.Address, d.BridgeWalletID, d.PrefundedAccountID} {
		if strings.TrimSpace(target) != "" {
			count++
		}
	}
	return count
}

// Create creates a virtual account for the customer customerID and returns
// it, deposit instructions included. It sends one POST with key as its
// Idempotency-Key, unchanged, and params as the body.
//
// A blank or malformed customerID, or params that fail Validate, return
// *shared.ValidationError before any request. The spec documents 200 and the
// sandbox answered 201, observed in sandbox on 2026-12-05; any 2xx is success
// (CD-9, CD-62). The SDK never
// generates a key and never retries: retry a failed or interrupted create
// with the same key and the same params, and Bridge returns the account the
// first attempt created (CD-62).
func (s *Service) Create(ctx context.Context, customerID string, params CreateParams, key shared.IdempotencyKey) (*VirtualAccount, error) {
	escapedCustomerID, err := request.PathSegment("customer_id", customerID)
	if err != nil {
		return nil, err
	}
	if err := params.Validate(); err != nil {
		return nil, err
	}
	var account VirtualAccount
	path := request.Path(pathCustomers, escapedCustomerID, segmentVirtualAccounts)
	if err := s.client.Post(ctx, path, key, params, &account); err != nil {
		return nil, err
	}
	return &account, nil
}
