package prefundedaccounts

// EventType is the kind of a prefunded account history event. It is an open
// enum: values the SDK does not name, including refunded_transfer or any
// other spelling of the named values, decode unchanged, are never
// normalized, and report IsKnown false. Values come from the type enum of
// the spec schema PrefundedAccountHistory, where refunded transfer contains
// a space (CD-98).
type EventType string

// Event types the SDK names.
const (
	// EventTypeFunding is money added to the prefunded account.
	EventTypeFunding EventType = "funding"
	// EventTypeRefundedTransfer is a transfer refunded to the prefunded
	// account. The space is part of the value.
	EventTypeRefundedTransfer EventType = "refunded transfer"
)

// IsKnown reports whether t is one of the EventType constants, matched
// exactly.
func (t EventType) IsKnown() bool {
	switch t {
	case EventTypeFunding, EventTypeRefundedTransfer:
		return true
	}
	return false
}
