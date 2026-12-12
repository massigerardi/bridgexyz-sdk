package shared

// Receipt is the money breakdown of a payment: what was sent, the fees, the
// conversion and what arrived. It covers the spec schema Receipt
// (docs/SCHEMA-MAP.md, shared types), which virtual account events and
// transfers share.
//
// The spec requires the four base amounts and their currencies, but virtual
// account history receipts omitted every currency field, observed in sandbox
// on 2026-11-09 (CD-47), so no currency field is ever required. Optional
// amounts are nil when Bridge omits them or sends null.
//
// Receipt does not embed Raw: it is nested, and the parent object carries the
// raw bytes. Every fmt verb prints shared.Receipt{[REDACTED]} and slog prints
// [REDACTED]. Read the fields directly.
type Receipt struct {
	// InitialAmount is the amount taken from the source.
	InitialAmount Amount `json:"initial_amount"`
	// InitialAmountCurrency is the currency of InitialAmount.
	InitialAmountCurrency Currency `json:"initial_amount_currency,omitempty"`
	// DeveloperFee is the developer's fee, deducted from what the customer
	// receives.
	DeveloperFee Amount `json:"developer_fee"`
	// DeveloperFeeCurrency is the currency of DeveloperFee.
	DeveloperFeeCurrency Currency `json:"developer_fee_currency,omitempty"`
	// ExchangeFee is Bridge's fee, deducted from what the customer receives.
	ExchangeFee Amount `json:"exchange_fee"`
	// ExchangeFeeCurrency is the currency of ExchangeFee.
	ExchangeFeeCurrency Currency `json:"exchange_fee_currency,omitempty"`
	// DeveloperExchangeFee is the traded money returned to the developer on a
	// fixed-output trade.
	DeveloperExchangeFee *ReceiptFee `json:"developer_exchange_fee,omitempty"`
	// PreConversionSubtotalAmount is the amount passed into a variable trade.
	PreConversionSubtotalAmount *Amount `json:"pre_conversion_subtotal_amount,omitempty"`
	// PreConversionSubtotalAmountCurrency is the currency of
	// PreConversionSubtotalAmount.
	PreConversionSubtotalAmountCurrency Currency `json:"pre_conversion_subtotal_amount_currency,omitempty"`
	// MidMarketRate is the mid-market rate of a market rate trade.
	MidMarketRate *Amount `json:"mid_market_rate,omitempty"`
	// ConvertedAmount is the amount received after a variable trade, before
	// final fees.
	ConvertedAmount *Amount `json:"converted_amount,omitempty"`
	// ConvertedAmountCurrency is the currency of ConvertedAmount.
	ConvertedAmountCurrency Currency `json:"converted_amount_currency,omitempty"`
	// SubtotalAmount is the converted amount less the remaining non-gas fees.
	SubtotalAmount Amount `json:"subtotal_amount"`
	// SubtotalAmountCurrency is the currency of SubtotalAmount.
	SubtotalAmountCurrency Currency `json:"subtotal_amount_currency,omitempty"`
	// RemainingPrefundedBalance is a prefunded account's balance after the
	// payment.
	RemainingPrefundedBalance *Amount `json:"remaining_prefunded_balance,omitempty"`
	// RemainingPrefundedBalanceCurrency is the currency of
	// RemainingPrefundedBalance.
	RemainingPrefundedBalanceCurrency Currency `json:"remaining_prefunded_balance_currency,omitempty"`
	// GasFee is the gas fee deducted from a crypto withdrawal, nil until it
	// is known.
	GasFee *Amount `json:"gas_fee,omitempty"`
	// GasFeeCurrency is the currency of GasFee.
	GasFeeCurrency Currency `json:"gas_fee_currency,omitempty"`
	// FinalAmount is the subtotal less gas fees, nil while the gas fee is
	// unknown.
	FinalAmount *Amount `json:"final_amount,omitempty"`
	// FinalAmountCurrency is the currency of FinalAmount.
	FinalAmountCurrency Currency `json:"final_amount_currency,omitempty"`
	// SourceTxHash is the hash of the on-chain deposit to the source address.
	SourceTxHash string `json:"source_tx_hash,omitempty"`
	// DestinationTxHash is the hash of the on-chain transfer to the
	// destination address.
	DestinationTxHash string `json:"destination_tx_hash,omitempty"`
	// ExchangeRate is the effective exchange rate. The spec gives it no
	// type, and it decodes from a string or a number.
	ExchangeRate *Amount `json:"exchange_rate,omitempty"`
	// URL is the address of a user-facing copy of the receipt.
	URL string `json:"url,omitempty"`
	// BankDetails holds the bank-lookup details of the payment.
	BankDetails *ReceiptBankDetails `json:"bank_details,omitempty"`
}

// ReceiptFee is a receipt's developer_exchange_fee, part of the spec schema
// Receipt, which virtual account events and transfers share. Every fmt verb
// prints shared.ReceiptFee{[REDACTED]} and slog prints [REDACTED].
type ReceiptFee struct {
	// Amount is the fee amount.
	Amount Amount `json:"amount"`
	// Currency is the currency of Amount.
	Currency Currency `json:"currency,omitempty"`
}

// ReceiptBankDetails is a receipt's bank_details, part of the spec schema
// Receipt, which virtual account events and transfers share. Every fmt verb
// prints shared.ReceiptBankDetails{[REDACTED]} and slog prints [REDACTED].
type ReceiptBankDetails struct {
	// SendingRoutingNumber is the routing number of the sending bank.
	SendingRoutingNumber string `json:"sending_routing_number,omitempty"`
	// ACHDescription is the ACH description.
	ACHDescription string `json:"ach_description,omitempty"`
	// ACHTraceID is the ACH trace id.
	ACHTraceID string `json:"ach_trace_id,omitempty"`
	// WireMessage is the wire message.
	WireMessage string `json:"wire_message,omitempty"`
	// IMAD is the Fedwire IMAD.
	IMAD string `json:"imad,omitempty"`
	// RecipientName is the recipient's name.
	RecipientName string `json:"recipient_name,omitempty"`
	// SendingBIC is the BIC of the sending bank.
	SendingBIC string `json:"sending_bic,omitempty"`
	// SEPAReference is the SEPA reference.
	SEPAReference string `json:"sepa_reference,omitempty"`
	// UETR is the SWIFT unique end-to-end transaction reference.
	UETR string `json:"uetr,omitempty"`
	// ReceivingAccountLastFour is the last four digits of the receiving
	// account.
	ReceivingAccountLastFour string `json:"receiving_account_last_four,omitempty"`
	// ReceivingBIC is the BIC of the receiving bank.
	ReceivingBIC string `json:"receiving_bic,omitempty"`
}

// TransferRailReference is the identifier a payment rail assigned to a
// payment, for tracking it with the banks involved. It covers the spec schema
// TransferRailReference (docs/SCHEMA-MAP.md, shared types), which virtual
// account events and transfers share. fmt and slog show only ReferenceType,
// never ReferenceID.
type TransferRailReference struct {
	// ReferenceID is the identifier the rail assigned.
	ReferenceID string `json:"reference_id"`
	// ReferenceType says which identifier ReferenceID holds.
	ReferenceType TransferRailReferenceType `json:"reference_type"`
}

// DeveloperRejection is the transfer that sent a rejected deposit back. It
// covers the spec schema DeveloperRejectionDetails (docs/SCHEMA-MAP.md, shared
// types), which virtual account events and transfers share. fmt and slog show
// only TransferID, never the reference.
type DeveloperRejection struct {
	// TransferID is the id of the transfer that sent the deposit back.
	TransferID string `json:"transfer_id"`
	// Reference is the rail's identifier for the returned payment, nil until
	// the rail assigns one.
	Reference *TransferRailReference `json:"reference,omitempty"`
}
