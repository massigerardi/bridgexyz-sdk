package customers

import (
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/massigerardi/bridgexyz-sdk/shared"
)

// Validation messages of the create params. None echoes the value.
const (
	messageBlank             = "must not be blank when set"
	messageRequired          = "is required"
	messageStreetLine1Length = "must be at least 4 characters"
	messageCountryCode       = "must be an ISO 3166-1 alpha-3 code"
	messageSubdivisionLength = "must be 1 to 3 characters"
	messageReferenceIDLength = "must be 1 to 256 characters"
	messageMiddleNameNull    = "must not be set when middle_name is null"
)

// validateSetString refuses a set value that is blank after trimming space.
// An unset value passes.
func validateSetString(field string, value *string) error {
	if value != nil && strings.TrimSpace(*value) == "" {
		return &shared.ValidationError{Field: field, Message: messageBlank}
	}
	return nil
}

// validateAddress checks the spec's Address2025WinterRefresh constraints on
// address, reporting Field as field followed by the part's JSON name. A nil
// address passes.
func validateAddress(field string, address *shared.Address) error {
	if address == nil {
		return nil
	}
	if utf8.RuneCountInString(address.StreetLine1) < 4 {
		return &shared.ValidationError{Field: field + ".street_line_1", Message: messageStreetLine1Length}
	}
	if strings.TrimSpace(address.City) == "" {
		return &shared.ValidationError{Field: field + ".city", Message: messageRequired}
	}
	if !shared.IsCountryCode(address.Country) {
		return &shared.ValidationError{Field: field + ".country", Message: messageCountryCode}
	}
	if utf8.RuneCountInString(address.Subdivision) > 3 {
		return &shared.ValidationError{Field: field + ".subdivision", Message: messageSubdivisionLength}
	}
	return nil
}

// validateEndorsements refuses a blank endorsement, reporting Field as
// endorsements[i].
func validateEndorsements(endorsements []shared.Endorsement) error {
	for index, endorsement := range endorsements {
		if strings.TrimSpace(string(endorsement)) == "" {
			return &shared.ValidationError{Field: "endorsements[" + strconv.Itoa(index) + "]", Message: messageRequired}
		}
	}
	return nil
}

// validateIdentity runs each identifying information's and document's own
// Validate with its indexed field path.
func validateIdentity(identities []shared.IdentifyingInformation, documents []shared.Document) error {
	for index, identity := range identities {
		if err := identity.Validate("identifying_information[" + strconv.Itoa(index) + "]"); err != nil {
			return err
		}
	}
	for index, document := range documents {
		if err := document.Validate("documents[" + strconv.Itoa(index) + "]"); err != nil {
			return err
		}
	}
	return nil
}

// validateClientReferenceID refuses a set value outside 1 to 256 characters.
// An unset value passes.
func validateClientReferenceID(value *string) error {
	if value == nil {
		return nil
	}
	if length := utf8.RuneCountInString(*value); length < 1 || length > 256 {
		return &shared.ValidationError{Field: "client_reference_id", Message: messageReferenceIDLength}
	}
	return nil
}
