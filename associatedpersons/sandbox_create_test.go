package associatedpersons_test

import (
	"testing"

	"github.com/massigerardi/bridgexyz-sdk/associatedpersons"
	"github.com/massigerardi/bridgexyz-sdk/internal/sandboxtest"
)

func TestSandboxCreatePerson(t *testing.T) {
	client := sandboxtest.Client(t)
	sandboxtest.RequireWrite(t)

	customerID := sandboxBusinessCustomer(t, client)
	person := sandboxCreatePerson(t, associatedpersons.NewService(client), customerID)

	if person.ID == "" {
		t.Error("ID is empty, want the created person's id")
	}
	if person.HasOwnership == nil || !*person.HasOwnership {
		t.Errorf("HasOwnership is not a non-nil true in %s", person)
	}
	falseFlags := map[string]*bool{"HasControl": person.HasControl, "IsSigner": person.IsSigner}
	for name, flag := range falseFlags {
		if flag == nil || *flag {
			t.Errorf("%s is not a non-nil false in %s", name, person)
		}
	}
	t.Logf("flags: %s", person)
}
