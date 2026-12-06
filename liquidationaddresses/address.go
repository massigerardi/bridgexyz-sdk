package liquidationaddresses

import "github.com/massigerardi/bridge-sdk/shared"

// LiquidationAddress is a Bridge liquidation address: a crypto deposit
// address whose deposits Bridge pays out to a fixed destination. It covers
// the spec schemas LiquidationAddress and CreateLiquidationAddressResponse,
// except travel_rule_data and return_instructions.
//
// String, GoString, Format and LogValue show only ID, CustomerID, State,
// Chain, Currency, DestinationPaymentRail and DestinationCurrency, never the
// addresses, memos, references, SWIFT details, fees, return address, return
// memo or raw bytes. RawJSON returns the unredacted response; do not log it.
type LiquidationAddress struct {
	shared.Raw
	// ID is the id of the liquidation address.
	ID string `json:"id"`
	// CustomerID is the id of the customer that owns the address.
	CustomerID string `json:"customer_id"`
	// Chain is the chain the address receives deposits on, or evm for a
	// multi-chain address.
	Chain shared.Chain `json:"chain"`
	// Currency is the crypto currency the address accepts, or all_supported
	// for a multi-currency address.
	Currency shared.Currency `json:"currency"`
	// SupportedCurrencies lists the currencies the address accepts on each
	// chain. A multi-chain or multi-currency address lists every chain and
	// currency it accepts.
	SupportedCurrencies map[shared.Chain][]shared.Currency `json:"supported_currencies"`
	// Address is the crypto address the customer sends deposits to.
	Address string `json:"address"`
	// MemolessAddress is an alternative deposit address that encodes the
	// memo, so the customer can send funds without a separate memo. It is
	// only available for Stellar deposits.
	MemolessAddress string `json:"memoless_address"`
	// BlockchainMemo is the memo a deposit to Address must carry. It is only
	// present on chains that require memos, such as Stellar.
	BlockchainMemo string `json:"blockchain_memo"`
	// ExternalAccountID is the external bank account Bridge sends the funds
	// to.
	ExternalAccountID string `json:"external_account_id"`
	// BridgeWalletID is the Bridge wallet Bridge sends the funds to.
	BridgeWalletID string `json:"bridge_wallet_id"`
	// PrefundedAccountID is the developer's prefunded account Bridge sends
	// the funds to.
	PrefundedAccountID string `json:"prefunded_account_id"`
	// DestinationAddress is the crypto address Bridge sends the funds to.
	DestinationAddress string `json:"destination_address"`
	// DestinationBlockchainMemo is the memo sent on chain with the payout.
	DestinationBlockchainMemo string `json:"destination_blockchain_memo"`
	// DestinationPaymentRail is the rail Bridge pays out on.
	DestinationPaymentRail shared.PaymentRail `json:"destination_payment_rail"`
	// DestinationCurrency is the currency Bridge pays out in.
	DestinationCurrency shared.Currency `json:"destination_currency"`
	// DestinationWireMessage is the message sent with a wire payout.
	DestinationWireMessage string `json:"destination_wire_message"`
	// DestinationSEPAReference is the reference sent with a SEPA payout.
	DestinationSEPAReference string `json:"destination_sepa_reference"`
	// DestinationACHReference is the reference sent with an ACH payout.
	DestinationACHReference string `json:"destination_ach_reference"`
	// DestinationSPEIReference is the reference sent with a SPEI payout.
	DestinationSPEIReference string `json:"destination_spei_reference"`
	// DestinationSWIFTReference is the reference sent with a SWIFT payout.
	DestinationSWIFTReference string `json:"destination_swift_reference"`
	// DestinationReference is the reference sent with the payout on any
	// rail.
	DestinationReference string `json:"destination_reference"`
	// DestinationChargeBearer says which party bears the charges of each
	// SWIFT payout. It is only present on the swift rail.
	DestinationChargeBearer shared.ChargeBearer `json:"destination_charge_bearer"`
	// DestinationSWIFTDetails holds the SWIFT payout instructions. It is
	// only present on the swift rail once instructions have been set.
	DestinationSWIFTDetails *SWIFTDetails `json:"destination_swift_details"`
	// CustomDeveloperFeePercent is the developer fee of this address as a
	// base 100 percentage. Null means the default fee applies.
	CustomDeveloperFeePercent *shared.Amount `json:"custom_developer_fee_percent"`
	// GlobalDeveloperFeePercent is the developer's global fee, which applies
	// when CustomDeveloperFeePercent is null.
	GlobalDeveloperFeePercent *GlobalDeveloperFee `json:"global_developer_fee_percent"`
	// ReturnAddress is the crypto address Bridge returns funds to when a
	// payout fails. A null value decodes to "".
	//
	// Deprecated: use the return instructions instead; Bridge reports their
	// memo in ReturnMemo.
	ReturnAddress string `json:"return_address"`
	// ReturnMemo is the memo sent with returned funds. It is present when
	// return instructions were set with a memo.
	ReturnMemo string `json:"return_memo"`
	// State is the state of the address: active or deactivated. It is a
	// plain string until LIQ-09 adds a typed state.
	State string `json:"state"`
	// CreatedAt is when the address was created.
	CreatedAt shared.Timestamp `json:"created_at"`
	// UpdatedAt is when the address was last updated.
	UpdatedAt shared.Timestamp `json:"updated_at"`
}

// GlobalDeveloperFee is the developer's global liquidation address fee. It
// covers the spec schema LiquidationAddressGlobalDeveloperFeePercent.
type GlobalDeveloperFee struct {
	// Percent is the fee as a base 100 percentage, such as "0.2".
	Percent *shared.Amount `json:"percent"`
}
