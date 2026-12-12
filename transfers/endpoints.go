package transfers

import "github.com/massigerardi/bridgexyz-sdk/shared"

// Source is where a transfer takes its funds from: a Bridge wallet, an
// external account, a crypto address or a fiat rail. It covers the writable
// fields of the spec schema TransferSource plus from_address, and is both the
// request source and the decoded response source.
//
// ExternalAccountID appears only in the spec's response examples, not in
// TransferSource, and is not sandbox-verified (CD-74). The read-only fields
// Bridge adds on a response, such as imad, trace_number and the sender
// details, stay in Transfer.RawJSON.
//
// Source carries the source address. Every fmt verb prints
// transfers.Source{[REDACTED]} and slog prints the same. Its JSON encoding is
// the request body and is not redacted.
type Source struct {
	// Currency is the currency the funds leave in, such as usdc or usd. With
	// eur the rail must be sepa.
	Currency shared.Currency `json:"currency"`
	// PaymentRail is the rail the funds leave on, such as bridge_wallet,
	// ach_push, wire or a chain. With sepa the currency must be eur.
	PaymentRail shared.PaymentRail `json:"payment_rail"`
	// BridgeWalletID is the Bridge wallet the funds are drawn from (Bridge
	// wallet only).
	BridgeWalletID string `json:"bridge_wallet_id,omitempty"`
	// ExternalAccountID is the external account the funds come from (CD-74).
	ExternalAccountID string `json:"external_account_id,omitempty"`
	// FromAddress is the crypto address the customer sends funds from to
	// start the transfer (crypto rails only).
	FromAddress string `json:"from_address,omitempty"`
}

// Destination is where a transfer sends its funds: a Bridge wallet, an
// external account or a crypto address. It covers the writable fields of the
// spec schema TransferDestination plus amount, to_address and wire_message,
// except deposit_id, which the SDK does not model. It is both the request
// destination and the decoded response destination; the read-only fields
// Bridge adds on a response, such as imad and trace_number, stay in
// Transfer.RawJSON.
//
// Destination carries the destination address and the payment references.
// Every fmt verb prints transfers.Destination{[REDACTED]} and slog prints the
// same. Its JSON encoding is the request body and is not redacted.
type Destination struct {
	// Currency is the currency the funds arrive in. With eur the rail must be
	// sepa.
	Currency shared.Currency `json:"currency"`
	// PaymentRail is the rail the funds arrive on. With sepa the currency
	// must be eur, and with swift it must be usd.
	PaymentRail shared.PaymentRail `json:"payment_rail"`
	// Amount is the amount the recipient receives, in the destination
	// currency, for Fixed Outputs transfers.
	Amount *shared.Amount `json:"amount,omitempty"`
	// BridgeWalletID is the Bridge wallet that receives the funds; its chain
	// must match PaymentRail.
	BridgeWalletID string `json:"bridge_wallet_id,omitempty"`
	// ExternalAccountID is the external account that receives the funds; its
	// currency must match Currency.
	ExternalAccountID string `json:"external_account_id,omitempty"`
	// ToAddress is the crypto address that receives the funds (crypto rails
	// only).
	ToAddress string `json:"to_address,omitempty"`
	// WireMessage is the message sent with a wire (wire only).
	WireMessage string `json:"wire_message,omitempty"`
	// ACHReference is the reference sent with an ACH payment, at most 10
	// characters (ACH only).
	ACHReference string `json:"ach_reference,omitempty"`
	// SEPAReference is the reference sent with a SEPA payment, 6 to 140
	// characters (SEPA only).
	SEPAReference string `json:"sepa_reference,omitempty"`
	// SWIFTReference is the remittance information sent with a SWIFT payment
	// (SWIFT only).
	SWIFTReference string `json:"swift_reference,omitempty"`
	// SPEIReference is the reference sent with a SPEI payment (SPEI only).
	SPEIReference string `json:"spei_reference,omitempty"`
	// Reference is the reference for newer rails such as Pix, Faster
	// Payments and FedNow.
	Reference string `json:"reference,omitempty"`
	// BlockchainMemo is the memo sent on chain (memo chains such as Stellar
	// only).
	BlockchainMemo string `json:"blockchain_memo,omitempty"`
	// ChargeBearer says which party bears the SWIFT charges; Bridge defaults
	// it to sha (SWIFT only).
	ChargeBearer shared.ChargeBearer `json:"charge_bearer,omitempty"`
	// SWIFTDetails holds the SWIFT payout instructions (SWIFT only).
	SWIFTDetails *SWIFTDetails `json:"swift_details,omitempty"`
}

// SWIFTDetails holds the instructions of a SWIFT payout. It covers the spec
// schema DestinationSwiftDetails. Bridge accepts it only when the destination
// rail is swift and the account has access.
//
// Every fmt verb prints transfers.SWIFTDetails{[REDACTED]} and slog prints
// the same. Its JSON encoding is the request body and is not redacted.
type SWIFTDetails struct {
	// InstructedCurrency is the currency the beneficiary is credited in, as a
	// lowercase ISO 4217 code such as sgd.
	InstructedCurrency shared.Currency `json:"instructed_currency,omitempty"`
	// Purpose is the payment purpose the destination country requires, at
	// most 35 characters.
	Purpose string `json:"purpose,omitempty"`
	// CategoryPurposeCode is the category purpose code, such as SALA, at most
	// 35 characters.
	CategoryPurposeCode string `json:"category_purpose_code,omitempty"`
}

// ReturnInstructions says where Bridge sends the funds of a returned
// transfer. It covers the spec schema ReturnInstructions and is supported
// only when the source rail is a chain.
//
// Every fmt verb prints transfers.ReturnInstructions{[REDACTED]} and slog
// prints the same. Its JSON encoding is the request body and is not redacted.
type ReturnInstructions struct {
	// Address is the crypto address returned funds go to. It must be valid
	// on the source chain.
	Address string `json:"address"`
	// Memo is the memo of the return transaction, required when the source
	// rail is stellar.
	Memo string `json:"memo,omitempty"`
}

// Features turns on transfer features. The fields are pointers so that an
// explicit false is sent: Bridge treats false differently from an omitted
// feature.
type Features struct {
	// FlexibleAmount accepts any deposit amount. With it, leave
	// CreateParams.Amount nil and use DeveloperFeePercent, not DeveloperFee.
	// It must be true when the source rail is swift.
	FlexibleAmount *bool `json:"flexible_amount,omitempty"`
	// StaticTemplate makes the transfer a static template.
	StaticTemplate *bool `json:"static_template,omitempty"`
	// AllowAnyFromAddress accepts deposits from any address, not only
	// Source.FromAddress.
	AllowAnyFromAddress *bool `json:"allow_any_from_address,omitempty"`
}
