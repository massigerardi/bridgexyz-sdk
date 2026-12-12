package customers_test

import (
	"encoding/json"
	"maps"
	"net/http"
	"os"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/massigerardi/bridgexyz-sdk/customers"
	"github.com/massigerardi/bridgexyz-sdk/internal/fakeserver"
	"github.com/massigerardi/bridgexyz-sdk/internal/testkit"
	"github.com/massigerardi/bridgexyz-sdk/shared"
)

// withQuestionnaire sets all 18 fields CUS-10 added on params and returns
// params.
func withQuestionnaire(params *customers.CreateIndividualParams) *customers.CreateIndividualParams {
	params.TransliteratedFirstName = new("Ada")
	params.TransliteratedMiddleName = new("B")
	params.TransliteratedLastName = new("Lovelace")
	params.TransliteratedResidentialAddress = &shared.Address{
		StreetLine1: "2 Test Street",
		City:        "Testville",
		Subdivision: "CA",
		PostalCode:  "94105",
		Country:     "USA",
	}
	params.AccountPurpose = new(customers.AccountPurposeReceiveSalary)
	params.AccountPurposeOther = new("Savings for travel")
	params.EmploymentStatus = new(customers.EmploymentStatusEmployed)
	params.ExpectedMonthlyPaymentsUSD = new(customers.ExpectedMonthlyPayments0To4999)
	params.ActingAsIntermediary = new(false)
	params.MostRecentOccupation = new("132011")
	params.SourceOfFunds = new(customers.SourceOfFundsSalary)
	params.Nationality = new("USA")
	params.Nationalities = []string{"USA", "DEU"}
	params.PlaceOfBirth = &shared.PlaceOfBirth{Country: "DEU", City: "Berlin"}
	params.LivenessCheckSelfies = []customers.LivenessSelfie{{Image: "data:image/png;base64,AAA"}}
	params.VerifiedDatabaseAt = shared.Timestamp{Time: time.Date(2026, time.January, 2, 3, 4, 5, 0, time.UTC)}
	params.VerifiedGovIDAt = shared.Timestamp{Time: time.Date(2026, time.January, 3, 4, 5, 6, 0, time.UTC)}
	params.VerifiedSelfieAt = shared.Timestamp{Time: time.Date(2026, time.January, 4, 5, 6, 7, 0, time.UTC)}
	return params
}

// questionnaireBody is the wire body of withQuestionnaire on empty params.
const questionnaireBody = `{
	"type": "individual",
	"transliterated_first_name": "Ada",
	"transliterated_middle_name": "B",
	"transliterated_last_name": "Lovelace",
	"transliterated_residential_address": {
		"street_line_1": "2 Test Street",
		"city": "Testville",
		"subdivision": "CA",
		"postal_code": "94105",
		"country": "USA"
	},
	"account_purpose": "receive_salary",
	"account_purpose_other": "Savings for travel",
	"employment_status": "employed",
	"expected_monthly_payments_usd": "0_4999",
	"acting_as_intermediary": false,
	"most_recent_occupation": "132011",
	"source_of_funds": "salary",
	"nationality": "USA",
	"nationalities": ["USA", "DEU"],
	"place_of_birth": {"country": "DEU", "city": "Berlin"},
	"liveness_check_selfies": [{"image": "data:image/png;base64,AAA"}],
	"verified_database_at": "2026-01-02T03:04:05Z",
	"verified_govid_at": "2026-01-03T04:05:06Z",
	"verified_selfie_at": "2026-01-04T05:06:07Z"
}`

func TestCreateIndividualQuestionnaire(t *testing.T) {
	service, server := newService(t, createRoutes())

	params := withQuestionnaire(&customers.CreateIndividualParams{})
	if _, err := service.Create(t.Context(), params, createKey); err != nil {
		t.Fatalf("Create: %v", err)
	}
	got := onlyRequest(t, server)
	assertRoute(t, got, http.MethodPost, "/customers", "")
	assertIdempotencyKey(t, got, createKey)
	assertJSONBody(t, got.Body, questionnaireBody)
}

func TestValidateIndividualAcceptsAllFields(t *testing.T) {
	if err := withQuestionnaire(fullIndividualParams()).Validate(); err != nil {
		t.Errorf("Validate() = %v, want nil", err)
	}
}

func TestIndividualEnumsSpecValues(t *testing.T) {
	content, err := os.ReadFile(testkit.Path(t, "spec", "bridge-openapi.json"))
	if err != nil {
		t.Fatal(err)
	}
	var spec struct {
		Components struct {
			Schemas struct {
				UpdateIndividualCustomerPayload struct {
					Properties map[string]struct {
						Enum []string `json:"enum"`
					} `json:"properties"`
				} `json:"UpdateIndividualCustomerPayload"`
			} `json:"schemas"`
		} `json:"components"`
	}
	if err := json.Unmarshal(content, &spec); err != nil {
		t.Fatal(err)
	}
	properties := spec.Components.Schemas.UpdateIndividualCustomerPayload.Properties
	cases := map[string]struct {
		count   int
		isKnown func(string) bool
	}{
		"account_purpose":               {11, func(value string) bool { return customers.AccountPurpose(value).IsKnown() }},
		"employment_status":             {6, func(value string) bool { return customers.EmploymentStatus(value).IsKnown() }},
		"expected_monthly_payments_usd": {4, func(value string) bool { return customers.ExpectedMonthlyPayments(value).IsKnown() }},
		"source_of_funds":               {12, func(value string) bool { return customers.SourceOfFunds(value).IsKnown() }},
	}
	for _, property := range slices.Sorted(maps.Keys(cases)) {
		testCase := cases[property]
		t.Run(property, func(t *testing.T) {
			schema, ok := properties[property]
			if !ok || len(schema.Enum) == 0 {
				t.Fatalf("property %s or its enum not found in the spec", property)
			}
			if len(schema.Enum) != testCase.count {
				t.Errorf("spec has %d values, want %d", len(schema.Enum), testCase.count)
			}
			for _, value := range schema.Enum {
				if !testCase.isKnown(value) {
					t.Errorf("IsKnown(%q) = false, want true", value)
				}
			}
			if testCase.isKnown("not_a_value") {
				t.Error(`IsKnown("not_a_value") = true, want false`)
			}
		})
	}
}

func TestValidateIndividualQuestionnaire(t *testing.T) {
	// The value is checked against Error() only when it cannot appear in
	// the field name or message: "us" is in "must" and "de" in "code".
	cases := map[string]struct {
		params customers.CreateParams
		field  string
		value  string
	}{
		"account purpose blank": {
			params: &customers.CreateIndividualParams{AccountPurpose: new(customers.AccountPurpose(""))},
			field:  "account_purpose",
		},
		"employment status blank": {
			params: &customers.CreateIndividualParams{EmploymentStatus: new(customers.EmploymentStatus(" "))},
			field:  "employment_status",
		},
		"expected monthly payments blank": {
			params: &customers.CreateIndividualParams{ExpectedMonthlyPaymentsUSD: new(customers.ExpectedMonthlyPayments(""))},
			field:  "expected_monthly_payments_usd",
		},
		"liveness selfie without image": {
			params: &customers.CreateIndividualParams{LivenessCheckSelfies: []customers.LivenessSelfie{{Image: ""}}},
			field:  "liveness_check_selfies[0].image",
		},
		"most recent occupation blank": {
			params: &customers.CreateIndividualParams{MostRecentOccupation: new(" ")},
			field:  "most_recent_occupation",
		},
		"nationalities lower case": {
			params: &customers.CreateIndividualParams{Nationalities: []string{"USA", "de"}},
			field:  "nationalities[1]",
		},
		"nationalities lower case alpha-3": {
			params: &customers.CreateIndividualParams{Nationalities: []string{"USA", "fra"}},
			field:  "nationalities[1]",
			value:  "fra",
		},
		"nationality alpha-2": {
			params: &customers.CreateIndividualParams{Nationality: new("us")},
			field:  "nationality",
		},
		"nationality lower case alpha-3": {
			params: &customers.CreateIndividualParams{Nationality: new("deu")},
			field:  "nationality",
			value:  "deu",
		},
		"place of birth country invalid": {
			params: &customers.CreateIndividualParams{PlaceOfBirth: &shared.PlaceOfBirth{Country: "x"}},
			field:  "place_of_birth.country",
		},
		"source of funds blank": {
			params: &customers.CreateIndividualParams{SourceOfFunds: new(customers.SourceOfFunds(""))},
			field:  "source_of_funds",
		},
		"transliterated address country lower case": {
			params: &customers.CreateIndividualParams{TransliteratedResidentialAddress: validAddress(func(a *shared.Address) { a.Country = "usa" })},
			field:  "transliterated_residential_address.country",
			value:  "usa",
		},
		"transliterated first name blank": {
			params: &customers.CreateIndividualParams{TransliteratedFirstName: new("")},
			field:  "transliterated_first_name",
		},
		"transliterated middle name with null middle name": {
			params: &customers.CreateIndividualParams{MiddleName: shared.Null[string](), TransliteratedMiddleName: new("X")},
			field:  "transliterated_middle_name",
			value:  "X",
		},
	}
	for _, name := range slices.Sorted(maps.Keys(cases)) {
		testCase := cases[name]
		t.Run(name, func(t *testing.T) {
			service, server := newService(t, map[string]fakeserver.Route{})

			customer, err := service.Create(t.Context(), testCase.params, "key-refused")
			if customer != nil {
				t.Errorf("customer = %v, want nil", customer)
			}
			assertValidation(t, err, testCase.field)
			assertNoRequests(t, server)
			if testCase.value != "" && strings.Contains(err.Error(), testCase.value) {
				t.Errorf("Error() = %q contains the rejected value", err.Error())
			}
		})
	}
}
