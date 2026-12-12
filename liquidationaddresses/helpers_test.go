package liquidationaddresses_test

import (
	"encoding/json"
	"errors"
	"maps"
	"os"
	"reflect"
	"slices"
	"testing"

	"github.com/massigerardi/bridgexyz-sdk/internal/fakeserver"
	"github.com/massigerardi/bridgexyz-sdk/internal/testkit"
	"github.com/massigerardi/bridgexyz-sdk/internal/transport"
	"github.com/massigerardi/bridgexyz-sdk/liquidationaddresses"
	"github.com/massigerardi/bridgexyz-sdk/shared"
)

// newService returns a Service backed by a fake server serving routes, and
// the server.
func newService(t *testing.T, routes map[string]fakeserver.Route) (*liquidationaddresses.Service, *fakeserver.Server) {
	t.Helper()
	server := fakeserver.New(t, routes)
	client, err := transport.New(fakeserver.APIKey, true, server.HTTPClient())
	if err != nil {
		t.Fatalf("transport.New: %v", err)
	}
	return liquidationaddresses.NewService(client), server
}

// onlyRequest returns the one request server recorded, and fails the test
// unless exactly one was recorded.
func onlyRequest(t *testing.T, server *fakeserver.Server) fakeserver.Request {
	t.Helper()
	recorded := server.Recorded()
	if len(recorded) != 1 {
		t.Fatalf("recorded %d requests, want 1", len(recorded))
	}
	return recorded[0]
}

// assertRoute fails unless got was sent with method to path with rawQuery.
func assertRoute(t *testing.T, got fakeserver.Request, method, path, rawQuery string) {
	t.Helper()
	if got.Method != method || got.Path != path {
		t.Errorf("request = %s %s, want %s %s", got.Method, got.Path, method, path)
	}
	if got.RawQuery != rawQuery {
		t.Errorf("RawQuery = %q, want %q", got.RawQuery, rawQuery)
	}
}

// assertIdempotencyKey fails unless got carries exactly the Idempotency-Key
// want. An empty want means the header must be absent.
func assertIdempotencyKey(t *testing.T, got fakeserver.Request, want shared.IdempotencyKey) {
	t.Helper()
	values := got.Header.Values("Idempotency-Key")
	if want == "" {
		if len(values) > 0 {
			t.Errorf("Idempotency-Key present: %d values, want none", len(values))
		}
		return
	}
	if len(values) != 1 || values[0] != string(want) {
		t.Errorf("Idempotency-Key = %q, want exactly [%q]", values, want)
	}
}

// assertJSONBody fails unless got and want decode to equal JSON values. An
// empty want means got must be empty.
func assertJSONBody(t *testing.T, got []byte, want string) {
	t.Helper()
	if want == "" {
		if len(got) > 0 {
			t.Errorf("body = %s, want empty", got)
		}
		return
	}
	var gotValue, wantValue any
	if err := json.Unmarshal(got, &gotValue); err != nil {
		t.Fatalf("decode request body: %v", err)
	}
	if err := json.Unmarshal([]byte(want), &wantValue); err != nil {
		t.Fatalf("decode wanted body: %v", err)
	}
	if !reflect.DeepEqual(gotValue, wantValue) {
		t.Errorf("body = %s, want %s", got, want)
	}
}

// assertNoRequests fails unless server recorded no request.
func assertNoRequests(t *testing.T, server *fakeserver.Server) {
	t.Helper()
	if recorded := server.Recorded(); len(recorded) != 0 {
		t.Errorf("recorded %d requests, want 0", len(recorded))
	}
}

// assertValidation fails unless err is a *shared.ValidationError for field.
func assertValidation(t *testing.T, err error, field string) {
	t.Helper()
	validation, ok := errors.AsType[*shared.ValidationError](err)
	if !ok {
		t.Fatalf("err = %v, want *shared.ValidationError", err)
	}
	if validation.Field != field {
		t.Errorf("Field = %q, want %q", validation.Field, field)
	}
}

// fixtureBytes returns the bytes of the testdata fixture name.
func fixtureBytes(t *testing.T, name string) []byte {
	t.Helper()
	data, err := os.ReadFile(testkit.Path(t, "testdata", name))
	if err != nil {
		t.Fatal(err)
	}
	return data
}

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
