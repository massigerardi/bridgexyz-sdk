package customers

// BusinessType is how a business is legally registered. It is an open enum:
// values the SDK does not name are sent and decode without error and report
// IsKnown false. Values come from the business_type enum of the spec schema
// UpdateBusinessCustomerPayload.
type BusinessType string

// Business types the SDK names.
const (
	// BusinessTypeCooperative is a cooperative.
	BusinessTypeCooperative BusinessType = "cooperative"
	// BusinessTypeCorporation is a corporation.
	BusinessTypeCorporation BusinessType = "corporation"
	// BusinessTypeLLC is a limited liability company.
	BusinessTypeLLC BusinessType = "llc"
	// BusinessTypeOther is any other legal form.
	BusinessTypeOther BusinessType = "other"
	// BusinessTypePartnership is a partnership.
	BusinessTypePartnership BusinessType = "partnership"
	// BusinessTypeSoleProp is a sole proprietorship.
	BusinessTypeSoleProp BusinessType = "sole_prop"
	// BusinessTypeTrust is a trust.
	BusinessTypeTrust BusinessType = "trust"
)

// IsKnown reports whether b is one of the BusinessType constants, matched
// exactly.
func (b BusinessType) IsKnown() bool {
	switch b {
	case BusinessTypeCooperative, BusinessTypeCorporation, BusinessTypeLLC,
		BusinessTypeOther, BusinessTypePartnership, BusinessTypeSoleProp, BusinessTypeTrust:
		return true
	}
	return false
}
