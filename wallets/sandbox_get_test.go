package wallets_test

import (
	"testing"

	"github.com/shopspring/decimal"

	"github.com/massigerardi/bridgexyz-sdk/internal/sandboxtest"
	"github.com/massigerardi/bridgexyz-sdk/shared"
	"github.com/massigerardi/bridgexyz-sdk/wallets"
)

func TestSandboxGet(t *testing.T) {
	service := sandboxService(t)
	funded := sandboxtest.FundedWallet(t)

	scoped, err := service.Get(t.Context(), funded.CustomerID, funded.ID)
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	assertFundedWallet(t, "Get", scoped, funded)

	byID, err := service.GetByID(t.Context(), funded.ID)
	if err != nil {
		t.Fatalf("GetByID: %v", err)
	}
	assertFundedWallet(t, "GetByID", byID, funded)
}

// assertFundedWallet fails unless wallet is the funded base wallet holding at
// least 100.00 usdc. It logs only ids, the chain and whether customer_id was
// present, never balances.
func assertFundedWallet(t *testing.T, method string, wallet *wallets.Wallet, funded sandboxtest.Wallet) {
	t.Helper()
	t.Logf("%s wallet %s: id %s, chain %s, customer_id present: %v", method, funded.ID, wallet.ID, wallet.Chain, wallet.CustomerID != "")
	if wallet.ID != funded.ID {
		t.Errorf("%s ID = %q, want %q", method, wallet.ID, funded.ID)
	}
	if wallet.Chain != shared.ChainBase {
		t.Errorf("%s Chain = %q, want %q", method, wallet.Chain, shared.ChainBase)
	}
	usdc, ok := usdcBalance(wallet.Balances)
	if !ok {
		t.Fatalf("%s: no usdc balance, want one", method)
	}
	if !usdc.GreaterThanOrEqual(decimal.RequireFromString("100.00")) {
		t.Errorf("%s: usdc balance is below 100.00", method)
	}
}
