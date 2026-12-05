package customers

import "github.com/massigerardi/bridge-sdk/shared"

// CreateIndividualParams is the body of an individual customer create.
//
// Every field is optional and unset fields are never sent. Set scalars with
// new(value), such as FirstName: new("Ada"). MiddleName takes
// shared.Some(value) to send a value or shared.Null[string]() to send null.
// Validate checks structure only; Bridge decides which fields each
// endorsement requires.
//
// The params carry PII: every fmt verb prints
// customers.CreateIndividualParams{[REDACTED]} and slog prints [REDACTED].
type CreateIndividualParams struct {
	// FirstName is the customer's first name.
	FirstName *string `json:"first_name,omitempty"`
	// MiddleName is the customer's middle name. It is the only field that
	// can be sent as null.
	MiddleName shared.Nullable[string] `json:"middle_name,omitzero"`
	// LastName is the customer's last name.
	LastName *string `json:"last_name,omitempty"`
	// Email is the customer's email address.
	Email *string `json:"email,omitempty"`
	// Phone is the customer's phone number, such as "+12223334444".
	Phone *string `json:"phone,omitempty"`
	// ResidentialAddress is the customer's residential address. Bridge
	// reads its Subdivision, not State.
	ResidentialAddress *shared.Address `json:"residential_address,omitempty"`
	// BirthDate is the customer's date of birth, sent as yyyy-mm-dd. The
	// zero value is not sent.
	BirthDate shared.Date `json:"birth_date,omitzero"`
	// SignedAgreementID is the id of the terms of service agreement the
	// customer signed.
	SignedAgreementID *string `json:"signed_agreement_id,omitempty"`
	// Endorsements lists the endorsements requested for the customer.
	Endorsements []shared.Endorsement `json:"endorsements,omitempty"`
	// HasAcceptedTermsOfService reports that the customer accepted Bridge's
	// terms of service. It is absent from the spec's request schemas, and
	// the sandbox's handling of it is recorded in CD-35.
	HasAcceptedTermsOfService *bool `json:"has_accepted_terms_of_service,omitempty"`
	// IdentifyingInformation lists the customer's identity documents and
	// tax identification numbers.
	IdentifyingInformation []shared.IdentifyingInformation `json:"identifying_information,omitempty"`
	// Documents lists the customer's uploaded documents.
	Documents []shared.Document `json:"documents,omitempty"`
	// ClientReferenceID is the caller's own reference for the customer, 1 to
	// 256 characters.
	ClientReferenceID *string `json:"client_reference_id,omitempty"`
}

// individualCreateBody is the wire body of an individual create: "type"
// plus the fields of the embedded params.
type individualCreateBody struct {
	Type string `json:"type"`
	*CreateIndividualParams
}

// createBody returns the wire body with type "individual", sharing p rather
// than copying or changing it.
func (p *CreateIndividualParams) createBody() any {
	return individualCreateBody{Type: string(TypeIndividual), CreateIndividualParams: p}
}
