package externalaccounts_test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"testing"

	"github.com/massigerardi/bridgexyz-sdk/externalaccounts"
	"github.com/massigerardi/bridgexyz-sdk/internal/fakeserver"
	"github.com/massigerardi/bridgexyz-sdk/shared"
)

const (
	updateRoute     = "PUT /customers/cus_1/external_accounts/ea_1"
	updatePath      = "/customers/cus_1/external_accounts/ea_1"
	updateUSFixture = "spec/externalaccounts/create_us.json"
)

// updateAddress is a valid address for the update tests.
var updateAddress = shared.Address{StreetLine1: "1 Test Street", City: "San Francisco", State: "CA", PostalCode: "94105", Country: "USA"}

func TestUpdateAddress(t *testing.T) {
	service, server := newService(t, map[string]fakeserver.Route{
		updateRoute: {Status: 200, Fixture: getIBANFixture},
	})

	account, err := service.Update(t.Context(), "cus_1", "ea_1", externalaccounts.UpdateParams{Address: new(updateAddress)})
	if err != nil {
		t.Fatalf("Update: %v", err)
	}
	got := onlyRequest(t, server)
	assertRoute(t, got, http.MethodPut, updatePath, "")
	assertIdempotencyKey(t, got, "")
	assertJSONBody(t, got.Body,
		`{"address":{"street_line_1":"1 Test Street","city":"San Francisco","state":"CA","postal_code":"94105","country":"USA"}}`)
	if account.ID != "bridge_id_X8" || account.AccountType != externalaccounts.AccountTypeIBAN {
		t.Errorf("ID, AccountType = %q, %q, want %q, %q", account.ID, account.AccountType, "bridge_id_X8", externalaccounts.AccountTypeIBAN)
	}
	if want := fixtureBytes(t, getIBANFixture); !bytes.Equal(account.RawJSON(), want) {
		t.Errorf("RawJSON() = %s, want the fixture bytes %s", account.RawJSON(), want)
	}
}

func TestUpdateAccount(t *testing.T) {
	cases := []struct {
		name    string
		account externalaccounts.USAccountUpdate
		body    string
	}{
		{"routing number", externalaccounts.USAccountUpdate{RoutingNumber: "021000021"}, `{"account":{"routing_number":"021000021"}}`},
		{"checking or savings", externalaccounts.USAccountUpdate{CheckingOrSavings: externalaccounts.CheckingOrSavingsSavings}, `{"account":{"checking_or_savings":"savings"}}`},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			service, server := newService(t, map[string]fakeserver.Route{
				updateRoute: {Status: 200, Fixture: updateUSFixture},
			})

			account, err := service.Update(t.Context(), "cus_1", "ea_1", externalaccounts.UpdateParams{Account: new(testCase.account)})
			if err != nil {
				t.Fatalf("Update: %v", err)
			}
			got := onlyRequest(t, server)
			assertRoute(t, got, http.MethodPut, updatePath, "")
			assertIdempotencyKey(t, got, "")
			assertJSONBody(t, got.Body, testCase.body)
			if account.ID != "ea_123" || account.AccountType != externalaccounts.AccountTypeUS {
				t.Errorf("ID, AccountType = %q, %q, want %q, %q", account.ID, account.AccountType, "ea_123", externalaccounts.AccountTypeUS)
			}
			if account.US == nil {
				t.Fatal("US = nil, want the us detail")
			}
			if account.US.RoutingNumber != "121000248" || account.US.CheckingOrSavings != externalaccounts.CheckingOrSavingsChecking {
				t.Errorf("US.RoutingNumber, US.CheckingOrSavings = %q, %q, want %q, %q",
					account.US.RoutingNumber, account.US.CheckingOrSavings, "121000248", externalaccounts.CheckingOrSavingsChecking)
			}
		})
	}
}

func TestUpdateRefusals(t *testing.T) {
	cases := []struct {
		name, customerID, externalAccountID string
		params                              externalaccounts.UpdateParams
		field                               string
	}{
		{"empty params", "cus_1", "ea_1", externalaccounts.UpdateParams{}, "params"},
		{"empty account", "cus_1", "ea_1", externalaccounts.UpdateParams{Account: &externalaccounts.USAccountUpdate{}}, "account"},
		{"8-character routing number", "cus_1", "ea_1",
			externalaccounts.UpdateParams{Account: &externalaccounts.USAccountUpdate{RoutingNumber: "02100002"}}, "account.routing_number"},
		{"10-character routing number", "cus_1", "ea_1",
			externalaccounts.UpdateParams{Account: &externalaccounts.USAccountUpdate{RoutingNumber: "0210000210"}}, "account.routing_number"},
		{"no street line 1", "cus_1", "ea_1",
			externalaccounts.UpdateParams{Address: &shared.Address{City: "San Francisco", Country: "USA"}}, "address.street_line_1"},
		{"no city", "cus_1", "ea_1",
			externalaccounts.UpdateParams{Address: &shared.Address{StreetLine1: "1 Test Street", Country: "USA"}}, "address.city"},
		{"alpha-2 country", "cus_1", "ea_1",
			externalaccounts.UpdateParams{Address: &shared.Address{StreetLine1: "1 Test Street", City: "San Francisco", Country: "US"}}, "address.country"},
		{"blank customer", "", "ea_1", externalaccounts.UpdateParams{Address: new(updateAddress)}, "customer_id"},
		{"slash customer", "a/b", "ea_1", externalaccounts.UpdateParams{Address: new(updateAddress)}, "customer_id"},
		{"blank account", "cus_1", "", externalaccounts.UpdateParams{Address: new(updateAddress)}, "external_account_id"},
		{"slash account", "cus_1", "a/b", externalaccounts.UpdateParams{Address: new(updateAddress)}, "external_account_id"},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			service, server := newService(t, map[string]fakeserver.Route{})

			account, err := service.Update(t.Context(), testCase.customerID, testCase.externalAccountID, testCase.params)
			if account != nil {
				t.Errorf("account = %v, want nil", account)
			}
			assertValidation(t, err, testCase.field)
			assertNoRequests(t, server)
		})
	}
}

func TestUpdateRepeatable(t *testing.T) {
	service, server := newService(t, map[string]fakeserver.Route{
		updateRoute: {Status: 200, Fixture: updateUSFixture},
	})
	params := externalaccounts.UpdateParams{
		Address: new(updateAddress),
		Account: &externalaccounts.USAccountUpdate{CheckingOrSavings: externalaccounts.CheckingOrSavingsSavings, RoutingNumber: "021000021"},
	}
	before, err := json.Marshal(params)
	if err != nil {
		t.Fatalf("encode params: %v", err)
	}

	for range 2 {
		if _, err := service.Update(t.Context(), "cus_1", "ea_1", params); err != nil {
			t.Fatalf("Update: %v", err)
		}
	}
	recorded := server.Recorded()
	if len(recorded) != 2 {
		t.Fatalf("recorded %d requests, want 2", len(recorded))
	}
	for _, got := range recorded {
		assertRoute(t, got, http.MethodPut, updatePath, "")
		assertIdempotencyKey(t, got, "")
	}
	if !bytes.Equal(recorded[0].Body, recorded[1].Body) {
		t.Errorf("bodies differ: %s and %s", recorded[0].Body, recorded[1].Body)
	}
	after, err := json.Marshal(params)
	if err != nil {
		t.Fatalf("encode params: %v", err)
	}
	if !bytes.Equal(before, after) {
		t.Errorf("params changed: %s, want %s", after, before)
	}
}

func TestRedactUpdateParams(t *testing.T) {
	account := externalaccounts.USAccountUpdate{CheckingOrSavings: "KIND-SENTINEL", RoutingNumber: "ROUTING-SENTINEL"}
	params := externalaccounts.UpdateParams{Address: sentinelAddress, Account: &account}
	assertConstantRedaction(t, "UpdateParams", params, "STREET-SENTINEL", "CITY-SENTINEL", "ROUTING-SENTINEL", "KIND-SENTINEL")
	assertConstantRedaction(t, "USAccountUpdate", account, "ROUTING-SENTINEL", "KIND-SENTINEL")
	printed := map[string]any{
		"externalaccounts.UpdateParams{[REDACTED]}":    params,
		"externalaccounts.USAccountUpdate{[REDACTED]}": account,
	}
	for want, value := range printed {
		for _, verb := range []string{"%v", "%+v", "%#v", "%s"} {
			if got := fmt.Sprintf(verb, value); got != want {
				t.Errorf("%s = %q, want %q", verb, got, want)
			}
		}
	}
}
