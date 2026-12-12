package virtualaccounts_test

import (
	"bytes"
	"errors"
	"io"
	"net/http"
	"slices"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/shopspring/decimal"

	"github.com/massigerardi/bridgexyz-sdk/internal/fakeserver"
	"github.com/massigerardi/bridgexyz-sdk/internal/transport"
	"github.com/massigerardi/bridgexyz-sdk/shared"
	"github.com/massigerardi/bridgexyz-sdk/virtualaccounts"
)

const (
	simulateFixture = "sandbox/virtualaccounts/simulate_deposit.json"
	routeSimulate   = "POST /customers/cus_1/virtual_accounts/va_1/simulate_deposit"
	pathSimulate    = "/customers/cus_1/virtual_accounts/va_1/simulate_deposit"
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

// simulateRoutes serves the simulate deposit fixture with the observed 200.
func simulateRoutes() map[string]fakeserver.Route {
	return map[string]fakeserver.Route{routeSimulate: {Status: 200, Fixture: simulateFixture}}
}

// depositParams returns params depositing amount of usd.
func depositParams(amount string) virtualaccounts.SimulateDepositParams {
	return virtualaccounts.SimulateDepositParams{
		Amount:   shared.Amount{Decimal: decimal.RequireFromString(amount)},
		Currency: shared.CurrencyUSD,
	}
}

func TestSimulateDeposit(t *testing.T) {
	service, server := newService(t, simulateRoutes())

	result, err := service.SimulateDeposit(t.Context(), "cus_1", "va_1", depositParams("25.00"), "key-simulate")
	if err != nil {
		t.Fatalf("SimulateDeposit: %v", err)
	}
	got := onlyRequest(t, server)
	assertRoute(t, got, http.MethodPost, pathSimulate, "")
	assertIdempotencyKey(t, got, "key-simulate")
	assertBody(t, got.Body, `{"amount":"25.00","currency":"usd"}`)

	if !result.Success {
		t.Error("Success = false, want true")
	}
	if result.Message == "" {
		t.Error("Message is empty, want the fixture's message")
	}
	if want := fixtureBytes(t, simulateFixture); !bytes.Equal(result.RawJSON(), want) {
		t.Errorf("RawJSON() = %s, want the fixture bytes %s", result.RawJSON(), want)
	}
}

func TestSimulateDepositAmounts(t *testing.T) {
	cases := []struct {
		amount string
		body   string
	}{
		{amount: "0.123456789012345678", body: `{"amount":"0.123456789012345678","currency":"usd"}`},
		{amount: "0.01", body: `{"amount":"0.01","currency":"usd"}`},
	}
	for _, testCase := range cases {
		t.Run(testCase.amount, func(t *testing.T) {
			params := depositParams(testCase.amount)
			if err := params.Validate(); err != nil {
				t.Fatalf("Validate(%s) = %v, want nil", testCase.amount, err)
			}
			service, server := newService(t, simulateRoutes())

			if _, err := service.SimulateDeposit(t.Context(), "cus_1", "va_1", params, "key-amount"); err != nil {
				t.Fatalf("SimulateDeposit: %v", err)
			}
			assertBody(t, onlyRequest(t, server).Body, testCase.body)
		})
	}
}

func TestSimulateDepositRefusals(t *testing.T) {
	blankCurrency := depositParams("1.00")
	blankCurrency.Currency = " "
	cases := []struct {
		name             string
		customerID       string
		virtualAccountID string
		params           virtualaccounts.SimulateDepositParams
		field            string
	}{
		{name: "zero amount", customerID: "cus_1", virtualAccountID: "va_1", params: depositParams("0"), field: "amount"},
		{name: "negative amount", customerID: "cus_1", virtualAccountID: "va_1", params: depositParams("-1"), field: "amount"},
		{name: "blank currency", customerID: "cus_1", virtualAccountID: "va_1", params: blankCurrency, field: "currency"},
		{name: "blank customer id", customerID: "", virtualAccountID: "va_1", params: depositParams("1.00"), field: "customer_id"},
		{name: "customer id with slash", customerID: "a/b", virtualAccountID: "va_1", params: depositParams("1.00"), field: "customer_id"},
		{name: "blank virtual account id", customerID: "cus_1", virtualAccountID: "", params: depositParams("1.00"), field: "virtual_account_id"},
		{name: "virtual account id with slash", customerID: "cus_1", virtualAccountID: "a/b", params: depositParams("1.00"), field: "virtual_account_id"},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			service, server := newService(t, map[string]fakeserver.Route{})

			result, err := service.SimulateDeposit(t.Context(), testCase.customerID, testCase.virtualAccountID, testCase.params, "key-refused")
			if result != nil {
				t.Errorf("result = %v, want nil", result)
			}
			assertValidation(t, err, testCase.field)
			assertNoRequests(t, server)
		})
	}
}

func TestSimulateDepositLiveClient(t *testing.T) {
	var calls atomic.Int64
	client, err := transport.New("sk-live-x", false, countingClient(&calls))
	if err != nil {
		t.Fatalf("transport.New: %v", err)
	}

	result, err := virtualaccounts.NewService(client).SimulateDeposit(t.Context(), "cus_1", "va_1", depositParams("25.00"), "key-live")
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

func TestSimulateDepositError(t *testing.T) {
	service, server := newService(t, map[string]fakeserver.Route{
		routeSimulate: {Status: 422, Fixture: "errors/422_bad_idempotency_key.json"},
	})

	result, err := service.SimulateDeposit(t.Context(), "cus_1", "va_1", depositParams("25.00"), "key-error")
	if result != nil {
		t.Errorf("result = %v, want nil", result)
	}
	apiErr, ok := errors.AsType[*shared.APIError](err)
	if !ok {
		t.Fatalf("err = %v, want *shared.APIError", err)
	}
	if apiErr.StatusCode != http.StatusUnprocessableEntity {
		t.Errorf("StatusCode = %d, want 422", apiErr.StatusCode)
	}
	onlyRequest(t, server)
}

func TestRedactSimulateDeposit(t *testing.T) {
	result := virtualaccounts.SimulateDepositResult{Success: true, Message: "MESSAGE-SENTINEL"}
	if !shared.AttachRawJSON(&result, []byte(`{"unmodelled":"RAW-SENTINEL"}`)) {
		t.Fatal("AttachRawJSON(&result) = false, want true")
	}
	for name, value := range map[string]any{"value": result, "pointer": &result, "zero": virtualaccounts.SimulateDepositResult{}} {
		if leaking := leakingOutputs(value, simulateSentinels...); len(leaking) > 0 {
			t.Errorf("%s leaks under %v", name, leaking)
		}
	}

	// slog's JSON handler encodes a container without LogValue through
	// json.Marshal, which includes Message but never the raw bytes, as in
	// TestRedactSimulateKYCApprovalResult (AGENTS.md Redaction).
	nested := struct {
		R virtualaccounts.SimulateDepositResult
	}{R: result}
	if leaking := leakingOutputs(nested, "RAW-SENTINEL"); len(leaking) > 0 {
		t.Errorf("nested leaks the raw bytes under %v", leaking)
	}
	leaking := slices.DeleteFunc(leakingOutputs(nested, simulateSentinels...), func(key string) bool { return key == "slog-json" })
	if len(leaking) > 0 {
		t.Errorf("nested leaks under %v", leaking)
	}

	want := "virtualaccounts.SimulateDepositResult{Success: true}"
	if got := result.String(); got != want {
		t.Errorf("String() = %q, want %q", got, want)
	}
}
