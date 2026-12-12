package customers_test

import (
	"testing"

	"github.com/massigerardi/bridgexyz-sdk/customers"
	"github.com/massigerardi/bridgexyz-sdk/internal/sandboxtest"
)

func TestSandboxGet(t *testing.T) {
	client := sandboxtest.Client(t)
	id := sandboxtest.ApprovedCustomer(t)

	customer, err := customers.NewService(client).Get(t.Context(), id)
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	t.Logf("customer %s: status %s", customer.ID, customer.Status)
	if customer.ID != id {
		t.Errorf("ID = %q, want %q", customer.ID, id)
	}
	if customer.Status != customers.StatusActive {
		t.Errorf("Status = %q, want %q", customer.Status, customers.StatusActive)
	}
	if len(customer.Endorsements) == 0 {
		t.Fatal("Endorsements is empty, want at least one")
	}
	for _, endorsement := range customer.Endorsements {
		t.Logf("endorsement %s:%s", endorsement.Name, endorsement.Status)
		if endorsement.Status != customers.EndorsementStatusApproved {
			t.Errorf("endorsement %s: Status = %q, want %q", endorsement.Name, endorsement.Status, customers.EndorsementStatusApproved)
		}
		if endorsement.Requirements == nil {
			t.Errorf("endorsement %s: Requirements = nil, want non-nil", endorsement.Name)
		}
	}
}
