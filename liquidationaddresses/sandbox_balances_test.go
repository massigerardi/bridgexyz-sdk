package liquidationaddresses_test

import (
	"errors"
	"net/http"
	"testing"

	"github.com/massigerardi/bridgexyz-sdk/internal/sandboxtest"
	"github.com/massigerardi/bridgexyz-sdk/shared"
)

// TestSandboxGetBalances pins the refusal the sandbox answered on 2026-12-07:
// the deprecated balances route of a freshly created address is refused with
// 401 not_allowed, so the 200 path is not exercised (CD-90).
func TestSandboxGetBalances(t *testing.T) {
	service := sandboxService(t)
	customerID := sandboxtest.ApprovedCustomer(t)
	params := externalAccountSandboxParams(sandboxExternalAccount(t, customerID), shared.ChainAvalancheCChain)
	created, err := service.Create(t.Context(), customerID, params, sandboxtest.IdempotencyKey(t))
	if err != nil {
		t.Fatalf("Create: %v", err)
	}

	balance, err := service.GetBalances(t.Context(), customerID, created.ID)
	if balance != nil {
		t.Errorf("got balances of liquidation address %s, want a refusal", created.ID)
		logRawKeys(t, balance.RawJSON())
	}
	apiErr, ok := errors.AsType[*shared.APIError](err)
	if !ok {
		t.Fatalf("err = %v, want *shared.APIError", err)
	}
	t.Logf("liquidation address %s refused: status %d, code %q", created.ID, apiErr.StatusCode, apiErr.Code)
	if apiErr.StatusCode != http.StatusUnauthorized || apiErr.Code != "not_allowed" {
		t.Errorf("status, code = %d, %q, want 401, %q", apiErr.StatusCode, apiErr.Code, "not_allowed")
	}
}
