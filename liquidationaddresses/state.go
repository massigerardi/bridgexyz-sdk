package liquidationaddresses

// State is the state of a liquidation address. It is an open enum: values
// the SDK does not name decode without error and report IsKnown false.
// Values come from the description of the spec schema LiquidationAddress's
// state (CD-92).
type State string

// Liquidation address states the SDK names.
const (
	// StateActive means the address accepts deposits.
	StateActive State = "active"
	// StateDeactivated means the address was deactivated.
	StateDeactivated State = "deactivated"
)

// IsKnown reports whether s is one of the State constants, matched exactly.
func (s State) IsKnown() bool {
	switch s {
	case StateActive, StateDeactivated:
		return true
	}
	return false
}

// DrainState is where a drain is in its lifecycle. It is an open set: a
// state the SDK does not name decodes without error, and IsKnown reports
// false for it. Values come from the spec schema TransactionStatus, Bridge's
// drains docs and the drain examples of its webhook docs (CD-92).
type DrainState string

// The drain states the SDK names: the union of the sources DrainState lists.
const (
	// DrainStateAwaitingFunds means Bridge waits for the funds.
	DrainStateAwaitingFunds DrainState = "awaiting_funds"
	// DrainStateInReview means the drain is under review.
	DrainStateInReview DrainState = "in_review"
	// DrainStateFundsReceived means Bridge received the deposit.
	DrainStateFundsReceived DrainState = "funds_received"
	// DrainStatePaymentSubmitted means Bridge submitted the payment to the
	// destination.
	DrainStatePaymentSubmitted DrainState = "payment_submitted"
	// DrainStatePaymentValidated means Bridge validated the payment.
	DrainStatePaymentValidated DrainState = "payment_validated"
	// DrainStatePaymentProcessed means the funds reached the destination.
	DrainStatePaymentProcessed DrainState = "payment_processed"
	// DrainStateKYCRequired means the customer must complete KYC first.
	DrainStateKYCRequired DrainState = "kyc_required"
	// DrainStateKYCInReview means the customer's KYC is under review.
	DrainStateKYCInReview DrainState = "kyc_in_review"
	// DrainStateDeveloperKYBRequired means the developer must complete KYB
	// first.
	DrainStateDeveloperKYBRequired DrainState = "developer_kyb_required"
	// DrainStateUnderfunded means the deposit was less than required.
	DrainStateUnderfunded DrainState = "underfunded"
	// DrainStateMissingReturnPolicy means the drain waits for a return
	// policy.
	DrainStateMissingReturnPolicy DrainState = "missing_return_policy"
	// DrainStateUndeliverable means Bridge could not deliver the payment.
	DrainStateUndeliverable DrainState = "undeliverable"
	// DrainStateError means manual intervention may be required and Bridge
	// is investigating.
	DrainStateError DrainState = "error"
	// DrainStateCanceled means the drain was canceled and queued for
	// return.
	DrainStateCanceled DrainState = "canceled"
	// DrainStateDeactivated means the drain was deactivated and will no
	// longer be processed.
	DrainStateDeactivated DrainState = "deactivated"
	// DrainStateReturned means the funds were returned to Bridge.
	DrainStateReturned DrainState = "returned"
	// DrainStateRefundInFlight means a refund is under way.
	DrainStateRefundInFlight DrainState = "refund_in_flight"
	// DrainStateRefunded means the funds were refunded.
	DrainStateRefunded DrainState = "refunded"
	// DrainStateRefundFailed means a refund attempt failed.
	DrainStateRefundFailed DrainState = "refund_failed"
)

// IsKnown reports whether s is one of the DrainState constants, matched
// exactly.
func (s DrainState) IsKnown() bool {
	switch s {
	case DrainStateAwaitingFunds, DrainStateInReview, DrainStateFundsReceived,
		DrainStatePaymentSubmitted, DrainStatePaymentValidated, DrainStatePaymentProcessed,
		DrainStateKYCRequired, DrainStateKYCInReview, DrainStateDeveloperKYBRequired,
		DrainStateUnderfunded, DrainStateMissingReturnPolicy, DrainStateUndeliverable,
		DrainStateError, DrainStateCanceled, DrainStateDeactivated, DrainStateReturned,
		DrainStateRefundInFlight, DrainStateRefunded, DrainStateRefundFailed:
		return true
	}
	return false
}

// IsTerminal reports whether s is DrainStatePaymentProcessed,
// DrainStateRefunded, DrainStateRefundFailed or DrainStateDeactivated.
// Terminal means Bridge will not move the drain to another state on its own,
// so polling can stop. DrainStateCanceled is not terminal because Bridge's
// drains docs say a canceled drain is queued for return. DrainStateError is
// not terminal because Bridge is still investigating. DrainStateReturned,
// DrainStateUndeliverable and DrainStateRefundInFlight are not terminal
// because a refund follows or is under way. Unknown values are never
// terminal.
//
// IsTerminal is not a success check: it is also true for refunded, refund
// failed and deactivated drains. Only DrainStatePaymentProcessed means the
// funds reached the destination (CD-92).
func (s DrainState) IsTerminal() bool {
	switch s {
	case DrainStatePaymentProcessed, DrainStateRefunded, DrainStateRefundFailed,
		DrainStateDeactivated:
		return true
	default:
		return false
	}
}
