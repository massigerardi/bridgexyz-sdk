package testkit_test

import (
	"maps"
	"slices"
	"testing"

	"github.com/massigerardi/bridgexyz-sdk/internal/testkit"
)

const secret = "LEAK-SENTINEL"

func TestRedactionOutputs(t *testing.T) {
	outputs := testkit.RedactionOutputs(struct{ Key string }{Key: secret})
	want := []string{"%#v", "%+v", "%d", "%q", "%s", "%v", "%x", "slog-json", "slog-text"}
	if got := slices.Sorted(maps.Keys(outputs)); !slices.Equal(got, want) {
		t.Fatalf("keys = %v, want %v", got, want)
	}
	for _, key := range []string{"%v", "%x"} {
		if !testkit.ContainsSecret(outputs[key], secret) {
			t.Errorf("leaky struct under %s not flagged: %s", key, outputs[key])
		}
	}

	byteOutputs := testkit.RedactionOutputs([]byte(secret))
	for _, key := range []string{"%d", "slog-json"} {
		if !testkit.ContainsSecret(byteOutputs[key], secret) {
			t.Errorf("leaky []byte under %s not flagged: %s", key, byteOutputs[key])
		}
	}
}

func TestRedactionContainsSecret(t *testing.T) {
	if !testkit.ContainsSecret("prefix "+secret+" suffix", secret) {
		t.Error("secret embedded in a longer string not flagged")
	}
	if testkit.ContainsSecret("[REDACTED]", secret) {
		t.Error("[REDACTED] flagged as a leak")
	}
}
