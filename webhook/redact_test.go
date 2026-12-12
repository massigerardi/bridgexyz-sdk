package webhook_test

import (
	"log/slog"
	"maps"
	"slices"
	"testing"

	"github.com/massigerardi/bridgexyz-sdk/internal/testkit"
	"github.com/massigerardi/bridgexyz-sdk/webhook"
)

// redactSentinels are the Object and ObjectChanges values no formatted output
// may contain.
var redactSentinels = []string{"OBJECT-SENTINEL", "CHANGES-SENTINEL"}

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

func TestRedactEvent(t *testing.T) {
	event := webhook.Event{
		ID:            "wh_redact",
		Category:      webhook.CategoryTransfer,
		Type:          "transfer.created",
		Object:        []byte(`{"secret":"OBJECT-SENTINEL"}`),
		ObjectChanges: []byte(`{"x":"CHANGES-SENTINEL"}`),
	}
	values := map[string]any{"value": event, "pointer": &event, "zero": webhook.Event{}}
	for _, name := range slices.Sorted(maps.Keys(values)) {
		if leaking := leakingOutputs(values[name], redactSentinels...); len(leaking) > 0 {
			t.Errorf("%s leaks under %v", name, leaking)
		}
	}

	// slog's JSON handler encodes a container without LogValue through
	// json.Marshal, which includes Object, as for shared.Address in
	// shared/redact_test.go (Event godoc, AGENTS.md Redaction).
	nested := struct{ E *webhook.Event }{E: &event}
	leaking := slices.DeleteFunc(leakingOutputs(nested, redactSentinels...), func(key string) bool { return key == "slog-json" })
	if len(leaking) > 0 {
		t.Errorf("nested leaks under %v", leaking)
	}

	decoded, _ := eventFromVector(t)
	want := "webhook.Event{ID: wh_test_event_0001, Category: transfer, Type: transfer.updated.status_transitioned, ObjectID: transfer_test_0001, ObjectStatus: payment_processed}"
	if got := decoded.String(); got != want {
		t.Errorf("String() = %q, want %q", got, want)
	}
	if decoded.GoString() != decoded.String() {
		t.Errorf("GoString() = %q, want String()", decoded.GoString())
	}
	redactCheckLogValue(t, decoded.LogValue())
}

// redactCheckLogValue fails the test unless value is a group with exactly the
// keys id, category, type, object_id and object_status, in that order.
func redactCheckLogValue(t *testing.T, value slog.Value) {
	t.Helper()
	if value.Kind() != slog.KindGroup {
		t.Fatalf("LogValue().Kind() = %v, want Group", value.Kind())
	}
	var keys []string
	for _, attr := range value.Group() {
		keys = append(keys, attr.Key)
	}
	if want := []string{"id", "category", "type", "object_id", "object_status"}; !slices.Equal(keys, want) {
		t.Errorf("LogValue() keys = %v, want %v", keys, want)
	}
}
