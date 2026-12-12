package customers_test

import (
	"testing"

	"github.com/massigerardi/bridgexyz-sdk/customers"
	"github.com/massigerardi/bridgexyz-sdk/internal/sandboxtest"
	"github.com/massigerardi/bridgexyz-sdk/shared"
)

func TestSandboxCreateIndividualQuestionnaire(t *testing.T) {
	client := sandboxtest.Client(t)
	sandboxtest.RequireWrite(t)

	params := &customers.CreateIndividualParams{
		FirstName:                  new("Sandbox"),
		LastName:                   new("Tester"),
		Email:                      new(sandboxtest.UniqueEmail(t)),
		Endorsements:               []shared.Endorsement{shared.EndorsementBase},
		AccountPurpose:             new(customers.AccountPurposeReceiveSalary),
		EmploymentStatus:           new(customers.EmploymentStatusEmployed),
		ExpectedMonthlyPaymentsUSD: new(customers.ExpectedMonthlyPayments0To4999),
		SourceOfFunds:              new(customers.SourceOfFundsSalary),
		ActingAsIntermediary:       new(false),
		Nationalities:              []string{"USA"},
		PlaceOfBirth:               &shared.PlaceOfBirth{Country: "USA"},
	}
	customer, err := customers.NewService(client).Create(t.Context(), params, sandboxtest.IdempotencyKey(t))
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	t.Logf("created customer %s status %s", customer.ID, customer.Status)
	if customer.ID == "" {
		t.Error("ID is empty")
	}
}
