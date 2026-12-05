package customers

import (
	"strings"

	"github.com/massigerardi/bridge-sdk/shared"
)

// Validate returns a *shared.ValidationError for the first malformed field,
// and nil otherwise. A nil p is refused as "params". Set strings must not be
// blank, MiddleName set with shared.Some must not be blank (null passes), and
// the address, endorsements, identity items and ClientReferenceID must be
// well formed. Error messages never contain the value.
//
// The checks are structural only (D-03): Bridge's 4xx (*shared.APIError)
// decides which fields each endorsement requires and every other KYC rule.
func (p *CreateIndividualParams) Validate() error {
	if p == nil {
		return &shared.ValidationError{Field: "params", Message: messageRequired}
	}
	setStrings := []struct {
		field string
		value *string
	}{
		{"first_name", p.FirstName},
		{"last_name", p.LastName},
		{"email", p.Email},
		{"phone", p.Phone},
		{"signed_agreement_id", p.SignedAgreementID},
	}
	for _, setString := range setStrings {
		if err := validateSetString(setString.field, setString.value); err != nil {
			return err
		}
	}
	if middleName, ok := p.MiddleName.Get(); ok && strings.TrimSpace(middleName) == "" {
		return &shared.ValidationError{Field: "middle_name", Message: messageBlank}
	}
	if err := validateAddress("residential_address", p.ResidentialAddress); err != nil {
		return err
	}
	if err := validateEndorsements(p.Endorsements); err != nil {
		return err
	}
	if err := validateIdentity(p.IdentifyingInformation, p.Documents); err != nil {
		return err
	}
	return validateClientReferenceID(p.ClientReferenceID)
}
