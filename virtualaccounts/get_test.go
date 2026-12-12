package virtualaccounts_test

import (
	"bytes"
	"net/http"
	"testing"

	"github.com/massigerardi/bridgexyz-sdk/internal/fakeserver"
	"github.com/massigerardi/bridgexyz-sdk/shared"
)

const (
	getFixture = "sandbox/virtualaccounts/get.json"
	routeGet   = "GET /customers/cus_1/virtual_accounts/va_1"
)

func TestGet(t *testing.T) {
	service, server := newService(t, map[string]fakeserver.Route{routeGet: {Status: 200, Fixture: getFixture}})

	account, err := service.Get(t.Context(), "cus_1", "va_1")
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	got := onlyRequest(t, server)
	assertRoute(t, got, http.MethodGet, "/customers/cus_1/virtual_accounts/va_1", "")
	assertIdempotencyKey(t, got, "")
	assertJSONBody(t, got.Body, "")

	if account.ID != "bridge_id_X3" || account.CustomerID != "bridge_customer_id_X1" {
		t.Errorf("ID, CustomerID = %q, %q, want %q, %q", account.ID, account.CustomerID, "bridge_id_X3", "bridge_customer_id_X1")
	}
	if account.Status != shared.VirtualAccountActivationStatusActivated {
		t.Errorf("Status = %q, want %q", account.Status, shared.VirtualAccountActivationStatusActivated)
	}
	instructions := account.SourceDepositInstructions
	if instructions.Currency != shared.CurrencyUSD {
		t.Errorf("instructions Currency = %q, want %q", instructions.Currency, shared.CurrencyUSD)
	}
	if len(instructions.PaymentRails) == 0 {
		t.Error("PaymentRails is empty, want at least one rail")
	}
	if account.Destination.Currency != shared.CurrencyUSDC || account.Destination.PaymentRail != shared.PaymentRailEthereum {
		t.Errorf("Destination = %s on %s, want usdc on ethereum", account.Destination.Currency, account.Destination.PaymentRail)
	}
	if want := fixtureBytes(t, getFixture); !bytes.Equal(account.RawJSON(), want) {
		t.Errorf("RawJSON() = %s, want the fixture bytes %s", account.RawJSON(), want)
	}
}

func TestGetRefusesBadIDs(t *testing.T) {
	badIDs := map[string]string{"blank": "", "slash": "a/b"}
	for name, badID := range badIDs {
		t.Run("customer "+name, func(t *testing.T) {
			service, server := newService(t, map[string]fakeserver.Route{})
			_, err := service.Get(t.Context(), badID, "va_1")
			assertValidation(t, err, "customer_id")
			assertNoRequests(t, server)
		})
		t.Run("virtual account "+name, func(t *testing.T) {
			service, server := newService(t, map[string]fakeserver.Route{})
			_, err := service.Get(t.Context(), "cus_1", badID)
			assertValidation(t, err, "virtual_account_id")
			assertNoRequests(t, server)
		})
	}
}
