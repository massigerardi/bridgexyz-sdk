package virtualaccounts_test

import (
	"bytes"
	"context"
	"net/http"
	"testing"

	"github.com/massigerardi/bridgexyz-sdk/internal/fakeserver"
	"github.com/massigerardi/bridgexyz-sdk/shared"
	"github.com/massigerardi/bridgexyz-sdk/virtualaccounts"
)

const (
	deactivateFixture     = "sandbox/virtualaccounts/deactivate.json"
	reactivateFixture     = "sandbox/virtualaccounts/reactivate.json"
	actionConflictFixture = "errors/409_resource_state_conflict.json"
	pathDeactivate        = "/customers/cus_1/virtual_accounts/va_1/deactivate"
	pathReactivate        = "/customers/cus_1/virtual_accounts/va_1/reactivate"
)

// actionMethod is the shape Deactivate and Reactivate share.
type actionMethod func(*virtualaccounts.Service, context.Context, string, string, shared.IdempotencyKey) (*virtualaccounts.VirtualAccount, error)

// actionMethods names Deactivate and Reactivate for table tests.
var actionMethods = map[string]actionMethod{
	"Deactivate": (*virtualaccounts.Service).Deactivate,
	"Reactivate": (*virtualaccounts.Service).Reactivate,
}

// testAction calls method with key against a fake server answering path with
// fixture, and checks the request and the decoded account's status.
func testAction(t *testing.T, method actionMethod, path, fixture string, key shared.IdempotencyKey, wantStatus shared.VirtualAccountActivationStatus) {
	t.Helper()
	service, server := newService(t, map[string]fakeserver.Route{
		"POST " + path: {Status: 200, Fixture: fixture, ExpectEmptyBody: true},
	})

	account, err := method(service, t.Context(), "cus_1", "va_1", key)
	if err != nil {
		t.Fatalf("call: %v", err)
	}
	got := onlyRequest(t, server)
	assertRoute(t, got, http.MethodPost, path, "")
	assertIdempotencyKey(t, got, key)
	assertJSONBody(t, got.Body, "")
	if account.Status != wantStatus {
		t.Errorf("Status = %q, want %q", account.Status, wantStatus)
	}
	if want := fixtureBytes(t, fixture); !bytes.Equal(account.RawJSON(), want) {
		t.Errorf("RawJSON() = %s, want the fixture bytes %s", account.RawJSON(), want)
	}
}

func TestDeactivate(t *testing.T) {
	testAction(t, (*virtualaccounts.Service).Deactivate, pathDeactivate, deactivateFixture, "key-deactivate", shared.VirtualAccountActivationStatusDeactivated)
}

func TestReactivate(t *testing.T) {
	testAction(t, (*virtualaccounts.Service).Reactivate, pathReactivate, reactivateFixture, "key-reactivate", shared.VirtualAccountActivationStatusActivated)
}

func TestActionError(t *testing.T) {
	service, server := newService(t, map[string]fakeserver.Route{
		"POST " + pathDeactivate: {Status: 409, Fixture: actionConflictFixture, ExpectEmptyBody: true},
	})

	account, err := service.Deactivate(t.Context(), "cus_1", "va_1", "key-deactivate")
	if account != nil {
		t.Errorf("account = %v, want nil", account)
	}
	if !shared.IsConflict(err) {
		t.Errorf("IsConflict(%v) = false, want true", err)
	}
	onlyRequest(t, server)
}

func TestActionsRefuseBadIDs(t *testing.T) {
	cases := []struct {
		name, customerID, virtualAccountID, field string
	}{
		{"blank customer", "", "va_1", "customer_id"},
		{"slash customer", "a/b", "va_1", "customer_id"},
		{"blank account", "cus_1", "", "virtual_account_id"},
		{"slash account", "cus_1", "a/b", "virtual_account_id"},
	}
	for name, method := range actionMethods {
		for _, testCase := range cases {
			t.Run(name+" "+testCase.name, func(t *testing.T) {
				service, server := newService(t, map[string]fakeserver.Route{})

				account, err := method(service, t.Context(), testCase.customerID, testCase.virtualAccountID, "key-action")
				if account != nil {
					t.Errorf("account = %v, want nil", account)
				}
				assertValidation(t, err, testCase.field)
				assertNoRequests(t, server)
			})
		}
	}
}
