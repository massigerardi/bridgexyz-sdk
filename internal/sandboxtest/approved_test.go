package sandboxtest

import (
	"encoding/json"
	"errors"
	"net/http"
	"reflect"
	"strings"
	"testing"

	"github.com/massigerardi/bridgexyz-sdk/internal/fakeserver"
	"github.com/massigerardi/bridgexyz-sdk/internal/transport"
	"github.com/massigerardi/bridgexyz-sdk/shared"
)

const (
	approveEmail       = "sdk-test-approve@example.com"
	approveCreateKey   = shared.IdempotencyKey("key-create")
	approveSimulateKey = shared.IdempotencyKey("key-simulate")
	// approveCustomerID is the id in the customer fixtures.
	approveCustomerID = "bridge_id_X3"
	routeCreate       = "POST /customers"
	routeSimulate     = "POST /customers/" + approveCustomerID + "/simulate_kyc_approval"
	routeGetCustomer  = "GET /customers/" + approveCustomerID
	// createFixture stands in for the create response: the helper reads only
	// id and status.
	createFixture     = "sandbox/customers/get_not_started.json"
	notStartedFixture = "sandbox/customers/get_not_started.json"
	approvedFixture   = "sandbox/customers/get_approved.json"
	simulateFixture   = "sandbox/customers/simulate_kyc_approval.json"
)

// approveBody is the exact create body for approveEmail: the D-13 individual
// plus a residential address (FND-21).
const approveBody = `{"type":"individual","first_name":"Sandbox","last_name":"Tester","email":"` + approveEmail + `","residential_address":{"street_line_1":"1 Test Street","city":"San Francisco","subdivision":"CA","postal_code":"94105","country":"USA"},"endorsements":["base"]}`

// approveRoutes returns the create and simulate routes plus a GET of the
// customer serving getFixture.
func approveRoutes(getFixture string) map[string]fakeserver.Route {
	return map[string]fakeserver.Route{
		routeCreate:      {Status: 201, Fixture: createFixture},
		routeSimulate:    {Status: 200, Fixture: simulateFixture, ExpectEmptyBody: true},
		routeGetCustomer: {Status: 200, Fixture: getFixture},
	}
}

// fakeClient returns a transport client backed by a fake server serving
// routes, and the server.
func fakeClient(t *testing.T, routes map[string]fakeserver.Route) (*transport.Client, *fakeserver.Server) {
	t.Helper()
	server := fakeserver.New(t, routes)
	client, err := transport.New(fakeserver.APIKey, true, server.HTTPClient())
	if err != nil {
		t.Fatalf("transport.New: %v", err)
	}
	return client, server
}

// assertRequest fails unless got was sent with method to path and carries
// exactly the Idempotency-Key key, or none when key is empty.
func assertRequest(t *testing.T, got fakeserver.Request, method, path string, key shared.IdempotencyKey) {
	t.Helper()
	if got.Method != method || got.Path != path {
		t.Errorf("request = %s %s, want %s %s", got.Method, got.Path, method, path)
	}
	values := got.Header.Values("Idempotency-Key")
	if key == "" && len(values) > 0 {
		t.Errorf("%s %s carries an Idempotency-Key, want none", method, path)
	}
	if key != "" && (len(values) != 1 || values[0] != string(key)) {
		t.Errorf("%s %s Idempotency-Key = %q, want exactly [%q]", method, path, values, key)
	}
}

func TestApproveIndividual(t *testing.T) {
	client, server := fakeClient(t, approveRoutes(approvedFixture))

	id, err := approve(t.Context(), client, approveEmail, approveCreateKey, approveSimulateKey, approvalAttempts, 0)
	if err != nil {
		t.Fatalf("approve: %v", err)
	}
	if id != approveCustomerID {
		t.Errorf("id = %q, want %q", id, approveCustomerID)
	}
	recorded := server.Recorded()
	if len(recorded) != 3 {
		t.Fatalf("recorded %d requests, want 3", len(recorded))
	}
	assertRequest(t, recorded[0], http.MethodPost, "/customers", approveCreateKey)
	assertRequest(t, recorded[1], http.MethodPost, "/customers/"+approveCustomerID+"/simulate_kyc_approval", approveSimulateKey)
	assertRequest(t, recorded[2], http.MethodGet, "/customers/"+approveCustomerID, "")
	if len(recorded[1].Body) > 0 {
		t.Errorf("simulate body = %s, want empty", recorded[1].Body)
	}

	var gotBody, wantBody any
	if err := json.Unmarshal(recorded[0].Body, &gotBody); err != nil {
		t.Fatalf("decode create body: %v", err)
	}
	if err := json.Unmarshal([]byte(approveBody), &wantBody); err != nil {
		t.Fatalf("decode wanted body: %v", err)
	}
	if !reflect.DeepEqual(gotBody, wantBody) {
		t.Errorf("create body = %s, want %s", recorded[0].Body, approveBody)
	}
}

func TestApproveNeverActive(t *testing.T) {
	client, server := fakeClient(t, approveRoutes(notStartedFixture))

	id, err := approve(t.Context(), client, approveEmail, approveCreateKey, approveSimulateKey, 2, 0)
	if err == nil {
		t.Fatalf("approve = %q, want an error", id)
	}
	text := err.Error()
	for _, want := range []string{"bridge: sandbox approved customer:", `"not_started"`, "want active"} {
		if !strings.Contains(text, want) {
			t.Errorf("error %q lacks %q", text, want)
		}
	}
	for _, secret := range []string{approveEmail, string(approveCreateKey), string(approveSimulateKey)} {
		if strings.Contains(text, secret) {
			t.Errorf("error %q contains %q", text, secret)
		}
	}
	recorded := server.Recorded()
	if len(recorded) != 4 {
		t.Fatalf("recorded %d requests, want 4", len(recorded))
	}
	for _, got := range recorded[2:] {
		assertRequest(t, got, http.MethodGet, "/customers/"+approveCustomerID, "")
	}
}

func TestApproveCreateFails(t *testing.T) {
	client, server := fakeClient(t, map[string]fakeserver.Route{
		routeCreate: {Status: 400, Fixture: "errors/400_invalid_parameters_key_object.json"},
	})

	_, err := approve(t.Context(), client, approveEmail, approveCreateKey, approveSimulateKey, approvalAttempts, 0)
	if _, ok := errors.AsType[*shared.APIError](err); !ok {
		t.Fatalf("err = %v, want a *shared.APIError", err)
	}
	if recorded := server.Recorded(); len(recorded) != 1 {
		t.Errorf("recorded %d requests, want 1", len(recorded))
	}
}
