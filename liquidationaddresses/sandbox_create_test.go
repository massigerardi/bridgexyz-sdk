package liquidationaddresses_test

import (
	"testing"

	"github.com/massigerardi/bridgexyz-sdk/internal/sandboxtest"
	"github.com/massigerardi/bridgexyz-sdk/liquidationaddresses"
	"github.com/massigerardi/bridgexyz-sdk/shared"
)

func TestSandboxCreateExternalAccount(t *testing.T) {
	service := sandboxService(t)
	customerID := sandboxtest.ApprovedCustomer(t)
	externalAccountID := sandboxExternalAccount(t, customerID)

	address, err := service.Create(t.Context(), customerID, externalAccountSandboxParams(externalAccountID, shared.ChainBase), sandboxtest.IdempotencyKey(t))
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	t.Logf("created liquidation address %s: customer_id %q, external_account_id %q, state %s, chain %s, currency %s, rail %s, destination currency %s",
		address.ID, address.CustomerID, address.ExternalAccountID, address.State, address.Chain, address.Currency,
		address.DestinationPaymentRail, address.DestinationCurrency)
	if address.ID == "" || address.Address == "" {
		t.Errorf("ID = %q and Address set %v, want both set", address.ID, address.Address != "")
	}
	if address.Chain != shared.ChainBase || address.Currency != shared.CurrencyUSDC {
		t.Errorf("Chain, Currency = %q, %q, want base, usdc", address.Chain, address.Currency)
	}
	if address.ExternalAccountID != externalAccountID {
		t.Errorf("ExternalAccountID = %q, want %q", address.ExternalAccountID, externalAccountID)
	}
	if address.DestinationPaymentRail != shared.PaymentRailACH || address.DestinationCurrency != shared.CurrencyUSD {
		t.Errorf("DestinationPaymentRail, DestinationCurrency = %q, %q, want ach, usd", address.DestinationPaymentRail, address.DestinationCurrency)
	}
	if address.State != liquidationaddresses.StateActive {
		t.Errorf("State = %q, want %q", address.State, liquidationaddresses.StateActive)
	}
}

func TestSandboxCreateReplay(t *testing.T) {
	service := sandboxService(t)
	customerID := sandboxtest.ApprovedCustomer(t)
	params := externalAccountSandboxParams(sandboxExternalAccount(t, customerID), shared.ChainEthereum)
	key := sandboxtest.IdempotencyKey(t)

	first, err := service.Create(t.Context(), customerID, params, key)
	if err != nil {
		t.Fatalf("first Create: %v", err)
	}
	replayed, err := service.Create(t.Context(), customerID, params, key)
	if err != nil {
		t.Fatalf("replayed Create: %v", err)
	}
	t.Logf("first %s on %s, replayed %s", first.ID, first.Chain, replayed.ID)
	if first.ID == "" || replayed.ID != first.ID {
		t.Errorf("replayed ID = %q, want the first ID %q", replayed.ID, first.ID)
	}
}
