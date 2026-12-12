package virtualaccounts

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"strings"

	"github.com/massigerardi/bridgexyz-sdk/internal/request"
	"github.com/massigerardi/bridgexyz-sdk/shared"
)

// What fmt and slog print for the update params.
const (
	redactedUpdateParams      = "virtualaccounts.UpdateParams{[REDACTED]}"
	redactedUpdateDestination = "virtualaccounts.UpdateDestination{[REDACTED]}"
)

// UpdateDestination is the new destination of an UpdateParams. It covers the
// spec schema UpdateVirtualAccountDestination. Every field is optional and
// only the fields set are sent. Set at most one of Address and
// BridgeWalletID; the wallet's chain must match PaymentRail. A prefunded
// account can't be named on update.
//
// UpdateDestination carries the destination address and memo. Every fmt verb
// prints virtualaccounts.UpdateDestination{[REDACTED]} and slog prints the
// same. Its JSON encoding is the request body and is not redacted.
type UpdateDestination struct {
	// Currency is the crypto currency Bridge delivers, such as usdc.
	Currency shared.Currency `json:"currency,omitempty"`
	// PaymentRail is the chain Bridge delivers on, such as base.
	PaymentRail shared.PaymentRail `json:"payment_rail,omitempty"`
	// Address is the crypto address that receives the funds.
	Address string `json:"address,omitempty"`
	// BlockchainMemo is the memo sent on chain. It is only allowed on chains
	// that support memos, such as Stellar.
	BlockchainMemo string `json:"blockchain_memo,omitempty"`
	// BridgeWalletID is the Bridge wallet that receives the funds. The
	// wallet's chain must match PaymentRail.
	BridgeWalletID string `json:"bridge_wallet_id,omitempty"`
}

// isEmpty reports whether d sets no field.
func (d UpdateDestination) isEmpty() bool {
	return d.Currency == "" && d.PaymentRail == "" && d.Address == "" && d.BlockchainMemo == "" && d.BridgeWalletID == ""
}

// UpdateParams is a partial update of a virtual account. It covers the spec
// schema UpdateVirtualAccount. Every field is optional and only the fields
// set are sent; fields left unset keep their stored values. At least one
// field must be set.
//
// FeeConfig is available by request only. It fully replaces the stored fee
// configuration and clears developer_fee_percent. DeveloperFeePercent and
// FeeConfig cannot be combined in one update.
//
// UpdateParams carries the destination address. Every fmt verb prints
// virtualaccounts.UpdateParams{[REDACTED]} and slog prints the same. Its JSON
// encoding is the request body and is not redacted.
type UpdateParams struct {
	// Destination is the new destination of the funds.
	Destination *UpdateDestination `json:"destination,omitempty"`
	// DeveloperFeePercent is the new developer fee as a base 100
	// percentage, so 10.2% is 10.2. It must be at least 0 and below 100.
	DeveloperFeePercent *shared.Amount `json:"developer_fee_percent,omitempty"`
	// FeeConfig is the new per-rail developer fee configuration, which
	// replaces the stored one.
	FeeConfig *FeeConfig `json:"fee_config,omitempty"`
}

// Validate returns a *shared.ValidationError for the first problem, and nil
// otherwise. It refuses, in order, params with no field set as "params", a
// destination with no field set as "destination", a destination that sets
// both address and bridge_wallet_id as "destination", and then the fee
// fields as CreateParams.Validate does: a developer_fee_percent below 0 or at
// least 100, fee_config set together with developer_fee_percent, and a
// fee_config that fails FeeConfig.Validate. Unknown currencies and rails pass
// and are left to Bridge. Error messages never contain the value.
func (p UpdateParams) Validate() error {
	if p.Destination == nil && p.DeveloperFeePercent == nil && p.FeeConfig == nil {
		return &shared.ValidationError{Field: "params", Message: "must set at least one field"}
	}
	if destination := p.Destination; destination != nil {
		if destination.isEmpty() {
			return &shared.ValidationError{Field: "destination", Message: "must set at least one field"}
		}
		if strings.TrimSpace(destination.Address) != "" && strings.TrimSpace(destination.BridgeWalletID) != "" {
			return &shared.ValidationError{Field: "destination", Message: "cannot set both address and bridge_wallet_id"}
		}
	}
	return validateFees(p.DeveloperFeePercent, p.FeeConfig)
}

// Update changes the virtual account virtualAccountID of the customer
// customerID and returns the updated account. It sends one PUT with no
// Idempotency-Key whose body holds only the fields set in params, never
// modifies params and never retries.
//
// Before any request, a blank customerID or virtualAccountID, ".", ".." or
// an id containing "/" returns *shared.ValidationError for customer_id or
// virtual_account_id, and params that fail UpdateParams.Validate return its
// *shared.ValidationError. Any 2xx is success (CD-9); a status of 300 or
// above returns *shared.APIError.
//
// A developer_fee_percent update and an address destination update of a usd
// account succeeded and echoed the new values, observed in sandbox on
// 2026-12-06. A fee_config update was refused with 400 invalid_parameters on
// field fee_config, because the feature was not enabled for the developer
// account (CD-65).
func (s *Service) Update(ctx context.Context, customerID, virtualAccountID string, params UpdateParams) (*VirtualAccount, error) {
	customer, err := request.PathSegment("customer_id", customerID)
	if err != nil {
		return nil, err
	}
	virtualAccount, err := request.PathSegment("virtual_account_id", virtualAccountID)
	if err != nil {
		return nil, err
	}
	if err := params.Validate(); err != nil {
		return nil, err
	}
	var account VirtualAccount
	if err := s.client.Put(ctx, request.Path(pathCustomers, customer, segmentVirtualAccounts, virtualAccount), params, &account); err != nil {
		return nil, err
	}
	return &account, nil
}

// String returns virtualaccounts.UpdateParams{[REDACTED]}.
func (p UpdateParams) String() string {
	return redactedUpdateParams
}

// GoString returns virtualaccounts.UpdateParams{[REDACTED]}.
func (p UpdateParams) GoString() string {
	return redactedUpdateParams
}

// Format writes virtualaccounts.UpdateParams{[REDACTED]} for every verb and
// flag.
func (p UpdateParams) Format(state fmt.State, _ rune) {
	// fmt.State offers no way to report a write error from Format.
	_, _ = io.WriteString(state, redactedUpdateParams)
}

// LogValue returns virtualaccounts.UpdateParams{[REDACTED]} so slog never
// prints the params.
func (p UpdateParams) LogValue() slog.Value {
	return slog.StringValue(redactedUpdateParams)
}

// String returns virtualaccounts.UpdateDestination{[REDACTED]}.
func (d UpdateDestination) String() string {
	return redactedUpdateDestination
}

// GoString returns virtualaccounts.UpdateDestination{[REDACTED]}.
func (d UpdateDestination) GoString() string {
	return redactedUpdateDestination
}

// Format writes virtualaccounts.UpdateDestination{[REDACTED]} for every verb
// and flag.
func (d UpdateDestination) Format(state fmt.State, _ rune) {
	// fmt.State offers no way to report a write error from Format.
	_, _ = io.WriteString(state, redactedUpdateDestination)
}

// LogValue returns virtualaccounts.UpdateDestination{[REDACTED]} so slog
// never prints the address or memo.
func (d UpdateDestination) LogValue() slog.Value {
	return slog.StringValue(redactedUpdateDestination)
}
