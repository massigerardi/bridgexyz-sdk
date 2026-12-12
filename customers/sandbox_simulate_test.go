package customers_test

import (
	"testing"

	"github.com/massigerardi/bridgexyz-sdk/customers"
	"github.com/massigerardi/bridgexyz-sdk/internal/sandboxtest"
)

func TestSandboxSimulateKYCApproval(t *testing.T) {
	client := sandboxtest.Client(t)
	sandboxtest.RequireWrite(t)

	body := map[string]any{
		"type":         "individual",
		"first_name":   "Sandbox",
		"last_name":    "Tester",
		"email":        sandboxtest.UniqueEmail(t),
		"endorsements": []string{"base"},
	}
	var created struct {
		ID string `json:"id"`
	}
	if err := client.Post(t.Context(), "/customers", sandboxtest.IdempotencyKey(t), body, &created); err != nil {
		t.Fatalf("create customer: %v", err)
	}
	t.Logf("created customer %s", created.ID)

	result, err := customers.NewService(client).SimulateKYCApproval(t.Context(), created.ID, sandboxtest.IdempotencyKey(t))
	if err != nil {
		t.Fatalf("SimulateKYCApproval: %v", err)
	}
	t.Logf("simulate approval: success %v, kyc_status %s, IsKnown %v", result.Success, result.KYCStatus, result.KYCStatus.IsKnown())
	if !result.Success {
		t.Error("Success = false, want true")
	}
	if result.CustomerID != created.ID {
		t.Errorf("CustomerID = %q, want %q", result.CustomerID, created.ID)
	}
}
