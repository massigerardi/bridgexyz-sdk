package externalaccounts_test

import (
	"testing"

	"github.com/massigerardi/bridge-sdk/externalaccounts"
	"github.com/massigerardi/bridge-sdk/internal/sandboxtest"
	"github.com/massigerardi/bridge-sdk/shared"
)

// sandboxOwner is the owner name every sandbox create sends.
const sandboxOwner = "Sandbox Tester"

// sandboxIndividual is the individual owner of the sandbox creates that send
// owner details.
var sandboxIndividual = externalaccounts.OwnerDetails{
	AccountOwnerType: externalaccounts.OwnerTypeIndividual, FirstName: "Sandbox", LastName: "Tester",
}

// sandboxCreate creates params on the approved customer and fails unless the
// account is active with accountType and currency.
func sandboxCreate(t *testing.T, params externalaccounts.CreateParams, accountType externalaccounts.AccountType, currency shared.Currency) {
	t.Helper()
	service := sandboxService(t)
	customerID := sandboxtest.ApprovedCustomer(t)

	account, err := service.Create(t.Context(), customerID, params, sandboxtest.IdempotencyKey(t))
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	t.Logf("created external account %s: account_type %s, currency %s", account.ID, account.AccountType, account.Currency)
	if account.ID == "" {
		t.Error("ID is empty, want an id")
	}
	if account.AccountType != accountType || account.Currency != currency {
		t.Errorf("AccountType, Currency = %q, %q, want %q, %q", account.AccountType, account.Currency, accountType, currency)
	}
	if !account.Active {
		t.Error("Active = false, want true")
	}
}

func TestSandboxCreateUS(t *testing.T) {
	sandboxCreate(t, &externalaccounts.USParams{
		AccountOwnerName: sandboxOwner,
		Address:          &shared.Address{StreetLine1: "1 Test Street", City: "San Francisco", State: "CA", PostalCode: "94105", Country: "USA"},
		Account:          externalaccounts.USAccountInput{AccountNumber: "1234567890", RoutingNumber: "021000021"},
	}, externalaccounts.AccountTypeUS, shared.CurrencyUSD)
}

func TestSandboxCreateIBAN(t *testing.T) {
	sandboxCreate(t, &externalaccounts.IBANParams{
		AccountOwnerName: sandboxOwner,
		OwnerDetails:     sandboxIndividual,
		IBAN:             externalaccounts.IBANInput{AccountNumber: "DE89370400440532013000", BIC: "DEUTDEFF", Country: "DEU"},
	}, externalaccounts.AccountTypeIBAN, shared.CurrencyEUR)
}

func TestSandboxCreateSWIFT(t *testing.T) {
	sandboxCreate(t, &externalaccounts.SWIFTParams{
		AccountOwnerName: "Sandbox Business",
		OwnerDetails:     externalaccounts.OwnerDetails{AccountOwnerType: externalaccounts.OwnerTypeBusiness, BusinessName: "Sandbox Business"},
		Account:          externalaccounts.SWIFTAccountInput{AccountNumber: "12345678", BIC: "DEUTDEFF", Country: "DEU"},
	}, externalaccounts.AccountTypeSWIFT, shared.CurrencyUSD)
}

func TestSandboxCreateCLABE(t *testing.T) {
	sandboxCreate(t, &externalaccounts.CLABEParams{
		AccountOwnerName: sandboxOwner,
		CLABE:            externalaccounts.CLABEInput{AccountNumber: "032180000118359719"},
	}, externalaccounts.AccountTypeCLABE, shared.CurrencyMXN)
}

func TestSandboxCreatePixKey(t *testing.T) {
	sandboxCreate(t, &externalaccounts.PixKeyParams{
		AccountOwnerName: sandboxOwner,
		PixKey:           externalaccounts.PixKeyInput{PixKey: "sdk-test@example.com"},
	}, externalaccounts.AccountTypePix, shared.CurrencyBRL)
}

func TestSandboxCreatePixBRCode(t *testing.T) {
	sandboxCreate(t, &externalaccounts.PixBRCodeParams{
		AccountOwnerName: sandboxOwner,
		BRCode:           externalaccounts.BRCodeInput{BRCode: brCode},
	}, externalaccounts.AccountTypePix, shared.CurrencyBRL)
}

func TestSandboxCreateGB(t *testing.T) {
	sandboxCreate(t, &externalaccounts.GBParams{
		AccountOwnerName: sandboxOwner,
		Account:          externalaccounts.GBAccountInput{AccountNumber: "12345678", SortCode: "040004"},
	}, externalaccounts.AccountTypeGB, shared.CurrencyGBP)
}

func TestSandboxCreateBreB(t *testing.T) {
	sandboxCreate(t, &externalaccounts.BreBParams{
		AccountOwnerName: sandboxOwner,
		Account:          externalaccounts.BreBAccountInput{BreBKey: "@sdktest"},
	}, externalaccounts.AccountTypeBreB, shared.CurrencyCOP)
}

func TestSandboxCreateCOBankTransfer(t *testing.T) {
	sandboxCreate(t, &externalaccounts.COBankTransferParams{
		AccountOwnerName: sandboxOwner,
		OwnerDetails:     sandboxIndividual,
		Account: externalaccounts.COBankTransferAccountInput{
			AccountNumber:  "12345678901234",
			BankCode:       "1007",
			AccountType:    externalaccounts.COAccountTypeSavings,
			DocumentType:   shared.CoBankTransferDocumentTypeCC,
			DocumentNumber: "1234567890",
			PhoneNumber:    "+573001234567",
		},
	}, externalaccounts.AccountTypeCOBankTransfer, shared.CurrencyCOP)
}
