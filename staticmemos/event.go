package staticmemos

import "github.com/massigerardi/bridgexyz-sdk/shared"

// Event is one entry of a static memo's activity history: a deposit, a
// payment to the destination, a refund or a memo change. It covers the spec
// schema StaticMemoEvent.
//
// Which optional fields Bridge sends depends on Type. DestinationTxHash
// appears on payment events in the spec example. DeveloperRejection appears
// on every event of a deposit the developer rejected. account_update events
// carried an amount of 0, no deposit_id and no source, plus an undocumented
// account_updates object that the SDK does not model, observed in sandbox on
// 2026-12-07 (CD-95); read it from RawJSON.
//
// String, GoString, Format and LogValue show only ID, Type, CustomerID,
// StaticMemoID, Currency and CreatedAt, never the amounts, deposit id,
// transaction hash, deposit instructions, source or raw bytes. RawJSON
// returns the unredacted element; do not log it.
type Event struct {
	shared.Raw
	// ID is the id of the event, the cursor of ListHistory.
	ID string `json:"id"`
	// Type is the kind of event.
	Type EventType `json:"type"`
	// CustomerID is the id of the customer the static memo belongs to.
	CustomerID string `json:"customer_id"`
	// StaticMemoID is the id of the static memo the event belongs to.
	StaticMemoID string `json:"static_memo_id"`
	// Amount is the amount received for an incoming event, the amount sent
	// to the destination for an outgoing event, and zero for a
	// non-transactional event. It is never printed.
	Amount shared.Amount `json:"amount"`
	// Currency is the currency of Amount.
	Currency shared.Currency `json:"currency"`
	// DeveloperFeeAmount is the developer fee taken from what the customer
	// receives, nil when Bridge omits it. It is never printed.
	DeveloperFeeAmount *shared.Amount `json:"developer_fee_amount,omitempty"`
	// ExchangeFeeAmount is Bridge's exchange fee, nil when Bridge omits it.
	// It is never printed.
	ExchangeFeeAmount *shared.Amount `json:"exchange_fee_amount,omitempty"`
	// SubtotalAmount is the subtotal, nil when Bridge omits it. It is never
	// printed.
	SubtotalAmount *shared.Amount `json:"subtotal_amount,omitempty"`
	// GasFee is the gas fee, nil when Bridge omits it. It is never printed.
	GasFee *shared.Amount `json:"gas_fee,omitempty"`
	// DepositID is the id of the deposit the event belongs to, linking the
	// events of one deposit. It is never printed.
	DepositID string `json:"deposit_id"`
	// DestinationTxHash is the hash of the on-chain transfer to the
	// destination. It is never printed.
	DestinationTxHash string `json:"destination_tx_hash"`
	// DestinationPaymentRail is the rail the funds are sent on.
	DestinationPaymentRail shared.PaymentRail `json:"destination_payment_rail"`
	// SourceDepositInstructions holds the deposit message the deposit
	// carried, nil when Bridge omits it. Bridge sends only deposit_message,
	// so the other fields decode empty. It is never printed.
	SourceDepositInstructions *DepositInstructions `json:"source_deposit_instructions"`
	// Source is the deposit's sender details, nil when Bridge omits it. It
	// is never printed.
	Source *EventSource `json:"source"`
	// CreatedAt is when the event happened.
	CreatedAt shared.Timestamp `json:"created_at"`
	// DeveloperRejection is the latest transfer that sent this event's
	// deposit back, nil unless the developer rejected the deposit.
	DeveloperRejection *shared.DeveloperRejection `json:"developer_rejection"`
}

// EventSource is where a static memo event's deposit came from. It covers
// the spec schema StaticMemoEventSource, without the deprecated omad. Which
// fields Bridge sends depends on PaymentRail; the others decode to "". Every
// fmt verb and slog print staticmemos.EventSource{[REDACTED]}.
type EventSource struct {
	// PaymentRail is the rail the deposit came on.
	PaymentRail shared.PaymentRail `json:"payment_rail"`
	// Description is the description the customer sent with an ACH deposit.
	Description string `json:"description"`
	// SenderName is the name of who initiated an ACH deposit.
	SenderName string `json:"sender_name"`
	// SenderBankRoutingNumber is the routing number of who initiated an ACH
	// deposit.
	SenderBankRoutingNumber string `json:"sender_bank_routing_number"`
	// TraceNumber is the ACH trace number.
	TraceNumber string `json:"trace_number"`
	// BankRoutingNumber is the routing number of the bank a wire was sent
	// to.
	BankRoutingNumber string `json:"bank_routing_number"`
	// BankName is the name of the bank a wire was sent to.
	BankName string `json:"bank_name"`
	// BankBeneficiaryName is the beneficiary name of a wire.
	BankBeneficiaryName string `json:"bank_beneficiary_name"`
	// BankBeneficiaryAddress is the beneficiary address of a wire.
	BankBeneficiaryAddress string `json:"bank_beneficiary_address"`
	// OriginatorName is the originator name of a wire.
	OriginatorName string `json:"originator_name"`
	// OriginatorAddress is the originator address of a wire.
	OriginatorAddress string `json:"originator_address"`
	// WireMessage is the memo of a wire.
	WireMessage string `json:"wire_message"`
	// IMAD is a wire's Input Message Accountability Data.
	IMAD string `json:"imad"`
}
