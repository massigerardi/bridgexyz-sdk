package associatedpersons_test

import (
	"testing"

	"github.com/massigerardi/bridgexyz-sdk/associatedpersons"
	"github.com/massigerardi/bridgexyz-sdk/internal/sandboxtest"
)

func TestSandboxGet(t *testing.T) {
	client := sandboxtest.Client(t)
	sandboxtest.RequireWrite(t)

	service := associatedpersons.NewService(client)
	customerID := sandboxBusinessCustomer(t, client)
	created := sandboxCreatePerson(t, service, customerID)

	scoped, err := service.Get(t.Context(), customerID, created.ID)
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	if scoped.ID != created.ID {
		t.Errorf("Get ID = %q, want %q", scoped.ID, created.ID)
	}
	t.Logf("Get customer %s person %s: ok, id %s", customerID, created.ID, scoped.ID)

	byID, err := service.GetByID(t.Context(), created.ID)
	if err != nil {
		t.Fatalf("GetByID: %v", err)
	}
	if byID.ID != created.ID {
		t.Errorf("GetByID ID = %q, want %q", byID.ID, created.ID)
	}
	t.Logf("GetByID person %s: ok, id %s", created.ID, byID.ID)
}
