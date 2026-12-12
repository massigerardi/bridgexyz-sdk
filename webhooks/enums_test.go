package webhooks_test

import (
	"encoding/json"
	"os"
	"testing"

	"github.com/massigerardi/bridgexyz-sdk/internal/testkit"
	"github.com/massigerardi/bridgexyz-sdk/webhooks"
)

func TestEventCategorySpecValues(t *testing.T) {
	content, err := os.ReadFile(testkit.Path(t, "spec", "bridge-openapi.json"))
	if err != nil {
		t.Fatal(err)
	}
	var spec struct {
		Components struct {
			Schemas struct {
				WebhookEventCategory struct {
					Enum []string `json:"enum"`
				} `json:"WebhookEventCategory"`
			} `json:"schemas"`
		} `json:"components"`
	}
	if err := json.Unmarshal(content, &spec); err != nil {
		t.Fatal(err)
	}
	values := spec.Components.Schemas.WebhookEventCategory.Enum
	if len(values) != 13 {
		t.Errorf("spec has %d values, want 13", len(values))
	}
	for _, value := range values {
		if !webhooks.EventCategory(value).IsKnown() {
			t.Errorf("EventCategory(%q).IsKnown() = false, want true", value)
		}
	}
}

func TestEnumsKnownAndUnknown(t *testing.T) {
	cases := []struct {
		name  string
		value interface{ IsKnown() bool }
		known bool
	}{
		{name: "category known", value: webhooks.EventCategoryRFI, known: true},
		{name: "category unknown", value: webhooks.EventCategory("liquidation_address"), known: false},
		{name: "category other case", value: webhooks.EventCategory("TRANSFER"), known: false},
		{name: "epoch webhook creation", value: webhooks.EventEpochWebhookCreation, known: true},
		{name: "epoch beginning of time", value: webhooks.EventEpochBeginningOfTime, known: true},
		{name: "epoch unknown", value: webhooks.EventEpoch("now"), known: false},
		{name: "status active", value: webhooks.StatusActive, known: true},
		{name: "status disabled", value: webhooks.StatusDisabled, known: true},
		{name: "status deleted", value: webhooks.StatusDeleted, known: true},
		{name: "status unknown", value: webhooks.Status("paused"), known: false},
	}
	for _, testCase := range cases {
		if got := testCase.value.IsKnown(); got != testCase.known {
			t.Errorf("%s: IsKnown() = %v, want %v", testCase.name, got, testCase.known)
		}
	}
}

func TestEnumsDecodeUnknown(t *testing.T) {
	var endpoint webhooks.Endpoint
	body := `{"id":"wep_1","status":"paused","event_categories":["sdk_unnamed_category"]}`
	if err := json.Unmarshal([]byte(body), &endpoint); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if endpoint.Status != "paused" || endpoint.Status.IsKnown() {
		t.Errorf("Status = %q (IsKnown %v), want paused and unknown", endpoint.Status, endpoint.Status.IsKnown())
	}
	if len(endpoint.EventCategories) != 1 || endpoint.EventCategories[0] != "sdk_unnamed_category" {
		t.Errorf("EventCategories = %q, want [sdk_unnamed_category]", endpoint.EventCategories)
	}
}
