package staticmemos_test

import (
	"encoding/json"
	"os"
	"testing"

	"github.com/massigerardi/bridgexyz-sdk/internal/testkit"
	"github.com/massigerardi/bridgexyz-sdk/staticmemos"
)

func TestEventTypeSpecValues(t *testing.T) {
	content, err := os.ReadFile(testkit.Path(t, "spec", "bridge-openapi.json"))
	if err != nil {
		t.Fatal(err)
	}
	var spec struct {
		Components struct {
			Schemas struct {
				StaticMemoEvent struct {
					Properties struct {
						Type struct {
							Enum []string `json:"enum"`
						} `json:"type"`
					} `json:"properties"`
				} `json:"StaticMemoEvent"`
			} `json:"schemas"`
		} `json:"components"`
	}
	if err := json.Unmarshal(content, &spec); err != nil {
		t.Fatal(err)
	}
	values := spec.Components.Schemas.StaticMemoEvent.Properties.Type.Enum
	if len(values) == 0 {
		t.Fatal("schema StaticMemoEvent or its type enum not found in the spec")
	}
	if len(values) != 8 {
		t.Errorf("spec has %d values, want 8", len(values))
	}
	for _, value := range values {
		if !staticmemos.EventType(value).IsKnown() {
			t.Errorf("EventType(%q).IsKnown() = false, want true", value)
		}
	}
}

func TestEventTypeConstants(t *testing.T) {
	for _, testCase := range []struct {
		constant staticmemos.EventType
		want     string
	}{
		{staticmemos.EventTypeFundsReceived, "funds_received"},
		{staticmemos.EventTypePaymentSubmitted, "payment_submitted"},
		{staticmemos.EventTypePaymentProcessed, "payment_processed"},
		{staticmemos.EventTypeInReview, "in_review"},
		{staticmemos.EventTypeRefunded, "refunded"},
		{staticmemos.EventTypeRefundInFlight, "refund_in_flight"},
		{staticmemos.EventTypeRefundFailed, "refund_failed"},
		{staticmemos.EventTypeAccountUpdate, "account_update"},
	} {
		if string(testCase.constant) != testCase.want {
			t.Errorf("constant = %q, want %q", testCase.constant, testCase.want)
		}
	}
}

func TestEventTypeUnknown(t *testing.T) {
	for _, value := range []staticmemos.EventType{"zzz", "", "FUNDS_RECEIVED", "refund"} {
		if value.IsKnown() {
			t.Errorf("EventType(%q).IsKnown() = true, want false", value)
		}
	}
	// refund is in the spec's event_type filter enum but not in the event
	// type enum.
	var event staticmemos.Event
	if err := json.Unmarshal([]byte(`{"id":"sm_event_1","type":"refund"}`), &event); err != nil {
		t.Fatalf("Unmarshal: %v", err)
	}
	if event.Type != "refund" || event.Type.IsKnown() {
		t.Errorf("Type = %q (known %v), want unknown %q", event.Type, event.Type.IsKnown(), "refund")
	}
}
