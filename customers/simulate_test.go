package customers_test

import (
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"maps"
	"net/http"
	"slices"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/massigerardi/bridgexyz-sdk/customers"
	"github.com/massigerardi/bridgexyz-sdk/internal/fakeserver"
	"github.com/massigerardi/bridgexyz-sdk/internal/transport"
	"github.com/massigerardi/bridgexyz-sdk/shared"
)

const (
	simulateFixture    = "sandbox/customers/simulate_kyc_approval.json"
	simulateCustomerID = "cus_simulate"
	routeSimulate      = "POST /customers/" + simulateCustomerID + "/simulate_kyc_approval"
)

// simulateSentinels are the Message and raw-byte values no formatted output
// may contain.
var simulateSentinels = []string{"MESSAGE-SENTINEL", "RAW-SENTINEL"}

// roundTripFunc adapts a function to http.RoundTripper.
type roundTripFunc func(*http.Request) (*http.Response, error)

// RoundTrip calls f.
func (f roundTripFunc) RoundTrip(request *http.Request) (*http.Response, error) {
	return f(request)
}

// countingClient returns an HTTP client that counts its calls and answers
// 200 {} without touching the network.
func countingClient(calls *atomic.Int64) *http.Client {
	return &http.Client{Transport: roundTripFunc(func(request *http.Request) (*http.Response, error) {
		calls.Add(1)
		return &http.Response{
			StatusCode: http.StatusOK,
			Body:       io.NopCloser(strings.NewReader(`{}`)),
			Request:    request,
		}, nil
	})}
}

func TestSimulateKYCApproval(t *testing.T) {
	service, server := newService(t, map[string]fakeserver.Route{
		routeSimulate: {Status: 200, Fixture: simulateFixture, ExpectEmptyBody: true},
	})

	result, err := service.SimulateKYCApproval(t.Context(), simulateCustomerID, "key-simulate")
	if err != nil {
		t.Fatalf("SimulateKYCApproval: %v", err)
	}
	got := onlyRequest(t, server)
	assertRoute(t, got, http.MethodPost, "/customers/"+simulateCustomerID+"/simulate_kyc_approval", "")
	assertIdempotencyKey(t, got, "key-simulate")
	assertJSONBody(t, got.Body, "")

	if !result.Success {
		t.Error("Success = false, want true")
	}
	if result.CustomerID != "bridge_customer_id_X1" {
		t.Errorf("CustomerID = %q, want %q", result.CustomerID, "bridge_customer_id_X1")
	}
	if result.KYCStatus != "active" || result.KYCStatus.IsKnown() {
		t.Errorf("KYCStatus = %q (IsKnown %v), want \"active\" and not known", result.KYCStatus, result.KYCStatus.IsKnown())
	}
	if result.Message == "" {
		t.Error("Message is empty, want the fixture's message")
	}
	if want := fixtureBytes(t, simulateFixture); string(result.RawJSON()) != string(want) {
		t.Errorf("RawJSON() = %s, want the fixture bytes %s", result.RawJSON(), want)
	}
}

func TestSimulateKYCApprovalRefusals(t *testing.T) {
	ids := []string{"", ".", "..", "a/b"}
	slices.Sort(ids)
	for _, id := range ids {
		t.Run("id "+id, func(t *testing.T) {
			service, server := newService(t, map[string]fakeserver.Route{})

			result, err := service.SimulateKYCApproval(t.Context(), id, "key-refused")
			if result != nil {
				t.Errorf("result = %v, want nil", result)
			}
			assertValidation(t, err, "customer_id")
			assertNoRequests(t, server)
		})
	}
}

func TestSimulateKYCApprovalLiveClient(t *testing.T) {
	var calls atomic.Int64
	client, err := transport.New("sk-live-x", false, countingClient(&calls))
	if err != nil {
		t.Fatalf("transport.New: %v", err)
	}

	result, err := customers.NewService(client).SimulateKYCApproval(t.Context(), simulateCustomerID, "key-live")
	if result != nil {
		t.Errorf("result = %v, want nil", result)
	}
	if !errors.Is(err, shared.ErrSandboxOnly) {
		t.Errorf("err = %v, want shared.ErrSandboxOnly", err)
	}
	if calls.Load() != 0 {
		t.Errorf("HTTP calls = %d, want 0", calls.Load())
	}
}

func TestSimulateKYCApprovalStatusBytes(t *testing.T) {
	for _, status := range []string{"active", "ACTIVE"} {
		t.Run(status, func(t *testing.T) {
			var result customers.SimulateKYCApprovalResult
			body := `{"success":true,"customer_id":"cus_bytes","kyc_status":"` + status + `","message":"m"}`
			if err := json.Unmarshal([]byte(body), &result); err != nil {
				t.Fatalf("Unmarshal error = %v, want nil", err)
			}
			if string(result.KYCStatus) != status {
				t.Errorf("KYCStatus = %q, want %q unchanged", result.KYCStatus, status)
			}
			if result.KYCStatus.IsKnown() {
				t.Errorf("KYCStatus(%q).IsKnown() = true, want false", status)
			}
		})
	}
}

func TestRedactSimulateKYCApprovalResult(t *testing.T) {
	result := customers.SimulateKYCApprovalResult{
		Success:    true,
		CustomerID: "cus_redact",
		KYCStatus:  "active",
		Message:    "MESSAGE-SENTINEL",
	}
	if !shared.AttachRawJSON(&result, []byte(`{"unmodelled":"RAW-SENTINEL"}`)) {
		t.Fatal("AttachRawJSON(&result) = false, want true")
	}
	values := map[string]any{
		"value":   result,
		"pointer": &result,
		"zero":    customers.SimulateKYCApprovalResult{},
	}
	for _, name := range slices.Sorted(maps.Keys(values)) {
		if leaking := leakingOutputs(values[name], simulateSentinels...); len(leaking) > 0 {
			t.Errorf("%s leaks under %v", name, leaking)
		}
	}

	// slog's JSON handler encodes a container without LogValue through
	// json.Marshal, which includes Message but never the raw bytes, as for
	// webhook.Event in webhook/redact_test.go (AGENTS.md Redaction).
	nested := struct {
		R customers.SimulateKYCApprovalResult
	}{R: result}
	if leaking := leakingOutputs(nested, "RAW-SENTINEL"); len(leaking) > 0 {
		t.Errorf("nested leaks the raw bytes under %v", leaking)
	}
	leaking := slices.DeleteFunc(leakingOutputs(nested, simulateSentinels...), func(key string) bool { return key == "slog-json" })
	if len(leaking) > 0 {
		t.Errorf("nested leaks under %v", leaking)
	}

	want := "customers.SimulateKYCApprovalResult{CustomerID: cus_redact, KYCStatus: active, Success: true}"
	if got := result.String(); got != want {
		t.Errorf("String() = %q, want %q", got, want)
	}
	if result.GoString() != want {
		t.Errorf("GoString() = %q, want %q", result.GoString(), want)
	}
	logValue := result.LogValue()
	if logValue.Kind() != slog.KindGroup {
		t.Fatalf("LogValue().Kind() = %v, want Group", logValue.Kind())
	}
	var keys []string
	for _, attr := range logValue.Group() {
		keys = append(keys, attr.Key)
	}
	if wantKeys := []string{"customer_id", "kyc_status", "success"}; !slices.Equal(keys, wantKeys) {
		t.Errorf("LogValue() keys = %v, want %v", keys, wantKeys)
	}
}
