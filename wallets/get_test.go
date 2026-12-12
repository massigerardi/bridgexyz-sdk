package wallets_test

import (
	"bytes"
	"encoding/json"
	"testing"

	"github.com/shopspring/decimal"

	"github.com/massigerardi/bridgexyz-sdk/internal/fakeserver"
	"github.com/massigerardi/bridgexyz-sdk/shared"
	"github.com/massigerardi/bridgexyz-sdk/wallets"
)

const (
	getByIDFixture = "spec/wallets/get.json"
	routeGet       = "GET /customers/cus_1/wallets/wal_1"
	routeGetByID   = "GET /wallets/wal_1"
)

func TestGet(t *testing.T) {
	service, server := newService(t, map[string]fakeserver.Route{routeGet: {Status: 200, Fixture: simulateFixture}})

	wallet, err := service.Get(t.Context(), "cus_1", "wal_1")
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	got := onlyRequest(t, server)
	assertRoute(t, got, "GET", "/customers/cus_1/wallets/wal_1", "")
	assertIdempotencyKey(t, got, "")
	assertJSONBody(t, got.Body, "")

	if wallet.ID != "bridge_id_X8" {
		t.Errorf("ID = %q, want %q", wallet.ID, "bridge_id_X8")
	}
	if wallet.CustomerID != "bridge_customer_id_X7" {
		t.Errorf("CustomerID = %q, want %q", wallet.CustomerID, "bridge_customer_id_X7")
	}
	if wallet.Chain != shared.ChainEthereum {
		t.Errorf("Chain = %q, want %q", wallet.Chain, shared.ChainEthereum)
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

func TestGetByID(t *testing.T) {
	service, server := newService(t, map[string]fakeserver.Route{routeGetByID: {Status: 200, Fixture: getByIDFixture}})

	wallet, err := service.GetByID(t.Context(), "wal_1")
	if err != nil {
		t.Fatalf("GetByID: %v", err)
	}
	got := onlyRequest(t, server)
	assertRoute(t, got, "GET", "/wallets/wal_1", "")
	assertIdempotencyKey(t, got, "")
	assertJSONBody(t, got.Body, "")

	if wallet.ID != "bw_123" {
		t.Errorf("ID = %q, want %q", wallet.ID, "bw_123")
	}
	if wallet.Chain != shared.ChainSolana {
		t.Errorf("Chain = %q, want %q", wallet.Chain, shared.ChainSolana)
	}
	if len(wallet.Balances) != 1 {
		t.Fatalf("len(Balances) = %d, want 1", len(wallet.Balances))
	}
	balance := wallet.Balances[0]
	if balance.Currency != shared.CurrencyUSDB {
		t.Errorf("Currency = %q, want %q", balance.Currency, shared.CurrencyUSDB)
	}
	if want := decimal.RequireFromString("100.25"); !balance.Balance.Equal(want) {
		t.Errorf("balance = %s, want equal to %s", balance.Balance.String(), want)
	}
	if got := balance.Balance.String(); got != "100.25" {
		t.Errorf("balance String() = %q, want %q", got, "100.25")
	}
}

func TestDecodeBalancesPrecision(t *testing.T) {
	t.Run("zero", func(t *testing.T) {
		var wallet wallets.Wallet
		if err := json.Unmarshal([]byte(`{"id":"wal_1","balances":[{"balance":"0","currency":"usdc"}]}`), &wallet); err != nil {
			t.Fatalf("Unmarshal: %v", err)
		}
		if len(wallet.Balances) != 1 {
			t.Fatalf("len(Balances) = %d, want 1", len(wallet.Balances))
		}
		if !wallet.Balances[0].Balance.Equal(decimal.Zero) {
			t.Errorf("balance = %s, want equal to 0", wallet.Balances[0].Balance.String())
		}
	})
	t.Run("empty list", func(t *testing.T) {
		var wallet wallets.Wallet
		if err := json.Unmarshal([]byte(`{"id":"wal_1","balances":[]}`), &wallet); err != nil {
			t.Fatalf("Unmarshal: %v", err)
		}
		if len(wallet.Balances) != 0 {
			t.Errorf("len(Balances) = %d, want 0", len(wallet.Balances))
		}
	})
	t.Run("18 decimals", func(t *testing.T) {
		var wallet wallets.Wallet
		if err := json.Unmarshal([]byte(`{"id":"wal_1","balances":[{"balance":"0.123456789012345678","currency":"usdc"}]}`), &wallet); err != nil {
			t.Fatalf("Unmarshal: %v", err)
		}
		if len(wallet.Balances) != 1 {
			t.Fatalf("len(Balances) = %d, want 1", len(wallet.Balances))
		}
		if got := wallet.Balances[0].Balance.String(); got != "0.123456789012345678" {
			t.Errorf("balance String() = %q, want %q", got, "0.123456789012345678")
		}
	})
}

func TestGetRefusesBadIDs(t *testing.T) {
	badIDs := map[string]string{"blank": "", "slash": "a/b"}
	for name, badID := range badIDs {
		t.Run("customer "+name, func(t *testing.T) {
			service, server := newService(t, map[string]fakeserver.Route{})
			_, err := service.Get(t.Context(), badID, "wal_1")
			assertValidation(t, err, "customer_id")
			assertNoRequests(t, server)
		})
		t.Run("wallet "+name, func(t *testing.T) {
			service, server := newService(t, map[string]fakeserver.Route{})
			_, err := service.Get(t.Context(), "cus_1", badID)
			assertValidation(t, err, "wallet_id")
			assertNoRequests(t, server)
		})
		t.Run("by id "+name, func(t *testing.T) {
			service, server := newService(t, map[string]fakeserver.Route{})
			_, err := service.GetByID(t.Context(), badID)
			assertValidation(t, err, "wallet_id")
			assertNoRequests(t, server)
		})
	}
}
