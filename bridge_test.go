package bridge

import (
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/shopspring/decimal"

	"github.com/massigerardi/bridgexyz-sdk/shared"
)

// roundTripFunc lets a plain function serve as the http.RoundTripper of an
// injected client, so tests never open a socket.
type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(request *http.Request) (*http.Response, error) {
	return f(request)
}

func TestExchangeRatesGet_EndToEnd(t *testing.T) {
	const apiKey = "sk-test-tracer"
	// Sandbox capture from Blinx (s00-exchange-rates.json), typed by hand.
	const body = `{"midmarket_rate":"20.00025","buy_rate":"20.100251","sell_rate":"19.900249","updated_at":"2026-10-27T05:41:54.805Z"}`

	calls := 0
	var recorded *http.Request
	double := roundTripFunc(func(request *http.Request) (*http.Response, error) {
		calls++
		recorded = request
		return &http.Response{
			StatusCode: http.StatusOK,
			Header:     http.Header{"Content-Type": {"application/json"}},
			Body:       io.NopCloser(strings.NewReader(body)),
			Request:    request,
		}, nil
	})

	client, err := New(apiKey, WithSandbox(), WithHTTPClient(&http.Client{Transport: double}))
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	rate, err := client.ExchangeRates.Get(t.Context(), shared.CurrencyUSD, shared.CurrencyMXN)
	if err != nil {
		t.Fatalf("ExchangeRates.Get: %v", err)
	}

	if calls != 1 {
		t.Fatalf("calls = %d, want 1", calls)
	}
	if recorded.Method != http.MethodGet {
		t.Errorf("method = %s, want GET", recorded.Method)
	}
	if got, want := recorded.URL.String(), "https://api.sandbox.bridge.xyz/v0/exchange_rates?from=usd&to=mxn"; got != want {
		t.Errorf("URL = %s, want %s", got, want)
	}
	if recorded.Header.Get("Api-Key") != apiKey {
		t.Error("Api-Key header does not carry the API key")
	}
	for _, name := range []string{"Accept", "Content-Type"} {
		if got := recorded.Header.Get(name); got != "application/json" {
			t.Errorf("%s = %q, want application/json", name, got)
		}
	}
	if got := recorded.Header.Get("User-Agent"); !strings.HasPrefix(got, "bridge-sdk-go/") {
		t.Errorf("User-Agent = %q, want prefix bridge-sdk-go/", got)
	}
	if _, ok := recorded.Header["Idempotency-Key"]; ok {
		t.Error("GET carries an Idempotency-Key header")
	}

	if !rate.MidmarketRate.Equal(decimal.RequireFromString("20.00025")) {
		t.Errorf("MidmarketRate = %s, want 20.00025", rate.MidmarketRate)
	}
	if !rate.BuyRate.Equal(decimal.RequireFromString("20.100251")) {
		t.Errorf("BuyRate = %s, want 20.100251", rate.BuyRate)
	}
	if !rate.SellRate.Equal(decimal.RequireFromString("19.900249")) {
		t.Errorf("SellRate = %s, want 19.900249", rate.SellRate)
	}
}

func TestExchangeRatesGet_NotFound(t *testing.T) {
	const message = "Exchange rate not found"
	double := roundTripFunc(func(request *http.Request) (*http.Response, error) {
		return &http.Response{
			StatusCode: http.StatusNotFound,
			Header:     http.Header{"Content-Type": {"application/json"}, "X-Request-Id": {"req_404"}},
			Body:       io.NopCloser(strings.NewReader(`{"code":"not_found","message":"` + message + `"}`)),
			Request:    request,
		}, nil
	})

	client, err := New("sk-test-tracer", WithSandbox(), WithHTTPClient(&http.Client{Transport: double}))
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	_, err = client.ExchangeRates.Get(t.Context(), shared.CurrencyUSD, shared.CurrencyMXN)
	if !shared.IsNotFound(err) {
		t.Fatalf("IsNotFound(%v) = false, want true", err)
	}
	apiErr, ok := errors.AsType[*shared.APIError](err)
	if !ok {
		t.Fatalf("error %v is not *shared.APIError", err)
	}
	if apiErr.StatusCode != http.StatusNotFound || apiErr.Code != "not_found" || apiErr.RequestID != "req_404" {
		t.Errorf("APIError = %#v, want 404 not_found req_404", apiErr)
	}
	if apiErr.Method != http.MethodGet || apiErr.Path != "/exchange_rates" {
		t.Errorf("request = %s %s, want GET /exchange_rates", apiErr.Method, apiErr.Path)
	}
	if strings.Contains(err.Error(), message) {
		t.Errorf("Error() = %q contains Bridge's message", err.Error())
	}
}
