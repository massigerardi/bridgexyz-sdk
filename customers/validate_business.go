package customers

import (
	"strconv"
	"strings"

	"github.com/massigerardi/bridgexyz-sdk/shared"
)

// Validation messages of the business create params only. None echoes the
// value.
const (
	messageAtLeastOneItem = "must list at least one item"
	messagePercentage     = "must be 0 to 100"
)

// Validate returns a *shared.ValidationError for the first malformed field,
// and nil otherwise. A nil p is refused as "params". Set strings and a set
// BusinessType must not be blank, OtherWebsites items must not be blank, and
// the addresses, endorsements, identity items, associated persons and
// ClientReferenceID must be well formed. An associated person's fields are
// reported as associated_persons[i].<name>.
//
// For the KYB fields, set strings and set questionnaire answers must not be
// blank (unknown non-blank enum values pass), both transliterated addresses
// must be well formed, BusinessIndustry and HighRiskActivities items must not
// be blank, every PubliclyTradedListing needs all three parts, a set
// RegulatedActivity needs its description, authority name and license number
// and an ISO 3166-1 alpha-3 authority country, OwnershipThreshold must be 5
// to 25, and ExpectedMonthlyPaymentsUSD and
// ExpectedMonthlySwiftTransactionVolume must not be negative. Error messages
// never contain the value.
//
// The checks are structural only (D-03): Bridge's 4xx (*shared.APIError)
// decides which fields each endorsement requires and every other KYB rule.
func (p *CreateBusinessParams) Validate() error {
	if p == nil {
		return &shared.ValidationError{Field: "params", Message: messageRequired}
	}
	if err := p.validateNames(); err != nil {
		return err
	}
	if err := validateAddress("registered_address", p.RegisteredAddress); err != nil {
		return err
	}
	if err := validateAddress("physical_address", p.PhysicalAddress); err != nil {
		return err
	}
	if err := validateEndorsements(p.Endorsements); err != nil {
		return err
	}
	if err := validateIdentity(p.IdentifyingInformation, p.Documents); err != nil {
		return err
	}
	for index, person := range p.AssociatedPersons {
		if err := person.Validate("associated_persons[" + strconv.Itoa(index) + "]"); err != nil {
			return err
		}
	}
	if err := validateClientReferenceID(p.ClientReferenceID); err != nil {
		return err
	}
	return p.validateKYB()
}

// validateNames checks the set strings, the business type and the other
// websites.
func (p *CreateBusinessParams) validateNames() error {
	setStrings := []struct {
		field string
		value *string
	}{
		{"business_legal_name", p.BusinessLegalName},
		{"business_trade_name", p.BusinessTradeName},
		{"business_description", p.BusinessDescription},
		{"email", p.Email},
		{"phone", p.Phone},
		{"primary_website", p.PrimaryWebsite},
		{"signed_agreement_id", p.SignedAgreementID},
	}
	for _, setString := range setStrings {
		if err := validateSetString(setString.field, setString.value); err != nil {
			return err
		}
	}
	if p.BusinessType != nil && strings.TrimSpace(string(*p.BusinessType)) == "" {
		return &shared.ValidationError{Field: "business_type", Message: messageBlank}
	}
	for index, website := range p.OtherWebsites {
		if strings.TrimSpace(website) == "" {
			return &shared.ValidationError{Field: "other_websites[" + strconv.Itoa(index) + "]", Message: messageRequired}
		}
	}
	return nil
}

// Validate returns a *shared.ValidationError for the first structural problem
// and nil otherwise, with Field set to field followed by the part's JSON name
// (field is the caller's path, such as "associated_persons[0]"). It applies
// the checks of associatedpersons.CreateParams.Validate: FirstName, LastName
// and Email are not blank, BirthDate is set, IdentifyingInformation holds at
// least one valid item, both addresses are well formed, Nationality and
// Nationalities are alpha-3 codes, PlaceOfBirth and Documents are valid and
// OwnershipPercentage is 0 to 100. It does not refuse three false flags, a
// Bridge rule (CD-40). Messages never echo a value. It runs before any I/O.
func (p BusinessAssociatedPerson) Validate(field string) error {
	if err := p.validateRequired(field); err != nil {
		return err
	}
	if err := validateAddress(field+".residential_address", &p.ResidentialAddress); err != nil {
		return err
	}
	if err := validateAddress(field+".transliterated_residential_address", p.TransliteratedResidentialAddress); err != nil {
		return err
	}
	return p.validateOptional(field)
}

// validateRequired checks the required name, email, birth date and
// identifying information.
func (p BusinessAssociatedPerson) validateRequired(field string) error {
	required := []struct{ name, value string }{
		{"first_name", p.FirstName},
		{"last_name", p.LastName},
		{"email", p.Email},
	}
	for _, item := range required {
		if strings.TrimSpace(item.value) == "" {
			return &shared.ValidationError{Field: field + "." + item.name, Message: messageRequired}
		}
	}
	if p.BirthDate.IsZero() {
		return &shared.ValidationError{Field: field + ".birth_date", Message: messageRequired}
	}
	if len(p.IdentifyingInformation) == 0 {
		return &shared.ValidationError{Field: field + ".identifying_information", Message: messageAtLeastOneItem}
	}
	for index, identity := range p.IdentifyingInformation {
		if err := identity.Validate(field + ".identifying_information[" + strconv.Itoa(index) + "]"); err != nil {
			return err
		}
	}
	return nil
}

// validateOptional checks the optional nationality, place of birth,
// documents and ownership percentage when they are set.
func (p BusinessAssociatedPerson) validateOptional(field string) error {
	if p.Nationality != "" && !shared.IsCountryCode(p.Nationality) {
		return &shared.ValidationError{Field: field + ".nationality", Message: messageCountryCode}
	}
	for index, nationality := range p.Nationalities {
		if !shared.IsCountryCode(nationality) {
			return &shared.ValidationError{Field: field + ".nationalities[" + strconv.Itoa(index) + "]", Message: messageCountryCode}
		}
	}
	if p.PlaceOfBirth != nil {
		if err := p.PlaceOfBirth.Validate(field + ".place_of_birth"); err != nil {
			return err
		}
	}
	for index, document := range p.Documents {
		if err := document.Validate(field + ".documents[" + strconv.Itoa(index) + "]"); err != nil {
			return err
		}
	}
	if p.OwnershipPercentage != nil && (*p.OwnershipPercentage < 0 || *p.OwnershipPercentage > 100) {
		return &shared.ValidationError{Field: field + ".ownership_percentage", Message: messagePercentage}
	}
	return nil
}
