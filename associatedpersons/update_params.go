package associatedpersons

import (
	"fmt"
	"io"
	"log/slog"
	"strings"

	"github.com/massigerardi/bridgexyz-sdk/shared"
)

// redactedUpdateParams is what fmt prints for an UpdateParams.
const redactedUpdateParams = "associatedpersons.UpdateParams{" + redacted + "}"

// UpdateParams is the body of Update and UpdateByID. It covers the same
// properties of the spec schema AssociatedPerson as CreateParams, but every
// field is optional and only the fields the caller sets are sent, so stored
// data the caller leaves unset is never overwritten. It is a separate type
// from CreateParams for that reason. Set a field with new(value), such as
// HasControl: new(false).
//
// UpdateParams is PII. Every fmt verb prints
// associatedpersons.UpdateParams{[REDACTED]} and slog prints [REDACTED]. Its
// JSON encoding is the request-body wire format and is not redacted.
type UpdateParams struct {
	// FirstName is the person's first name. Nil omits it; a blank value is
	// refused.
	FirstName *string `json:"first_name,omitempty"`
	// MiddleName is the person's middle name. Nil omits it.
	MiddleName *string `json:"middle_name,omitempty"`
	// LastName is the person's last name. Nil omits it; a blank value is
	// refused.
	LastName *string `json:"last_name,omitempty"`
	// TransliteratedFirstName is the Latin-script first name. Nil omits it.
	TransliteratedFirstName *string `json:"transliterated_first_name,omitempty"`
	// TransliteratedMiddleName is the Latin-script middle name. Nil omits it.
	TransliteratedMiddleName *string `json:"transliterated_middle_name,omitempty"`
	// TransliteratedLastName is the Latin-script last name. Nil omits it.
	TransliteratedLastName *string `json:"transliterated_last_name,omitempty"`
	// Email is the person's email address. Nil omits it; a blank value is
	// refused.
	Email *string `json:"email,omitempty"`
	// Phone is the person's phone number. Nil omits it.
	Phone *string `json:"phone,omitempty"`
	// ResidentialAddress is the person's residential address. It uses
	// Subdivision, not State. Nil omits it.
	ResidentialAddress *shared.Address `json:"residential_address,omitempty"`
	// TransliteratedResidentialAddress is the Latin-script residential
	// address. It uses Subdivision, not State. Nil omits it.
	TransliteratedResidentialAddress *shared.Address `json:"transliterated_residential_address,omitempty"`
	// BirthDate is the person's date of birth. The zero value is omitted.
	BirthDate shared.Date `json:"birth_date,omitzero"`
	// Nationality is the ISO 3166-1 alpha-3 code of the person's nationality,
	// such as "USA". Nil omits it.
	Nationality *string `json:"nationality,omitempty"`
	// Nationalities lists the ISO 3166-1 alpha-3 codes of every nationality
	// the person holds. An empty list is omitted.
	Nationalities []string `json:"nationalities,omitempty"`
	// PlaceOfBirth is the country and city of birth. Nil omits it.
	PlaceOfBirth *shared.PlaceOfBirth `json:"place_of_birth,omitempty"`
	// HasOwnership reports whether the person owns at least 25% of the
	// business. Nil omits it; new(false) sends false.
	HasOwnership *bool `json:"has_ownership,omitempty"`
	// HasControl reports whether the person has significant control over the
	// business. Nil omits it; new(false) sends false.
	HasControl *bool `json:"has_control,omitempty"`
	// IsSigner reports whether the person can authorize transactions for the
	// business. Nil omits it; new(false) sends false.
	IsSigner *bool `json:"is_signer,omitempty"`
	// IsDirector reports whether the person is a director of the business.
	// Nil omits it; new(false) sends false.
	IsDirector *bool `json:"is_director,omitempty"`
	// Title is the person's job title. Nil omits it.
	Title *string `json:"title,omitempty"`
	// OwnershipPercentage is the percentage of the business the person owns,
	// 0 to 100. Nil omits it.
	OwnershipPercentage *int `json:"ownership_percentage,omitempty"`
	// VerifiedDatabaseAt is the time the person was verified against a
	// database. The zero value is omitted.
	VerifiedDatabaseAt shared.Timestamp `json:"verified_database_at,omitzero"`
	// AttestedOwnershipStructureAt is the time the ownership structure was
	// attested. The zero value is omitted.
	AttestedOwnershipStructureAt shared.Timestamp `json:"attested_ownership_structure_at,omitzero"`
	// VerifiedAccountAuthorizationAt is the time the person's account
	// authorization was verified. The zero value is omitted.
	VerifiedAccountAuthorizationAt shared.Timestamp `json:"verified_account_authorization_at,omitzero"`
	// RelationshipEstablishedAt is the time the relationship with the person
	// was established. The zero value is omitted.
	RelationshipEstablishedAt shared.Timestamp `json:"relationship_established_at,omitzero"`
	// VerifiedGovIDAt is the time the person's government id was verified.
	// The zero value is omitted.
	VerifiedGovIDAt shared.Timestamp `json:"verified_govid_at,omitzero"`
	// VerifiedSelfieAt is the time the person's selfie was verified. The zero
	// value is omitted.
	VerifiedSelfieAt shared.Timestamp `json:"verified_selfie_at,omitzero"`
	// IdentifyingInformation lists the person's identifying documents or tax
	// identification numbers. An empty list is omitted.
	IdentifyingInformation []shared.IdentifyingInformation `json:"identifying_information,omitempty"`
	// Documents lists the person's uploaded documents. An empty list is
	// omitted.
	Documents []shared.Document `json:"documents,omitempty"`
}

// Validate returns a *shared.ValidationError for the first structural problem
// among the fields that are set, and nil otherwise (D-03). It checks that p is
// not nil, that a set FirstName, LastName or Email is not blank, that a set
// address has a street line of at least 4 characters, a city, an alpha-3
// country and a subdivision of at most 3 characters, that a set Nationality
// and every Nationalities item are alpha-3 codes, that PlaceOfBirth,
// IdentifyingInformation and Documents are valid when set and that a set
// OwnershipPercentage is 0 to 100. It never refuses an empty update, and
// Bridge's rules, such as at least one flag being true, are left to Bridge
// (CD-40). Messages never echo a value. It runs before any I/O.
func (p *UpdateParams) Validate() error {
	if p == nil {
		return &shared.ValidationError{Field: "params", Message: messageRequired}
	}
	if err := p.validateNames(); err != nil {
		return err
	}
	if err := p.validateAddresses(); err != nil {
		return err
	}
	if err := p.validateNationalities(); err != nil {
		return err
	}
	return p.validateRest()
}

// validateNames checks that a set FirstName, LastName or Email is not blank,
// because each is required on create and a blank update would erase it.
func (p *UpdateParams) validateNames() error {
	names := []struct {
		field string
		value *string
	}{
		{"first_name", p.FirstName},
		{"last_name", p.LastName},
		{"email", p.Email},
	}
	for _, name := range names {
		if name.value != nil && strings.TrimSpace(*name.value) == "" {
			return &shared.ValidationError{Field: name.field, Message: messageRequired}
		}
	}
	return nil
}

// validateAddresses checks each address that is set.
func (p *UpdateParams) validateAddresses() error {
	if p.ResidentialAddress != nil {
		if err := validateAddress("residential_address", *p.ResidentialAddress); err != nil {
			return err
		}
	}
	if p.TransliteratedResidentialAddress != nil {
		return validateAddress("transliterated_residential_address", *p.TransliteratedResidentialAddress)
	}
	return nil
}

// validateNationalities checks that a set Nationality and every
// Nationalities item are alpha-3 codes.
func (p *UpdateParams) validateNationalities() error {
	if p.Nationality != nil && !shared.IsCountryCode(*p.Nationality) {
		return &shared.ValidationError{Field: "nationality", Message: messageCountryCode}
	}
	for index, nationality := range p.Nationalities {
		if !shared.IsCountryCode(nationality) {
			return &shared.ValidationError{Field: indexed("nationalities", index), Message: messageCountryCode}
		}
	}
	return nil
}

// validateRest checks the place of birth, identifying information, documents
// and ownership percentage when they are set.
func (p *UpdateParams) validateRest() error {
	if p.PlaceOfBirth != nil {
		if err := p.PlaceOfBirth.Validate("place_of_birth"); err != nil {
			return err
		}
	}
	for index, item := range p.IdentifyingInformation {
		if err := item.Validate(indexed("identifying_information", index)); err != nil {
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

// Format writes associatedpersons.UpdateParams{[REDACTED]} for every verb and
// flag.
func (p UpdateParams) Format(state fmt.State, _ rune) {
	// fmt.State offers no way to report a write error from Format.
	_, _ = io.WriteString(state, redactedUpdateParams)
}

// String returns associatedpersons.UpdateParams{[REDACTED]}.
func (p UpdateParams) String() string {
	return redactedUpdateParams
}

// LogValue returns [REDACTED] so slog never prints the params.
func (p UpdateParams) LogValue() slog.Value {
	return slog.StringValue(redacted)
}
