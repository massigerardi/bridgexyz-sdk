package virtualaccounts_test

import (
	"encoding/json"
	"os"
	"testing"

	"github.com/massigerardi/bridgexyz-sdk/internal/testkit"
	"github.com/massigerardi/bridgexyz-sdk/virtualaccounts"
)

func TestEventTypeSpecValues(t *testing.T) {
	content, err := os.ReadFile(testkit.Path(t, "spec", "bridge-openapi.json"))
	if err != nil {
		t.Fatal(err)
	}
	var spec struct {
		Components struct {
			Schemas struct {
				VirtualAccountEventType struct {
					Enum []string `json:"enum"`
				} `json:"VirtualAccountEventType"`
			} `json:"schemas"`
		} `json:"components"`
	}
	if err := json.Unmarshal(content, &spec); err != nil {
		t.Fatal(err)
	}
	values := spec.Components.Schemas.VirtualAccountEventType.Enum
	if len(values) == 0 {
		t.Fatal("schema VirtualAccountEventType or its enum not found in the spec")
	}
	if len(values) != 13 {
		t.Errorf("spec has %d values, want 13", len(values))
	}
	for _, value := range values {
		if !virtualaccounts.EventType(value).IsKnown() {
			t.Errorf("EventType(%q).IsKnown() = false, want true", value)
		}
	}
}

func TestEventTypeConstants(t *testing.T) {
	for _, testCase := range []struct {
		constant virtualaccounts.EventType
		want     string
	}{
		{virtualaccounts.EventTypeFundsScheduled, "funds_scheduled"},
		{virtualaccounts.EventTypeFundsReceived, "funds_received"},
		{virtualaccounts.EventTypeFundsBelowThreshold, "funds_below_threshold"},
		{virtualaccounts.EventTypePaymentSubmitted, "payment_submitted"},
		{virtualaccounts.EventTypePaymentProcessed, "payment_processed"},
		{virtualaccounts.EventTypeInReview, "in_review"},
		{virtualaccounts.EventTypeRefund, "refund"},
		{virtualaccounts.EventTypeRefundInFlight, "refund_in_flight"},
		{virtualaccounts.EventTypeRefundFailed, "refund_failed"},
		{virtualaccounts.EventTypeMicrodeposit, "microdeposit"},
		{virtualaccounts.EventTypeAccountUpdate, "account_update"},
		{virtualaccounts.EventTypeDeactivation, "deactivation"},
		{virtualaccounts.EventTypeActivation, "activation"},
	} {
		if string(testCase.constant) != testCase.want {
			t.Errorf("constant = %q, want %q", testCase.constant, testCase.want)
		}
	}
}

func TestEventTypeUnknown(t *testing.T) {
	for _, value := range []virtualaccounts.EventType{"zzz", "", "FUNDS_RECEIVED"} {
		if value.IsKnown() {
			t.Errorf("EventType(%q).IsKnown() = true, want false", value)
		}
	}
	var decoded virtualaccounts.EventType
	if err := json.Unmarshal([]byte(`"funds_later"`), &decoded); err != nil {
		t.Fatalf("Unmarshal: %v", err)
	}
	if decoded != "funds_later" || decoded.IsKnown() {
		t.Errorf("decoded = %q (known %v), want unknown %q", decoded, decoded.IsKnown(), "funds_later")
	}
}
