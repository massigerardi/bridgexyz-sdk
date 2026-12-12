package wallets_test

import (
	"net/url"
	"testing"

	"github.com/shopspring/decimal"

	"github.com/massigerardi/bridgexyz-sdk/internal/sandboxtest"
	"github.com/massigerardi/bridgexyz-sdk/shared"
	"github.com/massigerardi/bridgexyz-sdk/wallets"
)

// sandboxWallet holds the only wallet fields the sandbox test reads, because
// Wallets.Get does not exist yet.
type sandboxWallet struct {
	Balances []wallets.Balance `json:"balances"`
}

func TestSandboxSimulateDeposit(t *testing.T) {
	service := sandboxService(t)
	funded := sandboxtest.FundedWallet(t)

	var before sandboxWallet
	path := "/customers/" + url.PathEscape(funded.CustomerID) + "/wallets/" + url.PathEscape(funded.ID)
	if err := sandboxtest.Client(t).Get(t.Context(), path, nil, &before); err != nil {
		t.Fatalf("get wallet %s: %v", funded.ID, err)
	}
	previous, ok := usdcBalance(before.Balances)
	t.Logf("wallet %s of customer %s: usdc balance present before deposit: %v", funded.ID, funded.CustomerID, ok)

	wallet, err := service.SimulateDeposit(t.Context(), funded.CustomerID, funded.ID, depositParams("1.00"), sandboxtest.IdempotencyKey(t))
	if err != nil {
		t.Fatalf("SimulateDeposit: %v", err)
	}
	after, ok := usdcBalance(wallet.Balances)
	t.Logf("wallet %s: usdc balance present after deposit: %v", wallet.ID, ok)
	if wallet.ID != funded.ID {
		t.Errorf("ID = %q, want %q", wallet.ID, funded.ID)
	}
	want := previous.Add(decimal.RequireFromString("1.00"))
	if !after.Equal(want) {
		t.Error("usdc balance after deposit does not equal the earlier balance plus 1.00")
	}
	if wallet.Chain != shared.ChainBase {
		t.Errorf("Chain = %q, want %q", wallet.Chain, shared.ChainBase)
	}
}
