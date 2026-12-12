package liquidationaddresses

import (
	"context"
	"strings"

	"github.com/shopspring/decimal"

	"github.com/massigerardi/bridgexyz-sdk/internal/request"
	"github.com/massigerardi/bridgexyz-sdk/shared"
)

// maximumDeveloperFeePercent is the exclusive upper bound of
// custom_developer_fee_percent.
var maximumDeveloperFeePercent = decimal.NewFromInt(100)

// ReturnInstructions says where Bridge returns funds when a payout fails. It
// covers the spec schema ReturnInstructions.
//
// ReturnInstructions carries the return address and memo. Every fmt verb
// prints liquidationaddresses.ReturnInstructions{[REDACTED]} and slog prints
// the same. Its JSON encoding is the request body and is not redacted.
type ReturnInstructions struct {
	// Address is the crypto address that receives returned funds. It must be
	// on the same chain as the liquidation address.
	Address string `json:"address"`
	// Memo is the memo sent with returned funds. It is required on memo
	// chains such as Stellar, where it routes the funds to the right end
	// customer.
	Memo string `json:"memo,omitempty"`
}

// SWIFTDetails holds the SWIFT payout instructions applied to each payout. It
// covers the spec schema DestinationSwiftDetails. Bridge accepts it only on
// the swift rail. It is available on request only, and Bridge refuses it from
// developer accounts without access.
type SWIFTDetails struct {
	// InstructedCurrency is the currency the beneficiary is credited in, as
	// a lowercase ISO 4217 code such as sgd. Empty sends the payout in the
	// destination currency.
	InstructedCurrency shared.Currency `json:"instructed_currency,omitempty"`
	// Purpose is the purpose of the payment.
	Purpose string `json:"purpose,omitempty"`
	// CategoryPurposeCode is the ISO 20022 category purpose code, such as
	// SALA.
	CategoryPurposeCode string `json:"category_purpose_code,omitempty"`
}

// CreateParams is the body of Create. It covers the spec schema
// CreateLiquidationAddress except travel_rule_data, which the SDK does not
// model: send a body with travel_rule_data through Client.Do instead.
//
// Set exactly one destination: ExternalAccountID, BridgeWalletID,
// PrefundedAccountID or DestinationAddress. Bridge defaults the rail to ach
// and the currency to usd when DestinationPaymentRail and DestinationCurrency
// are omitted. Chain evm and currency all_supported create a multi-chain or
// multi-currency address; they are sent unchanged and report
// IsKnown() == false.
//
// CreateParams carries the destination, references and return address. Every
// fmt verb prints liquidationaddresses.CreateParams{[REDACTED]} and slog
// prints the same. Its JSON encoding is the request body and is not redacted.
type CreateParams struct {
	// Chain is the chain the liquidation address receives deposits on, such
	// as ethereum, or evm for a multi-chain address.
	Chain shared.Chain `json:"chain"`
	// Currency is the crypto currency the address accepts, such as usdc, or
	// all_supported for a multi-currency address.
	Currency shared.Currency `json:"currency"`
	// ExternalAccountID is the external bank account Bridge sends the funds
	// to. Its currency must match DestinationCurrency.
	ExternalAccountID string `json:"external_account_id,omitempty"`
	// BridgeWalletID is the Bridge wallet Bridge sends the funds to.
	BridgeWalletID string `json:"bridge_wallet_id,omitempty"`
	// PrefundedAccountID is the developer's prefunded account Bridge sends
	// the funds to.
	PrefundedAccountID string `json:"prefunded_account_id,omitempty"`
	// DestinationAddress is the crypto address Bridge sends the funds to.
	DestinationAddress string `json:"destination_address,omitempty"`
	// DestinationBlockchainMemo is the memo sent on chain with the payout,
	// for chains that support memos only.
	DestinationBlockchainMemo string `json:"destination_blockchain_memo,omitempty"`
	// DestinationPaymentRail is the rail Bridge pays out on. Bridge defaults
	// it to ach.
	DestinationPaymentRail shared.PaymentRail `json:"destination_payment_rail,omitempty"`
	// DestinationCurrency is the currency Bridge pays out in. Bridge defaults
	// it to usd.
	DestinationCurrency shared.Currency `json:"destination_currency,omitempty"`
	// DestinationWireMessage is the message sent with a wire payout.
	DestinationWireMessage string `json:"destination_wire_message,omitempty"`
	// DestinationSEPAReference is the reference sent with a SEPA payout.
	DestinationSEPAReference string `json:"destination_sepa_reference,omitempty"`
	// DestinationACHReference is the reference sent with an ACH payout.
	DestinationACHReference string `json:"destination_ach_reference,omitempty"`
	// DestinationSPEIReference is the reference sent with a SPEI payout.
	DestinationSPEIReference string `json:"destination_spei_reference,omitempty"`
	// DestinationSWIFTReference is the reference sent with a SWIFT payout.
	DestinationSWIFTReference string `json:"destination_swift_reference,omitempty"`
	// DestinationReference is the reference sent with the payout on any
	// rail.
	DestinationReference string `json:"destination_reference,omitempty"`
	// DestinationChargeBearer says which party bears the charges of each
	// SWIFT payout. Bridge accepts it only on the swift rail.
	DestinationChargeBearer shared.ChargeBearer `json:"destination_charge_bearer,omitempty"`
	// DestinationSWIFTDetails holds the SWIFT payout instructions. Bridge
	// accepts it only on the swift rail.
	DestinationSWIFTDetails *SWIFTDetails `json:"destination_swift_details,omitempty"`
	// CustomDeveloperFeePercent is the optional developer fee as a base 100
	// percentage, so 10.2% is 10.2. It must be at least 0 and below 100. Nil
	// leaves the default fee.
	CustomDeveloperFeePercent *shared.Amount `json:"custom_developer_fee_percent,omitempty"`
	// ReturnAddress is the crypto address Bridge returns funds to when a
	// payout fails. It cannot be combined with ReturnInstructions.
	//
	// Deprecated: use ReturnInstructions instead.
	ReturnAddress string `json:"return_address,omitempty"`
	// ReturnInstructions says where Bridge returns funds when a payout
	// fails. It cannot be combined with ReturnAddress.
	ReturnInstructions *ReturnInstructions `json:"return_instructions,omitempty"`
}

// Validate returns a *shared.ValidationError for the first structural problem
// in p, and nil otherwise. It checks, in order: a blank chain or currency; a
// destination that sets none or more than one of external_account_id,
// bridge_wallet_id, prefunded_account_id and destination_address; a
// custom_developer_fee_percent below 0 or at least 100; return_address set
// together with return_instructions; and return_instructions with a blank
// address. Unknown chains, currencies and rails pass, and the rail and
// currency pairing, the SWIFT-only fields and the reference lengths are left
// to Bridge. It runs before any I/O.
func (p CreateParams) Validate() error {
	required := []struct{ field, value string }{
		{"chain", string(p.Chain)},
		{"currency", string(p.Currency)},
	}
	for _, check := range required {
		if strings.TrimSpace(check.value) == "" {
			return &shared.ValidationError{Field: check.field, Message: "is required"}
		}
	}
	if p.destinationCount() != 1 {
		return &shared.ValidationError{Field: "destination", Message: "must set exactly one of external_account_id, bridge_wallet_id, prefunded_account_id and destination_address"}
	}
	if fee := p.CustomDeveloperFeePercent; fee != nil && (fee.IsNegative() || fee.GreaterThanOrEqual(maximumDeveloperFeePercent)) {
		return &shared.ValidationError{Field: "custom_developer_fee_percent", Message: "must be at least 0 and below 100"}
	}
	if p.ReturnInstructions == nil {
		return nil
	}
	if strings.TrimSpace(p.ReturnAddress) != "" {
		return &shared.ValidationError{Field: "return_instructions", Message: "cannot be combined with return_address"}
	}
	if strings.TrimSpace(p.ReturnInstructions.Address) == "" {
		return &shared.ValidationError{Field: "return_instructions.address", Message: "is required"}
	}
	return nil
}

// destinationCount returns how many of ExternalAccountID, BridgeWalletID,
// PrefundedAccountID and DestinationAddress are set.
func (p CreateParams) destinationCount() int {
	count := 0
	for _, destination := range []string{p.ExternalAccountID, p.BridgeWalletID, p.PrefundedAccountID, p.DestinationAddress} {
		if strings.TrimSpace(destination) != "" {
			count++
		}
	}
	return count
}

// Create creates a liquidation address for the customer customerID and
// returns it, deposit address included. It sends one POST with key as its
// Idempotency-Key, unchanged, and params as the body.
//
// A blank or malformed customerID, or params that fail Validate, return
// *shared.ValidationError before any request. The spec documents 201; any
// 2xx is success (CD-9, CD-80). The SDK never generates a key and never
// retries: retry a failed or interrupted create with the same key and the
// same params, and Bridge returns the address the first attempt created.
// Bridge refuses a second address with the same external account, chain,
// currency and destination rail for one customer with 400
// invalid_parameters, observed in sandbox on 2026-12-06 (CD-80).
func (s *Service) Create(ctx context.Context, customerID string, params CreateParams, key shared.IdempotencyKey) (*LiquidationAddress, error) {
	escapedCustomerID, err := request.PathSegment("customer_id", customerID)
	if err != nil {
		return nil, err
	}
	if err := params.Validate(); err != nil {
		return nil, err
	}
	var address LiquidationAddress
	path := request.Path(pathCustomers, escapedCustomerID, segmentLiquidationAddresses)
	if err := s.client.Post(ctx, path, key, params, &address); err != nil {
		return nil, err
	}
	return &address, nil
}
