package liquidationaddresses_test

import (
	"bytes"
	"encoding/json"
	"errors"
	"net/http"
	"testing"

	"github.com/massigerardi/bridgexyz-sdk/internal/fakeserver"
	"github.com/massigerardi/bridgexyz-sdk/liquidationaddresses"
	"github.com/massigerardi/bridgexyz-sdk/shared"
)

const (
	getBalancesFixture = "spec/liquidationaddresses/get_balances.json"
	routeGetBalances   = "GET /customers/cus_1/liquidation_addresses/la_1/balances"
)

// fixtureBalances holds the fixture's balances as the strings Bridge sent.
type fixtureBalances struct {
	ActiveBalance  string `json:"active_balance"`
	PendingBalance string `json:"pending_balance"`
}

func TestGetBalances(t *testing.T) {
	service, server := newService(t, map[string]fakeserver.Route{routeGetBalances: {Status: 200, Fixture: getBalancesFixture}})

	balance, err := service.GetBalances(t.Context(), "cus_1", "la_1")
	if err != nil {
		t.Fatalf("GetBalances: %v", err)
	}
	got := onlyRequest(t, server)
	assertRoute(t, got, http.MethodGet, "/customers/cus_1/liquidation_addresses/la_1/balances", "")
	assertIdempotencyKey(t, got, "")
	assertJSONBody(t, got.Body, "")

	fixture := fixtureBytes(t, getBalancesFixture)
	var want fixtureBalances
	if err := json.Unmarshal(fixture, &want); err != nil {
		t.Fatalf("decode fixture: %v", err)
	}
	assertAmount(t, "ActiveBalance", &balance.ActiveBalance, want.ActiveBalance)
	assertAmount(t, "PendingBalance", &balance.PendingBalance, want.PendingBalance)
	if !bytes.Equal(balance.RawJSON(), fixture) {
		t.Errorf("RawJSON() = %s, want the fixture bytes %s", balance.RawJSON(), fixture)
	}
}

func TestGetBalancesRefusesBadIDs(t *testing.T) {
	badIDs := []struct{ name, id string }{
		{"blank", ""},
		{"dot dot", ".."},
		{"slash", "a/b"},
		{"encoded slash", "a%2Fb"},
	}
	for _, badID := range badIDs {
		cases := []struct {
			name, customerID, liquidationAddressID, field string
		}{
			{"customer " + badID.name, badID.id, "la_1", "customer_id"},
			{"liquidation address " + badID.name, "cus_1", badID.id, "liquidation_address_id"},
		}
		for _, testCase := range cases {
			t.Run(testCase.name, func(t *testing.T) {
				service, server := newService(t, map[string]fakeserver.Route{})

				balance, err := service.GetBalances(t.Context(), testCase.customerID, testCase.liquidationAddressID)
				if balance != nil {
					t.Errorf("balance = %v, want nil", balance)
				}
				assertValidation(t, err, testCase.field)
				assertNoRequests(t, server)
			})
		}
	}
}

func TestGetBalancesAPIError(t *testing.T) {
	service, server := newService(t, map[string]fakeserver.Route{
		routeGetBalances: {Status: 401, Fixture: "errors/401_not_allowed.json"},
	})

	balance, err := service.GetBalances(t.Context(), "cus_1", "la_1")
	if balance != nil {
		t.Errorf("balance = %v, want nil", balance)
	}
	apiError, ok := errors.AsType[*shared.APIError](err)
	if !ok {
		t.Fatalf("err = %v, want *shared.APIError", err)
	}
	if apiError.StatusCode != http.StatusUnauthorized || apiError.Code != "not_allowed" {
		t.Errorf("StatusCode, Code = %d, %q, want 401, not_allowed", apiError.StatusCode, apiError.Code)
	}
	assertRoute(t, onlyRequest(t, server), http.MethodGet, "/customers/cus_1/liquidation_addresses/la_1/balances", "")
}

func TestRedactBalance(t *testing.T) {
	sentinels := []string{"13579.2468", "97531.8642"}
	body := []byte(`{"active_balance":"13579.2468","pending_balance":"97531.8642"}`)
	var balance liquidationaddresses.Balance
	if err := json.Unmarshal(body, &balance); err != nil {
		t.Fatalf("decode balance: %v", err)
	}
	if !shared.AttachRawJSON(&balance, body) {
		t.Fatal("AttachRawJSON(&balance) = false, want true")
	}
	nested := struct {
		B liquidationaddresses.Balance
	}{B: balance}
	assertRedacted(t, balance, &balance, liquidationaddresses.Balance{}, nested, sentinels...)
	assertConstantForm(t, balance, balance.LogValue(), "liquidationaddresses.Balance{[REDACTED]}")
}
