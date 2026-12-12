package associatedpersons_test

import (
	"slices"
	"testing"

	"github.com/massigerardi/bridgexyz-sdk/associatedpersons"
	"github.com/massigerardi/bridgexyz-sdk/internal/sandboxtest"
)

func TestSandboxList(t *testing.T) {
	client := sandboxtest.Client(t)
	sandboxtest.RequireWrite(t)

	service := associatedpersons.NewService(client)
	customerID := sandboxBusinessCustomer(t, client)
	first := sandboxCreatePerson(t, service, customerID)
	second := sandboxCreatePerson(t, service, customerID)

	page, err := service.List(t.Context(), customerID)
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	ids := personIDs(page.Data)
	for _, created := range []string{first.ID, second.ID} {
		if !slices.Contains(ids, created) {
			t.Errorf("Data ids = %v, want them to include %s", ids, created)
		}
	}
	t.Logf("customer %s: Count %d, ids %v", customerID, page.Count, ids)
}
