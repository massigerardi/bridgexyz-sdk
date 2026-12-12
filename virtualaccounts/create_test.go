package virtualaccounts_test

import (
	"bytes"
	"encoding/json"
	"errors"
	"net/http"
	"slices"
	"sync"
	"testing"

	"github.com/shopspring/decimal"

	"github.com/massigerardi/bridgexyz-sdk/internal/fakeserver"
	"github.com/massigerardi/bridgexyz-sdk/shared"
	"github.com/massigerardi/bridgexyz-sdk/virtualaccounts"
)

const (
	createUSDFixture = "sandbox/virtualaccounts/create_usd.json"
	routeCreate      = "POST /customers/cus_1/virtual_accounts"
	pathCreate       = "/customers/cus_1/virtual_accounts"
	// walletBody is the encoding of walletParams.
	walletBody = `{"source":{"currency":"usd"},"destination":{"currency":"usdc","payment_rail":"base","bridge_wallet_id":"wal_1"}}`
	// addressBody is the encoding of addressParams without fees.
	addressBody = `{"source":{"currency":"usd"},"destination":{"currency":"usdc","payment_rail":"base","address":"0xdeadbeef"}`
)

// createRoutes serves fixture with the observed 201.
func createRoutes(fixture string) map[string]fakeserver.Route {
	return map[string]fakeserver.Route{routeCreate: {Status: 201, Fixture: fixture}}
}

// newAmount returns a pointer to the Amount value.
func newAmount(value string) *shared.Amount {
	return &shared.Amount{Decimal: decimal.RequireFromString(value)}
}

// walletParams returns usd to usdc on base into the Bridge wallet wal_1.
func walletParams() virtualaccounts.CreateParams {
	return virtualaccounts.CreateParams{
		Source:      virtualaccounts.Source{Currency: shared.CurrencyUSD},
		Destination: virtualaccounts.Destination{Currency: shared.CurrencyUSDC, PaymentRail: shared.PaymentRailBase, BridgeWalletID: "wal_1"},
	}
}

// addressParams returns usd to usdc on base into the address 0xdeadbeef.
func addressParams() virtualaccounts.CreateParams {
	return virtualaccounts.CreateParams{
		Source:      virtualaccounts.Source{Currency: shared.CurrencyUSD},
		Destination: virtualaccounts.Destination{Currency: shared.CurrencyUSDC, PaymentRail: shared.PaymentRailBase, Address: "0xdeadbeef"},
	}
}

// assertBody fails unless got is exactly want, byte for byte.
func assertBody(t *testing.T, got []byte, want string) {
	t.Helper()
	if string(got) != want {
		t.Errorf("body = %s, want exactly %s", got, want)
	}
}

func TestCreateUSD(t *testing.T) {
	service, server := newService(t, createRoutes(createUSDFixture))

	account, err := service.Create(t.Context(), "cus_1", walletParams(), "key-1")
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	got := onlyRequest(t, server)
	assertRoute(t, got, http.MethodPost, pathCreate, "")
	assertIdempotencyKey(t, got, "key-1")
	assertBody(t, got.Body, walletBody)

	if account.ID != "bridge_id_X3" || account.CustomerID != "bridge_customer_id_X1" {
		t.Errorf("ID, CustomerID = %q, %q, want %q, %q", account.ID, account.CustomerID, "bridge_id_X3", "bridge_customer_id_X1")
	}
	if account.Status != shared.VirtualAccountActivationStatusActivated || !account.Status.IsKnown() {
		t.Errorf("Status = %q (IsKnown %v), want activated and known", account.Status, account.Status.IsKnown())
	}
	instructions := account.SourceDepositInstructions
	if instructions.Currency != shared.CurrencyUSD {
		t.Errorf("SourceDepositInstructions.Currency = %q, want %q", instructions.Currency, shared.CurrencyUSD)
	}
	if instructions.BankAccountNumber == "" || instructions.BankRoutingNumber == "" {
		t.Errorf("BankAccountNumber, BankRoutingNumber = %q, %q, want both non-empty", instructions.BankAccountNumber, instructions.BankRoutingNumber)
	}
	wantRails := virtualaccounts.PaymentRails{shared.PaymentRailACHPush, shared.PaymentRailFedNow, shared.PaymentRailWire}
	if !slices.Equal(instructions.PaymentRails, wantRails) {
		t.Errorf("PaymentRails = %v, want %v", []shared.PaymentRail(instructions.PaymentRails), []shared.PaymentRail(wantRails))
	}
	if account.Destination.Currency != shared.CurrencyUSDC {
		t.Errorf("Destination.Currency = %q, want %q", account.Destination.Currency, shared.CurrencyUSDC)
	}
	if account.DeveloperFeePercent == nil || !account.DeveloperFeePercent.Equal(decimal.Zero) {
		t.Errorf("DeveloperFeePercent = %v, want 0.0", account.DeveloperFeePercent)
	}
	if want := fixtureBytes(t, createUSDFixture); !bytes.Equal(account.RawJSON(), want) {
		t.Errorf("RawJSON() = %s, want the fixture bytes %s", account.RawJSON(), want)
	}
}

func TestCreateWithFee(t *testing.T) {
	withPercent := addressParams()
	withPercent.DeveloperFeePercent = newAmount("0.1")
	withConfig := addressParams()
	withConfig.FeeConfig = &virtualaccounts.FeeConfig{Rails: map[shared.PaymentRail]virtualaccounts.FeeParams{
		shared.PaymentRailWire:    {FeePercent: newAmount("1.0"), FeeAmount: newAmount("10.00")},
		shared.PaymentRailACHPush: {FeePercent: newAmount("0.5"), MinimumFee: newAmount("1.00")},
	}}
	cases := []struct {
		name   string
		params virtualaccounts.CreateParams
		body   string
	}{
		{name: "developer fee percent", params: withPercent, body: addressBody + `,"developer_fee_percent":"0.1"}`},
		{name: "fee config", params: withConfig, body: addressBody +
			`,"fee_config":{"source":{"ach_push":{"fee_percent":"0.5","minimum_fee":"1.00"},"wire":{"fee_percent":"1.0","fee_amount":"10.00"}}}}`},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			service, server := newService(t, createRoutes(createUSDFixture))

			if _, err := service.Create(t.Context(), "cus_1", testCase.params, "key-fee"); err != nil {
				t.Fatalf("Create: %v", err)
			}
			got := onlyRequest(t, server)
			assertRoute(t, got, http.MethodPost, pathCreate, "")
			assertIdempotencyKey(t, got, "key-fee")
			assertBody(t, got.Body, testCase.body)
		})
	}
}

func TestCreateSendsKeyOnce(t *testing.T) {
	service, server := newService(t, map[string]fakeserver.Route{
		routeCreate: {Status: 500, Fixture: "errors/500_unexpected.json"},
	})

	account, err := service.Create(t.Context(), "cus_1", walletParams(), "key-once")
	if account != nil {
		t.Errorf("account = %v, want nil", account)
	}
	if _, ok := errors.AsType[*shared.APIError](err); !ok {
		t.Errorf("err = %v, want *shared.APIError", err)
	}
	got := onlyRequest(t, server)
	assertRoute(t, got, http.MethodPost, pathCreate, "")
	assertIdempotencyKey(t, got, "key-once")
	assertJSONBody(t, got.Body, walletBody)
}

func TestCreateConcurrent(t *testing.T) {
	const callers = 8
	service, server := newService(t, createRoutes(createUSDFixture))
	params := walletParams()
	params.DeveloperFeePercent = newAmount("0.5")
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
