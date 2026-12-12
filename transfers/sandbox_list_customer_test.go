package transfers_test

import (
	"slices"
	"testing"
	"time"

	"github.com/massigerardi/bridgexyz-sdk/internal/sandboxtest"
	"github.com/massigerardi/bridgexyz-sdk/shared"
	"github.com/massigerardi/bridgexyz-sdk/transfers"
)

func TestSandboxListForCustomer(t *testing.T) {
	service := sandboxService(t)
	wallet := sandboxtest.FundedWallet(t)
	since := time.Now().Add(-time.Minute)
	created, err := service.Create(t.Context(), transfers.CreateParams{
		OnBehalfOf:        wallet.CustomerID,
		ClientReferenceID: "sdk-trf05-" + string(sandboxtest.IdempotencyKey(t)),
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

	updated, err := service.ListForCustomer(t.Context(), wallet.CustomerID, transfers.ListParams{
		CursorParams: shared.CursorParams{Limit: 100}, UpdatedAfter: since,
	})
	if err != nil {
		t.Fatalf("ListForCustomer updated after: %v", err)
	}
	t.Logf("updated after: count %d, %d items", updated.Count, len(updated.Data))
	if !slices.ContainsFunc(updated.Data, func(transfer transfers.Transfer) bool { return transfer.ID == created.ID }) {
		t.Errorf("ListForCustomer updated after did not return transfer %s", created.ID)
	}
	assertOnBehalfOf(t, updated.Data, wallet.CustomerID)

	byState, err := service.ListForCustomer(t.Context(), wallet.CustomerID, transfers.ListParams{
		CursorParams: shared.CursorParams{Limit: 100}, State: created.State,
	})
	if err != nil {
		t.Fatalf("ListForCustomer by state: %v", err)
	}
	t.Logf("state %s: count %d, %d items", created.State, byState.Count, len(byState.Data))
	for _, transfer := range byState.Data {
		if transfer.State != created.State {
			t.Errorf("transfer %s state = %s, want %s", transfer.ID, transfer.State, created.State)
		}
	}

	seen := map[string]bool{}
	allParams := transfers.ListParams{CursorParams: shared.CursorParams{Limit: 1}, State: created.State}
	for transfer, err := range service.AllForCustomer(t.Context(), wallet.CustomerID, allParams) {
		if err != nil {
			t.Fatalf("AllForCustomer: %v", err)
		}
		t.Logf("AllForCustomer yielded transfer %s in state %s", transfer.ID, transfer.State)
		if seen[transfer.ID] {
			t.Errorf("AllForCustomer yielded transfer %s twice", transfer.ID)
		}
		seen[transfer.ID] = true
		assertOnBehalfOf(t, []transfers.Transfer{transfer}, wallet.CustomerID)
		if len(seen) == 3 {
			break
		}
	}
}

// assertOnBehalfOf fails for every transfer in page not made on behalf of
// customerID.
func assertOnBehalfOf(t *testing.T, page []transfers.Transfer, customerID string) {
	t.Helper()
	for _, transfer := range page {
		if transfer.OnBehalfOf != customerID {
			t.Errorf("transfer %s is on behalf of another customer", transfer.ID)
		}
	}
}
