package virtualaccounts

// EventType is the kind of a virtual account history event. It is an open
// enum: values the SDK does not name decode unchanged, are never normalized,
// and report IsKnown false. Values come from the spec schema
// VirtualAccountEventType.
//
// The spec's history event_type filter lists only 11 of these values: it
// leaves out funds_scheduled and funds_below_threshold.
type EventType string

// Event types the SDK names.
const (
	// EventTypeFundsScheduled is a deposit scheduled to arrive but not received yet.
	EventTypeFundsScheduled EventType = "funds_scheduled"
	// EventTypeFundsReceived is a deposit Bridge has received.
	EventTypeFundsReceived EventType = "funds_received"
	// EventTypeFundsBelowThreshold is a deposit too small to pay out, carried forward to a later payment.
	EventTypeFundsBelowThreshold EventType = "funds_below_threshold"
	// EventTypePaymentSubmitted is a payment to the destination that Bridge has submitted.
	EventTypePaymentSubmitted EventType = "payment_submitted"
	// EventTypePaymentProcessed is a payment to the destination that has completed.
	EventTypePaymentProcessed EventType = "payment_processed"
	// EventTypeInReview is a deposit held for review.
	EventTypeInReview EventType = "in_review"
	// EventTypeRefund is a deposit refunded to its sender.
	EventTypeRefund EventType = "refund"
	// EventTypeRefundInFlight is a refund that is under way.
	EventTypeRefundInFlight EventType = "refund_in_flight"
	// EventTypeRefundFailed is a refund that failed.
	EventTypeRefundFailed EventType = "refund_failed"
	// EventTypeMicrodeposit is a microdeposit to the virtual account.
	EventTypeMicrodeposit EventType = "microdeposit"
	// EventTypeAccountUpdate is a change to the virtual account.
	EventTypeAccountUpdate EventType = "account_update"
	// EventTypeDeactivation is the virtual account being deactivated.
	EventTypeDeactivation EventType = "deactivation"
	// EventTypeActivation is the virtual account being activated.
	EventTypeActivation EventType = "activation"
)

// IsKnown reports whether t is one of the EventType constants, matched
// exactly.
func (t EventType) IsKnown() bool {
	switch t {
	case EventTypeFundsScheduled, EventTypeFundsReceived, EventTypeFundsBelowThreshold,
		EventTypePaymentSubmitted, EventTypePaymentProcessed, EventTypeInReview,
		EventTypeRefund, EventTypeRefundInFlight, EventTypeRefundFailed,
		EventTypeMicrodeposit, EventTypeAccountUpdate, EventTypeDeactivation, EventTypeActivation:
		return true
	}
	return false
}
