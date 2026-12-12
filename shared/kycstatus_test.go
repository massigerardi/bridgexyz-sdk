package shared_test

import (
	"encoding/json"
	"testing"

	"github.com/massigerardi/bridgexyz-sdk/shared"
)

func TestKYCStatusDecode(t *testing.T) {
	tests := []struct {
		body     string
		want     shared.KYCStatus
		known    bool
		terminal bool
	}{
		{`{"kyc_status":"approved"}`, shared.KYCStatusApproved, true, true},
		{`{"kyc_status":"active"}`, shared.KYCStatus("active"), false, false},
	}
	for _, test := range tests {
		t.Run(test.body, func(t *testing.T) {
			var decoded struct {
				KYCStatus shared.KYCStatus `json:"kyc_status"`
			}
			if err := json.Unmarshal([]byte(test.body), &decoded); err != nil {
				t.Fatalf("Unmarshal(%s) error = %v, want nil", test.body, err)
			}
			if decoded.KYCStatus != test.want {
				t.Errorf("kyc_status = %q, want %q", decoded.KYCStatus, test.want)
			}
			if got := decoded.KYCStatus.IsKnown(); got != test.known {
				t.Errorf("IsKnown() = %v, want %v", got, test.known)
			}
			if got := decoded.KYCStatus.IsTerminal(); got != test.terminal {
				t.Errorf("IsTerminal() = %v, want %v", got, test.terminal)
			}
		})
	}
}

func TestKYCStatusIsKnown(t *testing.T) {
	tests := []struct {
		status shared.KYCStatus
		want   bool
	}{
		{shared.KYCStatusNotStarted, true},
		{shared.KYCStatusIncomplete, true},
		{shared.KYCStatusAwaitingQuestionnaire, true},
		{shared.KYCStatusAwaitingUBO, true},
		{shared.KYCStatusUnderReview, true},
		{shared.KYCStatusApproved, true},
		{shared.KYCStatusRejected, true},
		{shared.KYCStatusPaused, true},
		{shared.KYCStatusOffboarded, true},
		{shared.KYCStatusDepositsRestricted, true},
		{"active", false},
		{"", false},
		{"APPROVED", false},
		{"suspended", false},
	}
	for _, test := range tests {
		if got := test.status.IsKnown(); got != test.want {
			t.Errorf("KYCStatus(%q).IsKnown() = %v, want %v", test.status, got, test.want)
		}
	}
}

func TestKYCStatusIsTerminal(t *testing.T) {
	tests := []struct {
		status shared.KYCStatus
		want   bool
	}{
		{shared.KYCStatusApproved, true},
		{shared.KYCStatusRejected, true},
		{shared.KYCStatusOffboarded, true},
		{shared.KYCStatusNotStarted, false},
		{shared.KYCStatusIncomplete, false},
		{shared.KYCStatusAwaitingQuestionnaire, false},
		{shared.KYCStatusAwaitingUBO, false},
		{shared.KYCStatusUnderReview, false},
		{shared.KYCStatusPaused, false},
		{shared.KYCStatusDepositsRestricted, false},
		{"active", false},
		{"", false},
		{"APPROVED", false},
		{"zzz_new", false},
	}
	for _, test := range tests {
		if got := test.status.IsTerminal(); got != test.want {
			t.Errorf("KYCStatus(%q).IsTerminal() = %v, want %v", test.status, got, test.want)
		}
	}
}
