package bridge

import (
	"context"
	"errors"
	"maps"
	"net/http"
	"net/url"
	"reflect"
	"slices"
	"strings"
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

// redactClient returns a sandbox client with redactAPIKey whose transport is
// roundTrip.
func redactClient(t *testing.T, roundTrip roundTripFunc) *Client {
	t.Helper()
	client, err := New(redactAPIKey, WithSandbox(), WithHTTPClient(&http.Client{Transport: roundTrip}))
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	return client
}

func TestRedactClient(t *testing.T) {
	client := redactClient(t, nil)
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
	if got, want := client.String(), "bridge.Client{sandbox: true, apiKey: [REDACTED]}"; got != want {
		t.Errorf("String() = %q, want %q", got, want)
	}
	if got, want := (Client{}).String(), "bridge.Client{sandbox: false, apiKey: [REDACTED]}"; got != want {
		t.Errorf("zero String() = %q, want %q", got, want)
	}
	if client.GoString() != client.String() {
		t.Error("GoString() differs from String()")
	}
}

func TestRedactServices(t *testing.T) {
	client := redactClient(t, nil)
	clientValue := reflect.ValueOf(*client)
	services := 0
	for index := range clientValue.NumField() {
		field := clientValue.Type().Field(index)
		if !field.IsExported() {
			continue
		}
		services++
		service := clientValue.Field(index)
		values := map[string]any{"pointer": service.Interface(), "value": service.Elem().Interface()}
		for _, shape := range slices.Sorted(maps.Keys(values)) {
			if leaking := leakingOutputs(values[shape], redactAPIKey); len(leaking) > 0 {
				t.Errorf("%s %s leaks the API key under %v", field.Name, shape, leaking)
			}
		}
	}
	if services != 12 {
		t.Errorf("exported service fields = %d, want 12", services)
	}
}

func TestRedactTransportError(t *testing.T) {
	tests := []struct {
		name      string
		roundTrip roundTripFunc
	}{
		{
			name: "nested url.Error",
			roundTrip: func(request *http.Request) (*http.Response, error) {
				return nil, &url.Error{Op: "Get", URL: request.URL.String(), Err: context.DeadlineExceeded}
			},
		},
		{
			name: "plain error",
			roundTrip: func(*http.Request) (*http.Response, error) {
				return nil, context.DeadlineExceeded
			},
		},
	}
	secrets := []string{redactAPIKey, "leak@example.com", "leak%40example.com"}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			client := redactClient(t, test.roundTrip)
			err := client.Do(t.Context(), "GET", "/customers/cus_X1?email=leak@example.com", nil, "", nil)
			if err == nil {
				t.Fatal("Do returned nil, want the transport error")
			}
			for _, secret := range secrets {
				if testkit.ContainsSecret(err.Error(), secret) {
					t.Errorf("Error() leaks %s: %s", secret, err)
				}
			}
			if leaking := leakingOutputs(err, secrets...); len(leaking) > 0 {
				t.Errorf("error leaks under %v", leaking)
			}
			if !strings.Contains(err.Error(), "/customers/cus_X1") {
				t.Errorf("Error() = %q, want the path", err)
			}
			if !errors.Is(err, context.DeadlineExceeded) {
				t.Errorf("errors.Is(err, context.DeadlineExceeded) = false for %q", err)
			}
		})
	}
}
