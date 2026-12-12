package customers_test

import (
	"testing"
	"time"

	"github.com/massigerardi/bridgexyz-sdk/customers"
	"github.com/massigerardi/bridgexyz-sdk/internal/sandboxtest"
	"github.com/massigerardi/bridgexyz-sdk/shared"
)

func TestSandboxCreateIndividual(t *testing.T) {
	client := sandboxtest.Client(t)
	sandboxtest.RequireWrite(t)

	// The sandbox refused subdivision NY with 400 "Unsupported subdivision"
	// on 2026-12-05, so the address is in California.
	params := &customers.CreateIndividualParams{
		FirstName: new("Sandbox"),
		LastName:  new("Tester"),
		Email:     new(sandboxtest.UniqueEmail(t)),
		ResidentialAddress: &shared.Address{
			StreetLine1: "1 Test Street",
			City:        "San Francisco",
			Subdivision: "CA",
			PostalCode:  "94105",
			Country:     "USA",
		},
		BirthDate:                 shared.Date{Time: time.Date(1990, time.January, 2, 0, 0, 0, 0, time.UTC)},
		Endorsements:              []shared.Endorsement{shared.EndorsementBase},
		HasAcceptedTermsOfService: new(true),
	}
	customer, err := customers.NewService(client).Create(t.Context(), params, sandboxtest.IdempotencyKey(t))
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	t.Logf("created customer %s status %s has_accepted_terms_of_service %v", customer.ID, customer.Status, customer.HasAcceptedTermsOfService)
	if customer.ID == "" {
		t.Error("ID is empty")
	}
	if customer.Type != customers.TypeIndividual {
		t.Errorf("Type = %q, want %q", customer.Type, customers.TypeIndividual)
	}
	if !customer.Status.IsKnown() {
		t.Errorf("Status %q is not known", customer.Status)
	}
}
