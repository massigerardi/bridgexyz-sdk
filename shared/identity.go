package shared

import "strings"

// Validation messages shared by the identity inputs. None echoes the value.
const (
	messageRequired    = "is required"
	messageCountryCode = "must be an ISO 3166-1 alpha-3 code"
)

// IsCountryCode reports whether code has the ISO 3166-1 alpha-3 shape: exactly
// three upper-case ASCII letters, such as "USA". It checks the shape only, not
// that the code is assigned to a country.
func IsCountryCode(code string) bool {
	if len(code) != 3 {
		return false
	}
	for index := range len(code) {
		if code[index] < 'A' || code[index] > 'Z' {
			return false
		}
	}
	return true
}

// IdentifyingInformation is one identifying document or tax identification
// number of a customer or associated person. It covers the items of the spec
// schema IdentifyingInformation (docs/SCHEMA-MAP.md, shared types).
// ImageFront and ImageBack are base64 data URIs, such as
// "data:image/png;base64,...".
//
// An IdentifyingInformation is PII. Every fmt verb prints
// shared.IdentifyingInformation{[REDACTED]} and slog prints [REDACTED]. Read
// the fields directly.
//
// Its JSON encoding is the request-body wire format and is not redacted.
// slog's JSON handler encodes a value without LogValue through json.Marshal,
// so a type that contains an IdentifyingInformation must implement its own
// LogValue to stay redacted there.
type IdentifyingInformation struct {
	// Type is the document or tax identification number type.
	Type IdentificationType `json:"type"`
	// IssuingCountry is the ISO 3166-1 alpha-3 code of the issuing country,
	// such as "USA".
	IssuingCountry string `json:"issuing_country"`
	// Number is the optional document or tax identification number.
	Number string `json:"number,omitempty"`
	// Description is the optional description of the document. Bridge
	// requires it when Type is IdentificationTypeOther.
	Description string `json:"description,omitempty"`
	// Expiration is the optional expiry date of the document. The zero value
	// is omitted.
	Expiration Date `json:"expiration,omitzero"`
	// ImageFront is the optional front image of the document as a base64 data
	// URI.
	ImageFront string `json:"image_front,omitempty"`
	// ImageBack is the optional back image of the document as a base64 data
	// URI.
	ImageBack string `json:"image_back,omitempty"`
}

// Validate returns a *ValidationError for the first missing or malformed
// required part, with Field set to field followed by the part's JSON name
// (field is the caller's path, such as "identifying_information[0]"), and nil
// otherwise. Type and IssuingCountry must not be blank, and IssuingCountry
// must pass IsCountryCode. Unknown types pass, and no other rule is checked.
// It runs before any I/O.
func (i IdentifyingInformation) Validate(field string) error {
	if strings.TrimSpace(string(i.Type)) == "" {
		return &ValidationError{Field: field + ".type", Message: messageRequired}
	}
	if strings.TrimSpace(i.IssuingCountry) == "" {
		return &ValidationError{Field: field + ".issuing_country", Message: messageRequired}
	}
	if !IsCountryCode(i.IssuingCountry) {
		return &ValidationError{Field: field + ".issuing_country", Message: messageCountryCode}
	}
	return nil
}

// Document is one uploaded document of a customer or associated person. It
// covers the items of the spec schemas IndividualDocuments and
// BusinessDocuments (docs/SCHEMA-MAP.md, shared types). File is a base64 data
// URI, such as "data:application/pdf;base64,...".
//
// A Document is PII. Every fmt verb prints shared.Document{[REDACTED]} and
// slog prints [REDACTED]. Read the fields directly.
//
// Its JSON encoding is the request-body wire format and is not redacted.
// slog's JSON handler encodes a value without LogValue through json.Marshal,
// so a type that contains a Document must implement its own LogValue to stay
// redacted there.
type Document struct {
	// Purposes lists what the document proves. At least one is required.
	Purposes []DocumentPurpose `json:"purposes"`
	// File is the document as a base64 data URI.
	File string `json:"file"`
	// Description is the optional description of the document. Bridge
	// requires it when Purposes contains DocumentPurposeOther.
	Description string `json:"description,omitempty"`
}

// Validate returns a *ValidationError for the first missing required part,
// with Field set to field followed by the part's JSON name (field is the
// caller's path, such as "documents[0]"), and nil otherwise. Purposes must
// hold at least one purpose and no blank one, and File must not be blank.
// Unknown purposes pass, and no other rule is checked. It runs before any I/O.
func (d Document) Validate(field string) error {
	if len(d.Purposes) == 0 {
		return &ValidationError{Field: field + ".purposes", Message: "must list at least one purpose"}
	}
	for _, purpose := range d.Purposes {
		if strings.TrimSpace(string(purpose)) == "" {
			return &ValidationError{Field: field + ".purposes", Message: "must not contain a blank purpose"}
		}
	}
	if strings.TrimSpace(d.File) == "" {
		return &ValidationError{Field: field + ".file", Message: messageRequired}
	}
	return nil
}

// PlaceOfBirth is the country and optional city where a customer or
// associated person was born. It covers the spec schema PlaceOfBirthInput
// (docs/SCHEMA-MAP.md, shared types).
//
// A PlaceOfBirth is PII. Every fmt verb prints shared.PlaceOfBirth{[REDACTED]}
// and slog prints [REDACTED]. Read the fields directly.
//
// Its JSON encoding is the request-body wire format and is not redacted.
// slog's JSON handler encodes a value without LogValue through json.Marshal,
// so a type that contains a PlaceOfBirth must implement its own LogValue to
// stay redacted there.
type PlaceOfBirth struct {
	// Country is the ISO 3166-1 alpha-3 code of the country of birth, such as
	// "DEU".
	Country string `json:"country"`
	// City is the optional city of birth.
	City string `json:"city,omitempty"`
}

// Validate returns a *ValidationError with Field set to field followed by
// ".country" when Country fails IsCountryCode, blank included (field is the
// caller's path, such as "place_of_birth"), and nil otherwise. No other rule
// is checked. It runs before any I/O.
func (p PlaceOfBirth) Validate(field string) error {
	if !IsCountryCode(p.Country) {
		return &ValidationError{Field: field + ".country", Message: messageCountryCode}
	}
	return nil
}
