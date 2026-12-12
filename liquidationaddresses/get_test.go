package liquidationaddresses_test

import (
	"bytes"
	"net/http"
	"slices"
	"testing"

	"github.com/massigerardi/bridgexyz-sdk/internal/fakeserver"
	"github.com/massigerardi/bridgexyz-sdk/liquidationaddresses"
	"github.com/massigerardi/bridgexyz-sdk/shared"
)

const (
	getFixture             = "spec/liquidationaddresses/get.json"
	getUnknownStateFixture = "spec/liquidationaddresses/get_unknown_state.json"
	routeGet               = "GET /customers/cus_1/liquidation_addresses/la_1"
)

func TestGet(t *testing.T) {
	service, server := newService(t, map[string]fakeserver.Route{routeGet: {Status: 200, Fixture: getFixture}})

	address, err := service.Get(t.Context(), "cus_1", "la_1")
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	got := onlyRequest(t, server)
	assertRoute(t, got, http.MethodGet, "/customers/cus_1/liquidation_addresses/la_1", "")
	assertIdempotencyKey(t, got, "")
	assertJSONBody(t, got.Body, "")

	if address.ID != "la_123" || address.CustomerID != "cust_123" || address.ExternalAccountID != "ext_123" {
		t.Errorf("ID, CustomerID, ExternalAccountID = %q, %q, %q, want la_123, cust_123, ext_123", address.ID, address.CustomerID, address.ExternalAccountID)
	}
	if address.Chain != shared.ChainEthereum || address.Currency != shared.CurrencyUSDC {
		t.Errorf("Chain, Currency = %q, %q, want ethereum, usdc", address.Chain, address.Currency)
	}
	if address.DestinationPaymentRail != shared.PaymentRailWire || address.DestinationCurrency != shared.CurrencyUSD {
		t.Errorf("DestinationPaymentRail, DestinationCurrency = %q, %q, want wire, usd", address.DestinationPaymentRail, address.DestinationCurrency)
	}
	if address.DestinationWireMessage != "a wire message" {
		t.Errorf("DestinationWireMessage = %q, want %q", address.DestinationWireMessage, "a wire message")
	}
	if len(address.SupportedCurrencies) != 1 || !slices.Equal(address.SupportedCurrencies[shared.ChainEthereum], []shared.Currency{shared.CurrencyUSDC}) {
		t.Errorf("SupportedCurrencies = %v, want {ethereum: [usdc]}", address.SupportedCurrencies)
	}
	if address.State != liquidationaddresses.StateActive || !address.State.IsKnown() {
		t.Errorf("State = %q (IsKnown %v), want %q and known", address.State, address.State.IsKnown(), liquidationaddresses.StateActive)
	}
	if want := fixtureBytes(t, getFixture); !bytes.Equal(address.RawJSON(), want) {
		t.Errorf("RawJSON() = %s, want the fixture bytes %s", address.RawJSON(), want)
	}
}

func TestGetUnknownState(t *testing.T) {
	service, _ := newService(t, map[string]fakeserver.Route{routeGet: {Status: 200, Fixture: getUnknownStateFixture}})

	address, err := service.Get(t.Context(), "cus_1", "la_1")
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	if address.State != "sdk_unnamed_state" || address.State.IsKnown() {
		t.Errorf("State = %q (IsKnown %v), want %q and unknown", address.State, address.State.IsKnown(), "sdk_unnamed_state")
	}
}

func TestGetRefusesBadIDs(t *testing.T) {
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

				address, err := service.Get(t.Context(), testCase.customerID, testCase.liquidationAddressID)
				if address != nil {
					t.Errorf("address = %v, want nil", address)
				}
				assertValidation(t, err, testCase.field)
				assertNoRequests(t, server)
			})
		}
	}
}
