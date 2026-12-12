package customers

import (
	"encoding/json"

	"github.com/massigerardi/bridgexyz-sdk/shared"
)

// Customer is a Bridge customer, individual or business.
//
// Only StatusActive means the customer is approved. Fields the SDK does not
// model yet are reachable through RawJSON, which returns the unredacted
// response; do not log it.
//
// String, GoString, Format and LogValue show only ID, Type, Status,
// HasAcceptedTermsOfService and the endorsement names and statuses. Names,
// email, ClientReferenceID, the ToS link, the addresses, associated persons'
// emails, rejection reasons and the raw bytes never print.
type Customer struct {
	shared.Raw
	// ID is the customer's id.
	ID string `json:"id"`
	// Type is the customer's type. It was observed in sandbox on 2026-12-05
	// and is absent from the spec's Customer schema (D-06, CD-37).
	Type Type `json:"type"`
	// Status is the customer's onboarding status. Only StatusActive means
	// approved.
	Status Status `json:"status"`
	// FirstName is the individual's first name.
	FirstName string `json:"first_name"`
	// MiddleName is the individual's middle name.
	MiddleName string `json:"middle_name"`
	// LastName is the individual's last name.
	LastName string `json:"last_name"`
	// Email is the customer's email address.
	Email string `json:"email"`
	// HasAcceptedTermsOfService reports whether the customer accepted
	// Bridge's terms of service.
	HasAcceptedTermsOfService bool `json:"has_accepted_terms_of_service"`
	// ClientReferenceID is the caller's own reference for the customer.
	ClientReferenceID string `json:"client_reference_id"`
	// Endorsements lists the customer's endorsements and their statuses.
	Endorsements []Endorsement `json:"endorsements"`
	// CreatedAt is when the customer was created.
	CreatedAt shared.Timestamp `json:"created_at"`
	// UpdatedAt is when the customer was last updated.
	UpdatedAt shared.Timestamp `json:"updated_at"`
	// Capabilities reports the state of the customer's payin and payout
	// capabilities.
	//
	// Deprecated: Bridge deprecates capabilities; read Endorsements instead.
	Capabilities *Capabilities `json:"capabilities"`
	// RequirementsDue lists what the customer must still provide, such as
	// "external_account".
	//
	// Deprecated: Bridge deprecates requirements_due; read each
	// Endorsement's Requirements instead.
	RequirementsDue []string `json:"requirements_due"`
	// FutureRequirementsDue lists what the customer will have to provide.
	//
	// Deprecated: Bridge deprecates future_requirements_due; read each
	// Endorsement's FutureRequirements instead.
	FutureRequirementsDue []string `json:"future_requirements_due"`
	// RejectionReasons lists why the customer's onboarding was rejected. It
	// is never printed.
	//
	// Deprecated: Bridge deprecates rejection_reasons on customers.
	RejectionReasons []RejectionReason `json:"rejection_reasons"`
	// PersonaInquiryType is the kind of identity inquiry behind the
	// customer, such as "business". It was observed in sandbox on
	// 2026-10-30, not in the spec (CD-37).
	PersonaInquiryType string `json:"persona_inquiry_type"`
	// TosLinkURL is the URL of the hosted terms of service acceptance. It is
	// never printed. It was observed in sandbox on 2026-10-30, not in the
	// spec (CD-37), and is absent from some responses.
	TosLinkURL string `json:"tos_link"`
	// AssociatedPersons lists the business's associated persons by id and
	// email. It was observed in sandbox on 2026-10-30, not in the spec
	// (CD-37).
	AssociatedPersons []AssociatedPersonRef `json:"associated_persons"`
	// PhysicalAddress is the business's physical address, possibly partial
	// with null parts that decode to "". It was observed in sandbox on
	// 2026-10-30, not in the spec (CD-37).
	PhysicalAddress *shared.Address `json:"physical_address"`
	// RegisteredAddress is the business's registered address, possibly
	// partial with null parts that decode to "". It was observed in sandbox
	// on 2026-10-30, not in the spec (CD-37).
	RegisteredAddress *shared.Address `json:"registered_address"`
}

// Endorsement is one of a customer's endorsements, its status and its
// requirements.
type Endorsement struct {
	// Name is the endorsement.
	Name shared.Endorsement `json:"name"`
	// Status is the endorsement's status.
	Status EndorsementStatus `json:"status"`
	// Requirements lists what the endorsement has and still needs.
	Requirements *EndorsementRequirements `json:"requirements"`
	// AdditionalRequirements lists the endorsement's outstanding
	// requirements, such as "kyc_approval". It was observed in sandbox on
	// 2026-10-27 on incomplete endorsements.
	//
	// Deprecated: Bridge deprecates additional_requirements; read
	// Requirements instead.
	AdditionalRequirements []string `json:"additional_requirements"`
	// FutureRequirements lists requirements Bridge will enforce from an
	// effective date. Items stay raw JSON so shape drift never fails a
	// decode.
	FutureRequirements []json.RawMessage `json:"future_requirements"`
}
