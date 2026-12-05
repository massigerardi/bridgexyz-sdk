package sandboxtest

import (
	"net/url"
	"testing"
)

func TestSandboxApprovedCustomer(t *testing.T) {
	client := Client(t)
	RequireWrite(t)

	first := ApprovedCustomer(t)
	second := ApprovedCustomer(t)
	if first == "" || first != second {
		t.Fatalf("ApprovedCustomer = %q then %q, want the same non-empty id", first, second)
	}

	var customer customerStatus
	if err := client.Get(t.Context(), "/customers/"+url.PathEscape(first), nil, &customer); err != nil {
		t.Fatalf("get customer %s: %v", first, err)
	}
	t.Logf("customer %s status %s", first, customer.Status)
	if customer.Status != statusActive {
		t.Errorf("status = %q, want %q", customer.Status, statusActive)
	}
}
