package customers

import "github.com/massigerardi/bridge-sdk/shared"

// CreateBusinessParams is the body of a business customer create.
//
// Every field is optional and unset fields are never sent. Set scalars with
// new(value), such as BusinessLegalName: new("Acme Inc."). Validate checks
// structure only; Bridge decides which fields each endorsement requires.
//
// The params carry PII: every fmt verb prints
// customers.CreateBusinessParams{[REDACTED]} and slog prints [REDACTED].
type CreateBusinessParams struct {
	// BusinessLegalName is the business's official registered name.
	BusinessLegalName *string `json:"business_legal_name,omitempty"`
	// BusinessTradeName is the name the business trades under (DBA).
	BusinessTradeName *string `json:"business_trade_name,omitempty"`
	// BusinessDescription is a brief summary of the business.
	BusinessDescription *string `json:"business_description,omitempty"`
	// Email is the business's primary email address.
	Email *string `json:"email,omitempty"`
	// Phone is the business's primary phone number, such as "+12223334444".
	Phone *string `json:"phone,omitempty"`
	// BusinessType is how the business is legally registered.
	BusinessType *BusinessType `json:"business_type,omitempty"`
	// PrimaryWebsite is the business's primary website or web presence.
	PrimaryWebsite *string `json:"primary_website,omitempty"`
	// OtherWebsites lists the business's other websites and social media
	// handles.
	OtherWebsites []string `json:"other_websites,omitempty"`
	// RegisteredAddress is the business's official registered address.
	// Bridge reads its Subdivision, not State.
	RegisteredAddress *shared.Address `json:"registered_address,omitempty"`
	// PhysicalAddress is the address of the business's primary place of
	// business. Bridge reads its Subdivision, not State.
	PhysicalAddress *shared.Address `json:"physical_address,omitempty"`
	// SignedAgreementID is the id of the terms of service agreement the
	// business signed.
	SignedAgreementID *string `json:"signed_agreement_id,omitempty"`
	// Endorsements lists the endorsements requested for the customer.
	Endorsements []shared.Endorsement `json:"endorsements,omitempty"`
	// HasAcceptedTermsOfService reports that the customer accepted Bridge's
	// terms of service. It is absent from the spec's request schemas, and
	// the sandbox's handling of it is recorded in CD-35. The SDK promises no
	// effect of it on the customer's terms of service state.
	HasAcceptedTermsOfService *bool `json:"has_accepted_terms_of_service,omitempty"`
	// IdentifyingInformation lists the business's tax identification numbers
	// and registration documents.
	IdentifyingInformation []shared.IdentifyingInformation `json:"identifying_information,omitempty"`
	// Documents lists the business's uploaded documents, such as its
	// formation document or shareholder register.
	Documents []shared.Document `json:"documents,omitempty"`
	// IncorporationDate is the date the business was incorporated, sent as
	// yyyy-mm-dd. The zero value is not sent.
	IncorporationDate shared.Date `json:"incorporation_date,omitzero"`
	// AssociatedPersons lists the business's owners, controllers and
	// signers.
	AssociatedPersons []BusinessAssociatedPerson `json:"associated_persons,omitempty"`
	// ClientReferenceID is the caller's own reference for the customer, 1 to
	// 256 characters.
	ClientReferenceID *string `json:"client_reference_id,omitempty"`
}

// businessCreateBody is the wire body of a business create: "type" plus the
// fields of the embedded params.
type businessCreateBody struct {
	Type string `json:"type"`
	*CreateBusinessParams
}

// createBody returns the wire body with type "business", sharing p rather
// than copying or changing it.
func (p *CreateBusinessParams) createBody() any {
	return businessCreateBody{Type: string(TypeBusiness), CreateBusinessParams: p}
}
