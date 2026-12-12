package externalaccounts_test

import (
	"errors"
	"net/http"
	"slices"
	"testing"

	"github.com/massigerardi/bridgexyz-sdk/externalaccounts"
	"github.com/massigerardi/bridgexyz-sdk/internal/sandboxtest"
	"github.com/massigerardi/bridgexyz-sdk/shared"
)

// sandboxOwner is the owner name every sandbox create sends.
const sandboxOwner = "Sandbox Tester"

// sandboxIndividual is the individual owner of the sandbox creates that send
// owner details.
var sandboxIndividual = externalaccounts.OwnerDetails{
	AccountOwnerType: externalaccounts.OwnerTypeIndividual, FirstName: "Sandbox", LastName: "Tester",
}

// staticBRCode is brCode without its fixed amount (field 54, "10.00") and
// with its CRC recomputed. The sandbox refuses brCode itself: it does not
// support BR codes with a fixed transaction amount (CD-49).
const staticBRCode = "00020126580014br.gov.bcb.pix0136a629532e-7693-4846-852d-1bbff6b2f8cd5204000053039865802BR5913Fulano de Tal6008BRASILIA62070503***6304BDA4"

// sandboxCreate creates params on the customer customerID and fails unless
// the account is active with accountType and currency.
func sandboxCreate(t *testing.T, customerID string, params externalaccounts.CreateParams, accountType externalaccounts.AccountType, currency shared.Currency) {
	t.Helper()
	service := sandboxService(t)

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
	sandboxCreate(t, sandboxtest.ApprovedCustomer(t), &externalaccounts.USParams{
		AccountOwnerName: sandboxOwner,
		BankName:         "JPMorgan Chase",
		Address:          &shared.Address{StreetLine1: "1 Test Street", City: "San Francisco", State: "CA", PostalCode: "94105", Country: "USA"},
		Account:          externalaccounts.USAccountInput{AccountNumber: "1234567890", RoutingNumber: "021000021"},
	}, externalaccounts.AccountTypeUS, shared.CurrencyUSD)
}

func TestSandboxCreateIBAN(t *testing.T) {
	sandboxCreate(t, sandboxtest.ApprovedCustomer(t), &externalaccounts.IBANParams{
		AccountOwnerName: sandboxOwner,
		OwnerDetails:     sandboxIndividual,
		IBAN:             externalaccounts.IBANInput{AccountNumber: "DE89370400440532013000", BIC: "DEUTDEFF", Country: "DEU"},
	}, externalaccounts.AccountTypeIBAN, shared.CurrencyEUR)
}

// TestSandboxCreateSWIFT is a live contract check: the sandbox developer
// account has no SWIFT services, so Bridge refuses every swift create with
// 400 invalid_parameters on account_type (CD-70). The test fails once Bridge
// accepts the create, so the row can be revisited.
func TestSandboxCreateSWIFT(t *testing.T) {
	customerID := sandboxtest.ApprovedCustomer(t)
	service := sandboxService(t)

	account, err := service.Create(t.Context(), customerID, &externalaccounts.SWIFTParams{
		AccountOwnerName: "Sandbox Business",
		Address:          &shared.Address{StreetLine1: "Taunusanlage 12", City: "Frankfurt am Main", PostalCode: "60325", Country: "DEU"},
		OwnerDetails:     externalaccounts.OwnerDetails{AccountOwnerType: externalaccounts.OwnerTypeBusiness, BusinessName: "Sandbox Business"},
		Account:          externalaccounts.SWIFTAccountInput{AccountNumber: "12345678", BIC: "DEUTDEFF", Country: "DEU"},
	}, sandboxtest.IdempotencyKey(t))
	if err == nil {
		t.Fatalf("created external account %s: account_type %s, currency %s; want the CD-70 refusal", account.ID, account.AccountType, account.Currency)
	}
	apiError, ok := errors.AsType[*shared.APIError](err)
	if !ok {
		t.Fatalf("err = %v, want *shared.APIError", err)
	}
	t.Logf("swift create refused: status %d, code %s, fields %v", apiError.StatusCode, apiError.Code, apiError.Fields)
	if apiError.StatusCode != http.StatusBadRequest || apiError.Code != "invalid_parameters" || !slices.Equal(apiError.Fields, []string{"account_type"}) {
		t.Errorf("refusal = %d %q %v, want 400 %q [account_type]", apiError.StatusCode, apiError.Code, apiError.Fields, "invalid_parameters")
	}
}

func TestSandboxCreateCLABE(t *testing.T) {
	sandboxCreate(t, endorsedCustomer(t, shared.EndorsementSPEI), &externalaccounts.CLABEParams{
		AccountOwnerName: sandboxOwner,
		CLABE:            externalaccounts.CLABEInput{AccountNumber: "032180000118359719"},
	}, externalaccounts.AccountTypeCLABE, shared.CurrencyMXN)
}

func TestSandboxCreatePixKey(t *testing.T) {
	sandboxCreate(t, endorsedCustomer(t, shared.EndorsementPixOfframp), &externalaccounts.PixKeyParams{
		AccountOwnerName: sandboxOwner,
		PixKey:           externalaccounts.PixKeyInput{PixKey: "sdk-test@example.com"},
	}, externalaccounts.AccountTypePix, shared.CurrencyBRL)
}

func TestSandboxCreatePixBRCode(t *testing.T) {
	sandboxCreate(t, endorsedCustomer(t, shared.EndorsementPixOfframp), &externalaccounts.PixBRCodeParams{
		AccountOwnerName: sandboxOwner,
		BRCode:           externalaccounts.BRCodeInput{BRCode: staticBRCode},
	}, externalaccounts.AccountTypePix, shared.CurrencyBRL)
}

func TestSandboxCreateGB(t *testing.T) {
	sandboxCreate(t, endorsedCustomer(t, shared.EndorsementFasterPayments), &externalaccounts.GBParams{
		AccountOwnerName: sandboxOwner,
		OwnerDetails:     sandboxIndividual,
		Account:          externalaccounts.GBAccountInput{AccountNumber: "12345678", SortCode: "040004"},
	}, externalaccounts.AccountTypeGB, shared.CurrencyGBP)
}

func TestSandboxCreateBreB(t *testing.T) {
	sandboxCreate(t, endorsedCustomer(t, shared.EndorsementCOP), &externalaccounts.BreBParams{
		AccountOwnerName: sandboxOwner,
		Account:          externalaccounts.BreBAccountInput{BreBKey: "@sdktest"},
	}, externalaccounts.AccountTypeBreB, shared.CurrencyCOP)
}

func TestSandboxCreateCOBankTransfer(t *testing.T) {
	sandboxCreate(t, endorsedCustomer(t, shared.EndorsementCOP), &externalaccounts.COBankTransferParams{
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
