package externalaccounts_test

import (
	"bytes"
	"context"
	"errors"
	"net/http"
	"testing"

	"github.com/massigerardi/bridgexyz-sdk/externalaccounts"
	"github.com/massigerardi/bridgexyz-sdk/internal/fakeserver"
	"github.com/massigerardi/bridgexyz-sdk/shared"
)

const (
	actionFixture        = "sandbox/externalaccounts/create_iban.json"
	actionRefusedFixture = "errors/400_invalid_parameters_key_object.json"
	actionAccountID      = "bridge_id_X8"
	pathDeactivate       = "/customers/cus_1/external_accounts/ea_1/deactivate"
	pathReactivate       = "/customers/cus_1/external_accounts/ea_1/reactivate"
)

// actionMethod is the shape Deactivate and Reactivate share.
type actionMethod func(*externalaccounts.Service, context.Context, string, string, shared.IdempotencyKey) (*externalaccounts.ExternalAccount, error)

// actionMethods names Deactivate and Reactivate for table tests.
var actionMethods = map[string]actionMethod{
	"Deactivate": (*externalaccounts.Service).Deactivate,
	"Reactivate": (*externalaccounts.Service).Reactivate,
}

// testAction calls method with key against a fake server answering path with
// the IBAN fixture, and checks the request and the decoded account.
func testAction(t *testing.T, method actionMethod, path string, key shared.IdempotencyKey) {
	t.Helper()
	service, server := newService(t, map[string]fakeserver.Route{
		"POST " + path: {Status: 200, Fixture: actionFixture, ExpectEmptyBody: true},
	})

	account, err := method(service, t.Context(), "cus_1", "ea_1", key)
	if err != nil {
		t.Fatalf("call: %v", err)
	}
	got := onlyRequest(t, server)
	assertRoute(t, got, http.MethodPost, path, "")
	assertIdempotencyKey(t, got, key)
	assertJSONBody(t, got.Body, "")
	if account.ID != actionAccountID {
		t.Errorf("ID = %q, want %q", account.ID, actionAccountID)
	}
	if want := fixtureBytes(t, actionFixture); !bytes.Equal(account.RawJSON(), want) {
		t.Errorf("RawJSON() = %s, want the fixture bytes %s", account.RawJSON(), want)
	}
}

func TestDeactivate(t *testing.T) {
	testAction(t, (*externalaccounts.Service).Deactivate, pathDeactivate, "key-deactivate")
}

func TestReactivate(t *testing.T) {
	testAction(t, (*externalaccounts.Service).Reactivate, pathReactivate, "key-reactivate")
}

func TestReactivateRefused(t *testing.T) {
	service, server := newService(t, map[string]fakeserver.Route{
		"POST " + pathReactivate: {Status: 400, Fixture: actionRefusedFixture, ExpectEmptyBody: true},
	})

	account, err := service.Reactivate(t.Context(), "cus_1", "ea_1", "key-reactivate")
	if account != nil {
		t.Errorf("account = %v, want nil", account)
	}
	apiError, ok := errors.AsType[*shared.APIError](err)
	if !ok {
		t.Fatalf("err = %v, want *shared.APIError", err)
	}
	if apiError.StatusCode != http.StatusBadRequest {
		t.Errorf("StatusCode = %d, want %d", apiError.StatusCode, http.StatusBadRequest)
	}
	onlyRequest(t, server)
}

func TestActionsRefuseBadIDs(t *testing.T) {
	cases := []struct {
		name, customerID, externalAccountID, field string
	}{
		{"blank customer", "", "ea_1", "customer_id"},
		{"slash customer", "a/b", "ea_1", "customer_id"},
		{"blank account", "cus_1", "", "external_account_id"},
		{"slash account", "cus_1", "a/b", "external_account_id"},
	}
	for name, method := range actionMethods {
		for _, testCase := range cases {
			t.Run(name+" "+testCase.name, func(t *testing.T) {
				service, server := newService(t, map[string]fakeserver.Route{})

				account, err := method(service, t.Context(), testCase.customerID, testCase.externalAccountID, "key-action")
				if account != nil {
					t.Errorf("account = %v, want nil", account)
				}
				assertValidation(t, err, testCase.field)
				assertNoRequests(t, server)
			})
		}
	}
}
