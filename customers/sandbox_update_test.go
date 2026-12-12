package customers_test

import (
	"testing"

	"github.com/massigerardi/bridgexyz-sdk/customers"
	"github.com/massigerardi/bridgexyz-sdk/internal/sandboxtest"
	"github.com/massigerardi/bridgexyz-sdk/shared"
)

func TestSandboxUpdate(t *testing.T) {
	client := sandboxtest.Client(t)
	sandboxtest.RequireWrite(t)
	service := customers.NewService(client)

	t.Run("individual", func(t *testing.T) {
		sandboxUpdateIndividual(t, service)
	})
	t.Run("business", func(t *testing.T) {
		sandboxUpdateBusiness(t, service)
	})
}

// sandboxUpdateIndividual creates an individual with a middle name, clears it
// with null, then updates only the residential address.
func sandboxUpdateIndividual(t *testing.T, service *customers.Service) {
	created, err := service.Create(t.Context(), &customers.CreateIndividualParams{
		FirstName:  new("Sandbox"),
		MiddleName: shared.Some("Sandbox"),
		LastName:   new("Updater"),
		Email:      new(sandboxtest.UniqueEmail(t)),
	}, sandboxtest.IdempotencyKey(t))
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	t.Logf("created individual %s status %s", created.ID, created.Status)
	if created.MiddleName != "Sandbox" {
		t.Fatal("create did not store the middle name, so clearing it proves nothing")
	}

	cleared, err := service.Update(t.Context(), created.ID, &customers.UpdateIndividualParams{MiddleName: shared.Null[string]()})
	if err != nil {
		t.Fatalf("Update middle_name null: %v", err)
	}
	t.Logf("cleared middle name of %s status %s", cleared.ID, cleared.Status)
	if cleared.MiddleName != "" {
		read, err := service.Get(t.Context(), created.ID)
		if err != nil {
			t.Fatalf("Get: %v", err)
		}
		cleared = read
	}
	if cleared.MiddleName != "" {
		t.Error("middle name is still set after the null update")
	}
	if cleared.FirstName != created.FirstName || cleared.LastName != created.LastName {
		t.Error("first or last name changed, but the update did not set them")
	}

	addressed, err := service.Update(t.Context(), created.ID, &customers.UpdateIndividualParams{ResidentialAddress: sandboxAddress()})
	if err != nil {
		t.Fatalf("Update residential_address: %v", err)
	}
	t.Logf("updated address of %s status %s", addressed.ID, addressed.Status)
	if addressed.ID != created.ID {
		t.Errorf("ID = %q, want %q", addressed.ID, created.ID)
	}
}

// sandboxUpdateBusiness creates a bare business, then updates only its trade
// name.
func sandboxUpdateBusiness(t *testing.T, service *customers.Service) {
	created, err := service.Create(t.Context(), &customers.CreateBusinessParams{
		BusinessLegalName: new("Sandbox Update LLC"),
		Email:             new(sandboxtest.UniqueEmail(t)),
		BusinessType:      new(customers.BusinessTypeLLC),
		RegisteredAddress: sandboxAddress(),
	}, sandboxtest.IdempotencyKey(t))
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	t.Logf("created business %s status %s", created.ID, created.Status)

	updated, err := service.Update(t.Context(), created.ID, &customers.UpdateBusinessParams{BusinessTradeName: new("Sandbox Trading")})
	if err != nil {
		t.Fatalf("Update business_trade_name: %v", err)
	}
	t.Logf("updated trade name of %s status %s", updated.ID, updated.Status)
	if updated.ID != created.ID {
		t.Errorf("ID = %q, want %q", updated.ID, created.ID)
	}
}
