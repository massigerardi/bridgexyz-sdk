package customers

// Status is a customer's onboarding status. It is an open enum: values the
// SDK does not name decode without error and report IsKnown false. Values
// come from the spec schema CustomerStatus.
type Status string

// Customer statuses the SDK names.
const (
	// StatusActive means the customer is approved. It is the only status
	// that does.
	StatusActive Status = "active"
	// StatusAwaitingQuestionnaire means Bridge waits for the customer's
	// questionnaire.
	StatusAwaitingQuestionnaire Status = "awaiting_questionnaire"
	// StatusAwaitingUBO means Bridge waits for the business's ultimate
	// beneficial owners.
	StatusAwaitingUBO Status = "awaiting_ubo"
	// StatusDepositsRestricted means the customer cannot make new deposits
	// because of activity on the platform.
	StatusDepositsRestricted Status = "deposits_restricted"
	// StatusIncomplete means the customer's onboarding data is incomplete.
	StatusIncomplete Status = "incomplete"
	// StatusNotStarted means the customer's onboarding has not started.
	StatusNotStarted Status = "not_started"
	// StatusOffboarded means the customer's account was reviewed and closed
	// because of suspicious activity.
	StatusOffboarded Status = "offboarded"
	// StatusPaused means the customer's account is under review because of
	// activity on the platform.
	StatusPaused Status = "paused"
	// StatusRejected means the customer's onboarding was rejected.
	StatusRejected Status = "rejected"
	// StatusUnderReview means Bridge is reviewing the customer.
	StatusUnderReview Status = "under_review"
)

// IsKnown reports whether s is one of the Status constants, matched exactly.
func (s Status) IsKnown() bool {
	switch s {
	case StatusActive, StatusAwaitingQuestionnaire, StatusAwaitingUBO,
		StatusDepositsRestricted, StatusIncomplete, StatusNotStarted,
		StatusOffboarded, StatusPaused, StatusRejected, StatusUnderReview:
		return true
	}
	return false
}

// IsTerminal reports whether s is StatusActive, StatusRejected or
// StatusOffboarded. Terminal means the onboarding outcome is reached, so
// polling can stop. It is not permanent: Bridge can later pause or offboard
// an active customer. StatusPaused and StatusDepositsRestricted are not
// terminal because Bridge can lift them, and unknown values are never
// terminal.
//
// IsTerminal is not an access or approval check: it is also true for
// StatusRejected and StatusOffboarded. Only StatusActive means the customer
// is approved. The KYC equivalent is shared.KYCStatus, where approval reads
// "approved" (CD-32).
func (s Status) IsTerminal() bool {
	switch s {
	case StatusActive, StatusRejected, StatusOffboarded:
		return true
	default:
		return false
	}
}

// Type is a customer's type. It is an open enum: values the SDK does not name
// decode without error and report IsKnown false.
type Type string

// Customer types the SDK names.
const (
	// TypeIndividual is an individual customer.
	TypeIndividual Type = "individual"
	// TypeBusiness is a business customer.
	TypeBusiness Type = "business"
)

// IsKnown reports whether t is one of the Type constants, matched exactly.
func (t Type) IsKnown() bool {
	switch t {
	case TypeIndividual, TypeBusiness:
		return true
	}
	return false
}

// EndorsementStatus is the status of a customer's endorsement. It is an open
// enum: values the SDK does not name decode without error and report IsKnown
// false. Values come from the spec schema Endorsement.
type EndorsementStatus string

// Endorsement statuses the SDK names.
const (
	// EndorsementStatusIncomplete means the endorsement still has
	// requirements to meet.
	EndorsementStatusIncomplete EndorsementStatus = "incomplete"
	// EndorsementStatusApproved means the endorsement is granted.
	EndorsementStatusApproved EndorsementStatus = "approved"
	// EndorsementStatusRevoked means the endorsement was withdrawn.
	EndorsementStatusRevoked EndorsementStatus = "revoked"
)

// IsKnown reports whether s is one of the EndorsementStatus constants,
// matched exactly.
func (s EndorsementStatus) IsKnown() bool {
	switch s {
	case EndorsementStatusIncomplete, EndorsementStatusApproved, EndorsementStatusRevoked:
		return true
	}
	return false
}
