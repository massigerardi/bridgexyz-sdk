package testkit_test

import (
	"encoding/json"
	"maps"
	"slices"
	"strings"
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

func TestRedactionOutputsOmitTime(t *testing.T) {
	outputs := testkit.RedactionOutputs(struct{ Key string }{Key: secret})
	if strings.Contains(outputs["slog-text"], "time=") {
		t.Errorf("slog-text carries a time attribute: %s", outputs["slog-text"])
	}
	var record map[string]any
	if err := json.Unmarshal([]byte(outputs["slog-json"]), &record); err != nil {
		t.Fatalf("slog-json does not decode: %v", err)
	}
	if _, ok := record["time"]; ok {
		t.Errorf("slog-json carries a time key: %s", outputs["slog-json"])
	}
	for _, key := range []string{"msg", "value"} {
		if _, ok := record[key]; !ok {
			t.Errorf("slog-json misses the %s key: %s", key, outputs["slog-json"])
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
