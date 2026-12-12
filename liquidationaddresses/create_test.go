package liquidationaddresses_test

import (
	"bytes"
	"encoding/json"
	"errors"
	"net/http"
	"sync"
	"testing"
	"time"

	"github.com/shopspring/decimal"

	"github.com/massigerardi/bridgexyz-sdk/internal/fakeserver"
	"github.com/massigerardi/bridgexyz-sdk/liquidationaddresses"
	"github.com/massigerardi/bridgexyz-sdk/shared"
)

const (
	createFixture = "spec/liquidationaddresses/create.json"
	routeCreate   = "POST /customers/cus_1/liquidation_addresses"
	pathCreate    = "/customers/cus_1/liquidation_addresses"
	// externalAccountBody is the encoding of externalAccountParams.
	externalAccountBody = `{"chain":"base","currency":"usdc","external_account_id":"ea_1","destination_payment_rail":"ach","destination_currency":"usd"}`
)

// createRoutes serves fixture with the documented 201.
func createRoutes(fixture string) map[string]fakeserver.Route {
	return map[string]fakeserver.Route{routeCreate: {Status: 201, Fixture: fixture}}
}

// newAmount returns a pointer to the Amount value.
func newAmount(value string) *shared.Amount {
	return &shared.Amount{Decimal: decimal.RequireFromString(value)}
}

// externalAccountParams returns usdc on base paid out by ach in usd to the
// external account ea_1.
func externalAccountParams() liquidationaddresses.CreateParams {
	return liquidationaddresses.CreateParams{
		Chain: shared.ChainBase, Currency: shared.CurrencyUSDC, ExternalAccountID: "ea_1",
		DestinationPaymentRail: shared.PaymentRailACH, DestinationCurrency: shared.CurrencyUSD,
	}
}

// assertBody fails unless got is exactly want, byte for byte.
func assertBody(t *testing.T, got []byte, want string) {
	t.Helper()
	if string(got) != want {
		t.Errorf("body = %s, want exactly %s", got, want)
	}
}

// fixtureAddress holds the create.json fields TestCreateExternalAccount
// compares, read without the SDK's types.
type fixtureAddress struct {
	ID                string `json:"id"`
	CustomerID        string `json:"customer_id"`
	Chain             string `json:"chain"`
	Currency          string `json:"currency"`
	ExternalAccountID string `json:"external_account_id"`
	Address           string `json:"address"`
	State             string `json:"state"`
	CreatedAt         string `json:"created_at"`
}

func TestCreateExternalAccount(t *testing.T) {
	service, server := newService(t, createRoutes(createFixture))

	address, err := service.Create(t.Context(), "cus_1", externalAccountParams(), "key-1")
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	got := onlyRequest(t, server)
	assertRoute(t, got, http.MethodPost, pathCreate, "")
	assertIdempotencyKey(t, got, "key-1")
	assertBody(t, got.Body, externalAccountBody)

	fixture := fixtureBytes(t, createFixture)
	var want fixtureAddress
	if err := json.Unmarshal(fixture, &want); err != nil {
		t.Fatalf("decode fixture: %v", err)
	}
	if address.ID != "la_123" || address.ID != want.ID || address.CustomerID != want.CustomerID {
		t.Errorf("ID, CustomerID = %q, %q, want la_123 and %q", address.ID, address.CustomerID, want.CustomerID)
	}
	if string(address.Chain) != want.Chain || string(address.Currency) != want.Currency {
		t.Errorf("Chain, Currency = %q, %q, want %q, %q", address.Chain, address.Currency, want.Chain, want.Currency)
	}
	if address.ExternalAccountID != want.ExternalAccountID || address.Address != want.Address || address.Address == "" {
		t.Errorf("ExternalAccountID = %q and Address set %v, want %q and the fixture address", address.ExternalAccountID, address.Address != "", want.ExternalAccountID)
	}
	if address.State != liquidationaddresses.StateActive || string(address.State) != want.State {
		t.Errorf("State = %q, want active", address.State)
	}
	wantCreatedAt, err := time.Parse(time.RFC3339Nano, want.CreatedAt)
	if err != nil {
		t.Fatalf("parse fixture created_at: %v", err)
	}
	if !address.CreatedAt.Equal(wantCreatedAt) {
		t.Errorf("CreatedAt = %v, want %v", address.CreatedAt.Time, wantCreatedAt)
	}
	if !bytes.Equal(address.RawJSON(), fixture) {
		t.Errorf("RawJSON() = %s, want the fixture bytes %s", address.RawJSON(), fixture)
	}
}

func TestCreateDestinations(t *testing.T) {
	cases := []struct {
		name   string
		params liquidationaddresses.CreateParams
		body   string
	}{
		{name: "bridge wallet", params: liquidationaddresses.CreateParams{
			Chain: shared.ChainBase, Currency: shared.CurrencyUSDC, BridgeWalletID: "wal_1",
			DestinationPaymentRail: shared.PaymentRailBase, DestinationCurrency: shared.CurrencyUSDC,
		}, body: `{"chain":"base","currency":"usdc","bridge_wallet_id":"wal_1","destination_payment_rail":"base","destination_currency":"usdc"}`},
		{name: "prefunded account", params: liquidationaddresses.CreateParams{
			Chain: shared.ChainBase, Currency: shared.CurrencyUSDC, PrefundedAccountID: "pa_1",
		}, body: `{"chain":"base","currency":"usdc","prefunded_account_id":"pa_1"}`},
		{name: "address", params: liquidationaddresses.CreateParams{
			Chain: shared.ChainBase, Currency: shared.CurrencyUSDC, DestinationAddress: "0xdeadbeef", DestinationBlockchainMemo: "m1",
			DestinationPaymentRail: shared.PaymentRailStellar, DestinationCurrency: shared.CurrencyUSDC,
		}, body: `{"chain":"base","currency":"usdc","destination_address":"0xdeadbeef","destination_blockchain_memo":"m1","destination_payment_rail":"stellar","destination_currency":"usdc"}`},
		{name: "deprecated return address", params: liquidationaddresses.CreateParams{
			Chain: shared.ChainBase, Currency: shared.CurrencyUSDC, BridgeWalletID: "wal_1", ReturnAddress: "0xdeadbeef",
		}, body: `{"chain":"base","currency":"usdc","bridge_wallet_id":"wal_1","return_address":"0xdeadbeef"}`},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			service, server := newService(t, createRoutes(createFixture))

			if _, err := service.Create(t.Context(), "cus_1", testCase.params, "key-destination"); err != nil {
				t.Fatalf("Create: %v", err)
			}
			got := onlyRequest(t, server)
			assertRoute(t, got, http.MethodPost, pathCreate, "")
			assertIdempotencyKey(t, got, "key-destination")
			assertBody(t, got.Body, testCase.body)
		})
	}
}

func TestCreateAllFields(t *testing.T) {
	service, server := newService(t, createRoutes(createFixture))
	params := liquidationaddresses.CreateParams{
		Chain: shared.ChainEthereum, Currency: shared.CurrencyUSDC, ExternalAccountID: "ea_1",
		DestinationPaymentRail: shared.PaymentRailSWIFT, DestinationCurrency: shared.CurrencyUSD,
		DestinationWireMessage: "wire msg", DestinationSEPAReference: "sepa ref 1", DestinationACHReference: "ach1",
		DestinationSPEIReference: "spei1", DestinationSWIFTReference: "swift ref", DestinationReference: "ref",
		DestinationChargeBearer:   shared.ChargeBearerOUR,
		DestinationSWIFTDetails:   &liquidationaddresses.SWIFTDetails{InstructedCurrency: "sgd", Purpose: "salary", CategoryPurposeCode: "SALA"},
		CustomDeveloperFeePercent: newAmount("0.50"),
		ReturnInstructions:        &liquidationaddresses.ReturnInstructions{Address: "0xdeadbeef", Memo: "m1"},
	}

	if _, err := service.Create(t.Context(), "cus_1", params, "key-all"); err != nil {
		t.Fatalf("Create: %v", err)
	}
	got := onlyRequest(t, server)
	assertRoute(t, got, http.MethodPost, pathCreate, "")
	assertIdempotencyKey(t, got, "key-all")
	assertBody(t, got.Body, `{"chain":"ethereum","currency":"usdc","external_account_id":"ea_1",`+
		`"destination_payment_rail":"swift","destination_currency":"usd","destination_wire_message":"wire msg",`+
		`"destination_sepa_reference":"sepa ref 1","destination_ach_reference":"ach1","destination_spei_reference":"spei1",`+
		`"destination_swift_reference":"swift ref","destination_reference":"ref","destination_charge_bearer":"our",`+
		`"destination_swift_details":{"instructed_currency":"sgd","purpose":"salary","category_purpose_code":"SALA"},`+
		`"custom_developer_fee_percent":"0.50","return_instructions":{"address":"0xdeadbeef","memo":"m1"}}`)
}

func TestCreateSendsKeyOnce(t *testing.T) {
	service, server := newService(t, map[string]fakeserver.Route{
		routeCreate: {Status: 500, Fixture: "errors/500_unexpected.json"},
	})

	address, err := service.Create(t.Context(), "cus_1", externalAccountParams(), "key-once")
	if address != nil {
		t.Errorf("address = %v, want nil", address)
	}
	if _, ok := errors.AsType[*shared.APIError](err); !ok {
		t.Errorf("err = %v, want *shared.APIError", err)
	}
	got := onlyRequest(t, server)
	assertRoute(t, got, http.MethodPost, pathCreate, "")
	assertIdempotencyKey(t, got, "key-once")
	assertJSONBody(t, got.Body, externalAccountBody)
}

func TestCreateConcurrent(t *testing.T) {
	const callers = 8
	service, server := newService(t, createRoutes(createFixture))
	params := externalAccountParams()
	params.CustomDeveloperFeePercent = newAmount("0.5")
	params.ReturnInstructions = &liquidationaddresses.ReturnInstructions{Address: "0xdeadbeef"}
	before, err := json.Marshal(params)
	if err != nil {
		t.Fatalf("marshal params: %v", err)
	}

	errs := make([]error, callers)
	var group sync.WaitGroup
	for index := range callers {
		group.Go(func() {
			_, errs[index] = service.Create(t.Context(), "cus_1", params, "key-concurrent")
		})
	}
	group.Wait()
	for index, err := range errs {
		if err != nil {
			t.Errorf("caller %d: Create: %v", index, err)
		}
	}
	if recorded := len(server.Recorded()); recorded != callers {
		t.Errorf("recorded %d requests, want %d", recorded, callers)
	}
	after, err := json.Marshal(params)
	if err != nil {
		t.Fatalf("marshal params: %v", err)
	}
	if !bytes.Equal(before, after) {
		t.Errorf("params = %s after Create, want unchanged %s", after, before)
	}
}
