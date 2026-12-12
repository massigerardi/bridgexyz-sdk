package wallets_test

import (
	"bytes"
	"errors"
	"io"
	"net/http"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/shopspring/decimal"

	"github.com/massigerardi/bridgexyz-sdk/internal/fakeserver"
	"github.com/massigerardi/bridgexyz-sdk/internal/transport"
	"github.com/massigerardi/bridgexyz-sdk/shared"
	"github.com/massigerardi/bridgexyz-sdk/wallets"
)

const (
	simulateFixture = "sandbox/wallets/simulate_deposit.json"
	routeSimulate   = "POST /customers/cus_1/wallets/wal_1/simulate_deposit"
	pathSimulate    = "/customers/cus_1/wallets/wal_1/simulate_deposit"
)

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

// depositParams returns params crediting amount of usdc.
func depositParams(amount string) wallets.SimulateDepositParams {
	return wallets.SimulateDepositParams{
		Amount:   shared.Amount{Decimal: decimal.RequireFromString(amount)},
		Currency: shared.CurrencyUSDC,
	}
}

func TestSimulateDeposit(t *testing.T) {
	service, server := newService(t, simulateRoutes())

	wallet, err := service.SimulateDeposit(t.Context(), "cus_1", "wal_1", depositParams("25.0"), "key-simulate")
	if err != nil {
		t.Fatalf("SimulateDeposit: %v", err)
	}
	got := onlyRequest(t, server)
	assertRoute(t, got, http.MethodPost, pathSimulate, "")
	assertIdempotencyKey(t, got, "key-simulate")
	assertBody(t, got.Body, `{"amount":"25.0","currency":"usdc"}`)

	if wallet.ID != "bridge_id_X8" {
		t.Errorf("ID = %q, want %q", wallet.ID, "bridge_id_X8")
	}
	usdc, ok := usdcBalance(wallet.Balances)
	if !ok {
		t.Fatal("no usdc balance, want one")
	}
	if want := decimal.RequireFromString("25.0"); !usdc.Equal(want) {
		t.Errorf("usdc balance = %s, want equal to %s", usdc.String(), want)
	}
	if want := fixtureBytes(t, simulateFixture); !bytes.Equal(wallet.RawJSON(), want) {
		t.Errorf("RawJSON() = %s, want the fixture bytes %s", wallet.RawJSON(), want)
	}
}

// usdcBalance returns the usdc entry of balances and whether there is one.
func usdcBalance(balances []wallets.Balance) (shared.Amount, bool) {
	for _, balance := range balances {
		if balance.Currency == shared.CurrencyUSDC {
			return balance.Balance, true
		}
	}
	return shared.Amount{}, false
}

func TestSimulateDepositKeepsScale(t *testing.T) {
	service, server := newService(t, simulateRoutes())

	if _, err := service.SimulateDeposit(t.Context(), "cus_1", "wal_1", depositParams("100.00"), "key-scale"); err != nil {
		t.Fatalf("SimulateDeposit: %v", err)
	}
	assertBody(t, onlyRequest(t, server).Body, `{"amount":"100.00","currency":"usdc"}`)
}

func TestSimulateDepositValidate(t *testing.T) {
	if err := depositParams("0.01").Validate(); err != nil {
		t.Errorf("Validate(0.01) = %v, want nil", err)
	}
	blankCurrency := depositParams("1.00")
	blankCurrency.Currency = " "
	cases := []struct {
		name       string
		customerID string
		walletID   string
		params     wallets.SimulateDepositParams
		field      string
	}{
		{name: "zero amount", customerID: "cus_1", walletID: "wal_1", params: depositParams("0"), field: "amount"},
		{name: "negative amount", customerID: "cus_1", walletID: "wal_1", params: depositParams("-1"), field: "amount"},
		{name: "blank currency", customerID: "cus_1", walletID: "wal_1", params: blankCurrency, field: "currency"},
		{name: "blank customer id", customerID: "", walletID: "wal_1", params: depositParams("1.00"), field: "customer_id"},
		{name: "customer id with slash", customerID: "a/b", walletID: "wal_1", params: depositParams("1.00"), field: "customer_id"},
		{name: "blank wallet id", customerID: "cus_1", walletID: "", params: depositParams("1.00"), field: "wallet_id"},
		{name: "wallet id with slash", customerID: "cus_1", walletID: "a/b", params: depositParams("1.00"), field: "wallet_id"},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			service, server := newService(t, map[string]fakeserver.Route{})

			wallet, err := service.SimulateDeposit(t.Context(), testCase.customerID, testCase.walletID, testCase.params, "key-refused")
			if wallet != nil {
				t.Errorf("wallet = %v, want nil", wallet)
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

	wallet, err := wallets.NewService(client).SimulateDeposit(t.Context(), "cus_1", "wal_1", depositParams("25.0"), "key-live")
	if wallet != nil {
		t.Errorf("wallet = %v, want nil", wallet)
	}
	if !errors.Is(err, shared.ErrSandboxOnly) {
		t.Errorf("err = %v, want shared.ErrSandboxOnly", err)
	}
	if calls.Load() != 0 {
		t.Errorf("HTTP calls = %d, want 0", calls.Load())
	}
}
