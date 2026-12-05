package customers

import "github.com/massigerardi/bridge-sdk/shared"

// Customer is a Bridge customer, individual or business.
//
// Only StatusActive means the customer is approved. Fields the SDK does not
// model yet are reachable through RawJSON, which returns the unredacted
// response; do not log it.
//
// String, GoString, Format and LogValue show only ID, Type, Status,
// HasAcceptedTermsOfService and the endorsement names and statuses. Names,
// email, ClientReferenceID and the raw bytes never print.
type Customer struct {
	shared.Raw
	// ID is the customer's id.
	ID string `json:"id"`
	// Type is the customer's type. It is observed in sandbox and absent from
	// the spec's Customer schema (D-06).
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
}

// Endorsement is one of a customer's endorsements and its status.
type Endorsement struct {
	// Name is the endorsement.
	Name shared.Endorsement `json:"name"`
	// Status is the endorsement's status.
	Status EndorsementStatus `json:"status"`
}
