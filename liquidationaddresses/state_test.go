package liquidationaddresses_test

import (
	"testing"

	"github.com/massigerardi/bridgexyz-sdk/liquidationaddresses"
)

func TestStateIsKnown(t *testing.T) {
	tests := []struct {
		state liquidationaddresses.State
		want  bool
	}{
		{liquidationaddresses.StateActive, true},
		{liquidationaddresses.StateDeactivated, true},
		{"", false},
		{"sdk_unnamed_state", false},
		{"ACTIVE", false},
	}
	for _, test := range tests {
		if got := test.state.IsKnown(); got != test.want {
			t.Errorf("State(%q).IsKnown() = %v, want %v", test.state, got, test.want)
		}
	}
}

func TestDrainStateIsKnown(t *testing.T) {
	tests := []struct {
		state liquidationaddresses.DrainState
		want  bool
	}{
		{liquidationaddresses.DrainStateAwaitingFunds, true},
		{liquidationaddresses.DrainStateInReview, true},
		{liquidationaddresses.DrainStateFundsReceived, true},
		{liquidationaddresses.DrainStatePaymentSubmitted, true},
		{liquidationaddresses.DrainStatePaymentValidated, true},
		{liquidationaddresses.DrainStatePaymentProcessed, true},
		{liquidationaddresses.DrainStateKYCRequired, true},
		{liquidationaddresses.DrainStateKYCInReview, true},
		{liquidationaddresses.DrainStateDeveloperKYBRequired, true},
		{liquidationaddresses.DrainStateUnderfunded, true},
		{liquidationaddresses.DrainStateMissingReturnPolicy, true},
		{liquidationaddresses.DrainStateUndeliverable, true},
		{liquidationaddresses.DrainStateError, true},
		{liquidationaddresses.DrainStateCanceled, true},
		{liquidationaddresses.DrainStateDeactivated, true},
		{liquidationaddresses.DrainStateReturned, true},
		{liquidationaddresses.DrainStateRefundInFlight, true},
		{liquidationaddresses.DrainStateRefunded, true},
		{liquidationaddresses.DrainStateRefundFailed, true},
		{"", false},
		{"sdk_unnamed_state", false},
		{"PAYMENT_PROCESSED", false},
		{"pending", false},
	}
	for _, test := range tests {
		if got := test.state.IsKnown(); got != test.want {
			t.Errorf("DrainState(%q).IsKnown() = %v, want %v", test.state, got, test.want)
		}
	}
}

func TestDrainStateIsTerminal(t *testing.T) {
	tests := []struct {
		state liquidationaddresses.DrainState
		want  bool
	}{
		{liquidationaddresses.DrainStatePaymentProcessed, true},
		{liquidationaddresses.DrainStateRefunded, true},
		{liquidationaddresses.DrainStateRefundFailed, true},
		{liquidationaddresses.DrainStateDeactivated, true},
		{liquidationaddresses.DrainStateAwaitingFunds, false},
		{liquidationaddresses.DrainStateInReview, false},
		{liquidationaddresses.DrainStateFundsReceived, false},
		{liquidationaddresses.DrainStatePaymentSubmitted, false},
		{liquidationaddresses.DrainStatePaymentValidated, false},
		{liquidationaddresses.DrainStateKYCRequired, false},
		{liquidationaddresses.DrainStateKYCInReview, false},
		{liquidationaddresses.DrainStateDeveloperKYBRequired, false},
		{liquidationaddresses.DrainStateUnderfunded, false},
		{liquidationaddresses.DrainStateMissingReturnPolicy, false},
		{liquidationaddresses.DrainStateUndeliverable, false},
		{liquidationaddresses.DrainStateError, false},
		{liquidationaddresses.DrainStateCanceled, false},
		{liquidationaddresses.DrainStateReturned, false},
		{liquidationaddresses.DrainStateRefundInFlight, false},
		{"", false},
		{"sdk_unnamed_state", false},
		{"PAYMENT_PROCESSED", false},
		{"pending", false},
	}
	for _, test := range tests {
		if got := test.state.IsTerminal(); got != test.want {
			t.Errorf("DrainState(%q).IsTerminal() = %v, want %v", test.state, got, test.want)
		}
	}
}
