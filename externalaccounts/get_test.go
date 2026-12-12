package externalaccounts_test

import (
	"bytes"
	"net/http"
	"slices"
	"testing"

	"github.com/massigerardi/bridgexyz-sdk/externalaccounts"
	"github.com/massigerardi/bridgexyz-sdk/internal/fakeserver"
)

const getIBANFixture = "sandbox/externalaccounts/create_iban.json"

func TestGetIBAN(t *testing.T) {
	service, server := newService(t, map[string]fakeserver.Route{
		"GET /customers/cus_1/external_accounts/ea_1": {Status: 200, Fixture: getIBANFixture},
	})

	account, err := service.Get(t.Context(), "cus_1", "ea_1")
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	got := onlyRequest(t, server)
	assertRoute(t, got, http.MethodGet, "/customers/cus_1/external_accounts/ea_1", "")
	assertIdempotencyKey(t, got, "")
	assertJSONBody(t, got.Body, "")
	if account.AccountType != externalaccounts.AccountTypeIBAN || !account.Active {
		t.Errorf("AccountType, Active = %q, %v, want %q, true", account.AccountType, account.Active, externalaccounts.AccountTypeIBAN)
	}
	if account.IBAN == nil {
		t.Fatal("IBAN = nil, want the iban detail")
	}
	if account.IBAN.Last4 != "3391" || account.IBAN.Country != "DEU" {
		t.Errorf("IBAN.Last4, IBAN.Country = %q, %q, want %q, %q", account.IBAN.Last4, account.IBAN.Country, "3391", "DEU")
	}
	if set := setDetails(account); !slices.Equal(set, []string{"IBAN"}) {
		t.Errorf("detail pointers set = %v, want [IBAN]", set)
	}
	if account.Last4 != "3391" {
		t.Errorf("Last4 = %q, want %q", account.Last4, "3391")
	}
	if want := fixtureBytes(t, getIBANFixture); !bytes.Equal(account.RawJSON(), want) {
		t.Errorf("RawJSON() = %s, want the fixture bytes %s", account.RawJSON(), want)
	}
}

func TestGetRefusesBadIDs(t *testing.T) {
	cases := []struct {
		name, customerID, externalAccountID, field string
	}{
		{"blank customer", "", "ea_1", "customer_id"},
		{"slash customer", "a/b", "ea_1", "customer_id"},
		{"blank account", "cus_1", "", "external_account_id"},
		{"slash account", "cus_1", "a/b", "external_account_id"},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			service, server := newService(t, map[string]fakeserver.Route{})

			account, err := service.Get(t.Context(), testCase.customerID, testCase.externalAccountID)
			if account != nil {
				t.Errorf("account = %v, want nil", account)
			}
			assertValidation(t, err, testCase.field)
			assertNoRequests(t, server)
		})
	}
}
