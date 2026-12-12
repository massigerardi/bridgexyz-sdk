package customers_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"testing"

	"github.com/massigerardi/bridgexyz-sdk/customers"
	"github.com/massigerardi/bridgexyz-sdk/internal/fakeserver"
	"github.com/massigerardi/bridgexyz-sdk/shared"
)

const (
	updateAddressFixture  = "sandbox/customers/update_address.json"
	updateBusinessFixture = "sandbox/customers/update_business.json"
	routeUpdate           = "PUT /customers/cus_u1"
	// updateFixtureID is the id both scrubbed update captures hold.
	updateFixtureID = "bridge_id_X3"
)

// updateRoutes serves fixture on PUT /customers/cus_u1.
func updateRoutes(fixture string) map[string]fakeserver.Route {
	return map[string]fakeserver.Route{routeUpdate: {Status: 200, Fixture: fixture}}
}

// updateAddress returns a USA address for update bodies.
func updateAddress() *shared.Address {
	return &shared.Address{
		StreetLine1: "1 Test Street",
		City:        "Testville",
		Subdivision: "CA",
		PostalCode:  "94105",
		Country:     "USA",
	}
}

// assertUpdateRequest fails unless server recorded exactly one keyless PUT to
// /customers/cus_u1 with no query and the body want.
func assertUpdateRequest(t *testing.T, server *fakeserver.Server, want string) {
	t.Helper()
	got := onlyRequest(t, server)
	assertRoute(t, got, http.MethodPut, "/customers/cus_u1", "")
	assertIdempotencyKey(t, got, "")
	assertJSONBody(t, got.Body, want)
}

func TestUpdateIndividual(t *testing.T) {
	service, server := newService(t, updateRoutes(updateAddressFixture))

	params := &customers.UpdateIndividualParams{
		MiddleName:         shared.Null[string](),
		ResidentialAddress: updateAddress(),
	}
	customer, err := service.Update(t.Context(), "cus_u1", params)
	if err != nil {
		t.Fatalf("Update: %v", err)
	}
	assertUpdateRequest(t, server, `{
		"middle_name": null,
		"residential_address": {
			"street_line_1": "1 Test Street",
			"city": "Testville",
			"subdivision": "CA",
			"postal_code": "94105",
			"country": "USA"
		}
	}`)
	if customer.ID != updateFixtureID {
		t.Errorf("ID = %q, want %q", customer.ID, updateFixtureID)
	}
}

func TestUpdateBusiness(t *testing.T) {
	service, server := newService(t, updateRoutes(updateBusinessFixture))

	params := &customers.UpdateBusinessParams{BusinessTradeName: new("Acme Trading")}
	customer, err := service.Update(t.Context(), "cus_u1", params)
	if err != nil {
		t.Fatalf("Update: %v", err)
	}
	assertUpdateRequest(t, server, `{"business_trade_name":"Acme Trading"}`)
	if customer.ID != updateFixtureID {
		t.Errorf("ID = %q, want %q", customer.ID, updateFixtureID)
	}
}

func TestUpdateEmpty(t *testing.T) {
	service, server := newService(t, updateRoutes(updateAddressFixture))

	if _, err := service.Update(t.Context(), "cus_u1", &customers.UpdateIndividualParams{}); err != nil {
		t.Fatalf("Update: %v", err)
	}
	assertUpdateRequest(t, server, `{}`)
}

func TestUpdateRepeatable(t *testing.T) {
	service, server := newService(t, updateRoutes(updateAddressFixture))

	params := &customers.UpdateIndividualParams{
		FirstName:          new("Ada"),
		MiddleName:         shared.Null[string](),
		ResidentialAddress: updateAddress(),
	}
	before, err := json.Marshal(params)
	if err != nil {
		t.Fatalf("marshal params before: %v", err)
	}
	for range 2 {
		if _, err := service.Update(t.Context(), "cus_u1", params); err != nil {
			t.Fatalf("Update: %v", err)
		}
	}
	after, err := json.Marshal(params)
	if err != nil {
		t.Fatalf("marshal params after: %v", err)
	}
	if !bytes.Equal(before, after) {
		t.Errorf("params changed: before %s, after %s", before, after)
	}
	recorded := server.Recorded()
	if len(recorded) != 2 {
		t.Fatalf("recorded %d requests, want 2", len(recorded))
	}
	if !bytes.Equal(recorded[0].Body, recorded[1].Body) {
		t.Errorf("bodies differ: %s then %s", recorded[0].Body, recorded[1].Body)
	}
}

func TestUpdateRefusals(t *testing.T) {
	lowercaseCountry := updateAddress()
	lowercaseCountry.Country = "us"
	cases := []struct {
		name       string
		customerID string
		params     customers.UpdateParams
		field      string
	}{
		{"nil params", "cus_u1", nil, "params"},
		{"typed nil individual", "cus_u1", (*customers.UpdateIndividualParams)(nil), "params"},
		{"typed nil business", "cus_u1", (*customers.UpdateBusinessParams)(nil), "params"},
		{"blank email", "cus_u1", &customers.UpdateIndividualParams{Email: new("")}, "email"},
		{
			"transliterated middle name with null middle name", "cus_u1",
			&customers.UpdateIndividualParams{MiddleName: shared.Null[string](), TransliteratedMiddleName: new("X")},
			"transliterated_middle_name",
		},
		{
			"lowercase registered country", "cus_u1",
			&customers.UpdateBusinessParams{RegisteredAddress: lowercaseCountry},
			"registered_address.country",
		},
		{"slash in customer id", "a/b", &customers.UpdateIndividualParams{}, "customer_id"},
		{"blank customer id", "", &customers.UpdateIndividualParams{}, "customer_id"},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			service, server := newService(t, updateRoutes(updateAddressFixture))

			customer, err := service.Update(t.Context(), testCase.customerID, testCase.params)
			if customer != nil {
				t.Errorf("customer = %v, want nil", customer)
			}
			assertValidation(t, err, testCase.field)
			assertNoRequests(t, server)
		})
	}
}
