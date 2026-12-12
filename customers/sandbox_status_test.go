package customers_test

import (
	"testing"

	"github.com/massigerardi/bridgexyz-sdk/customers"
	"github.com/massigerardi/bridgexyz-sdk/internal/sandboxtest"
)

func TestSandboxStatusTerminal(t *testing.T) {
	client := sandboxtest.Client(t)
	id := sandboxtest.ApprovedCustomer(t)

	customer, err := customers.NewService(client).Get(t.Context(), id)
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	t.Logf("customer %s: status %s", customer.ID, customer.Status)
	if !customer.Status.IsTerminal() {
		t.Errorf("Status(%q).IsTerminal() = false, want true", customer.Status)
	}
}
