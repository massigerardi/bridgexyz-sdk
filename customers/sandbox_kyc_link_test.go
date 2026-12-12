package customers_test

import (
	"testing"
	"time"

	"github.com/massigerardi/bridgexyz-sdk/customers"
	"github.com/massigerardi/bridgexyz-sdk/internal/sandboxtest"
	"github.com/massigerardi/bridgexyz-sdk/shared"
)

func TestSandboxGetKYCLink(t *testing.T) {
	client := sandboxtest.Client(t)
	sandboxtest.RequireWrite(t)
	service := customers.NewService(client)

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
	customer, err := service.Create(t.Context(), params, sandboxtest.IdempotencyKey(t))
	if err != nil {
		t.Fatalf("Create: %v", err)
	}

	link, err := service.GetKYCLink(t.Context(), customer.ID, customers.KYCLinkGetParams{
		Endorsement: shared.EndorsementSEPA,
		RedirectURI: "https://example.com/done",
	})
	if err != nil {
		t.Fatalf("GetKYCLink(%s, sepa): %v", customer.ID, err)
	}
	t.Logf("kyc link with endorsement sepa for customer %s: %s", customer.ID, urlPresence(link))
	if link.URL == "" {
		t.Errorf("GetKYCLink(%s, sepa) URL is empty", customer.ID)
	}

	dedicated, err := service.GetKYCLink(t.Context(), customer.ID, customers.KYCLinkGetParams{Dedicated: new(true)})
	if err != nil {
		t.Fatalf("GetKYCLink(%s, dedicated): %v", customer.ID, err)
	}
	t.Logf("dedicated kyc link for customer %s: %s", customer.ID, urlPresence(dedicated))
}
