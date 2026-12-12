package virtualaccounts

import "github.com/massigerardi/bridgexyz-sdk/shared"

// Event is one entry of a virtual account's activity history: a deposit, a
// payment to the destination, a refund or an account change. It covers the
// spec schema VirtualAccountEvent.
//
// Which optional fields Bridge sends depends on Type. Receipt and
// DestinationTxHash appeared on payment_submitted and payment_processed
// events, observed in sandbox on 2026-11-09 (CD-47). Refund appears on
// refund events. AccruedFundsAmount appears on funds_below_threshold events,
// and CombinedFrom and CombinedSubtotalAmount on payment events that combined
// earlier remainders. DeveloperRejection appears on every event of a deposit
// the developer rejected.
//
// String, GoString, Format and LogValue show only ID, Type, CustomerID,
// VirtualAccountID, Currency and CreatedAt, never the amounts, deposit id,
// transaction hash, source, receipt, refund or raw bytes (D-08). RawJSON
// returns the unredacted element; do not log it.
type Event struct {
	shared.Raw
	// ID is the id of the event, the cursor of ListHistory.
	ID string `json:"id"`
	// Type is the kind of event.
	Type EventType `json:"type"`
	// CustomerID is the id of the customer the virtual account belongs to.
	CustomerID string `json:"customer_id"`
	// VirtualAccountID is the id of the virtual account the event belongs
	// to.
	VirtualAccountID string `json:"virtual_account_id"`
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
	// AccruedFundsAmount is the total carried forward on the virtual
	// account, net of developer fees, on a funds_below_threshold event. It
	// is never printed.
	AccruedFundsAmount *shared.Amount `json:"accrued_funds_amount,omitempty"`
	// CombinedFrom holds the ids of the funds_below_threshold events whose
	// remainders this payment combined, oldest first.
	CombinedFrom []string `json:"combined_from"`
	// CombinedSubtotalAmount is the subtotal of the triggering deposit plus
	// those of CombinedFrom, net of developer fees. It is never printed.
	CombinedSubtotalAmount *shared.Amount `json:"combined_subtotal_amount,omitempty"`
	// GasFee is the gas fee, nil when Bridge omits it. It is never printed.
	GasFee *shared.Amount `json:"gas_fee,omitempty"`
	// DepositID is the id of the deposit the event belongs to, linking the
	// events of one deposit. Bridge omits it for some refunds. It is never
	// printed.
	DepositID string `json:"deposit_id"`
	// DestinationTxHash is the hash of the on-chain transfer to the
	// destination. It is never printed.
	DestinationTxHash string `json:"destination_tx_hash"`
	// DestinationPaymentRail is the rail the funds are sent on.
	DestinationPaymentRail shared.PaymentRail `json:"destination_payment_rail"`
	// Source is the deposit's sender details, nil when Bridge omits it. It
	// is never printed.
	Source *EventSource `json:"source"`
	// CreatedAt is when the event happened.
	CreatedAt shared.Timestamp `json:"created_at"`
	// Receipt is the money breakdown of a payment event, nil otherwise.
	// Virtual account receipts omit their currency fields (CD-47).
	Receipt *shared.Receipt `json:"receipt"`
	// Refund is the refund details of a refund event, nil otherwise. It is
	// never printed.
	Refund *Refund `json:"refund"`
	// DeveloperRejection is the latest transfer that sent this event's
	// deposit back, nil unless the developer rejected the deposit.
	DeveloperRejection *shared.DeveloperRejection `json:"developer_rejection"`
}

// EventSource is where a virtual account event's deposit came from. It
// covers the spec schema VirtualAccountEventSource. Which fields Bridge sends
// depends on PaymentRail; the others decode to "". Every fmt verb and slog
// print virtualaccounts.EventSource{[REDACTED]}.
type EventSource struct {
	// AccountNumber is the sending account's number, when the sending bank
	// reports it.
	AccountNumber string `json:"account_number"`
	// BankBeneficiaryAddress is the beneficiary address of a wire.
	BankBeneficiaryAddress string `json:"bank_beneficiary_address"`
	// BankBeneficiaryName is the beneficiary name of a wire.
	BankBeneficiaryName string `json:"bank_beneficiary_name"`
	// BankCode is the sending bank's code on SPEI and PIX.
	BankCode string `json:"bank_code"`
	// BankName is the name of the sending bank on wire, SPEI and PIX.
	BankName string `json:"bank_name"`
	// BankRoutingNumber is the routing number of the bank that sent a wire.
	BankRoutingNumber string `json:"bank_routing_number"`
	// BIC is the BIC of the sending bank on SEPA and wire.
	BIC string `json:"bic"`
	// ChargeBearer is which party bore a SWIFT wire's charges.
	ChargeBearer string `json:"charge_bearer"`
	// CLABE is the sending account's CLABE on SPEI.
	CLABE string `json:"clabe"`
	// Description is the deposit's description on ACH, SPEI, FedNow and
	// RTP.
	Description string `json:"description"`
	// EndToEndID is the payment's end-to-end id.
	EndToEndID string `json:"end_to_end_id"`
	// IBAN is the sending account's full IBAN on SEPA.
	IBAN string `json:"iban"`
	// IBANLast4 is the last 4 digits of the sending IBAN on SEPA.
	IBANLast4 string `json:"iban_last_4"`
	// IMAD is a wire's Input Message Accountability Data.
	IMAD string `json:"imad"`
	// OriginatorAddress is the originator address of a wire.
	OriginatorAddress string `json:"originator_address"`
	// OriginatorName is the originator name of a wire.
	OriginatorName string `json:"originator_name"`
	// PaymentRail is the rail the deposit came on.
	PaymentRail shared.PaymentRail `json:"payment_rail"`
	// PaymentScheme is the SEPA payment scheme, such as SEPA Instant.
	PaymentScheme string `json:"payment_scheme"`
	// RecipientName is the recipient's name on ACH, FedNow, SEPA and Faster
	// Payments.
	RecipientName string `json:"recipient_name"`
	// Reference is the SEPA or SPEI reference set by the sender.
	Reference string `json:"reference"`
	// SenderBankRoutingNumber is the routing number of the sender on ACH,
	// FedNow and RTP.
	SenderBankRoutingNumber string `json:"sender_bank_routing_number"`
	// SenderName is the sender's name on ACH, SEPA, SPEI, FedNow and RTP.
	SenderName string `json:"sender_name"`
	// TraceNumber is the ACH trace number.
	TraceNumber string `json:"trace_number"`
	// TrackingNumber is the payment's primary tracking identifier, such as
	// a SWIFT UETR or the SPEI clave de rastreo.
	TrackingNumber string `json:"tracking_number"`
	// UETR is the SWIFT Unique End-to-end Transaction Reference.
	UETR string `json:"uetr"`
	// WireMessage is the memo of a wire.
	WireMessage string `json:"wire_message"`
}

// Refund is the refund details of a virtual account refund event. It covers
// the spec schema VirtualAccountRefundDetails. Every fmt verb and slog print
// virtualaccounts.Refund{[REDACTED]}.
type Refund struct {
	// Code is the refund code, such as R03.
	Code string `json:"code"`
	// Reason is the refund reason.
	Reason string `json:"reason"`
	// RefundedAt is when the refund happened, kept as the string Bridge
	// sends, as the spec types it.
	RefundedAt string `json:"refunded_at"`
	// RiskRejectionReason is the risk-related reason for the refund, such
	// as "Exceeds Transaction Limits", when Bridge gives one.
	RiskRejectionReason string `json:"risk_rejection_reason"`
}
