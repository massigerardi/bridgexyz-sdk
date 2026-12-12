package transfers_test

import (
	"slices"
	"testing"
	"time"

	"github.com/massigerardi/bridgexyz-sdk/internal/sandboxtest"
	"github.com/massigerardi/bridgexyz-sdk/shared"
	"github.com/massigerardi/bridgexyz-sdk/transfers"
)

func TestSandboxList(t *testing.T) {
	service := sandboxService(t)
	wallet := sandboxtest.FundedWallet(t)
	since := time.Now().Add(-time.Minute)
	created, err := service.Create(t.Context(), transfers.CreateParams{
		OnBehalfOf:        wallet.CustomerID,
		ClientReferenceID: "sdk-trf04-" + string(sandboxtest.IdempotencyKey(t)),
		Amount:            newAmount("1.00"),
		Source: transfers.Source{
			Currency: shared.CurrencyUSDC, PaymentRail: shared.PaymentRailBridgeWallet, BridgeWalletID: wallet.ID,
		},
		Destination: transfers.Destination{
			Currency: shared.CurrencyUSDC, PaymentRail: shared.PaymentRailBase, ToAddress: sandboxDestinationAddress,
		},
	}, sandboxtest.IdempotencyKey(t))
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	t.Logf("created transfer %s in state %s", created.ID, created.State)

	updated, err := service.List(t.Context(), transfers.ListParams{CursorParams: shared.CursorParams{Limit: 100}, UpdatedAfter: since})
	if err != nil {
		t.Fatalf("List updated after: %v", err)
	}
	t.Logf("updated after: count %d, %d items", updated.Count, len(updated.Data))
	if !slices.ContainsFunc(updated.Data, func(transfer transfers.Transfer) bool { return transfer.ID == created.ID }) {
		t.Errorf("List updated after did not return transfer %s", created.ID)
	}

	byState, err := service.List(t.Context(), transfers.ListParams{CursorParams: shared.CursorParams{Limit: 100}, State: created.State})
	if err != nil {
		t.Fatalf("List by state: %v", err)
	}
	t.Logf("state %s: count %d, %d items", created.State, byState.Count, len(byState.Data))
	for _, transfer := range byState.Data {
		if transfer.State != created.State {
			t.Errorf("transfer %s state = %s, want %s", transfer.ID, transfer.State, created.State)
		}
	}

	seen := map[string]bool{}
	for transfer, err := range service.All(t.Context(), transfers.ListParams{CursorParams: shared.CursorParams{Limit: 1}, State: created.State}) {
		if err != nil {
			t.Fatalf("All: %v", err)
		}
		t.Logf("All yielded transfer %s in state %s", transfer.ID, transfer.State)
		if seen[transfer.ID] {
			t.Errorf("All yielded transfer %s twice", transfer.ID)
		}
		seen[transfer.ID] = true
		if len(seen) == 3 {
			break
		}
	}
}
