package customers_test

import (
	"testing"

	"github.com/massigerardi/bridgexyz-sdk/customers"
	"github.com/massigerardi/bridgexyz-sdk/internal/sandboxtest"
)

// urlPresence returns "url present" or "url empty", so a test can log the
// outcome without the URL itself.
func urlPresence(link *customers.Link) string {
	if link.URL == "" {
		return "url empty"
	}
	return "url present"
}

func TestSandboxTosLinks(t *testing.T) {
	client := sandboxtest.Client(t)
	sandboxtest.RequireWrite(t)
	service := customers.NewService(client)

	created, err := service.CreateTosLink(t.Context(), sandboxtest.IdempotencyKey(t))
	if err != nil {
		t.Fatalf("CreateTosLink: %v", err)
	}
	t.Logf("create tos link: %s", urlPresence(created))
	if created.URL == "" {
		t.Error("CreateTosLink URL is empty")
	}

	customerID := sandboxtest.ApprovedCustomer(t)
	acceptance, err := service.GetTosAcceptanceLink(t.Context(), customerID)
	if err != nil {
		t.Fatalf("GetTosAcceptanceLink(%s): %v", customerID, err)
	}
	t.Logf("tos acceptance link for customer %s: %s", customerID, urlPresence(acceptance))
	if acceptance.URL == "" {
		t.Errorf("GetTosAcceptanceLink(%s) URL is empty", customerID)
	}
}
