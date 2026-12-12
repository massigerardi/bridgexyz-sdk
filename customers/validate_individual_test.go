package customers_test

import (
	"maps"
	"slices"
	"strings"
	"testing"

	"github.com/massigerardi/bridgexyz-sdk/customers"
	"github.com/massigerardi/bridgexyz-sdk/internal/fakeserver"
	"github.com/massigerardi/bridgexyz-sdk/shared"
)

// validAddress returns a well-formed residential address with change
// applied.
func validAddress(change func(*shared.Address)) *shared.Address {
	address := &shared.Address{StreetLine1: "1 Test Street", City: "Testville", Country: "USA"}
	change(address)
	return address
}

func TestValidateIndividual(t *testing.T) {
	longReference := strings.Repeat("r", 257)
	cases := map[string]struct {
		params customers.CreateParams
		field  string
		value  string
	}{
		"address city blank": {
			params: &customers.CreateIndividualParams{ResidentialAddress: validAddress(func(a *shared.Address) { a.City = "" })},
			field:  "residential_address.city",
		},
		"address country lower case": {
			params: &customers.CreateIndividualParams{ResidentialAddress: validAddress(func(a *shared.Address) { a.Country = "usa" })},
			field:  "residential_address.country",
			value:  "usa",
		},
		"address street line 1 short": {
			params: &customers.CreateIndividualParams{ResidentialAddress: validAddress(func(a *shared.Address) { a.StreetLine1 = "abc" })},
			field:  "residential_address.street_line_1",
			value:  "abc",
		},
		"address subdivision long": {
			params: &customers.CreateIndividualParams{ResidentialAddress: validAddress(func(a *shared.Address) { a.Subdivision = "ABCD" })},
			field:  "residential_address.subdivision",
			value:  "ABCD",
		},
		"client reference id too long": {
			params: &customers.CreateIndividualParams{ClientReferenceID: &longReference},
			field:  "client_reference_id",
			value:  longReference,
		},
		"document without file": {
			params: &customers.CreateIndividualParams{Documents: []shared.Document{
				{Purposes: []shared.DocumentPurpose{shared.DocumentPurposeProofOfAddress}},
			}},
			field: "documents[0].file",
		},
		"email empty": {
			params: &customers.CreateIndividualParams{Email: new("")},
			field:  "email",
		},
		"endorsement blank": {
			params: &customers.CreateIndividualParams{Endorsements: []shared.Endorsement{shared.EndorsementBase, ""}},
			field:  "endorsements[1]",
		},
		"first name blank": {
			params: &customers.CreateIndividualParams{FirstName: new("  ")},
			field:  "first_name",
		},
		"identifying information without type": {
			params: &customers.CreateIndividualParams{IdentifyingInformation: []shared.IdentifyingInformation{
				{IssuingCountry: "USA", Number: "N1"},
			}},
			field: "identifying_information[0].type",
		},
		"middle name empty": {
			params: &customers.CreateIndividualParams{MiddleName: shared.Some("")},
			field:  "middle_name",
		},
		"nil interface": {
			params: nil,
			field:  "params",
		},
		"nil pointer": {
			params: (*customers.CreateIndividualParams)(nil),
			field:  "params",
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

func TestValidateIndividualAcceptsFullParams(t *testing.T) {
	if err := fullIndividualParams().Validate(); err != nil {
		t.Errorf("Validate() = %v, want nil", err)
	}
}
