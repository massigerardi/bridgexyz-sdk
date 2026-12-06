package staticmemos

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

// Source is the fiat side of a static memo: the currency its deposits arrive
// in. It covers the spec schema StaticMemoSourceInput.
type Source struct {
	// Currency is the fiat currency the memo accepts, usd (spec schema
	// FiatCurrency). A value the SDK does not name is sent unchanged.
	Currency shared.Currency `json:"currency"`
	// PaymentRail is the optional deposit rail, such as wire or ach_push.
	// Static memos accept both wire and ACH push whatever its value.
	PaymentRail shared.PaymentRail `json:"payment_rail,omitempty"`
}

// Destination is where Bridge sends the funds a static memo receives. It
// covers the spec schema StaticMemoDestination.
//
// Set Address, BridgeWalletID or both.
//
// Destination carries the destination address and memo. Every fmt verb
// prints staticmemos.Destination{[REDACTED]} and slog prints the same. Its
// JSON encoding is the request body and is not redacted.
type Destination struct {
	// Currency is the crypto currency Bridge delivers, such as usdc.
	Currency shared.Currency `json:"currency"`
	// PaymentRail is the chain Bridge delivers on, such as base.
	PaymentRail shared.PaymentRail `json:"payment_rail"`
	// Address is the crypto address that receives the funds.
	Address string `json:"address,omitempty"`
	// BlockchainMemo is the memo sent on chain. It is only allowed on chains
	// that support memos, such as Stellar.
	BlockchainMemo string `json:"blockchain_memo,omitempty"`
	// BridgeWalletID is the Bridge wallet that receives the funds. The
	// wallet's chain must match PaymentRail.
	BridgeWalletID string `json:"bridge_wallet_id,omitempty"`
}

// CreateParams is the body of Create. It covers the spec schema
// CreateStaticMemo.
//
// CreateParams carries the destination address and the fee. Every fmt verb
// prints staticmemos.CreateParams{[REDACTED]} and slog prints the same. Its
// JSON encoding is the request body and is not redacted.
type CreateParams struct {
	// Source is the fiat currency the memo accepts.
	Source Source `json:"source"`
	// Destination is where Bridge sends the funds.
	Destination Destination `json:"destination"`
	// DeveloperFeePercent is the optional developer fee as a base 100
	// percentage, so 10.2% is 10.2. It must be at least 0 and below 100.
	DeveloperFeePercent *shared.Amount `json:"developer_fee_percent,omitempty"`
}

// Validate returns a *shared.ValidationError for the first structural problem
// in p, and nil otherwise. It checks, in order: a blank source.currency,
// destination.currency or destination.payment_rail; a destination that sets
// neither address nor bridge_wallet_id; and a developer_fee_percent below 0
// or at least 100. Unknown currencies and rails pass and are left to Bridge.
// It runs before any I/O.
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
	if strings.TrimSpace(p.Destination.Address) == "" && strings.TrimSpace(p.Destination.BridgeWalletID) == "" {
		return &shared.ValidationError{Field: "destination", Message: "must set address or bridge_wallet_id"}
	}
	if fee := p.DeveloperFeePercent; fee != nil && (fee.IsNegative() || fee.GreaterThanOrEqual(maximumDeveloperFeePercent)) {
		return &shared.ValidationError{Field: "developer_fee_percent", Message: "must be at least 0 and below 100"}
	}
	return nil
}

// Create creates a static memo for the customer customerID and returns it,
// deposit instructions included. It sends one POST with key as its
// Idempotency-Key, unchanged, and params as the body.
//
// A blank or malformed customerID, or params that fail Validate, return
// *shared.ValidationError before any request. The spec documents 200 and the
// sandbox answered 201, observed in sandbox on 2026-12-06; any 2xx is success
// (CD-9, CD-72). The SDK never generates a key and never retries: retry a
// failed or interrupted create with the same key and the same params, and
// Bridge returns the memo the first attempt created, with the same id (CD-72).
func (s *Service) Create(ctx context.Context, customerID string, params CreateParams, key shared.IdempotencyKey) (*StaticMemo, error) {
	escapedCustomerID, err := request.PathSegment("customer_id", customerID)
	if err != nil {
		return nil, err
	}
	if err := params.Validate(); err != nil {
		return nil, err
	}
	var memo StaticMemo
	path := request.Path(pathCustomers, escapedCustomerID, segmentStaticMemos)
	if err := s.client.Post(ctx, path, key, params, &memo); err != nil {
		return nil, err
	}
	return &memo, nil
}
