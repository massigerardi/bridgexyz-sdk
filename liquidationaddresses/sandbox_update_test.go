package liquidationaddresses_test

import (
	"strings"
	"testing"

	"github.com/massigerardi/bridgexyz-sdk/internal/sandboxtest"
	"github.com/massigerardi/bridgexyz-sdk/liquidationaddresses"
	"github.com/massigerardi/bridgexyz-sdk/shared"
)

const (
	// sandboxACHReference is the ACH reference the update sets: at most 10
	// letters, digits and spaces.
	sandboxACHReference = "LIQ04 REF1"
	// sandboxReturnAddress is the EVM return address the update sets.
	sandboxReturnAddress = "0x000000000000000000000000000000000000dEaD"
)

// sandboxUpdate calls Update on the address addressID of customerID with
// params and fails the test on an error. It logs the id, rail and state.
func sandboxUpdate(t *testing.T, service *liquidationaddresses.Service, customerID, addressID, step string, params liquidationaddresses.UpdateParams) *liquidationaddresses.LiquidationAddress {
	t.Helper()
	updated, err := service.Update(t.Context(), customerID, addressID, params)
	if err != nil {
		t.Fatalf("%s: Update: %v", step, err)
	}
	t.Logf("%s: updated %s, rail %s, state %s", step, updated.ID, updated.DestinationPaymentRail, updated.State)
	if updated.ID != addressID {
		t.Errorf("%s: ID = %q, want %q", step, updated.ID, addressID)
	}
	return updated
}

// assertFee fails unless fee is set and equals want.
func assertFee(t *testing.T, step string, fee *shared.Amount, want string) {
	t.Helper()
	if fee == nil || !fee.Equal(newAmount(want).Decimal) {
		t.Errorf("%s: CustomDeveloperFeePercent = %v, want %s", step, fee, want)
	}
}

// TestSandboxUpdate pins what the sandbox answered on 2026-12-06 (CD-87):
// references, fee and return instructions are echoed, a null reference is
// cleared, the rail moves from ach to wire, and a null charge bearer and
// SWIFT details on a non-swift address are accepted as a no-op that leaves
// updated_at unchanged.
func TestSandboxUpdate(t *testing.T) {
	service := sandboxService(t)
	customerID := sandboxtest.ApprovedCustomer(t)
	params := externalAccountSandboxParams(sandboxExternalAccount(t, customerID), shared.ChainArbitrum)
	created, err := service.Create(t.Context(), customerID, params, sandboxtest.IdempotencyKey(t))
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	t.Logf("created liquidation address %s, chain %s, rail %s, state %s", created.ID, created.Chain, created.DestinationPaymentRail, created.State)

	set := sandboxUpdate(t, service, customerID, created.ID, "set", liquidationaddresses.UpdateParams{
		CustomDeveloperFeePercent: newAmount("0.5"),
		DestinationACHReference:   shared.Some(sandboxACHReference),
		ReturnInstructions:        &liquidationaddresses.ReturnInstructions{Address: sandboxReturnAddress},
	})
	if set.DestinationACHReference != sandboxACHReference {
		t.Error("set: DestinationACHReference differs from the reference sent")
	}
	assertFee(t, "set", set.CustomDeveloperFeePercent, "0.5")
	// Bridge reports the return instructions' address as return_address,
	// lowercased.
	if !strings.EqualFold(set.ReturnAddress, sandboxReturnAddress) {
		t.Error("set: ReturnAddress differs from the return instructions address sent")
	}

	cleared := sandboxUpdate(t, service, customerID, created.ID, "clear", liquidationaddresses.UpdateParams{
		DestinationACHReference: shared.Null[string](),
	})
	if cleared.DestinationACHReference != "" {
		t.Error("clear: DestinationACHReference still set, want cleared")
	}
	assertFee(t, "clear", cleared.CustomDeveloperFeePercent, "0.5")

	moved := sandboxUpdate(t, service, customerID, created.ID, "destination", liquidationaddresses.UpdateParams{
		Destination: &liquidationaddresses.UpdateDestination{Currency: shared.CurrencyUSD, PaymentRail: shared.PaymentRailWire},
	})
	if moved.DestinationPaymentRail != shared.PaymentRailWire || moved.DestinationCurrency != shared.CurrencyUSD {
		t.Errorf("destination: DestinationPaymentRail, DestinationCurrency = %q, %q, want wire, usd", moved.DestinationPaymentRail, moved.DestinationCurrency)
	}

	reset := sandboxUpdate(t, service, customerID, created.ID, "swift reset", liquidationaddresses.UpdateParams{
		DestinationChargeBearer: shared.Null[shared.ChargeBearer](),
		DestinationSWIFTDetails: shared.Null[liquidationaddresses.SWIFTDetails](),
	})
	if reset.DestinationChargeBearer != "" || reset.DestinationSWIFTDetails != nil {
		t.Errorf("swift reset: DestinationChargeBearer %q and DestinationSWIFTDetails set %v, want neither", reset.DestinationChargeBearer, reset.DestinationSWIFTDetails != nil)
	}
	if reset.DestinationPaymentRail != shared.PaymentRailWire {
		t.Errorf("swift reset: DestinationPaymentRail = %q, want wire", reset.DestinationPaymentRail)
	}
	if !reset.UpdatedAt.Equal(moved.UpdatedAt.Time) {
		t.Errorf("swift reset: UpdatedAt = %v, want unchanged %v", reset.UpdatedAt.Time, moved.UpdatedAt.Time)
	}
}
