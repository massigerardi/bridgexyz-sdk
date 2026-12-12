package transfers_test

import (
	"testing"

	"github.com/massigerardi/bridgexyz-sdk/internal/sandboxtest"
	"github.com/massigerardi/bridgexyz-sdk/shared"
	"github.com/massigerardi/bridgexyz-sdk/transfers"
)

func TestSandboxGet(t *testing.T) {
	service := sandboxService(t)

	t.Run("wallet source", func(t *testing.T) {
		wallet := sandboxtest.FundedWallet(t)
		created, err := service.Create(t.Context(), sandboxWalletParams(wallet), sandboxtest.IdempotencyKey(t))
		if err != nil {
			t.Fatalf("Create: %v", err)
		}

		transfer, err := service.Get(t.Context(), created.ID)
		if err != nil {
			t.Fatalf("Get: %v", err)
		}
		t.Logf("sandbox test: got transfer %s in state %s", transfer.ID, transfer.State)
		if transfer.ID != created.ID || transfer.OnBehalfOf != created.OnBehalfOf {
			t.Errorf("ID, OnBehalfOf = %q, %q, want %q, %q", transfer.ID, transfer.OnBehalfOf, created.ID, created.OnBehalfOf)
		}
		if !transfer.State.IsKnown() {
			t.Errorf("State = %q, want a known state", transfer.State)
		}
		if transfer.Receipt == nil {
			t.Error("Receipt = nil, want a receipt")
		}
		if transfer.SourceDepositInstructions != nil {
			t.Error("SourceDepositInstructions is set, want nil for a wallet source")
		}
	})

	t.Run("wire onramp", func(t *testing.T) {
		params := transfers.CreateParams{
			OnBehalfOf:  sandboxtest.ApprovedCustomer(t),
			Amount:      newAmount("10.00"),
			Source:      transfers.Source{Currency: shared.CurrencyUSD, PaymentRail: shared.PaymentRailWire},
			Destination: transfers.Destination{Currency: shared.CurrencyUSDC, PaymentRail: shared.PaymentRailBase, ToAddress: sandboxDestinationAddress},
		}
		created, err := service.Create(t.Context(), params, sandboxtest.IdempotencyKey(t))
		if err != nil {
			t.Fatalf("Create: %v", err)
		}

		transfer, err := service.Get(t.Context(), created.ID)
		if err != nil {
			t.Fatalf("Get: %v", err)
		}
		t.Logf("sandbox test: got transfer %s in state %s", transfer.ID, transfer.State)
		if transfer.State != transfers.TransferStateAwaitingFunds {
			t.Errorf("State = %q, want %q", transfer.State, transfers.TransferStateAwaitingFunds)
		}
		if transfer.Receipt == nil {
			t.Error("Receipt = nil, want a receipt")
		}
		instructions := transfer.SourceDepositInstructions
		if instructions == nil {
			t.Fatal("SourceDepositInstructions = nil, want fiat instructions")
		}
		if instructions.PaymentRail != shared.PaymentRailWire {
			t.Errorf("SourceDepositInstructions.PaymentRail = %q, want %q", instructions.PaymentRail, shared.PaymentRailWire)
		}
	})
}
