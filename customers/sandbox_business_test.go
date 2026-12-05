package customers_test

import (
	"testing"
	"time"

	"github.com/massigerardi/bridge-sdk/customers"
	"github.com/massigerardi/bridge-sdk/internal/sandboxtest"
	"github.com/massigerardi/bridge-sdk/internal/transport"
	"github.com/massigerardi/bridge-sdk/shared"
)

// sandboxAddress returns a California address: the sandbox refused
// subdivision NY with 400 "Unsupported subdivision" (CD-35).
func sandboxAddress() *shared.Address {
	return &shared.Address{
		StreetLine1: "123 Main St",
		City:        "San Francisco",
		Subdivision: "CA",
		PostalCode:  "94105",
		Country:     "USA",
	}
}

func TestSandboxCreateBusiness(t *testing.T) {
	client := sandboxtest.Client(t)
	sandboxtest.RequireWrite(t)
	service := customers.NewService(client)

	params := &customers.CreateBusinessParams{
		BusinessLegalName:         new("Sandbox Business LLC"),
		Email:                     new(sandboxtest.UniqueEmail(t)),
		BusinessType:              new(customers.BusinessTypeLLC),
		RegisteredAddress:         sandboxAddress(),
		Endorsements:              []shared.Endorsement{shared.EndorsementBase},
		HasAcceptedTermsOfService: new(true),
		AssociatedPersons: []customers.BusinessAssociatedPerson{{
			FirstName:          "Sandbox",
			LastName:           "Owner",
			Email:              sandboxtest.UniqueEmail(t),
			ResidentialAddress: *sandboxAddress(),
			BirthDate:          shared.Date{Time: time.Date(1980, 1, 1, 0, 0, 0, 0, time.UTC)},
			IdentifyingInformation: []shared.IdentifyingInformation{
				{Type: shared.IdentificationTypeSSN, IssuingCountry: "USA", Number: "123-45-6789"},
			},
			HasOwnership: true,
			HasControl:   false,
			IsSigner:     false,
		}},
	}
	customer, err := service.Create(t.Context(), params, sandboxtest.IdempotencyKey(t))
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	t.Logf("created business customer %s status %s with %d associated persons", customer.ID, customer.Status, len(customer.AssociatedPersons))
	if customer.ID == "" {
		t.Fatal("ID is empty")
	}
	if customer.Type != customers.TypeBusiness {
		t.Errorf("Type = %q, want %q", customer.Type, customers.TypeBusiness)
	}
	if !customer.Status.IsKnown() {
		t.Errorf("Status %q is not known", customer.Status)
	}

	assertSandboxPersonFlags(t, client, customer.ID, sandboxPersonID(t, service, customer))
}

// sandboxPersonID returns the id of the business's only associated person,
// read from the create response or, when it lists none, from a Get.
func sandboxPersonID(t *testing.T, service *customers.Service, customer *customers.Customer) string {
	t.Helper()
	persons := customer.AssociatedPersons
	if len(persons) == 0 {
		read, err := service.Get(t.Context(), customer.ID)
		if err != nil {
			t.Fatalf("Get: %v", err)
		}
		persons = read.AssociatedPersons
		t.Logf("create listed no associated persons; Get lists %d", len(persons))
	}
	if len(persons) != 1 || persons[0].ID == "" {
		t.Fatalf("customer lists %d associated persons, want 1 with an id", len(persons))
	}
	return persons[0].ID
}

// assertSandboxPersonFlags reads the associated person with a raw GET and
// fails unless has_ownership is true and has_control and is_signer are an
// explicit false: Bridge returns omitted flags as null (CD-40).
func assertSandboxPersonFlags(t *testing.T, client *transport.Client, customerID, personID string) {
	t.Helper()
	var person struct {
		ID           string `json:"id"`
		HasOwnership *bool  `json:"has_ownership"`
		HasControl   *bool  `json:"has_control"`
		IsSigner     *bool  `json:"is_signer"`
	}
	if err := client.Get(t.Context(), "/customers/"+customerID+"/associated_persons/"+personID, nil, &person); err != nil {
		t.Fatalf("get associated person: %v", err)
	}
	t.Logf("associated person %s", person.ID)
	if person.HasOwnership == nil || !*person.HasOwnership {
		t.Error("has_ownership is not a non-nil true")
	}
	falseFlags := map[string]*bool{"has_control": person.HasControl, "is_signer": person.IsSigner}
	for name, flag := range falseFlags {
		if flag == nil || *flag {
			t.Errorf("%s is not a non-nil false", name)
		}
	}
}
