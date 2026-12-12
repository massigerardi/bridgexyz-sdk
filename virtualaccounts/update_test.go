package virtualaccounts_test

import (
	"bytes"
	"net/http"
	"reflect"
	"sync"
	"testing"

	"github.com/massigerardi/bridgexyz-sdk/internal/fakeserver"
	"github.com/massigerardi/bridgexyz-sdk/shared"
	"github.com/massigerardi/bridgexyz-sdk/virtualaccounts"
)

const (
	routeUpdate = "PUT /customers/cus_1/virtual_accounts/va_1"
	pathUpdate  = "/customers/cus_1/virtual_accounts/va_1"
)

// updateRoutes serves the usd create fixture as the update response.
func updateRoutes() map[string]fakeserver.Route {
	return map[string]fakeserver.Route{routeUpdate: {Status: 200, Fixture: createUSDFixture}}
}

// assertUpdate calls Update with params and fails unless it sends one PUT to
// pathUpdate with no query, no key and exactly body, and returns the
// fixture's account.
func assertUpdate(t *testing.T, params virtualaccounts.UpdateParams, body string) {
	t.Helper()
	service, server := newService(t, updateRoutes())

	account, err := service.Update(t.Context(), "cus_1", "va_1", params)
	if err != nil {
		t.Fatalf("Update: %v", err)
	}
	got := onlyRequest(t, server)
	assertRoute(t, got, http.MethodPut, pathUpdate, "")
	assertIdempotencyKey(t, got, "")
	assertBody(t, got.Body, body)
	if account.ID != "bridge_id_X3" {
		t.Errorf("ID = %q, want %q", account.ID, "bridge_id_X3")
	}
	if want := fixtureBytes(t, createUSDFixture); !bytes.Equal(account.RawJSON(), want) {
		t.Errorf("RawJSON() = %s, want the fixture bytes %s", account.RawJSON(), want)
	}
}

func TestUpdateDeveloperFee(t *testing.T) {
	assertUpdate(t, virtualaccounts.UpdateParams{DeveloperFeePercent: newAmount("0.5")}, `{"developer_fee_percent":"0.5"}`)
}

func TestUpdateDestination(t *testing.T) {
	cases := []struct {
		name        string
		destination virtualaccounts.UpdateDestination
		body        string
	}{
		{"address", virtualaccounts.UpdateDestination{Currency: shared.CurrencyUSDC, PaymentRail: shared.PaymentRailBase, Address: "addr-1"},
			`{"destination":{"currency":"usdc","payment_rail":"base","address":"addr-1"}}`},
		{"bridge wallet only", virtualaccounts.UpdateDestination{BridgeWalletID: "wal_2"}, `{"destination":{"bridge_wallet_id":"wal_2"}}`},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			assertUpdate(t, virtualaccounts.UpdateParams{Destination: new(testCase.destination)}, testCase.body)
		})
	}
}

func TestUpdateFeeConfig(t *testing.T) {
	params := virtualaccounts.UpdateParams{FeeConfig: &virtualaccounts.FeeConfig{Default: &virtualaccounts.FeeParams{FeePercent: newAmount("0.5")}}}
	assertUpdate(t, params, `{"fee_config":{"source":{"default":{"fee_percent":"0.5"}}}}`)
}

func TestUpdateRefusals(t *testing.T) {
	fee := virtualaccounts.UpdateParams{DeveloperFeePercent: newAmount("0.5")}
	cases := []struct {
		name, customerID, virtualAccountID string
		params                             virtualaccounts.UpdateParams
		field                              string
	}{
		{"empty params", "cus_1", "va_1", virtualaccounts.UpdateParams{}, "params"},
		{"empty destination", "cus_1", "va_1", virtualaccounts.UpdateParams{Destination: &virtualaccounts.UpdateDestination{}}, "destination"},
		{"address and bridge wallet", "cus_1", "va_1",
			virtualaccounts.UpdateParams{Destination: &virtualaccounts.UpdateDestination{Address: "addr-1", BridgeWalletID: "wal_2"}}, "destination"},
		{"negative fee", "cus_1", "va_1", virtualaccounts.UpdateParams{DeveloperFeePercent: newAmount("-1")}, "developer_fee_percent"},
		{"fee of 100", "cus_1", "va_1", virtualaccounts.UpdateParams{DeveloperFeePercent: newAmount("100")}, "developer_fee_percent"},
		{"fee and fee config", "cus_1", "va_1", virtualaccounts.UpdateParams{
			DeveloperFeePercent: newAmount("0.5"),
			FeeConfig:           &virtualaccounts.FeeConfig{Default: &virtualaccounts.FeeParams{FeePercent: newAmount("0.5")}},
		}, "fee_config"},
		{"empty fee config", "cus_1", "va_1", virtualaccounts.UpdateParams{FeeConfig: &virtualaccounts.FeeConfig{}}, "fee_config"},
		{"blank customer", "", "va_1", fee, "customer_id"},
		{"slash customer", "a/b", "va_1", fee, "customer_id"},
		{"blank virtual account", "cus_1", "", fee, "virtual_account_id"},
		{"slash virtual account", "cus_1", "a/b", fee, "virtual_account_id"},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			service, server := newService(t, map[string]fakeserver.Route{})

			account, err := service.Update(t.Context(), testCase.customerID, testCase.virtualAccountID, testCase.params)
			if account != nil {
				t.Errorf("account = %v, want nil", account)
			}
			assertValidation(t, err, testCase.field)
			assertNoRequests(t, server)
		})
	}
	for _, value := range []string{"0", "99.99"} {
		t.Run("fee of "+value+" passes", func(t *testing.T) {
			assertUpdate(t, virtualaccounts.UpdateParams{DeveloperFeePercent: newAmount(value)}, `{"developer_fee_percent":"`+value+`"}`)
		})
	}
}

// repeatableParams returns a fresh UpdateParams with a destination and a
// developer fee, so two calls build equal values that share no pointer.
func repeatableParams() virtualaccounts.UpdateParams {
	return virtualaccounts.UpdateParams{
		Destination:         &virtualaccounts.UpdateDestination{Currency: shared.CurrencyUSDC, PaymentRail: shared.PaymentRailBase, Address: "addr-1"},
		DeveloperFeePercent: newAmount("0.5"),
	}
}

func TestUpdateRepeatable(t *testing.T) {
	service, server := newService(t, updateRoutes())
	params := repeatableParams()
	// Both values parse the same literal, so their decimals share one
	// internal form and reflect.DeepEqual detects any change.
	before := repeatableParams()

	for range 2 {
		if _, err := service.Update(t.Context(), "cus_1", "va_1", params); err != nil {
			t.Fatalf("Update: %v", err)
		}
	}
	recorded := server.Recorded()
	if len(recorded) != 2 {
		t.Fatalf("recorded %d requests, want 2", len(recorded))
	}
	for _, got := range recorded {
		assertRoute(t, got, http.MethodPut, pathUpdate, "")
		assertIdempotencyKey(t, got, "")
	}
	if !bytes.Equal(recorded[0].Body, recorded[1].Body) {
		t.Errorf("bodies differ: %s and %s", recorded[0].Body, recorded[1].Body)
	}
	if !reflect.DeepEqual(params, before) {
		t.Error("params changed by Update, want unchanged")
	}
}

func TestUpdateConcurrent(t *testing.T) {
	const callers = 8
	service, server := newService(t, updateRoutes())
	params := repeatableParams()

	errs := make([]error, callers)
	var group sync.WaitGroup
	for index := range callers {
		group.Go(func() {
			_, errs[index] = service.Update(t.Context(), "cus_1", "va_1", params)
		})
	}
	group.Wait()
	for index, err := range errs {
		if err != nil {
			t.Errorf("caller %d: Update: %v", index, err)
		}
	}
	if recorded := len(server.Recorded()); recorded != callers {
		t.Errorf("recorded %d requests, want %d", recorded, callers)
	}
}

func TestRedactUpdateParams(t *testing.T) {
	destination := virtualaccounts.UpdateDestination{
		Currency: shared.CurrencyUSDC, PaymentRail: shared.PaymentRailBase,
		Address: "ADDRESS-SENTINEL", BlockchainMemo: "MEMO-SENTINEL",
	}
	t.Run("UpdateParams", func(t *testing.T) {
		params := virtualaccounts.UpdateParams{Destination: new(destination)}
		assertRedacted(t, params, &params, virtualaccounts.UpdateParams{},
			struct{ P virtualaccounts.UpdateParams }{P: params}, destinationSentinels...)
		assertConstantForm(t, params, params.LogValue(), "virtualaccounts.UpdateParams{[REDACTED]}")
	})
	t.Run("UpdateDestination", func(t *testing.T) {
		assertRedacted(t, destination, &destination, virtualaccounts.UpdateDestination{},
			struct {
				D virtualaccounts.UpdateDestination
			}{D: destination}, destinationSentinels...)
		assertConstantForm(t, destination, destination.LogValue(), "virtualaccounts.UpdateDestination{[REDACTED]}")
	})
}
