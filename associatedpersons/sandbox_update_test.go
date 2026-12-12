package associatedpersons_test

import (
	"testing"

	"github.com/massigerardi/bridgexyz-sdk/associatedpersons"
	"github.com/massigerardi/bridgexyz-sdk/internal/sandboxtest"
)

func TestSandboxUpdate(t *testing.T) {
	client := sandboxtest.Client(t)
	sandboxtest.RequireWrite(t)

	service := associatedpersons.NewService(client)
	customerID := sandboxBusinessCustomer(t, client)
	created := sandboxCreatePerson(t, service, customerID)

	titled, err := service.Update(t.Context(), customerID, created.ID, &associatedpersons.UpdateParams{Title: new("CFO")})
	if err != nil {
		t.Fatalf("Update: %v", err)
	}
	t.Logf("after Update: %s", titled)
	if titled.Title != "CFO" {
		t.Error("Title is not the sent value after Update")
	}
	if titled.HasControl == nil || *titled.HasControl {
		t.Errorf("HasControl is not a non-nil false after Update in %s", titled)
	}

	controlled, err := service.UpdateByID(t.Context(), created.ID, &associatedpersons.UpdateParams{HasControl: new(true)})
	if err != nil {
		t.Fatalf("UpdateByID: %v", err)
	}
	t.Logf("after UpdateByID: %s", controlled)
	if controlled.HasControl == nil || !*controlled.HasControl {
		t.Errorf("HasControl is not a non-nil true after UpdateByID in %s", controlled)
	}
	if controlled.Title != "CFO" {
		t.Error("Title did not keep the value set by Update")
	}
}
