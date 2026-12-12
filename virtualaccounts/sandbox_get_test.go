package virtualaccounts_test

import (
	"testing"

	"github.com/massigerardi/bridgexyz-sdk/shared"
)

func TestSandboxGet(t *testing.T) {
	created := newSandboxVirtualAccount(t)
	service := sandboxService(t)

	account, err := service.Get(t.Context(), created.CustomerID, created.ID)
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	t.Logf("sandbox test: got virtual account %s, status %s", account.ID, account.Status)
	if account.ID != created.ID || account.CustomerID != created.CustomerID {
		t.Errorf("ID, CustomerID = %q, %q, want %q, %q", account.ID, account.CustomerID, created.ID, created.CustomerID)
	}
	if account.Status != shared.VirtualAccountActivationStatusActivated {
		t.Errorf("Status = %q, want %q", account.Status, shared.VirtualAccountActivationStatusActivated)
	}
	if got, want := account.SourceDepositInstructions.Currency, created.SourceDepositInstructions.Currency; got != want {
		t.Errorf("source Currency = %q, want %q", got, want)
	}
}
