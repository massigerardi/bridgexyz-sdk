package wallets_test

import (
	"testing"

	"github.com/massigerardi/bridgexyz-sdk/internal/sandboxtest"
	"github.com/massigerardi/bridgexyz-sdk/shared"
	"github.com/massigerardi/bridgexyz-sdk/wallets"
)

func TestSandboxCreateBase(t *testing.T) {
	sandboxCreate(t, shared.ChainBase)
}

func TestSandboxCreateSolana(t *testing.T) {
	sandboxCreate(t, shared.ChainSolana)
}

// sandboxCreate creates a wallet on chain for the approved sandbox customer
// and checks its id, address and chain.
func sandboxCreate(t *testing.T, chain shared.Chain) {
	t.Helper()
	service := sandboxService(t)
	customerID := sandboxtest.ApprovedCustomer(t)

	wallet, err := service.Create(t.Context(), customerID, wallets.CreateParams{Chain: chain}, sandboxtest.IdempotencyKey(t))
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	t.Logf("created wallet %s on %s at %s", wallet.ID, wallet.Chain, wallet.Address)
	if wallet.ID == "" || wallet.Address == "" {
		t.Errorf("ID, Address = %q, %q, want both non-empty", wallet.ID, wallet.Address)
	}
	if wallet.Chain != chain {
		t.Errorf("Chain = %q, want %q", wallet.Chain, chain)
	}
}
