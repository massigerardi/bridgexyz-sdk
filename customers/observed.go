package customers

import (
	"fmt"
	"io"
	"log/slog"

	"github.com/massigerardi/bridgexyz-sdk/shared"
)

// redactedRejectionReason is what fmt prints for a RejectionReason.
const redactedRejectionReason = "customers.RejectionReason{[REDACTED]}"

// CapabilityState is the state of one of a customer's capabilities. It is an
// open enum: values the SDK does not name decode without error and report
// IsKnown false. Values come from the spec schema CustomerCapabilityState.
type CapabilityState string

// Capability states the SDK names.
const (
	// CapabilityStatePending means Bridge has not decided the capability yet.
	CapabilityStatePending CapabilityState = "pending"
	// CapabilityStateActive means the capability is granted.
	CapabilityStateActive CapabilityState = "active"
	// CapabilityStateInactive means the capability is not available.
	CapabilityStateInactive CapabilityState = "inactive"
	// CapabilityStateRejected means the capability was refused.
	CapabilityStateRejected CapabilityState = "rejected"
)

// IsKnown reports whether s is one of the CapabilityState constants, matched
// exactly.
func (s CapabilityState) IsKnown() bool {
	switch s {
	case CapabilityStatePending, CapabilityStateActive, CapabilityStateInactive, CapabilityStateRejected:
		return true
	}
	return false
}

// Capabilities reports the state of a customer's payin and payout
// capabilities.
//
// Deprecated: Bridge deprecates capabilities; read the customer's
// Endorsements instead.
type Capabilities struct {
	// PayinCrypto is the state of crypto payins.
	PayinCrypto CapabilityState `json:"payin_crypto"`
	// PayoutCrypto is the state of crypto payouts.
	PayoutCrypto CapabilityState `json:"payout_crypto"`
	// PayinFiat is the state of fiat payins.
	PayinFiat CapabilityState `json:"payin_fiat"`
	// PayoutFiat is the state of fiat payouts.
	PayoutFiat CapabilityState `json:"payout_fiat"`
}

// RejectionReason is one reason a customer's onboarding was rejected. Every
// fmt verb prints customers.RejectionReason{[REDACTED]}, because the
// developer reason is not for the customer and a reason can quote personal
// data.
//
// Deprecated: Bridge deprecates rejection_reasons on customers.
type RejectionReason struct {
	// DeveloperReason is the reason written for the developer. Bridge says
	// not to share it with the customer.
	DeveloperReason string `json:"developer_reason"`
	// Reason is the reason written for the customer.
	Reason string `json:"reason"`
	// CreatedAt is when the reason was recorded. Bridge may send null, which
	// decodes to the zero Timestamp.
	CreatedAt shared.Timestamp `json:"created_at"`
}

// AssociatedPersonRef is a business customer's reference to one of its
// associated persons, as listed on the customer. It is not the
// associatedpersons package's AssociatedPerson. String, GoString, Format and
// LogValue show only ID, never Email.
type AssociatedPersonRef struct {
	// ID is the associated person's id.
	ID string `json:"id"`
	// Email is the associated person's email address. It is never printed.
	Email string `json:"email"`
}

// String returns customers.RejectionReason{[REDACTED]}.
func (r RejectionReason) String() string {
	return redactedRejectionReason
}

// GoString returns customers.RejectionReason{[REDACTED]}.
func (r RejectionReason) GoString() string {
	return redactedRejectionReason
}

// Format writes customers.RejectionReason{[REDACTED]} for every verb and
// flag.
func (r RejectionReason) Format(state fmt.State, _ rune) {
	// fmt.State offers no way to report a write error from Format.
	_, _ = io.WriteString(state, redactedRejectionReason)
}

// LogValue returns [REDACTED] so slog never prints the reason.
func (r RejectionReason) LogValue() slog.Value {
	return slog.StringValue("[REDACTED]")
}

// String returns customers.AssociatedPersonRef{ID: ...}. It never shows
// Email.
func (p AssociatedPersonRef) String() string {
	return "customers.AssociatedPersonRef{ID: " + p.ID + "}"
}

// GoString returns String, so %#v never shows Email.
func (p AssociatedPersonRef) GoString() string {
	return p.String()
}

// Format writes GoString for %#v and String for every other verb and flag, so
// no verb can show Email.
func (p AssociatedPersonRef) Format(state fmt.State, verb rune) {
	text := p.String()
	if verb == 'v' && state.Flag('#') {
		text = p.GoString()
	}
	// fmt.State offers no way to report a write error from Format.
	_, _ = io.WriteString(state, text)
}

// LogValue returns a slog group of id. It never shows Email.
func (p AssociatedPersonRef) LogValue() slog.Value {
	return slog.GroupValue(slog.String("id", p.ID))
}
