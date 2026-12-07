package staticmemos

// EventType is the kind of a static memo history event. It is an open enum:
// values the SDK does not name decode unchanged, are never normalized, and
// report IsKnown false. Values come from the type enum of the spec schema
// StaticMemoEvent.
//
// The spec's history event_type filter lists a different set, the virtual
// account values, with refund and not refunded. HistoryListParams sends any
// EventType unchanged and Bridge decides: it refused event_type=refunded
// with 400 invalid_parameters and accepted refund, observed in sandbox on
// 2026-12-07 (CD-95).
type EventType string

// Event types the SDK names.
const (
	// EventTypeFundsReceived is a deposit Bridge has received.
	EventTypeFundsReceived EventType = "funds_received"
	// EventTypePaymentSubmitted is a payment to the destination that Bridge has submitted.
	EventTypePaymentSubmitted EventType = "payment_submitted"
	// EventTypePaymentProcessed is a payment to the destination that has completed.
	EventTypePaymentProcessed EventType = "payment_processed"
	// EventTypeInReview is a deposit held for review.
	EventTypeInReview EventType = "in_review"
	// EventTypeRefunded is a deposit refunded to its sender.
	EventTypeRefunded EventType = "refunded"
	// EventTypeRefundInFlight is a refund that is under way.
	EventTypeRefundInFlight EventType = "refund_in_flight"
	// EventTypeRefundFailed is a refund that failed.
	EventTypeRefundFailed EventType = "refund_failed"
	// EventTypeAccountUpdate is a change to the static memo.
	EventTypeAccountUpdate EventType = "account_update"
)

// IsKnown reports whether t is one of the EventType constants, matched
// exactly.
func (t EventType) IsKnown() bool {
	switch t {
	case EventTypeFundsReceived, EventTypePaymentSubmitted, EventTypePaymentProcessed, EventTypeInReview,
		EventTypeRefunded, EventTypeRefundInFlight, EventTypeRefundFailed, EventTypeAccountUpdate:
		return true
	}
	return false
}
