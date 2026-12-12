package virtualaccounts_test

import (
	"errors"
	"net/http"
	"net/url"
	"testing"

	"github.com/massigerardi/bridgexyz-sdk/internal/sandboxtest"
	"github.com/massigerardi/bridgexyz-sdk/shared"
)

func TestSandboxSimulateDeposit(t *testing.T) {
	service := sandboxService(t)
	account := newSandboxVirtualAccount(t)

	result, err := service.SimulateDeposit(t.Context(), account.CustomerID, account.ID, depositParams("25.00"), sandboxtest.IdempotencyKey(t))
	if err != nil {
		t.Fatalf("SimulateDeposit: %v", err)
	}
	t.Logf("sandbox test: simulated deposit into %s: success %v", account.ID, result.Success)
	if !result.Success {
		t.Error("Success = false, want true")
	}
	if ids := awaitEvents(t, account.CustomerID, account.ID, "funds_received", 1); len(ids) == 0 {
		t.Error("no funds_received event, want at least one")
	}
}

func TestSandboxSimulateDepositDeactivated(t *testing.T) {
	service := sandboxService(t)
	account := newSandboxVirtualAccount(t)
	deactivatePath := "/customers/" + url.PathEscape(account.CustomerID) + "/virtual_accounts/" + url.PathEscape(account.ID) + "/deactivate"
	if err := sandboxtest.Client(t).PostBodiless(t.Context(), deactivatePath, sandboxtest.IdempotencyKey(t), nil); err != nil {
		t.Fatalf("deactivate %s: %v", account.ID, err)
	}
	t.Logf("sandbox test: deactivated %s", account.ID)

	result, err := service.SimulateDeposit(t.Context(), account.CustomerID, account.ID, depositParams("25.00"), sandboxtest.IdempotencyKey(t))
	if result != nil {
		t.Errorf("result = %v, want nil", result)
	}
	apiErr, ok := errors.AsType[*shared.APIError](err)
	if !ok {
		t.Fatalf("err = %v, want *shared.APIError", err)
	}
	t.Logf("sandbox test: simulated deposit into deactivated %s: status %d, code %s", account.ID, apiErr.StatusCode, apiErr.Code)
	if apiErr.StatusCode != http.StatusUnprocessableEntity || apiErr.Code != "unprocessable_entity" {
		t.Errorf("APIError = %d %q, want 422 %q", apiErr.StatusCode, apiErr.Code, "unprocessable_entity")
	}
}
