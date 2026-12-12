package webhooks_test

import (
	"errors"
	"os"
	"testing"

	"github.com/massigerardi/bridgexyz-sdk/internal/fakeserver"
	"github.com/massigerardi/bridgexyz-sdk/internal/testkit"
	"github.com/massigerardi/bridgexyz-sdk/internal/transport"
	"github.com/massigerardi/bridgexyz-sdk/shared"
	"github.com/massigerardi/bridgexyz-sdk/webhooks"
)

// newService returns a Service backed by a fake server serving routes, and
// the server.
func newService(t *testing.T, routes map[string]fakeserver.Route) (*webhooks.Service, *fakeserver.Server) {
	t.Helper()
	server := fakeserver.New(t, routes)
	client, err := transport.New(fakeserver.APIKey, true, server.HTTPClient())
	if err != nil {
		t.Fatalf("transport.New: %v", err)
	}
	return webhooks.NewService(client), server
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
// want.
func assertIdempotencyKey(t *testing.T, got fakeserver.Request, want shared.IdempotencyKey) {
	t.Helper()
	values := got.Header.Values("Idempotency-Key")
	if len(values) != 1 || values[0] != string(want) {
		t.Errorf("Idempotency-Key = %q, want exactly [%q]", values, want)
	}
}

// assertBody fails unless got is exactly want, byte for byte.
func assertBody(t *testing.T, got []byte, want string) {
	t.Helper()
	if string(got) != want {
		t.Errorf("body = %s, want exactly %s", got, want)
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
