package sandboxtest

import (
	"net/url"
	"testing"
	"time"

	"github.com/shopspring/decimal"
)

func TestSandboxFundedWallet(t *testing.T) {
	client := Client(t)
	RequireWrite(t)

	start := time.Now()
	first := FundedWallet(t)
	t.Logf("first FundedWallet call took %s", time.Since(start))
	second := FundedWallet(t)
	if first.CustomerID == "" || first.ID == "" || first != second {
		t.Fatalf("FundedWallet = %+v then %+v, want the same non-empty ids", first, second)
	}

	var wallet walletBalances
	path := "/customers/" + url.PathEscape(first.CustomerID) + "/wallets/" + url.PathEscape(first.ID)
	if err := client.Get(t.Context(), path, nil, &wallet); err != nil {
		t.Fatalf("get wallet %s: %v", first.ID, err)
	}
	if !wallet.usdc().GreaterThanOrEqual(decimal.RequireFromString(fundedAmount)) {
		t.Errorf("wallet %s usdc balance is below %s", first.ID, fundedAmount)
	}
}
