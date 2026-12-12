package transfers_test

import (
	"testing"

	"github.com/massigerardi/bridgexyz-sdk/internal/sandboxtest"
	"github.com/massigerardi/bridgexyz-sdk/shared"
	"github.com/massigerardi/bridgexyz-sdk/transfers"
)

// deleteSandboxTransfer deletes transferID in the sandbox, logs the length of
// the response body and fails the test on an error.
func deleteSandboxTransfer(t *testing.T, service *transfers.Service, transferID string) *transfers.Transfer {
	t.Helper()
	deleted, err := service.Delete(t.Context(), transferID)
	if err != nil {
		t.Fatalf("Delete: %v", err)
	}
	t.Logf("deleted transfer %s: response body %d bytes, state %q", transferID, len(deleted.RawJSON()), deleted.State)
	return deleted
}

// TestSandboxDelete pins what the sandbox answered on 2026-12-06: deleting an
// awaiting_funds transfer answered 200 with the body {}, not the empty body
// CD-6 records, a repeated delete answered the same, and a following Get
// showed canceled (CD-82).
func TestSandboxDelete(t *testing.T) {
	service := sandboxService(t)
	created := createSandboxTransfer(t, service, transfers.CreateParams{
		OnBehalfOf:  sandboxtest.ApprovedCustomer(t),
		Amount:      newAmount("10.00"),
		Source:      transfers.Source{Currency: shared.CurrencyUSD, PaymentRail: shared.PaymentRailWire},
		Destination: transfers.Destination{Currency: shared.CurrencyUSDC, PaymentRail: shared.PaymentRailBase, ToAddress: sandboxDestinationAddress},
	})
	if created.State != transfers.TransferStateAwaitingFunds {
		t.Fatalf("State = %q, want %q", created.State, transfers.TransferStateAwaitingFunds)
	}

	for _, attempt := range []string{"first", "repeat"} {
		deleted := deleteSandboxTransfer(t, service, created.ID)
		if deleted.ID != "" || string(deleted.RawJSON()) != "{}" {
			t.Errorf("%s delete: ID empty %v, RawJSON() %d bytes, want an empty ID and {}", attempt, deleted.ID == "", len(deleted.RawJSON()))
		}
	}

	transfer, err := service.Get(t.Context(), created.ID)
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	t.Logf("read transfer %s in state %s", transfer.ID, transfer.State)
	if transfer.State != transfers.TransferStateCanceled {
		t.Errorf("State = %q, want %q", transfer.State, transfers.TransferStateCanceled)
	}
}
