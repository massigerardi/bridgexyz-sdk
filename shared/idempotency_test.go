package shared

import (
	"bytes"
	"fmt"
	"log/slog"
	"testing"
)

func TestIdempotencyKeyValid(t *testing.T) {
	tests := []struct {
		key  IdempotencyKey
		want bool
	}{
		{key: "", want: false},
		{key: "   ", want: false},
		{key: "a\r\nb", want: false},
		{key: "a\x00b", want: false},
		{key: "a\tb", want: false},
		{key: "abc", want: true},
		{key: "sdk-test-ABC234", want: true},
	}
	for _, test := range tests {
		if got := test.key.Valid(); got != test.want {
			t.Errorf("IdempotencyKey(%q).Valid() = %t, want %t", string(test.key), got, test.want)
		}
	}
	if got := string(IdempotencyKey("sdk-test-ABC234")); got != "sdk-test-ABC234" {
		t.Errorf("string(key) = %q, want %q", got, "sdk-test-ABC234")
	}
}

func TestIdempotencyKeyRedaction(t *testing.T) {
	const sentinel = "KEY-SENTINEL"
	key := IdempotencyKey(sentinel)
	params := struct{ Key IdempotencyKey }{Key: key}

	var outputs []string
	for _, verb := range []string{"%v", "%+v", "%#v", "%s", "%q", "%x", "%d"} {
		outputs = append(outputs, fmt.Sprintf(verb, key), fmt.Sprintf(verb, params))
	}
	var text bytes.Buffer
	slog.New(slog.NewTextHandler(&text, nil)).Info("request", "key", key, "params", params)
	var jsonOutput bytes.Buffer
	slog.New(slog.NewJSONHandler(&jsonOutput, nil)).Info("request", "key", key)
	outputs = append(outputs, text.String(), jsonOutput.String())

	for _, output := range outputs {
		if containsSentinel(output, sentinel) {
			t.Errorf("output leaks the key: %s", output)
		}
	}
}
