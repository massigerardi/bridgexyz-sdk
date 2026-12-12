package staticmemos_test

import (
	"testing"

	"github.com/massigerardi/bridgexyz-sdk/internal/sandboxtest"
	"github.com/massigerardi/bridgexyz-sdk/shared"
)

func TestSandboxCreate(t *testing.T) {
	service := sandboxService(t)
	customerID := sandboxtest.ApprovedCustomer(t)
	_, address := sandboxDestinationWallet(t, customerID)

	memo, err := service.Create(t.Context(), customerID, sandboxParams(address), sandboxtest.IdempotencyKey(t))
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	instructions := memo.SourceDepositInstructions
	t.Logf("static memo %s of customer %q, status %q, source %s on %v, destination %s on %s", memo.ID, memo.CustomerID, memo.Status,
		instructions.Currency, instructions.PaymentRails, memo.Destination.Currency, memo.Destination.PaymentRail)
	if memo.ID == "" || memo.CustomerID != customerID {
		t.Errorf("ID, CustomerID = %q, %q, want non-empty and %q", memo.ID, memo.CustomerID, customerID)
	}
	if memo.Status != shared.VirtualAccountActivationStatusActivated {
		t.Errorf("Status = %q, want %q", memo.Status, shared.VirtualAccountActivationStatusActivated)
	}
	if instructions.Currency != shared.CurrencyUSD || instructions.DepositMessage == "" {
		t.Errorf("instructions currency %q with deposit message set %v, want usd with a message",
			instructions.Currency, instructions.DepositMessage != "")
	}
	if len(instructions.PaymentRails) == 0 {
		t.Error("PaymentRails is empty, want at least one rail")
	}
	if memo.Destination.Currency != shared.CurrencyUSDC || memo.Destination.PaymentRail != shared.PaymentRailBase {
		t.Errorf("Destination = %s on %s, want usdc on base", memo.Destination.Currency, memo.Destination.PaymentRail)
	}
}

func TestSandboxCreateReplay(t *testing.T) {
	service := sandboxService(t)
	customerID := sandboxtest.ApprovedCustomer(t)
	_, address := sandboxDestinationWallet(t, customerID)
	params := sandboxParams(address)
	key := sandboxtest.IdempotencyKey(t)

	first, err := service.Create(t.Context(), customerID, params, key)
	if err != nil {
		t.Fatalf("first Create: %v", err)
	}
	replayed, err := service.Create(t.Context(), customerID, params, key)
	if err != nil {
		t.Fatalf("replayed Create: %v", err)
	}
	t.Logf("first %s, replayed %s", first.ID, replayed.ID)
	if first.ID == "" || replayed.ID != first.ID {
		t.Errorf("replayed ID = %q, want the first ID %q", replayed.ID, first.ID)
	}
}
