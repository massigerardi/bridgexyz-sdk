package liquidationaddresses_test

import (
	"encoding/json"
	"maps"
	"slices"
	"testing"

	"github.com/massigerardi/bridgexyz-sdk/internal/sandboxtest"
	"github.com/massigerardi/bridgexyz-sdk/liquidationaddresses"
	"github.com/massigerardi/bridgexyz-sdk/shared"
)

func TestSandboxGet(t *testing.T) {
	service := sandboxService(t)
	customerID := sandboxtest.ApprovedCustomer(t)
	params := externalAccountSandboxParams(sandboxExternalAccount(t, customerID), shared.ChainPolygon)
	created, err := service.Create(t.Context(), customerID, params, sandboxtest.IdempotencyKey(t))
	if err != nil {
		t.Fatalf("Create: %v", err)
	}

	address, err := service.Get(t.Context(), customerID, created.ID)
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	t.Logf("got liquidation address %s: customer_id %q, external_account_id %q, state %s, chain %s, currency %s, rail %s, destination currency %s",
		address.ID, address.CustomerID, address.ExternalAccountID, address.State, address.Chain, address.Currency,
		address.DestinationPaymentRail, address.DestinationCurrency)
	if address.ID != created.ID || address.CustomerID != created.CustomerID || address.ExternalAccountID != created.ExternalAccountID {
		t.Errorf("ID, CustomerID, ExternalAccountID = %q, %q, %q, want %q, %q, %q",
			address.ID, address.CustomerID, address.ExternalAccountID, created.ID, created.CustomerID, created.ExternalAccountID)
	}
	if address.Chain != created.Chain || address.Currency != created.Currency {
		t.Errorf("Chain, Currency = %q, %q, want %q, %q", address.Chain, address.Currency, created.Chain, created.Currency)
	}
	if address.DestinationPaymentRail != created.DestinationPaymentRail || address.DestinationCurrency != created.DestinationCurrency {
		t.Errorf("DestinationPaymentRail, DestinationCurrency = %q, %q, want %q, %q",
			address.DestinationPaymentRail, address.DestinationCurrency, created.DestinationPaymentRail, created.DestinationCurrency)
	}
	if address.Address == "" || address.Address != created.Address {
		t.Errorf("Address set %v and equal to the created address %v, want both true", address.Address != "", address.Address == created.Address)
	}
	if address.State != liquidationaddresses.StateActive || !address.State.IsKnown() {
		t.Errorf("State = %q (IsKnown %v), want %q and known", address.State, address.State.IsKnown(), liquidationaddresses.StateActive)
	}
	logRawKeys(t, address.RawJSON())
}

// logRawKeys logs the sorted top-level key names of the raw Get body, never
// a value.
func logRawKeys(t *testing.T, raw []byte) {
	t.Helper()
	var body map[string]json.RawMessage
	if err := json.Unmarshal(raw, &body); err != nil {
		t.Fatalf("decode raw body: %v", err)
	}
	t.Logf("raw keys %v", slices.Sorted(maps.Keys(body)))
}
