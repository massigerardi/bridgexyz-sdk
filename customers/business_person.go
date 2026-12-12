package customers

import "github.com/massigerardi/bridgexyz-sdk/shared"

// BusinessAssociatedPerson is an owner, controller or signer sent inside a
// business create (CreateBusinessParams.AssociatedPersons). It covers every
// property of the spec schema AssociatedPerson, with the same fields as
// associatedpersons.CreateParams.
//
// HasOwnership, HasControl and IsSigner are always sent, false included.
// Bridge refuses a person whose three flags are all false (CD-40); the SDK
// leaves that rule to Bridge (D-03), whose 400 surfaces as *shared.APIError.
//
// A BusinessAssociatedPerson is PII. Every fmt verb prints
// customers.BusinessAssociatedPerson{[REDACTED]} and slog prints [REDACTED].
// Its JSON encoding is the request-body wire format and is not redacted.
type BusinessAssociatedPerson struct {
	// FirstName is the person's first name. Required.
	FirstName string `json:"first_name"`
	// MiddleName is the person's optional middle name.
	MiddleName string `json:"middle_name,omitempty"`
	// LastName is the person's last name. Required.
	LastName string `json:"last_name"`
	// TransliteratedFirstName is the optional Latin-script first name.
	TransliteratedFirstName string `json:"transliterated_first_name,omitempty"`
	// TransliteratedMiddleName is the optional Latin-script middle name.
	TransliteratedMiddleName string `json:"transliterated_middle_name,omitempty"`
	// TransliteratedLastName is the optional Latin-script last name.
	TransliteratedLastName string `json:"transliterated_last_name,omitempty"`
	// Email is the person's email address. Required.
	Email string `json:"email"`
	// Phone is the person's optional phone number.
	Phone string `json:"phone,omitempty"`
	// ResidentialAddress is the person's residential address. Required. It
	// uses Subdivision, not State.
	ResidentialAddress shared.Address `json:"residential_address"`
	// TransliteratedResidentialAddress is the optional Latin-script
	// residential address. It uses Subdivision, not State.
	TransliteratedResidentialAddress *shared.Address `json:"transliterated_residential_address,omitempty"`
	// BirthDate is the person's date of birth. Required.
	BirthDate shared.Date `json:"birth_date"`
	// Nationality is the optional ISO 3166-1 alpha-3 code of the person's
	// nationality, such as "USA".
	Nationality string `json:"nationality,omitempty"`
	// Nationalities lists the optional ISO 3166-1 alpha-3 codes of every
	// nationality the person holds.
	Nationalities []string `json:"nationalities,omitempty"`
	// PlaceOfBirth is the optional country and city of birth.
	PlaceOfBirth *shared.PlaceOfBirth `json:"place_of_birth,omitempty"`
	// HasOwnership reports whether the person owns at least 25% of the
	// business. It is always sent, false included (CD-40).
	HasOwnership bool `json:"has_ownership"`
	// HasControl reports whether the person has significant control over the
	// business. It is always sent, false included (CD-40).
	HasControl bool `json:"has_control"`
	// IsSigner reports whether the person can authorize transactions for the
	// business. It is always sent, false included (CD-40).
	IsSigner bool `json:"is_signer"`
	// IsDirector optionally reports whether the person is a director of the
	// business. Nil omits it.
	IsDirector *bool `json:"is_director,omitempty"`
	// Title is the person's optional job title.
	Title string `json:"title,omitempty"`
	// OwnershipPercentage is the optional percentage of the business the
	// person owns, 0 to 100. Nil omits it.
	OwnershipPercentage *int `json:"ownership_percentage,omitempty"`
	// VerifiedDatabaseAt is the optional time the person was verified against
	// a database. The zero value is omitted.
	VerifiedDatabaseAt shared.Timestamp `json:"verified_database_at,omitzero"`
	// AttestedOwnershipStructureAt is the optional time the ownership
	// structure was attested. The zero value is omitted.
	AttestedOwnershipStructureAt shared.Timestamp `json:"attested_ownership_structure_at,omitzero"`
	// VerifiedAccountAuthorizationAt is the optional time the person's
	// account authorization was verified. The zero value is omitted.
	VerifiedAccountAuthorizationAt shared.Timestamp `json:"verified_account_authorization_at,omitzero"`
	// RelationshipEstablishedAt is the optional time the relationship with
	// the person was established. The zero value is omitted.
	RelationshipEstablishedAt shared.Timestamp `json:"relationship_established_at,omitzero"`
	// VerifiedGovIDAt is the optional time the person's government id was
	// verified. The zero value is omitted.
	VerifiedGovIDAt shared.Timestamp `json:"verified_govid_at,omitzero"`
	// VerifiedSelfieAt is the optional time the person's selfie was verified.
	// The zero value is omitted.
	VerifiedSelfieAt shared.Timestamp `json:"verified_selfie_at,omitzero"`
	// IdentifyingInformation lists the person's identifying documents or tax
	// identification numbers. At least one is required.
	IdentifyingInformation []shared.IdentifyingInformation `json:"identifying_information"`
	// Documents lists the person's optional uploaded documents.
	Documents []shared.Document `json:"documents,omitempty"`
}
