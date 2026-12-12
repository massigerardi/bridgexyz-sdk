package transport

import (
	"maps"
	"net/http"
	"slices"
	"testing"

	"github.com/massigerardi/bridgexyz-sdk/internal/testkit"
)

const redactAPIKey = "sk-test-redact-SENTINEL"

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

func TestRedactClient(t *testing.T) {
	client, err := New(redactAPIKey, true, &http.Client{})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	values := map[string]any{
		"value":   *client,
		"pointer": client,
		"nested":  struct{ C *Client }{C: client},
		"zero":    Client{},
	}
	for _, name := range slices.Sorted(maps.Keys(values)) {
		if leaking := leakingOutputs(values[name], redactAPIKey); len(leaking) > 0 {
			t.Errorf("%s leaks the API key under %v", name, leaking)
		}
	}
	if got, want := client.String(), "transport.Client{sandbox: true, apiKey: [REDACTED]}"; got != want {
		t.Errorf("String() = %q, want %q", got, want)
	}
	if got, want := (Client{}).String(), "transport.Client{sandbox: false, apiKey: [REDACTED]}"; got != want {
		t.Errorf("zero String() = %q, want %q", got, want)
	}
	if client.GoString() != client.String() {
		t.Error("GoString() differs from String()")
	}
	var nilClient *Client
	if nilClient.Sandbox() {
		t.Error("nil Client Sandbox() = true, want false")
	}
}

func TestRedactRequest(t *testing.T) {
	const keySentinel = "KEY-SENTINEL"
	request := Request{Method: "POST", Path: "/transfers", IdempotencyKey: keySentinel}
	values := map[string]any{"value": request, "pointer": &request}
	for _, name := range slices.Sorted(maps.Keys(values)) {
		if leaking := leakingOutputs(values[name], keySentinel); len(leaking) > 0 {
			t.Errorf("%s leaks the idempotency key under %v", name, leaking)
		}
	}
}
