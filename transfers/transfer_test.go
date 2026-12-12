package transfers_test

import (
	"testing"

	"github.com/massigerardi/bridgexyz-sdk/transfers"
)

func TestTransferStateIsKnown(t *testing.T) {
	tests := []struct {
		state transfers.TransferState
		want  bool
	}{
		{transfers.TransferStateAwaitingFunds, true},
		{transfers.TransferStateInReview, true},
		{transfers.TransferStateFundsReceived, true},
		{transfers.TransferStatePaymentSubmitted, true},
		{transfers.TransferStatePaymentProcessed, true},
		{transfers.TransferStateCanceled, true},
		{transfers.TransferStateUndeliverable, true},
		{transfers.TransferStateReturned, true},
		{transfers.TransferStateRefundInFlight, true},
		{transfers.TransferStateRefundFailed, true},
		{transfers.TransferStateRefunded, true},
		{transfers.TransferStatePending, true},
		{transfers.TransferStatePaymentValidated, true},
		{transfers.TransferStateKYCRequired, true},
		{transfers.TransferStateKYCInReview, true},
		{transfers.TransferStateDeveloperKYBRequired, true},
		{transfers.TransferStateUnderfunded, true},
		{transfers.TransferStateMissingReturnPolicy, true},
		{transfers.TransferStateError, true},
		{transfers.TransferStateDeactivated, true},
		{"", false},
		{"sdk_unnamed_state", false},
		{"PAYMENT_PROCESSED", false},
		{"valid", false},
	}
	for _, test := range tests {
		if got := test.state.IsKnown(); got != test.want {
			t.Errorf("TransferState(%q).IsKnown() = %v, want %v", test.state, got, test.want)
		}
	}
}

func TestTransferStateIsTerminal(t *testing.T) {
	tests := []struct {
		state transfers.TransferState
		want  bool
	}{
		{transfers.TransferStatePaymentProcessed, true},
		{transfers.TransferStateCanceled, true},
		{transfers.TransferStateRefunded, true},
		{transfers.TransferStateRefundFailed, true},
		{transfers.TransferStateDeactivated, true},
		{transfers.TransferStateAwaitingFunds, false},
		{transfers.TransferStateInReview, false},
		{transfers.TransferStateFundsReceived, false},
		{transfers.TransferStatePaymentSubmitted, false},
		{transfers.TransferStateUndeliverable, false},
		{transfers.TransferStateReturned, false},
		{transfers.TransferStateRefundInFlight, false},
		{transfers.TransferStatePending, false},
		{transfers.TransferStatePaymentValidated, false},
		{transfers.TransferStateKYCRequired, false},
		{transfers.TransferStateKYCInReview, false},
		{transfers.TransferStateDeveloperKYBRequired, false},
		{transfers.TransferStateUnderfunded, false},
		{transfers.TransferStateMissingReturnPolicy, false},
		{transfers.TransferStateError, false},
		{"", false},
		{"sdk_unnamed_state", false},
		{"PAYMENT_PROCESSED", false},
		{"valid", false},
	}
	for _, test := range tests {
		if got := test.state.IsTerminal(); got != test.want {
			t.Errorf("TransferState(%q).IsTerminal() = %v, want %v", test.state, got, test.want)
		}
	}
}
