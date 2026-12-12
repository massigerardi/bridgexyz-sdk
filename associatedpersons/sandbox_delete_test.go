package associatedpersons_test

import (
	"slices"
	"testing"

	"github.com/massigerardi/bridgexyz-sdk/associatedpersons"
	"github.com/massigerardi/bridgexyz-sdk/internal/sandboxtest"
)

func TestSandboxDelete(t *testing.T) {
	client := sandboxtest.Client(t)
	sandboxtest.RequireWrite(t)

	service := associatedpersons.NewService(client)
	customerID := sandboxBusinessCustomer(t, client)
	first := sandboxCreatePerson(t, service, customerID)
	second := sandboxCreatePerson(t, service, customerID)

	// Bridge answers 204 with an empty body, so the returned person is empty
	// and only the list shows the delete took effect (CD-45).
	scoped, err := service.Delete(t.Context(), customerID, first.ID)
	if err != nil {
		t.Fatalf("Delete: %v", err)
	}
	t.Logf("Delete customer %s person %s: ok, id %q, %d raw bytes", customerID, first.ID, scoped.ID, len(scoped.RawJSON()))

	byID, err := service.DeleteByID(t.Context(), second.ID)
	if err != nil {
		t.Fatalf("DeleteByID: %v", err)
	}
	t.Logf("DeleteByID person %s: ok, id %q, %d raw bytes", second.ID, byID.ID, len(byID.RawJSON()))

	page, err := service.List(t.Context(), customerID)
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	ids := personIDs(page.Data)
	for _, deleted := range []string{first.ID, second.ID} {
		if slices.Contains(ids, deleted) {
			t.Errorf("Data ids = %v, want them to exclude deleted %s", ids, deleted)
		}
	}
	t.Logf("customer %s after deletes: Count %d, ids %v", customerID, page.Count, ids)
}
