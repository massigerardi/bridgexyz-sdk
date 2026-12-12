package externalaccounts_test

import (
	"bytes"
	"net/http"
	"testing"

	"github.com/massigerardi/bridgexyz-sdk/externalaccounts"
	"github.com/massigerardi/bridgexyz-sdk/internal/fakeserver"
	"github.com/massigerardi/bridgexyz-sdk/shared"
)

const (
	deleteFixture = "sandbox/externalaccounts/create_iban.json"
	deletePath    = "/customers/cus_1/external_accounts/ea_1"
)

// deleteRoutes serves status and fixture on the delete route of ea_1.
func deleteRoutes(status int, fixture string) map[string]fakeserver.Route {
	return map[string]fakeserver.Route{
		"DELETE " + deletePath: {Status: status, Fixture: fixture, ExpectEmptyBody: true},
	}
}

func TestDelete(t *testing.T) {
	service, server := newService(t, deleteRoutes(200, deleteFixture))

	account, err := service.Delete(t.Context(), "cus_1", "ea_1")
	if err != nil {
		t.Fatalf("Delete: %v", err)
	}
	got := onlyRequest(t, server)
	assertRoute(t, got, http.MethodDelete, deletePath, "")
	assertIdempotencyKey(t, got, "")
	assertJSONBody(t, got.Body, "")
	if account.AccountType != externalaccounts.AccountTypeIBAN {
		t.Errorf("AccountType = %q, want %q", account.AccountType, externalaccounts.AccountTypeIBAN)
	}
	if want := fixtureBytes(t, deleteFixture); !bytes.Equal(account.RawJSON(), want) {
		t.Error("RawJSON() does not equal the fixture bytes")
	}
}

func TestDeleteNotFound(t *testing.T) {
	service, server := newService(t, deleteRoutes(404, "errors/404_not_found.json"))

	account, err := service.Delete(t.Context(), "cus_1", "ea_1")
	if account != nil {
		t.Errorf("account = %v, want nil", account)
	}
	if !shared.IsNotFound(err) {
		t.Errorf("IsNotFound(%v) = false, want true", err)
	}
	onlyRequest(t, server)
}

func TestDeleteNoRetry(t *testing.T) {
	service, server := newService(t, deleteRoutes(500, "errors/500_unexpected.json"))

	account, err := service.Delete(t.Context(), "cus_1", "ea_1")
	if account != nil {
		t.Errorf("account = %v, want nil", account)
	}
	if err == nil {
		t.Error("err = nil, want the 500 error")
	}
	onlyRequest(t, server)
}

func TestDeleteRefusesBadIDs(t *testing.T) {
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
			service, server := newService(t, deleteRoutes(200, deleteFixture))

			account, err := service.Delete(t.Context(), testCase.customerID, testCase.externalAccountID)
			if account != nil {
				t.Errorf("account = %v, want nil", account)
			}
			assertValidation(t, err, testCase.field)
			assertNoRequests(t, server)
		})
	}
}
