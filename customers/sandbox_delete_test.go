package customers_test

import (
	"errors"
	"testing"

	"github.com/massigerardi/bridgexyz-sdk/customers"
	"github.com/massigerardi/bridgexyz-sdk/internal/sandboxtest"
	"github.com/massigerardi/bridgexyz-sdk/shared"
)

func TestSandboxDelete(t *testing.T) {
	client := sandboxtest.Client(t)
	sandboxtest.RequireWrite(t)
	service := customers.NewService(client)

	params := &customers.CreateIndividualParams{
		FirstName:    new("Sandbox"),
		LastName:     new("Tester"),
		Email:        new(sandboxtest.UniqueEmail(t)),
		Endorsements: []shared.Endorsement{shared.EndorsementBase},
	}
	created, err := service.Create(t.Context(), params, sandboxtest.IdempotencyKey(t))
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	t.Logf("created customer %s", created.ID)

	deleted, err := service.Delete(t.Context(), created.ID)
	if err != nil {
		t.Fatalf("Delete: %v", err)
	}
	t.Logf("deleted customer %s, status %s", deleted.ID, deleted.Status)
	if deleted.ID != created.ID {
		t.Errorf("deleted ID = %q, want %q", deleted.ID, created.ID)
	}

	var readBack customers.Customer
	err = client.Get(t.Context(), "/customers/"+created.ID, nil, &readBack)
	if err != nil {
		apiError, ok := errors.AsType[*shared.APIError](err)
		if !ok {
			t.Fatalf("read after delete: %v", err)
		}
		t.Logf("read after delete: status %d, IsNotFound %v", apiError.StatusCode, shared.IsNotFound(err))
		return
	}
	t.Logf("read after delete: 2xx, customer %s, status %s", readBack.ID, readBack.Status)
}
