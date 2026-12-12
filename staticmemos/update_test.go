package staticmemos_test

import (
	"errors"
	"net/http"
	"reflect"
	"testing"

	"github.com/massigerardi/bridgexyz-sdk/internal/fakeserver"
	"github.com/massigerardi/bridgexyz-sdk/shared"
	"github.com/massigerardi/bridgexyz-sdk/staticmemos"
)

const (
	routeUpdate = "PUT /customers/cus_1/static_memos/sm_1"
	pathUpdate  = "/customers/cus_1/static_memos/sm_1"
)

// updateRoutes serves the create fixture with the documented 200: the PUT
// has no example and answers the same StaticMemoResponse.
func updateRoutes() map[string]fakeserver.Route {
	return map[string]fakeserver.Route{routeUpdate: {Status: 200, Fixture: createFixture}}
}

// assertUpdate calls Update with params and fails unless it sends one PUT to
// pathUpdate with no query, no key and exactly body, and decodes the fixture.
func assertUpdate(t *testing.T, params staticmemos.UpdateParams, body string) {
	t.Helper()
	service, server := newService(t, updateRoutes())

	memo, err := service.Update(t.Context(), "cus_1", "sm_1", params)
	if err != nil {
		t.Fatalf("Update: %v", err)
	}
	got := onlyRequest(t, server)
	assertRoute(t, got, http.MethodPut, pathUpdate, "")
	assertIdempotencyKey(t, got, "")
	assertBody(t, got.Body, body)
	assertDecodedFixture(t, memo)
}

func TestUpdate(t *testing.T) {
	fullDestination := &staticmemos.UpdateDestination{Currency: shared.CurrencyUSDC, PaymentRail: shared.PaymentRailPolygon, Address: "0xdeadbeef"}
	cases := []struct {
		name   string
		params staticmemos.UpdateParams
		body   string
	}{
		{"fee only", staticmemos.UpdateParams{DeveloperFeePercent: newAmount("0.5")}, `{"developer_fee_percent":"0.5"}`},
		{"fee keeps its scale", staticmemos.UpdateParams{DeveloperFeePercent: newAmount("1.50")}, `{"developer_fee_percent":"1.50"}`},
		{"fee of 0", staticmemos.UpdateParams{DeveloperFeePercent: newAmount("0")}, `{"developer_fee_percent":"0"}`},
		{"fee of 99.99", staticmemos.UpdateParams{DeveloperFeePercent: newAmount("99.99")}, `{"developer_fee_percent":"99.99"}`},
		{"destination only", staticmemos.UpdateParams{Destination: fullDestination},
			`{"destination":{"currency":"usdc","payment_rail":"polygon","address":"0xdeadbeef"}}`},
		{"destination address only", staticmemos.UpdateParams{Destination: &staticmemos.UpdateDestination{Address: "0xdeadbeef"}},
			`{"destination":{"address":"0xdeadbeef"}}`},
		{"unknown currency and rail", staticmemos.UpdateParams{Destination: &staticmemos.UpdateDestination{Currency: "zzz", PaymentRail: "new_chain"}},
			`{"destination":{"currency":"zzz","payment_rail":"new_chain"}}`},
		{"destination and fee", staticmemos.UpdateParams{Destination: fullDestination, DeveloperFeePercent: newAmount("0.5")},
			`{"destination":{"currency":"usdc","payment_rail":"polygon","address":"0xdeadbeef"},"developer_fee_percent":"0.5"}`},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			assertUpdate(t, testCase.params, testCase.body)
		})
	}
}

func TestUpdateRefusals(t *testing.T) {
	fee := staticmemos.UpdateParams{DeveloperFeePercent: newAmount("0.5")}
	type refusal struct {
		name, customerID, staticMemoID string
		params                         staticmemos.UpdateParams
		field                          string
	}
	cases := []refusal{
		{"empty params", "cus_1", "sm_1", staticmemos.UpdateParams{}, "params"},
		{"empty destination", "cus_1", "sm_1", staticmemos.UpdateParams{Destination: &staticmemos.UpdateDestination{}}, "destination"},
		{"blank destination", "cus_1", "sm_1",
			staticmemos.UpdateParams{Destination: &staticmemos.UpdateDestination{Currency: " ", PaymentRail: "\t", Address: " "}}, "destination"},
		{"negative fee", "cus_1", "sm_1", staticmemos.UpdateParams{DeveloperFeePercent: newAmount("-1")}, "developer_fee_percent"},
		{"fee of 100", "cus_1", "sm_1", staticmemos.UpdateParams{DeveloperFeePercent: newAmount("100")}, "developer_fee_percent"},
	}
	badIDs := []struct{ name, id string }{{"blank", ""}, {"dot", "."}, {"dot dot", ".."}, {"slash", "a/b"}}
	for _, bad := range badIDs {
		cases = append(cases,
			refusal{bad.name + " customer id", bad.id, "sm_1", fee, "customer_id"},
			refusal{bad.name + " static memo id", "cus_1", bad.id, fee, "static_memo_id"})
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			service, server := newService(t, map[string]fakeserver.Route{})

			memo, err := service.Update(t.Context(), testCase.customerID, testCase.staticMemoID, testCase.params)
			if memo != nil {
				t.Errorf("memo = %v, want nil", memo)
			}
			assertValidation(t, err, testCase.field)
			assertNoRequests(t, server)
		})
	}
}

func TestUpdateAPIError(t *testing.T) {
	service, server := newService(t, map[string]fakeserver.Route{
		routeUpdate: {Status: 400, Fixture: "errors/400_invalid_parameters_key_string.json"},
	})

	memo, err := service.Update(t.Context(), "cus_1", "sm_1", staticmemos.UpdateParams{DeveloperFeePercent: newAmount("0.5")})
	if memo != nil {
		t.Errorf("memo = %v, want nil", memo)
	}
	apiError, ok := errors.AsType[*shared.APIError](err)
	if !ok {
		t.Fatalf("err = %v, want *shared.APIError", err)
	}
	if apiError.StatusCode != http.StatusBadRequest {
		t.Errorf("StatusCode = %d, want 400", apiError.StatusCode)
	}
	assertRoute(t, onlyRequest(t, server), http.MethodPut, pathUpdate, "")
}

// unchangedParams returns a fresh UpdateParams with a destination and a fee,
// so two calls build equal values that share no pointer.
func unchangedParams() staticmemos.UpdateParams {
	return staticmemos.UpdateParams{
		Destination:         &staticmemos.UpdateDestination{Currency: shared.CurrencyUSDC, PaymentRail: shared.PaymentRailPolygon, Address: "0xdeadbeef"},
		DeveloperFeePercent: newAmount("0.5"),
	}
}

func TestUpdateParamsUnchanged(t *testing.T) {
	service, _ := newService(t, updateRoutes())
	params := unchangedParams()
	// Both values parse the same literal, so their decimals share one
	// internal form and reflect.DeepEqual detects any change.
	before := unchangedParams()

	if _, err := service.Update(t.Context(), "cus_1", "sm_1", params); err != nil {
		t.Fatalf("Update: %v", err)
	}
	if !reflect.DeepEqual(params, before) {
		t.Error("params changed by Update, want unchanged")
	}
}

func TestRedactUpdateParams(t *testing.T) {
	t.Run("UpdateParams", func(t *testing.T) {
		params := staticmemos.UpdateParams{
			Destination:         &staticmemos.UpdateDestination{Currency: shared.CurrencyUSDC, PaymentRail: shared.PaymentRailBase, Address: "ADDRESS-SENTINEL"},
			DeveloperFeePercent: newAmount(feeSentinel),
		}
		assertRedacted(t, params, &params, staticmemos.UpdateParams{},
			struct{ P staticmemos.UpdateParams }{P: params}, "ADDRESS-SENTINEL", feeSentinel)
		assertConstantForm(t, params, params.LogValue(), "staticmemos.UpdateParams{[REDACTED]}")
	})
	t.Run("UpdateDestination", func(t *testing.T) {
		destination := staticmemos.UpdateDestination{Currency: shared.CurrencyUSDC, PaymentRail: shared.PaymentRailBase, Address: "ADDRESS-SENTINEL"}
		assertRedacted(t, destination, &destination, staticmemos.UpdateDestination{},
			struct{ D staticmemos.UpdateDestination }{D: destination}, "ADDRESS-SENTINEL")
		assertConstantForm(t, destination, destination.LogValue(), "staticmemos.UpdateDestination{[REDACTED]}")
	})
}
