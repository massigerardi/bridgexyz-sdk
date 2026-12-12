package shared_test

import (
	"encoding/json"
	"errors"
	"maps"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/massigerardi/bridgexyz-sdk/internal/testkit"
	"github.com/massigerardi/bridgexyz-sdk/shared"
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

func TestRedactIdempotencyKey(t *testing.T) {
	const sentinel = "KEY-SENTINEL"
	key := shared.IdempotencyKey(sentinel)
	values := map[string]any{
		"value":  key,
		"nested": struct{ Key shared.IdempotencyKey }{Key: key},
	}
	for _, name := range slices.Sorted(maps.Keys(values)) {
		if leaking := leakingOutputs(values[name], sentinel); len(leaking) > 0 {
			t.Errorf("%s leaks the key under %v", name, leaking)
		}
	}
	if got := testkit.RedactionOutputs(key)["%v"]; got != "[REDACTED]" {
		t.Errorf("%%v = %q, want [REDACTED]", got)
	}
}

func TestRedactIdempotencyKeyMarshalRefused(t *testing.T) {
	const sentinel = "KEY-SENTINEL"
	encoded, err := json.Marshal(shared.IdempotencyKey(sentinel))
	if err == nil {
		t.Fatalf("json.Marshal = %s, want an error", encoded)
	}
	if testkit.ContainsSecret(err.Error(), sentinel) {
		t.Error("json.Marshal error text contains the key")
	}
}

// apiErrorSentinels are the Message, FieldReasons and RawBody values no output
// may contain.
var apiErrorSentinels = []string{"MSG-SENTINEL", "REASON-SENTINEL", "BODY-SENTINEL"}

func sentinelAPIError() shared.APIError {
	return shared.APIError{
		StatusCode:   400,
		Code:         "invalid_parameters",
		Message:      apiErrorSentinels[0],
		Location:     "body",
		Fields:       []string{"amount"},
		FieldReasons: map[string]string{"amount": apiErrorSentinels[1]},
		RequestID:    "req_abc",
		RetryAfter:   2 * time.Second,
		Method:       "POST",
		Path:         "/transfers",
		RawBody:      []byte(apiErrorSentinels[2]),
	}
}

func TestRedactAPIError(t *testing.T) {
	apiErr := sentinelAPIError()
	values := map[string]any{
		"value":   apiErr,
		"pointer": &apiErr,
		"nested":  struct{ Err *shared.APIError }{Err: &apiErr},
	}
	for _, name := range slices.Sorted(maps.Keys(values)) {
		if leaking := leakingOutputs(values[name], apiErrorSentinels...); len(leaking) > 0 {
			t.Errorf("%s leaks under %v", name, leaking)
		}
	}
	if got := testkit.RedactionOutputs(apiErr)["%v"]; !strings.Contains(got, "HTTP 400") {
		t.Errorf("%%v = %q, want the status code", got)
	}
	if leaking := leakingOutputs(shared.APIError{StatusCode: 502}, apiErrorSentinels...); len(leaking) > 0 {
		t.Errorf("zero-field APIError leaks under %v", leaking)
	}
}

func TestRedactAPIErrorMarshal(t *testing.T) {
	encoded, err := json.Marshal(sentinelAPIError())
	if err != nil {
		t.Fatalf("Marshal: %v", err)
	}
	for _, sentinel := range apiErrorSentinels {
		if testkit.ContainsSecret(string(encoded), sentinel) {
			t.Errorf("Marshal = %s, leaks %s", encoded, sentinel)
		}
	}
	var keys map[string]any
	if err := json.Unmarshal(encoded, &keys); err != nil {
		t.Fatalf("Unmarshal: %v", err)
	}
	want := []string{"code", "fields", "method", "path", "request_id", "retry_after", "status"}
	if got := slices.Sorted(maps.Keys(keys)); !slices.Equal(got, want) {
		t.Errorf("Marshal keys = %v, want %v", got, want)
	}
}

// addressSentinels are the field values no formatted output may contain.
var addressSentinels = []string{"STREET-SENTINEL", "CITY-SENTINEL", "PC-SENTINEL"}

func TestRedactAddress(t *testing.T) {
	address := shared.Address{StreetLine1: addressSentinels[0], City: addressSentinels[1], PostalCode: addressSentinels[2], Country: "USA"}
	values := map[string]any{"value": address, "pointer": &address}
	for _, name := range slices.Sorted(maps.Keys(values)) {
		if leaking := leakingOutputs(values[name], addressSentinels...); len(leaking) > 0 {
			t.Errorf("%s leaks under %v", name, leaking)
		}
	}
	if got, want := address.String(), "shared.Address{[REDACTED]}"; got != want {
		t.Errorf("String() = %q, want %q", got, want)
	}

	// slog's JSON handler encodes a container without LogValue through
	// json.Marshal, which is Address's wire format, so a container must
	// implement its own LogValue (Address godoc, AGENTS.md Redaction).
	nested := struct{ Home shared.Address }{Home: address}
	leaking := slices.DeleteFunc(leakingOutputs(nested, addressSentinels...), func(key string) bool { return key == "slog-json" })
	if len(leaking) > 0 {
		t.Errorf("nested leaks under %v", leaking)
	}
}

func TestRedactRaw(t *testing.T) {
	probe := rawDecodedProbe(t)
	values := map[string]any{
		"value":   probe,
		"pointer": &probe,
		"nested":  struct{ Rate rawProbe }{Rate: probe},
	}
	for _, name := range slices.Sorted(maps.Keys(values)) {
		if leaking := leakingOutputs(values[name], rawSentinel); len(leaking) > 0 {
			t.Errorf("%s leaks the raw bytes under %v", name, leaking)
		}
	}
	if got := testkit.RedactionOutputs(probe)["%+v"]; !strings.Contains(got, "20.00025") || !strings.Contains(got, "Note:n") {
		t.Errorf("%%+v = %s, want the modelled field values", got)
	}
}

func TestRedactUnreadableResponseError(t *testing.T) {
	unreadable := &shared.UnreadableResponseError{StatusCode: 200, Err: errors.New("decode failed")}
	got := testkit.RedactionOutputs(unreadable)["%v"]
	if !strings.Contains(got, "HTTP 200") || !strings.Contains(got, "decode failed") {
		t.Errorf("%%v = %q, want the status and the wrapped error", got)
	}
}
