package bridge

import (
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/massigerardi/bridgexyz-sdk/internal/sandboxtest"
	"github.com/massigerardi/bridgexyz-sdk/shared"
)

// TestSandboxExchangeRatesGet is the foundations gate: one read-only call
// through the full transport path against the real Bridge sandbox.
func TestSandboxExchangeRatesGet(t *testing.T) {
	key := sandboxtest.APIKey(t)
	client, err := New(key, WithSandbox())
	if err != nil {
		t.Fatalf("New: %v", err)
	}

	rate, err := client.ExchangeRates.Get(t.Context(), shared.CurrencyUSD, shared.CurrencyMXN)
	if err != nil {
		t.Fatalf("ExchangeRates.Get: %v", err)
	}
	if !rate.MidmarketRate.IsPositive() || !rate.BuyRate.IsPositive() || !rate.SellRate.IsPositive() {
		t.Error("rates are not all positive")
	}
	if rate.UpdatedAt.IsZero() {
		t.Error("UpdatedAt is zero")
	}
	if rate.UpdatedAt.After(time.Now().Add(time.Hour)) {
		t.Error("UpdatedAt is more than 1 hour in the future")
	}
	if !strings.Contains(string(rate.RawJSON()), `"midmarket_rate"`) {
		t.Error(`RawJSON() does not contain "midmarket_rate"`)
	}
	t.Log("sandbox: GET /exchange_rates usd/mxn returned 200")
}

// TestSandboxUnauthorized proves the error envelope against the real Bridge
// sandbox with a key it rejects.
func TestSandboxUnauthorized(t *testing.T) {
	sandboxtest.APIKey(t)
	client, err := New("sk-test-invalid-sdk", WithSandbox())
	if err != nil {
		t.Fatalf("New: %v", err)
	}

	_, err = client.ExchangeRates.Get(t.Context(), shared.CurrencyUSD, shared.CurrencyMXN)
	if !shared.IsUnauthorized(err) {
		t.Fatalf("IsUnauthorized(%v) = false, want true", err)
	}
	apiError, ok := errors.AsType[*shared.APIError](err)
	if !ok {
		t.Fatalf("err = %v, want *shared.APIError", err)
	}
	if apiError.Code != "not_allowed" {
		t.Errorf("Code = %q, want not_allowed", apiError.Code)
	}
	if apiError.RequestID == "" {
		t.Error("RequestID is empty")
	}
	t.Logf("sandbox: GET /exchange_rates with an invalid key returned %d", apiError.StatusCode)
}
