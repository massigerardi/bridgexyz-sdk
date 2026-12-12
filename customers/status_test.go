package customers_test

import (
	"encoding/json"
	"testing"

	"github.com/massigerardi/bridgexyz-sdk/customers"
)

func TestStatusIsTerminal(t *testing.T) {
	tests := []struct {
		status customers.Status
		want   bool
	}{
		{customers.StatusActive, true},
		{customers.StatusRejected, true},
		{customers.StatusOffboarded, true},
		{customers.StatusAwaitingQuestionnaire, false},
		{customers.StatusAwaitingUBO, false},
		{customers.StatusDepositsRestricted, false},
		{customers.StatusIncomplete, false},
		{customers.StatusNotStarted, false},
		{customers.StatusPaused, false},
		{customers.StatusUnderReview, false},
		{"", false},
		{"ACTIVE", false},
		{"zzz", false},
	}
	for _, test := range tests {
		if got := test.status.IsTerminal(); got != test.want {
			t.Errorf("Status(%q).IsTerminal() = %v, want %v", test.status, got, test.want)
		}
	}
}

func TestStatusIsTerminalFromFixture(t *testing.T) {
	tests := []struct {
		fixture  string
		status   customers.Status
		terminal bool
	}{
		{getAfterApprovalFixture, customers.StatusActive, true},
		{getNotStartedFixture, customers.StatusNotStarted, false},
		{getRejectedFixture, customers.StatusRejected, true},
	}
	for _, test := range tests {
		t.Run(test.fixture, func(t *testing.T) {
			var customer customers.Customer
			if err := json.Unmarshal(fixtureBytes(t, test.fixture), &customer); err != nil {
				t.Fatalf("decode fixture: %v", err)
			}
			if customer.Status != test.status {
				t.Errorf("Status = %q, want %q", customer.Status, test.status)
			}
			if got := customer.Status.IsTerminal(); got != test.terminal {
				t.Errorf("IsTerminal() = %v, want %v", got, test.terminal)
			}
		})
	}
}
