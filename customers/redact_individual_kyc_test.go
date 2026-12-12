package customers_test

import (
	"fmt"
	"testing"

	"github.com/massigerardi/bridgexyz-sdk/customers"
	"github.com/massigerardi/bridgexyz-sdk/shared"
)

// questionnaireSentinels are the values of the CUS-10 fields no formatted
// CreateIndividualParams output may contain.
var questionnaireSentinels = []string{
	"TFIRST-SENTINEL", "TMIDDLE-SENTINEL", "TLAST-SENTINEL", "TSTREET-SENTINEL", "TCITY-SENTINEL",
	"PURPOSE-SENTINEL", "PURPOSE-OTHER-SENTINEL", "EMPLOYMENT-SENTINEL", "PAYMENTS-SENTINEL",
	"OCCUPATION-SENTINEL", "FUNDS-SENTINEL", "NATIONALITY-SENTINEL", "NATIONALITIES-0-SENTINEL",
	"NATIONALITIES-1-SENTINEL", "BIRTH-CITY-SENTINEL", "SELFIE-SENTINEL",
}

func TestRedactIndividualQuestionnaireFields(t *testing.T) {
	params := customers.CreateIndividualParams{
		TransliteratedFirstName:  new("TFIRST-SENTINEL"),
		TransliteratedMiddleName: new("TMIDDLE-SENTINEL"),
		TransliteratedLastName:   new("TLAST-SENTINEL"),
		TransliteratedResidentialAddress: &shared.Address{
			StreetLine1: "TSTREET-SENTINEL",
			City:        "TCITY-SENTINEL",
			Country:     "USA",
		},
		AccountPurpose:             new(customers.AccountPurpose("PURPOSE-SENTINEL")),
		AccountPurposeOther:        new("PURPOSE-OTHER-SENTINEL"),
		EmploymentStatus:           new(customers.EmploymentStatus("EMPLOYMENT-SENTINEL")),
		ExpectedMonthlyPaymentsUSD: new(customers.ExpectedMonthlyPayments("PAYMENTS-SENTINEL")),
		ActingAsIntermediary:       new(true),
		MostRecentOccupation:       new("OCCUPATION-SENTINEL"),
		SourceOfFunds:              new(customers.SourceOfFunds("FUNDS-SENTINEL")),
		Nationality:                new("NATIONALITY-SENTINEL"),
		Nationalities:              []string{"NATIONALITIES-0-SENTINEL", "NATIONALITIES-1-SENTINEL"},
		PlaceOfBirth:               &shared.PlaceOfBirth{Country: "DEU", City: "BIRTH-CITY-SENTINEL"},
		LivenessCheckSelfies:       []customers.LivenessSelfie{{Image: "SELFIE-SENTINEL"}},
	}
	assertNoLeaks(t, map[string]any{
		"value":   params,
		"pointer": &params,
		"zero":    customers.CreateIndividualParams{},
	}, questionnaireSentinels)

	// As for Customer, slog's JSON handler encodes a container without
	// LogValue through json.Marshal.
	nested := struct {
		P customers.CreateIndividualParams
	}{P: params}
	assertNestedLeaksOnlySlogJSON(t, nested, questionnaireSentinels)
}

func TestRedactLivenessSelfie(t *testing.T) {
	selfie := customers.LivenessSelfie{Image: "SELFIE-SENTINEL"}
	sentinels := []string{"SELFIE-SENTINEL"}
	assertNoLeaks(t, map[string]any{
		"value":   selfie,
		"pointer": &selfie,
		"zero":    customers.LivenessSelfie{},
	}, sentinels)

	// As for Customer, slog's JSON handler encodes a container without
	// LogValue through json.Marshal.
	nested := struct{ S customers.LivenessSelfie }{S: selfie}
	assertNestedLeaksOnlySlogJSON(t, nested, sentinels)

	want := "customers.LivenessSelfie{[REDACTED]}"
	if got := fmt.Sprint(selfie); got != want {
		t.Errorf("Sprint = %q, want %q", got, want)
	}
	if got := fmt.Sprintf("%#v", selfie); got != want {
		t.Errorf("%%#v = %q, want %q", got, want)
	}
}
