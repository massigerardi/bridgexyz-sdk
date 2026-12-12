package customers

import (
	"strconv"
	"strings"

	"github.com/massigerardi/bridgexyz-sdk/shared"
)

// validateTransliterations refuses a blank transliterated name, a
// transliterated middle name sent while MiddleName is null, and a malformed
// transliterated address.
func (p *CreateIndividualParams) validateTransliterations() error {
	setStrings := []struct {
		field string
		value *string
	}{
		{"transliterated_first_name", p.TransliteratedFirstName},
		{"transliterated_middle_name", p.TransliteratedMiddleName},
		{"transliterated_last_name", p.TransliteratedLastName},
	}
	for _, setString := range setStrings {
		if err := validateSetString(setString.field, setString.value); err != nil {
			return err
		}
	}
	if p.TransliteratedMiddleName != nil && p.MiddleName.IsNull() {
		return &shared.ValidationError{Field: "transliterated_middle_name", Message: messageMiddleNameNull}
	}
	return validateAddress("transliterated_residential_address", p.TransliteratedResidentialAddress)
}

// validateQuestionnaire refuses a questionnaire answer set to a blank value.
// Unknown non-blank enum values pass: the enums are open.
func (p *CreateIndividualParams) validateQuestionnaire() error {
	setStrings := []struct {
		field string
		value *string
	}{
		{"account_purpose", (*string)(p.AccountPurpose)},
		{"account_purpose_other", p.AccountPurposeOther},
		{"employment_status", (*string)(p.EmploymentStatus)},
		{"expected_monthly_payments_usd", (*string)(p.ExpectedMonthlyPaymentsUSD)},
		{"most_recent_occupation", p.MostRecentOccupation},
		{"source_of_funds", (*string)(p.SourceOfFunds)},
	}
	for _, setString := range setStrings {
		if err := validateSetString(setString.field, setString.value); err != nil {
			return err
		}
	}
	return nil
}

// validateNationalities refuses a set nationality or any nationalities item
// that fails shared.IsCountryCode, reporting Field as nationality or
// nationalities[i].
func validateNationalities(nationality *string, nationalities []string) error {
	if nationality != nil && !shared.IsCountryCode(*nationality) {
		return &shared.ValidationError{Field: "nationality", Message: messageCountryCode}
	}
	for index, code := range nationalities {
		if !shared.IsCountryCode(code) {
			return &shared.ValidationError{Field: "nationalities[" + strconv.Itoa(index) + "]", Message: messageCountryCode}
		}
	}
	return nil
}

// validateSelfies refuses a selfie whose image is blank after trimming
// space, reporting Field as liveness_check_selfies[i].image.
func validateSelfies(selfies []LivenessSelfie) error {
	for index, selfie := range selfies {
		if strings.TrimSpace(selfie.Image) == "" {
			return &shared.ValidationError{Field: "liveness_check_selfies[" + strconv.Itoa(index) + "].image", Message: messageRequired}
		}
	}
	return nil
}
