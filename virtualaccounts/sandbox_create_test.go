package virtualaccounts_test

import (
	"testing"

	"github.com/massigerardi/bridgexyz-sdk/internal/sandboxtest"
	"github.com/massigerardi/bridgexyz-sdk/shared"
)

func TestSandboxCreateUSD(t *testing.T) {
	account := newSandboxVirtualAccount(t)
	customerID := sandboxtest.ApprovedCustomer(t)

	if account.ID == "" || account.CustomerID != customerID {
		t.Errorf("ID, CustomerID = %q, %q, want non-empty and %q", account.ID, account.CustomerID, customerID)
	}
	if account.Status != shared.VirtualAccountActivationStatusActivated {
		t.Errorf("Status = %q, want %q", account.Status, shared.VirtualAccountActivationStatusActivated)
	}
	instructions := account.SourceDepositInstructions
	t.Logf("source %s on %v, destination %s on %s", instructions.Currency, []shared.PaymentRail(instructions.PaymentRails),
		account.Destination.Currency, account.Destination.PaymentRail)
	if instructions.Currency != shared.CurrencyUSD || instructions.BankAccountNumber == "" || instructions.BankRoutingNumber == "" {
		t.Errorf("instructions currency %q with account number set %v and routing number set %v, want usd with both set",
			instructions.Currency, instructions.BankAccountNumber != "", instructions.BankRoutingNumber != "")
	}
	if len(instructions.PaymentRails) == 0 {
		t.Error("PaymentRails is empty, want at least one rail")
	}
	if account.Destination.Currency != shared.CurrencyUSDC || account.Destination.PaymentRail != shared.PaymentRailBase {
		t.Errorf("Destination = %s on %s, want usdc on base", account.Destination.Currency, account.Destination.PaymentRail)
	}
}

func TestSandboxCreateReplay(t *testing.T) {
	service := sandboxService(t)
	customerID := sandboxtest.ApprovedCustomer(t)
	walletID, _ := sandboxDestinationWallet(t, customerID)
	params := usdParams(walletID)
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
