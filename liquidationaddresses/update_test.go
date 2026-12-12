package liquidationaddresses_test

import (
	"bytes"
	"encoding/json"
	"errors"
	"net/http"
	"reflect"
	"slices"
	"testing"

	"github.com/massigerardi/bridgexyz-sdk/internal/fakeserver"
	"github.com/massigerardi/bridgexyz-sdk/liquidationaddresses"
	"github.com/massigerardi/bridgexyz-sdk/shared"
)

const (
	routeUpdate = "PUT /customers/cus_1/liquidation_addresses/la_1"
	pathUpdate  = "/customers/cus_1/liquidation_addresses/la_1"
)

// updateRoutes serves the get fixture with the documented 200: the spec's
// update example is the same SuccessfulLiquidationAddressGetResponse value.
func updateRoutes() map[string]fakeserver.Route {
	return map[string]fakeserver.Route{routeUpdate: {Status: 200, Fixture: getFixture}}
}

// assertUpdate calls Update with params and fails unless it sends one PUT to
// pathUpdate with no query, no key and exactly body. It returns the decoded
// address.
func assertUpdate(t *testing.T, params liquidationaddresses.UpdateParams, body string) *liquidationaddresses.LiquidationAddress {
	t.Helper()
	service, server := newService(t, updateRoutes())

	address, err := service.Update(t.Context(), "cus_1", "la_1", params)
	if err != nil {
		t.Fatalf("Update: %v", err)
	}
	got := onlyRequest(t, server)
	assertRoute(t, got, http.MethodPut, pathUpdate, "")
	assertIdempotencyKey(t, got, "")
	assertBody(t, got.Body, body)
	return address
}

// fixtureUpdatedAddress holds the get.json fields TestUpdatePartial
// compares, read without the SDK's types.
type fixtureUpdatedAddress struct {
	ID                     string `json:"id"`
	DestinationPaymentRail string `json:"destination_payment_rail"`
	DestinationWireMessage string `json:"destination_wire_message"`
}

func TestUpdatePartial(t *testing.T) {
	params := liquidationaddresses.UpdateParams{
		CustomDeveloperFeePercent: newAmount("0.5"),
		DestinationACHReference:   shared.Some("REF1"),
	}
	address := assertUpdate(t, params, `{"custom_developer_fee_percent":"0.5","destination_ach_reference":"REF1"}`)

	fixture := fixtureBytes(t, getFixture)
	var want fixtureUpdatedAddress
	if err := json.Unmarshal(fixture, &want); err != nil {
		t.Fatalf("decode fixture: %v", err)
	}
	if address.ID != "la_123" || address.ID != want.ID {
		t.Errorf("ID = %q, want la_123 and %q", address.ID, want.ID)
	}
	if address.DestinationPaymentRail != shared.PaymentRailWire || string(address.DestinationPaymentRail) != want.DestinationPaymentRail {
		t.Errorf("DestinationPaymentRail = %q, want wire and %q", address.DestinationPaymentRail, want.DestinationPaymentRail)
	}
	if address.DestinationWireMessage == "" || address.DestinationWireMessage != want.DestinationWireMessage {
		t.Errorf("DestinationWireMessage = %q, want %q", address.DestinationWireMessage, want.DestinationWireMessage)
	}
	if !bytes.Equal(address.RawJSON(), fixture) {
		t.Errorf("RawJSON() = %s, want the fixture bytes %s", address.RawJSON(), fixture)
	}
}

func TestUpdateNullReset(t *testing.T) {
	swift := liquidationaddresses.SWIFTDetails{InstructedCurrency: "sgd", Purpose: "salary", CategoryPurposeCode: "SALA"}
	cases := []struct {
		name   string
		params liquidationaddresses.UpdateParams
		body   string
	}{
		{"null charge bearer and swift details", liquidationaddresses.UpdateParams{
			DestinationChargeBearer: shared.Null[shared.ChargeBearer](),
			DestinationSWIFTDetails: shared.Null[liquidationaddresses.SWIFTDetails](),
		}, `{"destination_charge_bearer":null,"destination_swift_details":null}`},
		{"empty swift details", liquidationaddresses.UpdateParams{
			DestinationSWIFTDetails: shared.Some(liquidationaddresses.SWIFTDetails{}),
		}, `{"destination_swift_details":{}}`},
		{"charge bearer and swift details values", liquidationaddresses.UpdateParams{
			DestinationChargeBearer: shared.Some(shared.ChargeBearerOUR),
			DestinationSWIFTDetails: shared.Some(swift),
		}, `{"destination_charge_bearer":"our","destination_swift_details":{"instructed_currency":"sgd","purpose":"salary","category_purpose_code":"SALA"}}`},
		{"null ach reference", liquidationaddresses.UpdateParams{DestinationACHReference: shared.Null[string]()}, `{"destination_ach_reference":null}`},
		{"null wire message", liquidationaddresses.UpdateParams{DestinationWireMessage: shared.Null[string]()}, `{"destination_wire_message":null}`},
		{"null sepa reference", liquidationaddresses.UpdateParams{DestinationSEPAReference: shared.Null[string]()}, `{"destination_sepa_reference":null}`},
		{"null spei reference", liquidationaddresses.UpdateParams{DestinationSPEIReference: shared.Null[string]()}, `{"destination_spei_reference":null}`},
		{"null swift reference", liquidationaddresses.UpdateParams{DestinationSWIFTReference: shared.Null[string]()}, `{"destination_swift_reference":null}`},
		{"null reference", liquidationaddresses.UpdateParams{DestinationReference: shared.Null[string]()}, `{"destination_reference":null}`},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			assertUpdate(t, testCase.params, testCase.body)
		})
	}
}

func TestUpdateDestinationAndReturnInstructions(t *testing.T) {
	params := liquidationaddresses.UpdateParams{
		ExternalAccountID:  "ea_2",
		Destination:        &liquidationaddresses.UpdateDestination{Currency: shared.CurrencyUSD, PaymentRail: shared.PaymentRailWire},
		ReturnInstructions: &liquidationaddresses.ReturnInstructions{Address: "0xdeadbeef", Memo: "m1"},
	}
	assertUpdate(t, params, `{"external_account_id":"ea_2","destination":{"currency":"usd","payment_rail":"wire"},`+
		`"return_instructions":{"address":"0xdeadbeef","memo":"m1"}}`)
}

func TestUpdateRefusals(t *testing.T) {
	fee := liquidationaddresses.UpdateParams{CustomDeveloperFeePercent: newAmount("0.5")}
	type refusal struct {
		name, customerID, liquidationAddressID string
		params                                 liquidationaddresses.UpdateParams
		field                                  string
	}
	cases := []refusal{
		{"empty params", "cus_1", "la_1", liquidationaddresses.UpdateParams{}, "params"},
		{"blank destination currency", "cus_1", "la_1",
			liquidationaddresses.UpdateParams{Destination: &liquidationaddresses.UpdateDestination{Currency: " ", PaymentRail: shared.PaymentRailWire}}, "destination.currency"},
		{"negative fee", "cus_1", "la_1", liquidationaddresses.UpdateParams{CustomDeveloperFeePercent: newAmount("-1")}, "custom_developer_fee_percent"},
		{"fee of 100", "cus_1", "la_1", liquidationaddresses.UpdateParams{CustomDeveloperFeePercent: newAmount("100")}, "custom_developer_fee_percent"},
		{"blank return instructions address", "cus_1", "la_1",
			liquidationaddresses.UpdateParams{ReturnInstructions: &liquidationaddresses.ReturnInstructions{Address: " ", Memo: "m1"}}, "return_instructions.address"},
	}
	badIDs := []struct{ name, id string }{{"blank", ""}, {"dot", "."}, {"dot dot", ".."}, {"slash", "a/b"}}
	for _, bad := range badIDs {
		cases = append(cases,
			refusal{bad.name + " customer id", bad.id, "la_1", fee, "customer_id"},
			refusal{bad.name + " liquidation address id", "cus_1", bad.id, fee, "liquidation_address_id"})
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			service, server := newService(t, map[string]fakeserver.Route{})

			address, err := service.Update(t.Context(), testCase.customerID, testCase.liquidationAddressID, testCase.params)
			if address != nil {
				t.Errorf("address = %v, want nil", address)
			}
			assertValidation(t, err, testCase.field)
			assertNoRequests(t, server)
		})
	}
	for _, value := range []string{"0", "99.99"} {
		t.Run("fee of "+value+" passes", func(t *testing.T) {
			assertUpdate(t, liquidationaddresses.UpdateParams{CustomDeveloperFeePercent: newAmount(value)},
				`{"custom_developer_fee_percent":"`+value+`"}`)
		})
	}
}

func TestUpdateAPIError(t *testing.T) {
	service, server := newService(t, map[string]fakeserver.Route{
		routeUpdate: {Status: 400, Fixture: "errors/400_invalid_parameters_key_string.json"},
	})

	address, err := service.Update(t.Context(), "cus_1", "la_1", liquidationaddresses.UpdateParams{DestinationReference: shared.Some("ref")})
	if address != nil {
		t.Errorf("address = %v, want nil", address)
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

// unchangedParams returns a fresh UpdateParams with an amount, return
// instructions and Nullable fields, so two calls build equal values that
// share no pointer.
func unchangedParams() liquidationaddresses.UpdateParams {
	return liquidationaddresses.UpdateParams{
		CustomDeveloperFeePercent: newAmount("0.5"),
		DestinationACHReference:   shared.Some("REF1"),
		DestinationSWIFTDetails:   shared.Null[liquidationaddresses.SWIFTDetails](),
		ReturnInstructions:        &liquidationaddresses.ReturnInstructions{Address: "0xdeadbeef", Memo: "m1"},
	}
}

func TestUpdateParamsUnchanged(t *testing.T) {
	service, _ := newService(t, updateRoutes())
	params := unchangedParams()
	// Both values parse the same literal, so their decimals share one
	// internal form and reflect.DeepEqual detects any change.
	before := unchangedParams()

	if _, err := service.Update(t.Context(), "cus_1", "la_1", params); err != nil {
		t.Fatalf("Update: %v", err)
	}
	if !reflect.DeepEqual(params, before) {
		t.Error("params changed by Update, want unchanged")
	}
}

func TestRedactUpdateParams(t *testing.T) {
	instructions := sentinelReturnInstructions()
	params := liquidationaddresses.UpdateParams{
		ExternalAccountID:         "EXTERNAL-ACCOUNT-SENTINEL",
		CustomDeveloperFeePercent: newAmount("11.111"),
		Destination:               &liquidationaddresses.UpdateDestination{Currency: shared.CurrencyUSD, PaymentRail: shared.PaymentRailWire},
		DestinationACHReference:   shared.Some("ACH-SENTINEL"),
		DestinationWireMessage:    shared.Some("WIRE-SENTINEL"),
		DestinationSEPAReference:  shared.Some("SEPA-SENTINEL"),
		DestinationSPEIReference:  shared.Some("SPEI-SENTINEL"),
		DestinationSWIFTReference: shared.Some("SWIFT-REFERENCE-SENTINEL"),
		DestinationChargeBearer:   shared.Some(shared.ChargeBearerOUR),
		DestinationSWIFTDetails:   shared.Some(*sentinelSWIFTDetails()),
		DestinationReference:      shared.Some("REFERENCE-SENTINEL"),
		ReturnInstructions:        &instructions,
	}
	sentinels := slices.Concat([]string{"EXTERNAL-ACCOUNT-SENTINEL", "WIRE-SENTINEL", "SEPA-SENTINEL", "ACH-SENTINEL",
		"SPEI-SENTINEL", "SWIFT-REFERENCE-SENTINEL", "REFERENCE-SENTINEL"}, swiftSentinels, returnSentinels, feeSentinels[:1])
	assertRedacted(t, params, &params, liquidationaddresses.UpdateParams{},
		struct {
			P liquidationaddresses.UpdateParams
		}{P: params}, sentinels...)
	assertConstantForm(t, params, params.LogValue(), "liquidationaddresses.UpdateParams{[REDACTED]}")
}
