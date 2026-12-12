package virtualaccounts_test

import (
	"errors"
	"net/http"
	"slices"
	"testing"

	"github.com/shopspring/decimal"

	"github.com/massigerardi/bridgexyz-sdk/shared"
	"github.com/massigerardi/bridgexyz-sdk/virtualaccounts"
)

func TestSandboxUpdateDeveloperFee(t *testing.T) {
	account := newSandboxVirtualAccount(t)
	service := sandboxService(t)

	updated, err := service.Update(t.Context(), account.CustomerID, account.ID, virtualaccounts.UpdateParams{DeveloperFeePercent: newAmount("0.5")})
	if err != nil {
		t.Fatalf("Update: %v", err)
	}
	t.Logf("updated %s, status %s", updated.ID, updated.Status)
	if updated.ID != account.ID {
		t.Errorf("ID = %q, want %q", updated.ID, account.ID)
	}
	if updated.DeveloperFeePercent == nil || !updated.DeveloperFeePercent.Equal(decimal.RequireFromString("0.5")) {
		t.Errorf("DeveloperFeePercent = %v, want 0.5", updated.DeveloperFeePercent)
	}
}

func TestSandboxUpdateDestination(t *testing.T) {
	account := newSandboxVirtualAccount(t)
	service := sandboxService(t)
	_, address := sandboxDestinationWallet(t, account.CustomerID)
	destination := virtualaccounts.UpdateDestination{Currency: shared.CurrencyUSDC, PaymentRail: shared.PaymentRailBase, Address: address}

	updated, err := service.Update(t.Context(), account.CustomerID, account.ID, virtualaccounts.UpdateParams{Destination: &destination})
	if err != nil {
		t.Fatalf("Update: %v", err)
	}
	t.Logf("updated %s, status %s, destination %s on %s", updated.ID, updated.Status, updated.Destination.Currency, updated.Destination.PaymentRail)
	if updated.ID != account.ID {
		t.Errorf("ID = %q, want %q", updated.ID, account.ID)
	}
	if updated.Destination.Address != address {
		t.Error("Destination.Address differs from the wallet address sent")
	}
}

// TestSandboxUpdateFeeConfig pins the refusal the sandbox answered on
// 2026-12-06: fee_config is not enabled for the developer account (CD-65).
func TestSandboxUpdateFeeConfig(t *testing.T) {
	account := newSandboxVirtualAccount(t)
	service := sandboxService(t)
	params := virtualaccounts.UpdateParams{FeeConfig: &virtualaccounts.FeeConfig{Default: &virtualaccounts.FeeParams{FeePercent: newAmount("0.5")}}}

	updated, err := service.Update(t.Context(), account.CustomerID, account.ID, params)
	if updated != nil {
		t.Errorf("updated = %v, want nil", updated)
	}
	apiErr, ok := errors.AsType[*shared.APIError](err)
	if !ok {
		t.Fatalf("err = %v, want *shared.APIError", err)
	}
	t.Logf("refused: status %d, code %q, fields %v", apiErr.StatusCode, apiErr.Code, apiErr.Fields)
	if apiErr.StatusCode != http.StatusBadRequest || apiErr.Code != "invalid_parameters" || !slices.Equal(apiErr.Fields, []string{"fee_config"}) {
		t.Errorf("status, code, fields = %d, %q, %v, want 400, %q, [fee_config]", apiErr.StatusCode, apiErr.Code, apiErr.Fields, "invalid_parameters")
	}
}
