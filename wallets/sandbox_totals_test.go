package wallets_test

import (
	"testing"

	"github.com/shopspring/decimal"

	"github.com/massigerardi/bridgexyz-sdk/internal/sandboxtest"
	"github.com/massigerardi/bridgexyz-sdk/shared"
)

func TestSandboxGetTotalBalances(t *testing.T) {
	service := sandboxService(t)
	sandboxtest.FundedWallet(t)

	totals, err := service.GetTotalBalances(t.Context())
	if err != nil {
		t.Fatalf("GetTotalBalances: %v", err)
	}
	t.Logf("total balances: %d entries", len(totals))
	minimum := decimal.RequireFromString("100.00")
	found := false
	for _, total := range totals {
		t.Logf("entry: %s on %s", total.Currency, total.Chain)
		if total.Currency == shared.CurrencyUSDC && total.Chain == shared.ChainBase && total.Balance.GreaterThanOrEqual(minimum) {
			found = true
		}
	}
	if !found {
		t.Error("no usdc on base total of at least 100.00")
	}
}
