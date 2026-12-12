package webhooks_test

import (
	"encoding/json"
	"fmt"
	"log/slog"
	"maps"
	"slices"
	"testing"
	"time"

	"github.com/massigerardi/bridgexyz-sdk/internal/testkit"
	"github.com/massigerardi/bridgexyz-sdk/shared"
	"github.com/massigerardi/bridgexyz-sdk/webhooks"
)

// leakingOutputs returns, in sorted order, the RedactionOutputs keys of value
// whose output contains any of secrets.
func leakingOutputs(value any, secrets ...string) []string {
	outputs := testkit.RedactionOutputs(value)
	var leaking []string
	for _, key := range slices.Sorted(maps.Keys(outputs)) {
		if slices.ContainsFunc(secrets, func(secret string) bool { return testkit.ContainsSecret(outputs[key], secret) }) {
			leaking = append(leaking, key)
		}
	}
	return leaking
}

// assertRedacted fails if value, pointer or zero leaks any of secrets, or if
// a struct holding value leaks one anywhere but slog-json. slog's JSON
// handler encodes a container without LogValue through json.Marshal, which is
// the unredacted wire format (AGENTS.md Redaction).
func assertRedacted(t *testing.T, value, pointer, zero, nested any, secrets ...string) {
	t.Helper()
	values := map[string]any{"value": value, "pointer": pointer, "zero": zero}
	for _, name := range slices.Sorted(maps.Keys(values)) {
		if leaking := leakingOutputs(values[name], secrets...); len(leaking) > 0 {
			t.Errorf("%s leaks under %v", name, leaking)
		}
	}
	leaking := slices.DeleteFunc(leakingOutputs(nested, secrets...), func(key string) bool { return key == "slog-json" })
	if len(leaking) > 0 {
		t.Errorf("nested leaks under %v", leaking)
	}
}

// assertLogKeys fails unless value is a slog group with exactly keys, in
// order.
func assertLogKeys(t *testing.T, value slog.Value, keys ...string) {
	t.Helper()
	if value.Kind() != slog.KindGroup {
		t.Fatalf("LogValue().Kind() = %v, want Group", value.Kind())
	}
	var got []string
	for _, attr := range value.Group() {
		got = append(got, attr.Key)
	}
	if !slices.Equal(got, keys) {
		t.Errorf("LogValue() keys = %v, want %v", got, keys)
	}
}

// assertPrints fails unless String, GoString, %v and %#v of value are want.
func assertPrints(t *testing.T, value interface {
	fmt.Stringer
	fmt.GoStringer
}, want string) {
	t.Helper()
	for verb, got := range map[string]string{
		"String": value.String(), "GoString": value.GoString(),
		"%v": fmt.Sprintf("%v", value), "%#v": fmt.Sprintf("%#v", value),
	} {
		if got != want {
			t.Errorf("%s = %q, want %q", verb, got, want)
		}
	}
}

func TestRedactEvent(t *testing.T) {
	event := webhooks.Event{
		APIVersion:    "v0",
		ID:            "wh_1",
		DeveloperID:   "DEVELOPER-SENTINEL",
		Sequence:      7,
		Category:      webhooks.EventCategoryTransfer,
		Type:          "transfer.updated",
		ObjectID:      "tr_1",
		ObjectStatus:  "payment_processed",
		Object:        json.RawMessage(`{"name":"OBJECT-SENTINEL"}`),
		ObjectChanges: json.RawMessage(`{"name":["CHANGES-SENTINEL","x"]}`),
		CreatedAt:     shared.Timestamp{Time: time.Date(2026, 12, 11, 10, 0, 0, 0, time.UTC)},
	}
	if !shared.AttachRawJSON(&event, []byte(`{"unmodelled":"RAW-SENTINEL"}`)) {
		t.Fatal("AttachRawJSON(&event) = false, want true")
	}
	sentinels := []string{"DEVELOPER-SENTINEL", "OBJECT-SENTINEL", "CHANGES-SENTINEL", "RAW-SENTINEL"}
	nested := struct{ E webhooks.Event }{E: event}
	assertRedacted(t, event, &event, webhooks.Event{}, nested, sentinels...)

	// A list page logs each item through its own LogValue, so no output
	// leaks, slog-json included.
	page := shared.Page[webhooks.Event]{Count: 1, Data: []webhooks.Event{event}}
	if leaking := leakingOutputs(page, sentinels...); len(leaking) > 0 {
		t.Errorf("page leaks under %v", leaking)
	}

	assertPrints(t, event, "webhooks.Event{ID: wh_1, Category: transfer, Type: transfer.updated, ObjectID: tr_1, ObjectStatus: payment_processed}")
	assertLogKeys(t, event.LogValue(), "id", "category", "type", "object_id", "object_status")
}

func TestRedactDeliveryLog(t *testing.T) {
	log := webhooks.DeliveryLog{
		StatusCode:   200,
		EventID:      "wh_1",
		ResponseBody: `{"echo":"RESPONSE-SENTINEL"}`,
		// 12:00:00.250 at UTC+2 is 10:00:00.250Z.
		CreatedAt: shared.Timestamp{Time: time.Date(2026, 12, 11, 12, 0, 0, 250_000_000, time.FixedZone("X", 2*3600))},
	}
	if !shared.AttachRawJSON(&log, []byte(`{"unmodelled":"RAW-SENTINEL"}`)) {
		t.Fatal("AttachRawJSON(&log) = false, want true")
	}
	sentinels := []string{"RESPONSE-SENTINEL", "RAW-SENTINEL"}
	nested := struct{ L webhooks.DeliveryLog }{L: log}
	assertRedacted(t, log, &log, webhooks.DeliveryLog{}, nested, sentinels...)

	// A list page logs each item through its own LogValue, so no output
	// leaks, slog-json included.
	page := shared.Page[webhooks.DeliveryLog]{Count: 1, Data: []webhooks.DeliveryLog{log}}
	if leaking := leakingOutputs(page, sentinels...); len(leaking) > 0 {
		t.Errorf("page leaks under %v", leaking)
	}

	assertPrints(t, log, "webhooks.DeliveryLog{EventID: wh_1, StatusCode: 200, CreatedAt: 2026-12-11T10:00:00.250Z}")
	assertLogKeys(t, log.LogValue(), "event_id", "status_code", "created_at")
}
