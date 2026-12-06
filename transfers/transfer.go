package transfers

import "github.com/massigerardi/bridge-sdk/shared"

// Transfer is a Bridge transfer: funds moving from a source to a destination
// on behalf of a customer. It covers the spec schema TransferResponse.
//
// return_details, exchange_details, swift_tracking, first_confirmed_at and
// the read-only source and destination fields, such as imad, trace_number,
// payment_received_rail and the sender details, are not modelled and stay in
// RawJSON. Amounts are nil when Bridge omits them or sends null, as on
// flexible amount transfers. Bridge canonicalises echoed amounts, so "0"
// comes back as "0.0" (CD-18, CD-73): compare amounts with Equal.
//
// String, GoString, Format and LogValue show only ID, OnBehalfOf, State and
// the source and destination currencies and payment rails, never amounts,
// addresses, references, the client reference id, the deposit instructions,
// the receipt or the raw bytes. RawJSON returns the unredacted response; do
// not log it.
type Transfer struct {
	shared.Raw
	// ID is the id of the transfer.
	ID string `json:"id"`
	// ClientReferenceID is the caller's own reference for the transfer.
	ClientReferenceID string `json:"client_reference_id"`
	// State is where the transfer is in its lifecycle.
	State TransferState `json:"state"`
	// OnBehalfOf is the id of the customer the funds move for.
	OnBehalfOf string `json:"on_behalf_of"`
	// Currency is the currency of Amount.
	Currency shared.Currency `json:"currency"`
	// Amount is the amount of the transfer, nil on a flexible amount transfer
	// until funds arrive.
	Amount *shared.Amount `json:"amount"`
	// DeveloperFee is the fixed developer fee.
	DeveloperFee *shared.Amount `json:"developer_fee"`
	// DeveloperFeePercent is the developer fee as a percentage.
	DeveloperFeePercent *shared.Amount `json:"developer_fee_percent"`
	// Source is where the funds come from.
	Source Source `json:"source"`
	// Destination is where the funds go.
	Destination Destination `json:"destination"`
	// SourceDepositInstructions says where the customer sends the funds, nil
	// when the transfer needs no deposit, as from a Bridge wallet.
	SourceDepositInstructions *DepositInstructions `json:"source_deposit_instructions"`
	// Receipt is the money breakdown of the transfer.
	Receipt *shared.Receipt `json:"receipt"`
	// ReturnInstructions says where returned funds go.
	ReturnInstructions *ReturnInstructions `json:"return_instructions"`
	// DeveloperRejection is the transfer that sent a rejected deposit back.
	DeveloperRejection *shared.DeveloperRejection `json:"developer_rejection"`
	// TemplateID is the id of the static template the transfer came from.
	TemplateID string `json:"template_id"`
	// CreatedAt is when the transfer was created.
	CreatedAt shared.Timestamp `json:"created_at"`
	// UpdatedAt is when the transfer last changed.
	UpdatedAt shared.Timestamp `json:"updated_at"`
}

// TransferState is where a transfer is in its lifecycle. It is an open set:
// a state the SDK does not name decodes without error, and IsKnown reports
// false for it.
type TransferState string

// The transfer states of the spec schema TransferState.
const (
	// TransferStateAwaitingFunds means Bridge waits for the source deposit.
	TransferStateAwaitingFunds TransferState = "awaiting_funds"
	// TransferStateInReview means the transfer is under review.
	TransferStateInReview TransferState = "in_review"
	// TransferStateFundsReceived means Bridge received the source funds.
	TransferStateFundsReceived TransferState = "funds_received"
	// TransferStatePaymentSubmitted means Bridge submitted the payment to the
	// destination.
	TransferStatePaymentSubmitted TransferState = "payment_submitted"
	// TransferStatePaymentProcessed means the payment reached the
	// destination.
	TransferStatePaymentProcessed TransferState = "payment_processed"
	// TransferStateCanceled means the transfer was canceled.
	TransferStateCanceled TransferState = "canceled"
	// TransferStateUndeliverable means Bridge could not deliver the payment.
	TransferStateUndeliverable TransferState = "undeliverable"
	// TransferStateReturned means the destination returned the payment.
	TransferStateReturned TransferState = "returned"
	// TransferStateRefundInFlight means a refund to the source is under way.
	TransferStateRefundInFlight TransferState = "refund_in_flight"
	// TransferStateRefundFailed means the refund failed.
	TransferStateRefundFailed TransferState = "refund_failed"
	// TransferStateRefunded means the funds went back to the source.
	TransferStateRefunded TransferState = "refunded"
)

// IsKnown reports whether s is one of the 11 states the spec names.
func (s TransferState) IsKnown() bool {
	switch s {
	case TransferStateAwaitingFunds, TransferStateInReview, TransferStateFundsReceived,
		TransferStatePaymentSubmitted, TransferStatePaymentProcessed, TransferStateCanceled,
		TransferStateUndeliverable, TransferStateReturned, TransferStateRefundInFlight,
		TransferStateRefundFailed, TransferStateRefunded:
		return true
	}
	return false
}
