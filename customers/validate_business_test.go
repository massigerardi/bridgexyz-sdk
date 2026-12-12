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

// Messages the SDK writes for a refused business value. None quotes the
// value.
const (
	refusalBlank       = "must not be blank when set"
	refusalRequired    = "is required"
	refusalCountryCode = "must be an ISO 3166-1 alpha-3 code"
)

// withPerson returns business params holding one minimal associated person
// with change applied.
func withPerson(change func(*customers.BusinessAssociatedPerson)) *customers.CreateBusinessParams {
	person := minimalBusinessPerson()
	person.HasOwnership = true
	change(&person)
	return &customers.CreateBusinessParams{AssociatedPersons: []customers.BusinessAssociatedPerson{person}}
}

func TestValidateBusiness(t *testing.T) {
	cases := map[string]struct {
		params  customers.CreateParams
		field   string
		message string
	}{
		"business type blank": {
			params: &customers.CreateBusinessParams{BusinessType: new(customers.BusinessType(" "))},
			field:  "business_type", message: refusalBlank,
		},
		"client reference id too long": {
			params: &customers.CreateBusinessParams{ClientReferenceID: new(strings.Repeat("r", 257))},
			field:  "client_reference_id", message: "must be 1 to 256 characters",
		},
		"document without file": {
			params: &customers.CreateBusinessParams{Documents: []shared.Document{
				{Purposes: []shared.DocumentPurpose{shared.DocumentPurposeBusinessFormation}},
			}},
			field: "documents[0].file", message: refusalRequired,
		},
		"legal name blank": {
			params: &customers.CreateBusinessParams{BusinessLegalName: new(" ")},
			field:  "business_legal_name", message: refusalBlank,
		},
		"nil pointer": {
			params: (*customers.CreateBusinessParams)(nil),
			field:  "params", message: refusalRequired,
		},
		"other website blank": {
			params: &customers.CreateBusinessParams{OtherWebsites: []string{"", "x"}},
			field:  "other_websites[0]", message: refusalRequired,
		},
		"person birth date zero": {
			params: withPerson(func(p *customers.BusinessAssociatedPerson) { p.BirthDate = shared.Date{} }),
			field:  "associated_persons[0].birth_date", message: refusalRequired,
		},
		"person first name blank": {
			params: withPerson(func(p *customers.BusinessAssociatedPerson) { p.FirstName = "" }),
			field:  "associated_persons[0].first_name", message: refusalRequired,
		},
		"person nationality lower case": {
			params: withPerson(func(p *customers.BusinessAssociatedPerson) { p.Nationalities = []string{"de"} }),
			field:  "associated_persons[0].nationalities[0]", message: refusalCountryCode,
		},
		"person ownership percentage 101": {
			params: withPerson(func(p *customers.BusinessAssociatedPerson) { p.OwnershipPercentage = new(101) }),
			field:  "associated_persons[0].ownership_percentage", message: "must be 0 to 100",
		},
		"person without identifying information": {
			params: withPerson(func(p *customers.BusinessAssociatedPerson) { p.IdentifyingInformation = nil }),
			field:  "associated_persons[0].identifying_information", message: "must list at least one item",
		},
		"physical address street line 1 short": {
			params: &customers.CreateBusinessParams{PhysicalAddress: validAddress(func(a *shared.Address) { a.StreetLine1 = "ab" })},
			field:  "physical_address.street_line_1", message: "must be at least 4 characters",
		},
		"registered address country lower case": {
			params: &customers.CreateBusinessParams{RegisteredAddress: validAddress(func(a *shared.Address) { a.Country = "us" })},
			field:  "registered_address.country", message: refusalCountryCode,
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
			// The exact text proves the refusal never echoes the value.
			if want := "bridge: invalid " + testCase.field + ": " + testCase.message; err.Error() != want {
				t.Errorf("Error() = %q, want %q", err.Error(), want)
			}
		})
	}
}

func TestValidateBusinessAcceptsFullParams(t *testing.T) {
	if err := fullBusinessParams().Validate(); err != nil {
		t.Errorf("Validate() = %v, want nil", err)
	}
}
