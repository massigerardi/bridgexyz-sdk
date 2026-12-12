package staticmemos_test

import (
	"strings"
	"testing"

	"github.com/massigerardi/bridgexyz-sdk/internal/sandboxtest"
	"github.com/massigerardi/bridgexyz-sdk/shared"
	"github.com/massigerardi/bridgexyz-sdk/staticmemos"
)

// sandboxExternalAddress is the EVM address the destination update moves to.
// It is not a Bridge wallet, so Bridge accepts it on any EVM rail; a Bridge
// wallet's address is refused on a rail other than the wallet's chain (CD-94).
const sandboxExternalAddress = "0x000000000000000000000000000000000000dEaD"

// sandboxUpdate calls Update on the memo memoID of customerID with params and
// fails the test on an error. It logs the id, status and destination rail.
func sandboxUpdate(t *testing.T, service *staticmemos.Service, customerID, memoID, step string, params staticmemos.UpdateParams) *staticmemos.StaticMemo {
	t.Helper()
	updated, err := service.Update(t.Context(), customerID, memoID, params)
	if err != nil {
		t.Fatalf("%s: Update: %v", step, err)
	}
	t.Logf("sandbox test: %s: updated static memo %s, status %s, rail %s", step, updated.ID, updated.Status, updated.Destination.PaymentRail)
	if updated.ID != memoID {
		t.Errorf("%s: ID = %q, want %q", step, updated.ID, memoID)
	}
	return updated
}

// assertMemoState fails unless memo's fee equals fee and its destination is
// usdc on rail at address, compared without case.
func assertMemoState(t *testing.T, step string, memo *staticmemos.StaticMemo, fee string, rail shared.PaymentRail, address string) {
	t.Helper()
	if memo.DeveloperFeePercent == nil || !memo.DeveloperFeePercent.Equal(newAmount(fee).Decimal) {
		t.Errorf("%s: DeveloperFeePercent = %v, want %s", step, memo.DeveloperFeePercent, fee)
	}
	if memo.Destination.Currency != shared.CurrencyUSDC || memo.Destination.PaymentRail != rail {
		t.Errorf("%s: Destination = %s on %s, want usdc on %s", step, memo.Destination.Currency, memo.Destination.PaymentRail, rail)
	}
	if !strings.EqualFold(memo.Destination.Address, address) {
		t.Errorf("%s: Destination.Address differs from the address expected", step)
	}
}

// TestSandboxUpdate pins what the sandbox answered on 2026-12-07 (CD-94): a
// fee-only update keeps the destination, a destination-only move to polygon
// at an external address keeps the fee, and Get shows both changes.
func TestSandboxUpdate(t *testing.T) {
	service := sandboxService(t)
	customerID := sandboxtest.ApprovedCustomer(t)
	memoID := newSandboxMemo(t, service, customerID)
	_, walletAddress := sandboxDestinationWallet(t, customerID)

	feeUpdated := sandboxUpdate(t, service, customerID, memoID, "fee", staticmemos.UpdateParams{DeveloperFeePercent: newAmount("0.5")})
	assertMemoState(t, "fee", feeUpdated, "0.5", shared.PaymentRailBase, walletAddress)

	moved := sandboxUpdate(t, service, customerID, memoID, "destination", staticmemos.UpdateParams{
		Destination: &staticmemos.UpdateDestination{Currency: shared.CurrencyUSDC, PaymentRail: shared.PaymentRailPolygon, Address: sandboxExternalAddress},
	})
	assertMemoState(t, "destination", moved, "0.5", shared.PaymentRailPolygon, sandboxExternalAddress)

	memo, err := service.Get(t.Context(), customerID, memoID)
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	t.Logf("sandbox test: got static memo %s, status %s, rail %s", memo.ID, memo.Status, memo.Destination.PaymentRail)
	assertMemoState(t, "get", memo, "0.5", shared.PaymentRailPolygon, sandboxExternalAddress)
}
