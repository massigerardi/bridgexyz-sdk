package transfers_test

import (
	"bytes"
	"encoding/json"
	"testing"

	"github.com/massigerardi/bridgexyz-sdk/internal/sandboxtest"
	"github.com/massigerardi/bridgexyz-sdk/shared"
	"github.com/massigerardi/bridgexyz-sdk/transfers"
)

func TestSandboxDryRun(t *testing.T) {
	service := sandboxService(t)
	wallet := sandboxtest.FundedWallet(t)
	params := transfers.CreateParams{
		OnBehalfOf:        wallet.CustomerID,
		ClientReferenceID: "sdk-trf02-" + string(sandboxtest.IdempotencyKey(t)),
		Amount:            newAmount("1.00"),
		Source: transfers.Source{
			Currency: shared.CurrencyUSDC, PaymentRail: shared.PaymentRailBridgeWallet, BridgeWalletID: wallet.ID,
		},
		Destination: transfers.Destination{
			Currency: shared.CurrencyUSDC, PaymentRail: shared.PaymentRailBase, ToAddress: sandboxDestinationAddress,
		},
	}
	before, err := json.Marshal(params)
	if err != nil {
		t.Fatalf("marshal params: %v", err)
	}

	result, err := service.DryRun(t.Context(), params, sandboxtest.IdempotencyKey(t))
	if err != nil {
		t.Fatalf("DryRun: %v", err)
	}
	t.Logf("dry run state %s with %d notes", result.State, len(result.Notes))
	if result.State != transfers.DryRunStateValid {
		t.Errorf("State = %q, want %q", result.State, transfers.DryRunStateValid)
	}
	after, err := json.Marshal(params)
	if err != nil {
		t.Fatalf("marshal params: %v", err)
	}
	if !bytes.Equal(after, before) {
		t.Error("params changed after DryRun")
	}
}
