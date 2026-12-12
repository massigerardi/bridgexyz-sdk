package transfers_test

import (
	"bytes"
	"errors"
	"net/http"
	"testing"

	"github.com/shopspring/decimal"

	"github.com/massigerardi/bridgexyz-sdk/internal/fakeserver"
	"github.com/massigerardi/bridgexyz-sdk/shared"
	"github.com/massigerardi/bridgexyz-sdk/transfers"
)

const (
	createFixture         = "sandbox/transfers/create.json"
	achOfframpFixture     = "spec/transfers/create_ach_offramp.json"
	wireOnrampFixture     = "spec/transfers/create_wire_onramp.json"
	routeCreate           = "POST /transfers"
	pathCreate            = "/transfers"
	walletToAddressFields = `{"on_behalf_of":"cus_1","client_reference_id":"ref-1","amount":"1.23","developer_fee":"0",` +
		`"source":{"currency":"usdc","payment_rail":"bridge_wallet","bridge_wallet_id":"wal_1"},` +
		`"destination":{"currency":"usdc","payment_rail":"base","to_address":"addr_1"}}`
)

// createRoutes serves fixture with the documented 201.
func createRoutes(fixture string) map[string]fakeserver.Route {
	return map[string]fakeserver.Route{routeCreate: {Status: 201, Fixture: fixture}}
}

func newAmount(value string) *shared.Amount {
	return &shared.Amount{Decimal: decimal.RequireFromString(value)}
}

// assertAmount fails unless got is non-nil and equal to want.
func assertAmount(t *testing.T, name string, got *shared.Amount, want string) {
	t.Helper()
	if got == nil || !got.Equal(decimal.RequireFromString(want)) {
		t.Errorf("%s = %v, want equal to %s", name, got, want)
	}
}

// walletToAddressParams returns the Blinx send body: 1.23 usdc from the
// Bridge wallet wal_1 to addr_1 on base, with an explicit zero developer fee.
func walletToAddressParams() transfers.CreateParams {
	return transfers.CreateParams{
		OnBehalfOf:        "cus_1",
		ClientReferenceID: "ref-1",
		Amount:            newAmount("1.23"),
		DeveloperFee:      newAmount("0"),
		Source: transfers.Source{
			Currency: shared.CurrencyUSDC, PaymentRail: shared.PaymentRailBridgeWallet, BridgeWalletID: "wal_1",
		},
		Destination: transfers.Destination{
			Currency: shared.CurrencyUSDC, PaymentRail: shared.PaymentRailBase, ToAddress: "addr_1",
		},
	}
}

func TestCreate(t *testing.T) {
	service, server := newService(t, createRoutes(createFixture))

	transfer, err := service.Create(t.Context(), walletToAddressParams(), "key-1")
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	got := onlyRequest(t, server)
	assertRoute(t, got, http.MethodPost, pathCreate, "")
	assertIdempotencyKey(t, got, "key-1")
	if string(got.Body) != walletToAddressFields {
		t.Errorf("body = %s, want exactly %s", got.Body, walletToAddressFields)
	}

	if transfer.ID != "bridge_id_X4" || transfer.OnBehalfOf != "X5" {
		t.Errorf("ID, OnBehalfOf = %q, %q, want %q, %q", transfer.ID, transfer.OnBehalfOf, "bridge_id_X4", "X5")
	}
	if transfer.State != transfers.TransferStateInReview || !transfer.State.IsKnown() {
		t.Errorf("State = %q (IsKnown %v), want %q and known", transfer.State, transfer.State.IsKnown(), transfers.TransferStateInReview)
	}
	if transfer.Currency != shared.CurrencyUSD {
		t.Errorf("Currency = %q, want %q", transfer.Currency, shared.CurrencyUSD)
	}
	assertAmount(t, "Amount", transfer.Amount, "1.23")
	assertAmount(t, "DeveloperFee", transfer.DeveloperFee, "0")
	if transfer.Source.PaymentRail != shared.PaymentRailBridgeWallet {
		t.Errorf("Source.PaymentRail = %q, want %q", transfer.Source.PaymentRail, shared.PaymentRailBridgeWallet)
	}
	if transfer.Destination.Currency != shared.CurrencyUSDC {
		t.Errorf("Destination.Currency = %q, want %q", transfer.Destination.Currency, shared.CurrencyUSDC)
	}
	if transfer.Receipt == nil {
		t.Fatal("Receipt = nil, want the fixture's receipt")
	}
	assertAmount(t, "Receipt.FinalAmount", transfer.Receipt.FinalAmount, "1.23")
	if transfer.SourceDepositInstructions != nil {
		t.Errorf("SourceDepositInstructions = %v, want nil", transfer.SourceDepositInstructions)
	}
	if want := fixtureBytes(t, createFixture); !bytes.Equal(transfer.RawJSON(), want) {
		t.Errorf("RawJSON() = %s, want the fixture bytes %s", transfer.RawJSON(), want)
	}
}

func TestCreateAllFields(t *testing.T) {
	service, server := newService(t, createRoutes(createFixture))
	params := transfers.CreateParams{
		OnBehalfOf:          "cus_1",
		ClientReferenceID:   "ref-1",
		Amount:              newAmount("10.50"),
		DeveloperFee:        newAmount("0.25"),
		DeveloperFeePercent: newAmount("1.5"),
		Source: transfers.Source{
			Currency: shared.CurrencyUSDC, PaymentRail: shared.PaymentRailEthereum,
			BridgeWalletID: "wal_1", ExternalAccountID: "ea_src", FromAddress: "from_1",
		},
		Destination: transfers.Destination{
			Currency: shared.CurrencyUSD, PaymentRail: shared.PaymentRailSWIFT, Amount: newAmount("10.00"),
			BridgeWalletID: "wal_2", ExternalAccountID: "ea_1", ToAddress: "to_1",
			WireMessage: "wire msg", ACHReference: "ach ref", SEPAReference: "sepa ref",
			SWIFTReference: "swift ref", SPEIReference: "spei ref", Reference: "ref",
			BlockchainMemo: "memo", ChargeBearer: shared.ChargeBearerOUR,
			SWIFTDetails: &transfers.SWIFTDetails{InstructedCurrency: "sgd", Purpose: "salary", CategoryPurposeCode: "SALA"},
		},
		Features: &transfers.Features{
			FlexibleAmount: new(true), StaticTemplate: new(true), AllowAnyFromAddress: new(false),
		},
		ReturnInstructions: &transfers.ReturnInstructions{Address: "return_1", Memo: "return memo"},
	}

	if _, err := service.Create(t.Context(), params, "key-all"); err != nil {
		t.Fatalf("Create: %v", err)
	}
	got := onlyRequest(t, server)
	assertRoute(t, got, http.MethodPost, pathCreate, "")
	assertIdempotencyKey(t, got, "key-all")
	assertJSONBody(t, got.Body, `{
		"on_behalf_of": "cus_1",
		"client_reference_id": "ref-1",
		"amount": "10.50",
		"developer_fee": "0.25",
		"developer_fee_percent": "1.5",
		"source": {
			"currency": "usdc", "payment_rail": "ethereum",
			"bridge_wallet_id": "wal_1", "external_account_id": "ea_src", "from_address": "from_1"
		},
		"destination": {
			"currency": "usd", "payment_rail": "swift", "amount": "10.00",
			"bridge_wallet_id": "wal_2", "external_account_id": "ea_1", "to_address": "to_1",
			"wire_message": "wire msg", "ach_reference": "ach ref", "sepa_reference": "sepa ref",
			"swift_reference": "swift ref", "spei_reference": "spei ref", "reference": "ref",
			"blockchain_memo": "memo", "charge_bearer": "our",
			"swift_details": {"instructed_currency": "sgd", "purpose": "salary", "category_purpose_code": "SALA"}
		},
		"features": {"flexible_amount": true, "static_template": true, "allow_any_from_address": false},
		"return_instructions": {"address": "return_1", "memo": "return memo"}
	}`)
}

func TestCreateSpecExamples(t *testing.T) {
	t.Run("ACH offramp", func(t *testing.T) {
		service, _ := newService(t, createRoutes(achOfframpFixture))

		transfer, err := service.Create(t.Context(), walletToAddressParams(), "key-ach")
		if err != nil {
			t.Fatalf("Create: %v", err)
		}
		if transfer.State != transfers.TransferStateAwaitingFunds {
			t.Errorf("State = %q, want %q", transfer.State, transfers.TransferStateAwaitingFunds)
		}
		if transfer.Destination.ExternalAccountID == "" {
			t.Error("Destination.ExternalAccountID is empty, want the fixture's id")
		}
		instructions := transfer.SourceDepositInstructions
		if instructions == nil {
			t.Fatal("SourceDepositInstructions = nil, want crypto instructions")
		}
		if instructions.PaymentRail != shared.PaymentRailEthereum || instructions.ToAddress == "" {
			t.Errorf("PaymentRail, ToAddress empty = %q, %v, want %q, false",
				instructions.PaymentRail, instructions.ToAddress == "", shared.PaymentRailEthereum)
		}
	})
	t.Run("wire onramp", func(t *testing.T) {
		service, _ := newService(t, createRoutes(wireOnrampFixture))

		transfer, err := service.Create(t.Context(), walletToAddressParams(), "key-wire")
		if err != nil {
			t.Fatalf("Create: %v", err)
		}
		assertAmount(t, "Amount", transfer.Amount, "75.0")
		instructions := transfer.SourceDepositInstructions
		if instructions == nil {
			t.Fatal("SourceDepositInstructions = nil, want fiat instructions")
		}
		if instructions.PaymentRail != shared.PaymentRailWire {
			t.Errorf("PaymentRail = %q, want %q", instructions.PaymentRail, shared.PaymentRailWire)
		}
		if instructions.BankAccountNumber == "" || instructions.DepositMessage == "" {
			t.Errorf("BankAccountNumber, DepositMessage empty = %v, %v, want both set",
				instructions.BankAccountNumber == "", instructions.DepositMessage == "")
		}
	})
}

func TestCreateRefusesBeforeIO(t *testing.T) {
	cases := []struct {
		name   string
		modify func(*transfers.CreateParams)
		field  string
	}{
		{name: "blank on_behalf_of", modify: func(p *transfers.CreateParams) { p.OnBehalfOf = " " }, field: "on_behalf_of"},
		{name: "blank source currency", modify: func(p *transfers.CreateParams) { p.Source.Currency = "" }, field: "source.currency"},
		{name: "blank source rail", modify: func(p *transfers.CreateParams) { p.Source.PaymentRail = " " }, field: "source.payment_rail"},
		{name: "blank destination currency", modify: func(p *transfers.CreateParams) { p.Destination.Currency = "" }, field: "destination.currency"},
		{name: "blank destination rail", modify: func(p *transfers.CreateParams) { p.Destination.PaymentRail = "" }, field: "destination.payment_rail"},
		{
			name: "blank return address",
			modify: func(p *transfers.CreateParams) {
				p.ReturnInstructions = &transfers.ReturnInstructions{Address: " ", Memo: "m"}
			},
			field: "return_instructions.address",
		},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			service, server := newService(t, map[string]fakeserver.Route{})
			params := walletToAddressParams()
			testCase.modify(&params)

			transfer, err := service.Create(t.Context(), params, "key-refused")
			if transfer != nil {
				t.Errorf("transfer = %v, want nil", transfer)
			}
			assertValidation(t, err, testCase.field)
			assertNoRequests(t, server)
		})
	}
	t.Run("blank key", func(t *testing.T) {
		service, server := newService(t, map[string]fakeserver.Route{})

		transfer, err := service.Create(t.Context(), walletToAddressParams(), " ")
		if transfer != nil {
			t.Errorf("transfer = %v, want nil", transfer)
		}
		if !errors.Is(err, shared.ErrIdempotencyKeyRequired) {
			t.Errorf("err = %v, want shared.ErrIdempotencyKeyRequired", err)
		}
		assertNoRequests(t, server)
	})
}

func TestCreateSendsKeyOnce(t *testing.T) {
	service, server := newService(t, map[string]fakeserver.Route{
		routeCreate: {Status: 500, Fixture: "errors/500_unexpected.json"},
	})

	transfer, err := service.Create(t.Context(), walletToAddressParams(), "key-once")
	if transfer != nil {
		t.Errorf("transfer = %v, want nil", transfer)
	}
	if _, ok := errors.AsType[*shared.APIError](err); !ok {
		t.Errorf("err = %v, want *shared.APIError", err)
	}
	got := onlyRequest(t, server)
	assertIdempotencyKey(t, got, "key-once")
}
