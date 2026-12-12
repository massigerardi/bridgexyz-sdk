package transfers_test

import (
	"testing"

	"github.com/massigerardi/bridgexyz-sdk/internal/sandboxtest"
	"github.com/massigerardi/bridgexyz-sdk/shared"
	"github.com/massigerardi/bridgexyz-sdk/transfers"
)

// sandboxDestinationAddress is the base address the sandbox transfer pays,
// the conventional EVM burn address.
const sandboxDestinationAddress = "0x000000000000000000000000000000000000dEaD"

// sandboxWalletParams returns the create params of a 1.00 usdc transfer from
// wallet to sandboxDestinationAddress on base.
func sandboxWalletParams(wallet sandboxtest.Wallet) transfers.CreateParams {
	return transfers.CreateParams{
		OnBehalfOf: wallet.CustomerID,
		Amount:     newAmount("1.00"),
		Source: transfers.Source{
			Currency: shared.CurrencyUSDC, PaymentRail: shared.PaymentRailBridgeWallet, BridgeWalletID: wallet.ID,
		},
		Destination: transfers.Destination{
			Currency: shared.CurrencyUSDC, PaymentRail: shared.PaymentRailBase, ToAddress: sandboxDestinationAddress,
		},
	}
}

func TestSandboxCreate(t *testing.T) {
	service := sandboxService(t)
	wallet := sandboxtest.FundedWallet(t)
	key := sandboxtest.IdempotencyKey(t)
	params := sandboxWalletParams(wallet)
	params.ClientReferenceID = "sdk-trf01-" + string(sandboxtest.IdempotencyKey(t))

	transfer, err := service.Create(t.Context(), params, key)
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	t.Logf("created transfer %s in state %s", transfer.ID, transfer.State)
	if transfer.ID == "" || transfer.State == "" {
		t.Errorf("ID, State = %q, %q, want both non-empty", transfer.ID, transfer.State)
	}
	if transfer.OnBehalfOf != wallet.CustomerID {
		t.Errorf("OnBehalfOf = %q, want %q", transfer.OnBehalfOf, wallet.CustomerID)
	}
	if transfer.ClientReferenceID != params.ClientReferenceID {
		t.Errorf("ClientReferenceID was not echoed")
	}
	if transfer.Source.PaymentRail != shared.PaymentRailBridgeWallet {
		t.Errorf("Source.PaymentRail = %q, want %q", transfer.Source.PaymentRail, shared.PaymentRailBridgeWallet)
	}
	if transfer.Destination.Currency != shared.CurrencyUSDC {
		t.Errorf("Destination.Currency = %q, want %q", transfer.Destination.Currency, shared.CurrencyUSDC)
	}

	replayed, err := service.Create(t.Context(), params, key)
	if err != nil {
		t.Fatalf("Create replay: %v", err)
	}
	t.Logf("replay returned transfer %s in state %s", replayed.ID, replayed.State)
	if replayed.ID != transfer.ID {
		t.Errorf("replay ID = %q, want %q", replayed.ID, transfer.ID)
	}
}
