package associatedpersons_test

import (
	"crypto/rand"
	"testing"
	"time"

	"github.com/massigerardi/bridgexyz-sdk/associatedpersons"
	"github.com/massigerardi/bridgexyz-sdk/internal/sandboxtest"
	"github.com/massigerardi/bridgexyz-sdk/internal/transport"
	"github.com/massigerardi/bridgexyz-sdk/shared"
)

// sandboxBusinessCustomer creates a bare business customer through a raw
// POST, as Blinx p01-create-customer.json does (D-15), and returns its id.
func sandboxBusinessCustomer(t *testing.T, client *transport.Client) string {
	t.Helper()
	body := map[string]any{
		"type":                "business",
		"client_reference_id": "sdk-test-" + rand.Text(),
		"endorsements":        []string{"base"},
	}
	var created struct {
		ID string `json:"id"`
	}
	if err := client.Post(t.Context(), "/customers", sandboxtest.IdempotencyKey(t), body, &created); err != nil {
		t.Fatalf("create business customer: %v", err)
	}
	t.Logf("created business customer %s", created.ID)
	return created.ID
}

// sandboxCreatePerson adds a test associated person to customerID and returns
// it. HasOwnership is true and HasControl and IsSigner are an explicit false:
// Bridge refuses a create with all three flags false (CD-40).
func sandboxCreatePerson(t *testing.T, service *associatedpersons.Service, customerID string) *associatedpersons.AssociatedPerson {
	t.Helper()
	params := &associatedpersons.CreateParams{
		FirstName: "Sandbox",
		LastName:  "Owner",
		Email:     sandboxtest.UniqueEmail(t),
		ResidentialAddress: shared.Address{
			StreetLine1: "123 Main St",
			City:        "San Francisco",
			Subdivision: "CA",
			PostalCode:  "94105",
			Country:     "USA",
		},
		BirthDate: shared.Date{Time: time.Date(1980, 1, 1, 0, 0, 0, 0, time.UTC)},
		IdentifyingInformation: []shared.IdentifyingInformation{
			{Type: shared.IdentificationTypeSSN, IssuingCountry: "USA", Number: "123-45-6789"},
		},
		HasOwnership: true,
	}
	person, err := service.Create(t.Context(), customerID, params, sandboxtest.IdempotencyKey(t))
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	t.Logf("created associated person %s", person.ID)
	return person
}
