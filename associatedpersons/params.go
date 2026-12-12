package associatedpersons

import (
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/massigerardi/bridgexyz-sdk/shared"
)

// Validation messages. None echoes the value.
const (
	messageRequired    = "is required"
	messageCountryCode = "must be an ISO 3166-1 alpha-3 code"
)

// CreateParams is the body of Create. It covers every property of the spec
// schema AssociatedPerson.
//
// CreateParams is PII. Every fmt verb prints
// associatedpersons.CreateParams{[REDACTED]} and slog prints [REDACTED]. Its
// JSON encoding is the request-body wire format and is not redacted.
type CreateParams struct {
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
	// business. It is always sent, false included (APR-02, CD-40).
	HasOwnership bool `json:"has_ownership"`
	// HasControl reports whether the person has significant control over the
	// business. It is always sent, false included (APR-02, CD-40).
	HasControl bool `json:"has_control"`
	// IsSigner reports whether the person can authorize transactions for the
	// business. It is always sent, false included (APR-02, CD-40).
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

// Validate returns a *shared.ValidationError for the first structural problem
// and nil otherwise (D-03). It checks that p is not nil, that FirstName,
// LastName and Email are not blank, that BirthDate is set, that
// IdentifyingInformation holds at least one valid item, that both addresses
// have a street line of at least 4 characters, a city, an alpha-3 country and
// a subdivision of at most 3 characters, that Nationality and Nationalities
// are alpha-3 codes, that PlaceOfBirth and Documents are valid and that
// OwnershipPercentage is 0 to 100. Bridge's KYC rules are left to Bridge.
// Messages never echo a value. It runs before any I/O.
func (p *CreateParams) Validate() error {
	if p == nil {
		return &shared.ValidationError{Field: "params", Message: messageRequired}
	}
	if err := p.validateIdentity(); err != nil {
		return err
	}
	if err := validateAddress("residential_address", p.ResidentialAddress); err != nil {
		return err
	}
	if p.TransliteratedResidentialAddress != nil {
		if err := validateAddress("transliterated_residential_address", *p.TransliteratedResidentialAddress); err != nil {
			return err
		}
	}
	return p.validateOptional()
}

// validateIdentity checks the required name, email, birth date and
// identifying information.
func (p *CreateParams) validateIdentity() error {
	required := []struct{ field, value string }{
		{"first_name", p.FirstName},
		{"last_name", p.LastName},
		{"email", p.Email},
	}
	for _, item := range required {
		if strings.TrimSpace(item.value) == "" {
			return &shared.ValidationError{Field: item.field, Message: messageRequired}
		}
	}
	if p.BirthDate.IsZero() {
		return &shared.ValidationError{Field: "birth_date", Message: messageRequired}
	}
	if len(p.IdentifyingInformation) == 0 {
		return &shared.ValidationError{Field: "identifying_information", Message: "must list at least one item"}
	}
	for index, item := range p.IdentifyingInformation {
		if err := item.Validate(indexed("identifying_information", index)); err != nil {
			return err
		}
	}
	return nil
}

// validateOptional checks the optional nationality, place of birth,
// documents and ownership percentage when they are set.
func (p *CreateParams) validateOptional() error {
	if p.Nationality != "" && !shared.IsCountryCode(p.Nationality) {
		return &shared.ValidationError{Field: "nationality", Message: messageCountryCode}
	}
	for index, nationality := range p.Nationalities {
		if !shared.IsCountryCode(nationality) {
			return &shared.ValidationError{Field: indexed("nationalities", index), Message: messageCountryCode}
		}
	}
	if p.PlaceOfBirth != nil {
		if err := p.PlaceOfBirth.Validate("place_of_birth"); err != nil {
			return err
		}
	}
	for index, document := range p.Documents {
		if err := document.Validate(indexed("documents", index)); err != nil {
			return err
		}
	}
	if p.OwnershipPercentage != nil && (*p.OwnershipPercentage < 0 || *p.OwnershipPercentage > 100) {
		return &shared.ValidationError{Field: "ownership_percentage", Message: "must be 0 to 100"}
	}
	return nil
}

// validateAddress checks the structure of an Address2025WinterRefresh address
// at field: a street line of at least 4 characters, a city, an alpha-3
// country and a subdivision of at most 3 characters.
func validateAddress(field string, address shared.Address) error {
	if utf8.RuneCountInString(address.StreetLine1) < 4 {
		return &shared.ValidationError{Field: field + ".street_line_1", Message: "must be at least 4 characters"}
	}
	if strings.TrimSpace(address.City) == "" {
		return &shared.ValidationError{Field: field + ".city", Message: messageRequired}
	}
	if !shared.IsCountryCode(address.Country) {
		return &shared.ValidationError{Field: field + ".country", Message: messageCountryCode}
	}
	if utf8.RuneCountInString(address.Subdivision) > 3 {
		return &shared.ValidationError{Field: field + ".subdivision", Message: "must be 1 to 3 characters"}
	}
	return nil
}

// indexed returns field followed by "[index]", such as "documents[0]".
func indexed(field string, index int) string {
	return field + "[" + strconv.Itoa(index) + "]"
}
