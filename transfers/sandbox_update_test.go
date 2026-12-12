package transfers_test

import (
	"errors"
	"net/http"
	"strings"
	"testing"

	"github.com/massigerardi/bridgexyz-sdk/internal/sandboxtest"
	"github.com/massigerardi/bridgexyz-sdk/shared"
	"github.com/massigerardi/bridgexyz-sdk/transfers"
)

// createSandboxTransfer creates params in the sandbox and returns the
// transfer.
func createSandboxTransfer(t *testing.T, service *transfers.Service, params transfers.CreateParams) *transfers.Transfer {
	t.Helper()
	created, err := service.Create(t.Context(), params, sandboxtest.IdempotencyKey(t))
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	t.Logf("created transfer %s in state %s", created.ID, created.State)
	return created
}

func TestSandboxUpdateAwaitingFunds(t *testing.T) {
	service := sandboxService(t)
	created := createSandboxTransfer(t, service, transfers.CreateParams{
		OnBehalfOf:  sandboxtest.ApprovedCustomer(t),
		Amount:      newAmount("10.00"),
		Source:      transfers.Source{Currency: shared.CurrencyUSD, PaymentRail: shared.PaymentRailWire},
		Destination: transfers.Destination{Currency: shared.CurrencyUSDC, PaymentRail: shared.PaymentRailBase, ToAddress: sandboxDestinationAddress},
	})

	updated, err := service.Update(t.Context(), created.ID, transfers.UpdateParams{Amount: newAmount("12.00"), DeveloperFee: newAmount("0.50")})
	if err != nil {
		t.Fatalf("Update: %v", err)
	}
	t.Logf("updated transfer %s in state %s", updated.ID, updated.State)
	if updated.ID != created.ID {
		t.Errorf("ID = %q, want %q", updated.ID, created.ID)
	}
	assertAmount(t, "Amount", updated.Amount, "12.00")
	assertAmount(t, "DeveloperFee", updated.DeveloperFee, "0.50")
	if updated.State != transfers.TransferStateAwaitingFunds {
		t.Errorf("State = %q, want %q", updated.State, transfers.TransferStateAwaitingFunds)
	}
}

// TestSandboxUpdateWalletSource pins the refusal the sandbox answered on
// 2026-12-06: an amount update of a wallet-sourced transfer, which starts in
// in_review, is refused with 400 invalid_parameters and no field names
// (CD-79).
func TestSandboxUpdateWalletSource(t *testing.T) {
	service := sandboxService(t)
	created := createSandboxTransfer(t, service, sandboxWalletParams(sandboxtest.FundedWallet(t)))

	updated, err := service.Update(t.Context(), created.ID, transfers.UpdateParams{Amount: newAmount("2.00")})
	if updated != nil {
		t.Errorf("updated = %v, want nil", updated)
	}
	apiErr, ok := errors.AsType[*shared.APIError](err)
	if !ok {
		t.Fatalf("err = %v, want *shared.APIError", err)
	}
	t.Logf("refused: status %d, code %q", apiErr.StatusCode, apiErr.Code)
	if apiErr.StatusCode != http.StatusBadRequest || apiErr.Code != "invalid_parameters" {
		t.Errorf("status, code = %d, %q, want 400, %q", apiErr.StatusCode, apiErr.Code, "invalid_parameters")
	}
}

// TestSandboxUpdateReturnInstructions updates the return instructions of an
// awaiting_funds transfer from usdc on base, a crypto source rail. The
// sandbox echoed the address lowercased on 2026-12-06, so it is compared
// without case (CD-79).
func TestSandboxUpdateReturnInstructions(t *testing.T) {
	service := sandboxService(t)
	created := createSandboxTransfer(t, service, transfers.CreateParams{
		OnBehalfOf:  sandboxtest.ApprovedCustomer(t),
		Amount:      newAmount("10.00"),
		Source:      transfers.Source{Currency: shared.CurrencyUSDC, PaymentRail: shared.PaymentRailBase, FromAddress: sandboxDestinationAddress},
		Destination: transfers.Destination{Currency: shared.CurrencyUSDC, PaymentRail: shared.PaymentRailEthereum, ToAddress: sandboxDestinationAddress},
	})

	params := transfers.UpdateParams{ReturnInstructions: &transfers.ReturnInstructions{Address: sandboxDestinationAddress}}
	updated, err := service.Update(t.Context(), created.ID, params)
	if err != nil {
		t.Fatalf("Update: %v", err)
	}
	t.Logf("updated transfer %s in state %s", updated.ID, updated.State)
	if updated.ID != created.ID {
		t.Errorf("ID = %q, want %q", updated.ID, created.ID)
	}
	if updated.ReturnInstructions == nil || !strings.EqualFold(updated.ReturnInstructions.Address, sandboxDestinationAddress) {
		t.Error("ReturnInstructions.Address differs from the address sent")
	}
}
