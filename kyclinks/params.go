package kyclinks

import (
	"net/url"
	"strconv"
	"strings"

	"github.com/massigerardi/bridgexyz-sdk/shared"
)

// messageRequired is the validation message for a missing value. No
// validation message echoes the value.
const messageRequired = "is required"

// CreateParams is the body of Create. It covers the spec schema
// CreateKycLinks. Email and Type are required; every other field is optional
// and omitted when empty, so the body holds exactly the fields that are set.
// Values are sent as given: they are only JSON-encoded, never normalized.
//
// CreateParams carries PII. Every fmt verb prints
// kyclinks.CreateParams{[REDACTED]} and slog prints the same. Its JSON
// encoding is the request body and is not redacted.
type CreateParams struct {
	// Email is the email address of the customer the link onboards.
	Email string `json:"email"`
	// Type is the kind of customer the link onboards, individual or business.
	Type Type `json:"type"`
	// FullName is the optional full name of the customer, or the legal name
	// of a business.
	FullName string `json:"full_name,omitempty"`
	// Endorsements lists the optional endorsements to request, such as
	// shared.EndorsementBase.
	Endorsements []shared.Endorsement `json:"endorsements,omitempty"`
	// RedirectURI is the optional URL Bridge sends the customer to after the
	// hosted flow. It is sent as given, with no normalization or extra
	// percent-encoding. Bridge requires an http:// or https:// URL.
	RedirectURI string `json:"redirect_uri,omitempty"`
	// TransliteratedFirstName is the optional Latin-1 transliteration of the
	// customer's first name, for a FullName outside Latin-1.
	TransliteratedFirstName string `json:"transliterated_first_name,omitempty"`
	// TransliteratedMiddleName is the optional Latin-1 transliteration of the
	// customer's middle name, for a FullName outside Latin-1.
	TransliteratedMiddleName string `json:"transliterated_middle_name,omitempty"`
	// TransliteratedLastName is the optional Latin-1 transliteration of the
	// customer's last name, for a FullName outside Latin-1.
	TransliteratedLastName string `json:"transliterated_last_name,omitempty"`
	// TransliteratedBusinessLegalName is the optional Latin-1 transliteration
	// of a business's legal name, for a FullName outside Latin-1.
	TransliteratedBusinessLegalName string `json:"transliterated_business_legal_name,omitempty"`
}

// Validate returns a *shared.ValidationError for the first structural
// problem, and nil otherwise. It refuses a nil receiver (Field "params"), a
// blank Email or Type, a blank endorsement (Field "endorsements[i]") and a
// set RedirectURI that does not parse as a URL with a scheme. Unknown types
// and endorsements pass, and Bridge's own rules (http or https only, Latin-1
// transliterated names) are left to Bridge. It runs before any I/O.
func (p *CreateParams) Validate() error {
	if p == nil {
		return &shared.ValidationError{Field: "params", Message: messageRequired}
	}
	if strings.TrimSpace(p.Email) == "" {
		return &shared.ValidationError{Field: "email", Message: messageRequired}
	}
	if strings.TrimSpace(string(p.Type)) == "" {
		return &shared.ValidationError{Field: "type", Message: messageRequired}
	}
	for index, endorsement := range p.Endorsements {
		if strings.TrimSpace(string(endorsement)) == "" {
			return &shared.ValidationError{Field: "endorsements[" + strconv.Itoa(index) + "]", Message: "must not be blank"}
		}
	}
	if p.RedirectURI != "" {
		parsed, err := url.Parse(p.RedirectURI)
		if err != nil || parsed.Scheme == "" {
			return &shared.ValidationError{Field: "redirect_uri", Message: "must be a URL with a scheme"}
		}
	}
	return nil
}
