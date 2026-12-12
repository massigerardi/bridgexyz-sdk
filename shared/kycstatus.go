package shared

// KYCStatus is the status of a customer's KYC or KYB review as kyc_status
// reports it, such as "approved". It is an open set: unknown values decode
// unchanged and are never normalized, and IsKnown reports whether the SDK
// names the value. Values come from the spec schema KycStatus
// (docs/SCHEMA-MAP.md, shared types). The simulate approval answered
// "active", observed in sandbox on 2026-12-05, which decodes without error but
// is not known (CD-33).
type KYCStatus string

// KYC statuses the SDK names.
const (
	// KYCStatusNotStarted is a review that has not started.
	KYCStatusNotStarted KYCStatus = "not_started"
	// KYCStatusIncomplete is a review that still needs information from the
	// customer.
	KYCStatusIncomplete KYCStatus = "incomplete"
	// KYCStatusAwaitingQuestionnaire is a review waiting for the customer's
	// questionnaire.
	KYCStatusAwaitingQuestionnaire KYCStatus = "awaiting_questionnaire"
	// KYCStatusAwaitingUBO is a review waiting for the ultimate beneficial
	// owners.
	KYCStatusAwaitingUBO KYCStatus = "awaiting_ubo"
	// KYCStatusUnderReview is a review Bridge is processing.
	KYCStatusUnderReview KYCStatus = "under_review"
	// KYCStatusApproved is an approved review. It is the only KYC status
	// that means approved.
	KYCStatusApproved KYCStatus = "approved"
	// KYCStatusRejected is a rejected review.
	KYCStatusRejected KYCStatus = "rejected"
	// KYCStatusPaused is a customer Bridge has paused.
	KYCStatusPaused KYCStatus = "paused"
	// KYCStatusOffboarded is a customer Bridge has offboarded.
	KYCStatusOffboarded KYCStatus = "offboarded"
	// KYCStatusDepositsRestricted is a customer whose deposits Bridge has
	// restricted.
	KYCStatusDepositsRestricted KYCStatus = "deposits_restricted"
)

// IsKnown reports whether s is one of the KYCStatus constants.
func (s KYCStatus) IsKnown() bool {
	switch s {
	case KYCStatusNotStarted, KYCStatusIncomplete,
		KYCStatusAwaitingQuestionnaire, KYCStatusAwaitingUBO,
		KYCStatusUnderReview, KYCStatusApproved, KYCStatusRejected,
		KYCStatusPaused, KYCStatusOffboarded, KYCStatusDepositsRestricted:
		return true
	default:
		return false
	}
}

// IsTerminal reports whether s is KYCStatusApproved, KYCStatusRejected or
// KYCStatusOffboarded. Terminal means the onboarding outcome is reached, so
// polling can stop. It does not mean permanent: Bridge can later pause or
// offboard an approved customer. KYCStatusPaused and
// KYCStatusDepositsRestricted are not terminal because Bridge can lift them,
// and unknown values are never terminal (CD-32).
//
// IsTerminal is not an access or approval check: it is also true for
// KYCStatusRejected and KYCStatusOffboarded. Only KYCStatusApproved means
// approved.
func (s KYCStatus) IsTerminal() bool {
	switch s {
	case KYCStatusApproved, KYCStatusRejected, KYCStatusOffboarded:
		return true
	default:
		return false
	}
}
