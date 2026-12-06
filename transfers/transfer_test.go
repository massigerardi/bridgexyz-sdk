package transfers_test

import (
	"testing"

	"github.com/massigerardi/bridge-sdk/transfers"
)

func TestTransferStateIsKnown(t *testing.T) {
	known := []transfers.TransferState{
		transfers.TransferStateAwaitingFunds, transfers.TransferStateInReview, transfers.TransferStateFundsReceived,
		transfers.TransferStatePaymentSubmitted, transfers.TransferStatePaymentProcessed, transfers.TransferStateCanceled,
		transfers.TransferStateUndeliverable, transfers.TransferStateReturned, transfers.TransferStateRefundInFlight,
		transfers.TransferStateRefundFailed, transfers.TransferStateRefunded,
	}
	for _, state := range known {
		if !state.IsKnown() {
			t.Errorf("%q.IsKnown() = false, want true", state)
		}
	}
	for _, state := range []transfers.TransferState{"error", ""} {
		if state.IsKnown() {
			t.Errorf("%q.IsKnown() = true, want false", state)
		}
	}
}
