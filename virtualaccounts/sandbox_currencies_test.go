package virtualaccounts_test

import (
	"errors"
	"net/http"
	"testing"

	"github.com/massigerardi/bridgexyz-sdk/internal/sandboxtest"
	"github.com/massigerardi/bridgexyz-sdk/shared"
	"github.com/massigerardi/bridgexyz-sdk/virtualaccounts"
)

// codeMissingEndorsements is the code of Bridge's refusal for a customer
// without the endorsement a source currency needs.
const codeMissingEndorsements = "missing_required_endorsements"

func TestSandboxCreateEUR(t *testing.T) {
	sandboxCreateCurrency(t, shared.CurrencyEUR, shared.CurrencyEURC, shared.EndorsementSEPA,
		func(i virtualaccounts.DepositInstructions) []string { return []string{i.IBAN, i.BIC} })
}

func TestSandboxCreateMXN(t *testing.T) {
	sandboxCreateCurrency(t, shared.CurrencyMXN, shared.CurrencyUSDC, shared.EndorsementSPEI,
		func(i virtualaccounts.DepositInstructions) []string { return []string{i.CLABE} })
}

func TestSandboxCreateBRL(t *testing.T) {
	sandboxCreateCurrency(t, shared.CurrencyBRL, shared.CurrencyUSDC, shared.EndorsementPix,
		func(i virtualaccounts.DepositInstructions) []string { return []string{i.BRCode} })
}

func TestSandboxCreateGBP(t *testing.T) {
	sandboxCreateCurrency(t, shared.CurrencyGBP, shared.CurrencyUSDC, shared.EndorsementFasterPayments,
		func(i virtualaccounts.DepositInstructions) []string { return []string{i.AccountNumber, i.SortCode} })
}

func TestSandboxCreateCOP(t *testing.T) {
	sandboxCreateCurrency(t, shared.CurrencyCOP, shared.CurrencyUSDC, shared.EndorsementCOP,
		func(i virtualaccounts.DepositInstructions) []string { return []string{i.BreBKey} })
}

// sandboxCreateCurrency creates a source to destination on base virtual
// account on sandboxtest.ApprovedCustomer. When Bridge refuses it for a
// missing endorsement, it retries on an endorsedCustomer with endorsement.
// It fails unless one create succeeds with the source currency and every
// variant field non-empty.
func sandboxCreateCurrency(t *testing.T, source, destination shared.Currency, endorsement shared.Endorsement, variantFields func(virtualaccounts.DepositInstructions) []string) {
	t.Helper()
	service := sandboxService(t)
	customerID := sandboxtest.ApprovedCustomer(t)
	account, err := createOnCustomer(t, service, customerID, source, destination)
	if apiErr, ok := errors.AsType[*shared.APIError](err); ok && apiErr.StatusCode == http.StatusForbidden && apiErr.Code == codeMissingEndorsements {
		t.Logf("%s on the approved customer: refused %d %s, retrying on a %s customer", source, apiErr.StatusCode, apiErr.Code, endorsement)
		customerID = endorsedCustomer(t, endorsement)
		account, err = createOnCustomer(t, service, customerID, source, destination)
	}
	if err != nil {
		t.Fatalf("Create %s on customer %s: %v", source, customerID, err)
	}
	instructions := account.SourceDepositInstructions
	t.Logf("%s: created %s on customer %s, rails %v", source, account.ID, customerID, []shared.PaymentRail(instructions.PaymentRails))
	if instructions.Currency != source {
		t.Errorf("Currency = %q, want %q", instructions.Currency, source)
	}
	if len(instructions.PaymentRails) == 0 {
		t.Error("PaymentRails is empty, want at least one rail")
	}
	for index, value := range variantFields(instructions) {
		if value == "" {
			t.Errorf("variant field %d is empty, want a value", index)
		}
	}
}

// createOnCustomer creates a source to destination on base virtual account
// on customerID into its destination wallet, with a fresh key.
func createOnCustomer(t *testing.T, service *virtualaccounts.Service, customerID string, source, destination shared.Currency) (*virtualaccounts.VirtualAccount, error) {
	t.Helper()
	walletID, _ := sandboxDestinationWallet(t, customerID)
	params := usdParams(walletID)
	params.Source.Currency = source
	params.Destination.Currency = destination
	return service.Create(t.Context(), customerID, params, sandboxtest.IdempotencyKey(t))
}
