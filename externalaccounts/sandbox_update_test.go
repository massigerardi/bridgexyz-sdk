package externalaccounts_test

import (
	"testing"

	"github.com/massigerardi/bridgexyz-sdk/externalaccounts"
	"github.com/massigerardi/bridgexyz-sdk/internal/sandboxtest"
	"github.com/massigerardi/bridgexyz-sdk/shared"
)

// sandboxAddress is the address the sandbox US create and address update
// send.
var sandboxAddress = shared.Address{StreetLine1: "1 Test Street", City: "San Francisco", State: "CA", PostalCode: "94105", Country: "USA"}

func TestSandboxUpdateAddress(t *testing.T) {
	customerID := sandboxtest.ApprovedCustomer(t)
	service := sandboxService(t)
	created, err := service.Create(t.Context(), customerID, &externalaccounts.IBANParams{
		AccountOwnerName: sandboxOwner,
		OwnerDetails:     sandboxIndividual,
		IBAN:             externalaccounts.IBANInput{AccountNumber: sandboxIBAN, BIC: "DEUTDEFF", Country: "DEU"},
	}, sandboxtest.IdempotencyKey(t))
	if err != nil {
		t.Fatalf("Create: %v", err)
	}

	account, err := service.Update(t.Context(), customerID, created.ID, externalaccounts.UpdateParams{Address: new(sandboxAddress)})
	if err != nil {
		t.Fatalf("Update: %v", err)
	}
	t.Logf("updated external account %s: account_type %s, active %v", account.ID, account.AccountType, account.Active)
	if account.ID != created.ID {
		t.Errorf("ID = %q, want %q", account.ID, created.ID)
	}
}

func TestSandboxUpdateUSAccount(t *testing.T) {
	customerID := sandboxtest.ApprovedCustomer(t)
	service := sandboxService(t)
	created, err := service.Create(t.Context(), customerID, &externalaccounts.USParams{
		AccountOwnerName: sandboxOwner,
		BankName:         "JPMorgan Chase",
		Address:          new(sandboxAddress),
		Account:          externalaccounts.USAccountInput{AccountNumber: "1234567890", RoutingNumber: "021000021"},
	}, sandboxtest.IdempotencyKey(t))
	if err != nil {
		t.Fatalf("Create: %v", err)
	}

	account, err := service.Update(t.Context(), customerID, created.ID, externalaccounts.UpdateParams{
		Account: &externalaccounts.USAccountUpdate{CheckingOrSavings: externalaccounts.CheckingOrSavingsSavings},
	})
	if err != nil {
		t.Fatalf("Update: %v", err)
	}
	t.Logf("updated external account %s: account_type %s, active %v", account.ID, account.AccountType, account.Active)
	if account.ID != created.ID {
		t.Errorf("ID = %q, want %q", account.ID, created.ID)
	}
	if account.US == nil {
		t.Fatal("US = nil, want the us detail")
	}
	if account.US.CheckingOrSavings != externalaccounts.CheckingOrSavingsSavings {
		t.Errorf("US.CheckingOrSavings = %q, want %q", account.US.CheckingOrSavings, externalaccounts.CheckingOrSavingsSavings)
	}
}
