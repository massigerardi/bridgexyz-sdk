package staticmemos_test

import (
	"testing"

	"github.com/massigerardi/bridgexyz-sdk/internal/sandboxtest"
	"github.com/massigerardi/bridgexyz-sdk/shared"
)

func TestSandboxGet(t *testing.T) {
	service := sandboxService(t)
	customerID := sandboxtest.ApprovedCustomer(t)
	_, address := sandboxDestinationWallet(t, customerID)
	created, err := service.Create(t.Context(), customerID, sandboxParams(address), sandboxtest.IdempotencyKey(t))
	if err != nil {
		t.Fatalf("Create: %v", err)
	}

	memo, err := service.Get(t.Context(), customerID, created.ID)
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	t.Logf("sandbox test: got static memo %s of customer %s, status %s", memo.ID, memo.CustomerID, memo.Status)
	if memo.ID != created.ID || memo.CustomerID != created.CustomerID {
		t.Errorf("ID, CustomerID = %q, %q, want %q, %q", memo.ID, memo.CustomerID, created.ID, created.CustomerID)
	}
	if memo.Status != shared.VirtualAccountActivationStatusActivated {
		t.Errorf("Status = %q, want %q", memo.Status, shared.VirtualAccountActivationStatusActivated)
	}
	if got := memo.SourceDepositInstructions.Currency; got != shared.CurrencyUSD {
		t.Errorf("source Currency = %q, want %q", got, shared.CurrencyUSD)
	}
	if memo.Destination.Currency != shared.CurrencyUSDC || memo.Destination.PaymentRail != shared.PaymentRailBase {
		t.Errorf("Destination = %s on %s, want usdc on base", memo.Destination.Currency, memo.Destination.PaymentRail)
	}
}
