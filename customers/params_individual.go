package customers

import "github.com/massigerardi/bridgexyz-sdk/shared"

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
	// terms of service. It is absent from the spec's request schemas. It was
	// accepted without a 4xx, observed in sandbox on 2026-12-05 (CD-35).
	HasAcceptedTermsOfService *bool `json:"has_accepted_terms_of_service,omitempty"`
	// IdentifyingInformation lists the customer's identity documents and
	// tax identification numbers.
	IdentifyingInformation []shared.IdentifyingInformation `json:"identifying_information,omitempty"`
	// Documents lists the customer's uploaded documents.
	Documents []shared.Document `json:"documents,omitempty"`
	// ClientReferenceID is the caller's own reference for the customer, 1 to
	// 256 characters.
	ClientReferenceID *string `json:"client_reference_id,omitempty"`
	// TransliteratedFirstName is the first name in Latin-1 characters,
	// required by Bridge when FirstName has other characters.
	TransliteratedFirstName *string `json:"transliterated_first_name,omitempty"`
	// TransliteratedMiddleName is the middle name in Latin-1 characters,
	// required by Bridge when MiddleName has other characters. It cannot be
	// sent when MiddleName is shared.Null.
	TransliteratedMiddleName *string `json:"transliterated_middle_name,omitempty"`
	// TransliteratedLastName is the last name in Latin-1 characters,
	// required by Bridge when LastName has other characters.
	TransliteratedLastName *string `json:"transliterated_last_name,omitempty"`
	// TransliteratedResidentialAddress is the residential address in
	// Latin-1 characters, required by Bridge when ResidentialAddress has
	// other characters.
	TransliteratedResidentialAddress *shared.Address `json:"transliterated_residential_address,omitempty"`
	// AccountPurpose is the primary purpose of the customer's account.
	AccountPurpose *AccountPurpose `json:"account_purpose,omitempty"`
	// AccountPurposeOther describes the account purpose, required by Bridge
	// when AccountPurpose is AccountPurposeOther.
	AccountPurposeOther *string `json:"account_purpose_other,omitempty"`
	// EmploymentStatus is the customer's current employment status.
	EmploymentStatus *EmploymentStatus `json:"employment_status,omitempty"`
	// ExpectedMonthlyPaymentsUSD is the expected monthly volume of payments
	// the customer sends or receives, as a range.
	ExpectedMonthlyPaymentsUSD *ExpectedMonthlyPayments `json:"expected_monthly_payments_usd,omitempty"`
	// ActingAsIntermediary reports whether the customer acts for a third
	// party. new(false) sends false.
	ActingAsIntermediary *bool `json:"acting_as_intermediary,omitempty"`
	// MostRecentOccupation is an occupation code from Bridge's occupation
	// list. The SDK sends any non-blank string and Bridge checks the code.
	MostRecentOccupation *string `json:"most_recent_occupation,omitempty"`
	// SourceOfFunds is the customer's source of funds.
	SourceOfFunds *SourceOfFunds `json:"source_of_funds,omitempty"`
	// Nationality is the legacy single nationality, an ISO 3166-1 alpha-3
	// code. Prefer Nationalities, which sends every nationality.
	Nationality *string `json:"nationality,omitempty"`
	// Nationalities lists every nationality the customer holds, as ISO
	// 3166-1 alpha-3 codes such as "USA".
	Nationalities []string `json:"nationalities,omitempty"`
	// PlaceOfBirth is the country and optional city where the customer was
	// born.
	PlaceOfBirth *shared.PlaceOfBirth `json:"place_of_birth,omitempty"`
	// LivenessCheckSelfies lists selfies for Bridge's liveness check.
	LivenessCheckSelfies []LivenessSelfie `json:"liveness_check_selfies,omitempty"`
	// VerifiedDatabaseAt is the write-only time a database identity check
	// was done, for EEA customers on reliance. The zero value is not sent.
	VerifiedDatabaseAt shared.Timestamp `json:"verified_database_at,omitzero"`
	// VerifiedGovIDAt is the write-only time a government id was verified,
	// for EEA customers on reliance. The zero value is not sent.
	VerifiedGovIDAt shared.Timestamp `json:"verified_govid_at,omitzero"`
	// VerifiedSelfieAt is the write-only time a selfie was verified, for EEA
	// customers on reliance. The zero value is not sent.
	VerifiedSelfieAt shared.Timestamp `json:"verified_selfie_at,omitzero"`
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
