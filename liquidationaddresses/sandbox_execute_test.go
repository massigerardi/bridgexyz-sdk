package liquidationaddresses_test

import (
	"errors"
	"net/http"
	"testing"

	"github.com/massigerardi/bridgexyz-sdk/internal/sandboxtest"
	"github.com/massigerardi/bridgexyz-sdk/shared"
)

// probeDrainID is a drain id that cannot exist on a fresh address.
const probeDrainID = "dr_sdk_probe"

// TestSandboxExecuteDrain pins the refusal the sandbox answered on
// 2026-12-07: execute of a made-up drain on a fresh solana address is
// refused with 400 not_found, not 404, so shared.IsNotFound is false. The
// sandbox produces no drain (CD-89), so the 200 path is not exercised
// (CD-93).
func TestSandboxExecuteDrain(t *testing.T) {
	service := sandboxService(t)
	customerID := sandboxtest.ApprovedCustomer(t)
	params := externalAccountSandboxParams(sandboxExternalAccount(t, customerID), shared.ChainSolana)
	address, err := service.Create(t.Context(), customerID, params, sandboxtest.IdempotencyKey(t))
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	t.Logf("created liquidation address %s on %s", address.ID, address.Chain)

	drain, err := service.ExecuteDrain(t.Context(), customerID, address.ID, probeDrainID, sandboxtest.IdempotencyKey(t))
	if drain != nil {
		t.Errorf("executed drain %s in state %s, want a refusal", drain.ID, drain.State)
	}
	apiErr, ok := errors.AsType[*shared.APIError](err)
	if !ok {
		t.Fatalf("err = %v, want *shared.APIError", err)
	}
	t.Logf("refused: status %d, code %q", apiErr.StatusCode, apiErr.Code)
	if apiErr.StatusCode != http.StatusBadRequest || apiErr.Code != "not_found" {
		t.Errorf("status, code = %d, %q, want 400, %q", apiErr.StatusCode, apiErr.Code, "not_found")
	}
}
