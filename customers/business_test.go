package customers_test

import (
	"bytes"
	"net/http"
	"testing"
	"time"

	"github.com/massigerardi/bridgexyz-sdk/customers"
	"github.com/massigerardi/bridgexyz-sdk/internal/fakeserver"
	"github.com/massigerardi/bridgexyz-sdk/shared"
)

const createBusinessFixture = "sandbox/customers/create_business.json"

// minimalBusinessPerson returns an associated person with only its required
// fields set and all three flags false.
func minimalBusinessPerson() customers.BusinessAssociatedPerson {
	return customers.BusinessAssociatedPerson{
		FirstName: "Grace",
		LastName:  "Hopper",
		Email:     "grace@example.com",
		ResidentialAddress: shared.Address{
			StreetLine1: "2 Owner Road",
			City:        "San Francisco",
			Subdivision: "CA",
			PostalCode:  "94105",
			Country:     "USA",
		},
		BirthDate: shared.Date{Time: time.Date(1980, time.March, 4, 0, 0, 0, 0, time.UTC)},
		IdentifyingInformation: []shared.IdentifyingInformation{
			{Type: shared.IdentificationTypeSSN, IssuingCountry: "USA", Number: "S1"},
		},
	}
}

// minimalBusinessPersonBody is the wire object of minimalBusinessPerson.
const minimalBusinessPersonBody = `{
	"first_name": "Grace",
	"last_name": "Hopper",
	"email": "grace@example.com",
	"residential_address": {
		"street_line_1": "2 Owner Road",
		"city": "San Francisco",
		"subdivision": "CA",
		"postal_code": "94105",
		"country": "USA"
	},
	"birth_date": "1980-03-04",
	"identifying_information": [{"type": "ssn", "issuing_country": "USA", "number": "S1"}],
	"has_ownership": false,
	"has_control": false,
	"is_signer": false
}`

// fullBusinessParams returns params with all 18 fields set.
func fullBusinessParams() *customers.CreateBusinessParams {
	person := minimalBusinessPerson()
	person.HasOwnership = true
	return &customers.CreateBusinessParams{
		BusinessLegalName:   new("Acme Inc."),
		BusinessTradeName:   new("Acme"),
		BusinessDescription: new("Widgets"),
		Email:               new("ops@example.com"),
		Phone:               new("+12223334444"),
		BusinessType:        new(customers.BusinessTypeLLC),
		PrimaryWebsite:      new("https://acme.example.com"),
		OtherWebsites:       []string{"https://blog.example.com"},
		RegisteredAddress: &shared.Address{
			StreetLine1: "1 Registered Way",
			City:        "San Francisco",
			Subdivision: "CA",
			PostalCode:  "94105",
			Country:     "USA",
		},
		PhysicalAddress: &shared.Address{
			StreetLine1: "3 Physical Street",
			City:        "Oakland",
			Subdivision: "CA",
			PostalCode:  "94607",
			Country:     "USA",
		},
		SignedAgreementID:         new("agreement-1"),
		Endorsements:              []shared.Endorsement{shared.EndorsementBase, shared.EndorsementSEPA},
		HasAcceptedTermsOfService: new(true),
		IdentifyingInformation: []shared.IdentifyingInformation{
			{Type: shared.IdentificationTypeEIN, IssuingCountry: "USA", Number: "E1"},
		},
		Documents: []shared.Document{
			{Purposes: []shared.DocumentPurpose{shared.DocumentPurposeBusinessFormation}, File: "data:application/pdf;base64,AAA"},
		},
		IncorporationDate: shared.Date{Time: time.Date(2015, time.June, 7, 0, 0, 0, 0, time.UTC)},
		AssociatedPersons: []customers.BusinessAssociatedPerson{person},
		ClientReferenceID: new("ref-1"),
	}
}

// fullBusinessBody is the wire body of fullBusinessParams.
const fullBusinessBody = `{
	"type": "business",
	"business_legal_name": "Acme Inc.",
	"business_trade_name": "Acme",
	"business_description": "Widgets",
	"email": "ops@example.com",
	"phone": "+12223334444",
	"business_type": "llc",
	"primary_website": "https://acme.example.com",
	"other_websites": ["https://blog.example.com"],
	"registered_address": {
		"street_line_1": "1 Registered Way",
		"city": "San Francisco",
		"subdivision": "CA",
		"postal_code": "94105",
		"country": "USA"
	},
	"physical_address": {
		"street_line_1": "3 Physical Street",
		"city": "Oakland",
		"subdivision": "CA",
		"postal_code": "94607",
		"country": "USA"
	},
	"signed_agreement_id": "agreement-1",
	"endorsements": ["base", "sepa"],
	"has_accepted_terms_of_service": true,
	"identifying_information": [{"type": "ein", "issuing_country": "USA", "number": "E1"}],
	"documents": [{"purposes": ["business_formation"], "file": "data:application/pdf;base64,AAA"}],
	"incorporation_date": "2015-06-07",
	"associated_persons": [{
		"first_name": "Grace",
		"last_name": "Hopper",
		"email": "grace@example.com",
		"residential_address": {
			"street_line_1": "2 Owner Road",
			"city": "San Francisco",
			"subdivision": "CA",
			"postal_code": "94105",
			"country": "USA"
		},
		"birth_date": "1980-03-04",
		"identifying_information": [{"type": "ssn", "issuing_country": "USA", "number": "S1"}],
		"has_ownership": true,
		"has_control": false,
		"is_signer": false
	}],
	"client_reference_id": "ref-1"
}`

// createBusinessRoutes serves the business create fixture on POST
// /customers.
func createBusinessRoutes() map[string]fakeserver.Route {
	return map[string]fakeserver.Route{routeCreate: {Status: 201, Fixture: createBusinessFixture}}
}

func TestCreateBusiness(t *testing.T) {
	service, server := newService(t, createBusinessRoutes())

	customer, err := service.Create(t.Context(), fullBusinessParams(), createKey)
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	got := onlyRequest(t, server)
	assertRoute(t, got, http.MethodPost, "/customers", "")
	assertIdempotencyKey(t, got, createKey)
	assertJSONBody(t, got.Body, fullBusinessBody)
	if !bytes.HasPrefix(got.Body, []byte(`{"type":"business",`)) {
		t.Errorf("body = %s, want \"type\" as the first key", got.Body)
	}

	if customer.ID != "bridge_id_X2" {
		t.Errorf("ID = %q, want the fixture's id", customer.ID)
	}
	if customer.Type != customers.TypeBusiness {
		t.Errorf("Type = %q, want %q", customer.Type, customers.TypeBusiness)
	}
	if want := fixtureBytes(t, createBusinessFixture); !bytes.Equal(customer.RawJSON(), want) {
		t.Errorf("RawJSON() = %s, want the fixture bytes %s", customer.RawJSON(), want)
	}
}

func TestCreateBusinessSendsOnlySetFields(t *testing.T) {
	cases := []struct {
		name   string
		params *customers.CreateBusinessParams
		want   string
	}{
		{
			name:   "legal name only",
			params: &customers.CreateBusinessParams{BusinessLegalName: new("Acme")},
			want:   `{"type":"business","business_legal_name":"Acme"}`,
		},
		{
			name: "person with false flags",
			params: &customers.CreateBusinessParams{
				AssociatedPersons: []customers.BusinessAssociatedPerson{minimalBusinessPerson()},
			},
			want: `{"type":"business","associated_persons":[` + minimalBusinessPersonBody + `]}`,
		},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			service, server := newService(t, createBusinessRoutes())

			if _, err := service.Create(t.Context(), testCase.params, createKey); err != nil {
				t.Fatalf("Create: %v", err)
			}
			assertJSONBody(t, onlyRequest(t, server).Body, testCase.want)
		})
	}
}

func TestBusinessTypeIsKnown(t *testing.T) {
	known := map[customers.BusinessType]string{
		customers.BusinessTypeCooperative: "cooperative",
		customers.BusinessTypeCorporation: "corporation",
		customers.BusinessTypeLLC:         "llc",
		customers.BusinessTypeOther:       "other",
		customers.BusinessTypePartnership: "partnership",
		customers.BusinessTypeSoleProp:    "sole_prop",
		customers.BusinessTypeTrust:       "trust",
	}
	if len(known) != 7 {
		t.Fatalf("%d distinct business types, want 7", len(known))
	}
	for businessType, want := range known {
		if string(businessType) != want || !businessType.IsKnown() {
			t.Errorf("BusinessType %q (IsKnown %v), want %q and known", businessType, businessType.IsKnown(), want)
		}
	}
	for _, value := range []string{"", "LLC"} {
		if customers.BusinessType(value).IsKnown() {
			t.Errorf("BusinessType(%q).IsKnown() = true, want false", value)
		}
	}
}
