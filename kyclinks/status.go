package kyclinks

// TosStatus is the status of a customer's terms of service acceptance on a
// KYC link, such as "pending". It is an open set: unknown values decode
// unchanged and are never normalized, and IsKnown reports whether the SDK
// names the value. Values come from the spec schema TosStatus.
type TosStatus string

// ToS statuses the SDK names.
const (
	// TosStatusPending is terms of service not yet accepted.
	TosStatusPending TosStatus = "pending"
	// TosStatusApproved is terms of service accepted.
	TosStatusApproved TosStatus = "approved"
)

// IsKnown reports whether s is one of the TosStatus constants.
func (s TosStatus) IsKnown() bool {
	switch s {
	case TosStatusPending, TosStatusApproved:
		return true
	default:
		return false
	}
}

// Type is the kind of customer a KYC link onboards, such as "individual". It
// is an open set: unknown values decode unchanged and are never normalized,
// and IsKnown reports whether the SDK names the value. Values come from the
// type property of the spec schema CreateKycLinks.
type Type string

// Customer types the SDK names.
const (
	// TypeIndividual is a person.
	TypeIndividual Type = "individual"
	// TypeBusiness is a business.
	TypeBusiness Type = "business"
)

// IsKnown reports whether t is one of the Type constants.
func (t Type) IsKnown() bool {
	switch t {
	case TypeIndividual, TypeBusiness:
		return true
	default:
		return false
	}
}
