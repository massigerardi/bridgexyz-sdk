package prefundedaccounts_test

import (
	"encoding/json"
	"os"
	"testing"

	"github.com/massigerardi/bridgexyz-sdk/internal/testkit"
	"github.com/massigerardi/bridgexyz-sdk/prefundedaccounts"
)

func TestEventTypeSpecValues(t *testing.T) {
	content, err := os.ReadFile(testkit.Path(t, "spec", "bridge-openapi.json"))
	if err != nil {
		t.Fatal(err)
	}
	var spec struct {
		Components struct {
			Schemas struct {
				PrefundedAccountHistory struct {
					Properties struct {
						Type struct {
							Enum []string `json:"enum"`
						} `json:"type"`
					} `json:"properties"`
				} `json:"PrefundedAccountHistory"`
			} `json:"schemas"`
		} `json:"components"`
	}
	if err := json.Unmarshal(content, &spec); err != nil {
		t.Fatal(err)
	}
	values := spec.Components.Schemas.PrefundedAccountHistory.Properties.Type.Enum
	if len(values) == 0 {
		t.Fatal("schema PrefundedAccountHistory or its type enum not found in the spec")
	}
	if len(values) != 2 {
		t.Errorf("spec has %d values, want 2", len(values))
	}
	for _, value := range values {
		if !prefundedaccounts.EventType(value).IsKnown() {
			t.Errorf("EventType(%q).IsKnown() = false, want true", value)
		}
	}
}

func TestEventTypeConstants(t *testing.T) {
	if prefundedaccounts.EventTypeFunding != "funding" {
		t.Errorf("EventTypeFunding = %q, want funding", prefundedaccounts.EventTypeFunding)
	}
	if prefundedaccounts.EventTypeRefundedTransfer != "refunded transfer" {
		t.Errorf("EventTypeRefundedTransfer = %q, want %q", prefundedaccounts.EventTypeRefundedTransfer, "refunded transfer")
	}
}

func TestEventTypeUnknown(t *testing.T) {
	for _, value := range []prefundedaccounts.EventType{"", "refunded_transfer", "Refunded Transfer", "refunded  transfer", "FUNDING"} {
		if value.IsKnown() {
			t.Errorf("EventType(%q).IsKnown() = true, want false", value)
		}
	}
}

func TestEventTypeDecodesUnchanged(t *testing.T) {
	for _, testCase := range []struct {
		body  string
		want  prefundedaccounts.EventType
		known bool
	}{
		{body: `{"id":"pa_event_1","type":"refunded transfer"}`, want: prefundedaccounts.EventTypeRefundedTransfer, known: true},
		{body: `{"id":"pa_event_1","type":"refunded_transfer"}`, want: "refunded_transfer", known: false},
	} {
		var event prefundedaccounts.Event
		if err := json.Unmarshal([]byte(testCase.body), &event); err != nil {
			t.Fatalf("Unmarshal: %v", err)
		}
		if event.Type != testCase.want || event.Type.IsKnown() != testCase.known {
			t.Errorf("Type = %q (known %v), want %q (known %v)", event.Type, event.Type.IsKnown(), testCase.want, testCase.known)
		}
	}
}
