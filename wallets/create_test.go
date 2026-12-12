package wallets_test

import (
	"bytes"
	"errors"
	"net/http"
	"sync"
	"testing"
	"time"

	"github.com/shopspring/decimal"

	"github.com/massigerardi/bridgexyz-sdk/internal/fakeserver"
	"github.com/massigerardi/bridgexyz-sdk/shared"
	"github.com/massigerardi/bridgexyz-sdk/wallets"
)

const (
	createFixture     = "sandbox/wallets/create_base.json"
	createSpecFixture = "spec/wallets/create.json"
	routeCreate       = "POST /customers/cus_1/wallets"
	pathCreate        = "/customers/cus_1/wallets"
)

// createRoutes serves fixture with the observed 201.
func createRoutes(fixture string) map[string]fakeserver.Route {
	return map[string]fakeserver.Route{routeCreate: {Status: 201, Fixture: fixture}}
}

// assertBody fails unless got is exactly want, byte for byte.
func assertBody(t *testing.T, got []byte, want string) {
	t.Helper()
	if string(got) != want {
		t.Errorf("body = %s, want exactly %s", got, want)
	}
}

func TestCreate(t *testing.T) {
	service, server := newService(t, createRoutes(createFixture))

	wallet, err := service.Create(t.Context(), "cus_1", wallets.CreateParams{Chain: shared.ChainBase}, "key-1")
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	got := onlyRequest(t, server)
	assertRoute(t, got, http.MethodPost, pathCreate, "")
	assertIdempotencyKey(t, got, "key-1")
	assertBody(t, got.Body, `{"chain":"base"}`)
	assertFixtureWallet(t, wallet)
}

// assertFixtureWallet fails unless wallet holds the values of the sandbox
// create fixture.
func assertFixtureWallet(t *testing.T, wallet *wallets.Wallet) {
	t.Helper()
	if wallet.ID != "bridge_id_X6" || wallet.CustomerID != "bridge_customer_id_X5" {
		t.Errorf("ID, CustomerID = %q, %q, want %q, %q", wallet.ID, wallet.CustomerID, "bridge_id_X6", "bridge_customer_id_X5")
	}
	if wallet.Chain != shared.ChainBase || !wallet.Chain.IsKnown() {
		t.Errorf("Chain = %q (IsKnown %v), want %q and known", wallet.Chain, wallet.Chain.IsKnown(), shared.ChainBase)
	}
	if wallet.Address == "" {
		t.Error("Address is empty, want the fixture's address")
	}
	if wallet.Name != "" || len(wallet.Tags) != 0 {
		t.Errorf("Name, Tags = %q, %v, want empty", wallet.Name, wallet.Tags)
	}
	wantCreated := time.Date(2026, 10, 30, 16, 20, 35, 579_000_000, time.UTC)
	if !wallet.CreatedAt.Equal(wantCreated) {
		t.Errorf("CreatedAt = %v, want %v", wallet.CreatedAt.Time, wantCreated)
	}
	assertFixtureBalances(t, wallet.Balances)
	if want := fixtureBytes(t, createFixture); !bytes.Equal(wallet.RawJSON(), want) {
		t.Errorf("RawJSON() = %s, want the fixture bytes %s", wallet.RawJSON(), want)
	}
}

// assertFixtureBalances fails unless balances are the fixture's three zero
// balances on base.
func assertFixtureBalances(t *testing.T, balances []wallets.Balance) {
	t.Helper()
	wantCurrencies := []shared.Currency{shared.CurrencyEURC, shared.CurrencyUSDB, shared.CurrencyUSDC}
	if len(balances) != len(wantCurrencies) {
		t.Fatalf("len(Balances) = %d, want %d", len(balances), len(wantCurrencies))
	}
	zero := decimal.RequireFromString("0.0")
	for index, balance := range balances {
		if balance.Currency != wantCurrencies[index] || balance.Chain != shared.ChainBase {
			t.Errorf("Balances[%d] Currency, Chain = %q, %q, want %q, %q", index, balance.Currency, balance.Chain, wantCurrencies[index], shared.ChainBase)
		}
		// Amount keeps the received scale; its promoted String would print "0".
		encoded, err := balance.Balance.MarshalJSON()
		if err != nil {
			t.Fatalf("Balances[%d].Balance.MarshalJSON: %v", index, err)
		}
		if !balance.Balance.Equal(zero) || string(encoded) != `"0.0"` {
			t.Errorf("Balances[%d].Balance = %s, want equal to 0.0 with its scale kept", index, encoded)
		}
	}
}

func TestCreateBodyPerChain(t *testing.T) {
	chains := []shared.Chain{
		shared.ChainArbitrum, shared.ChainBase, shared.ChainEthereum, shared.ChainLinea,
		shared.ChainMonad, shared.ChainOptimism, shared.ChainPolygon, shared.ChainSolana,
		shared.ChainStellar, shared.ChainTempo, shared.ChainTron, shared.ChainXDC,
	}
	for _, chain := range chains {
		t.Run(string(chain), func(t *testing.T) {
			service, server := newService(t, createRoutes(createFixture))

			if _, err := service.Create(t.Context(), "cus_1", wallets.CreateParams{Chain: chain}, "key-chain"); err != nil {
				t.Fatalf("Create: %v", err)
			}
			assertBody(t, onlyRequest(t, server).Body, `{"chain":"`+string(chain)+`"}`)
		})
	}
}

func TestCreateSpecExample(t *testing.T) {
	service, _ := newService(t, createRoutes(createSpecFixture))

	wallet, err := service.Create(t.Context(), "cus_1", wallets.CreateParams{Chain: shared.ChainSolana}, "key-spec")
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	if wallet.ID != "bw_123" || wallet.Chain != shared.ChainSolana {
		t.Errorf("ID, Chain = %q, %q, want %q, %q", wallet.ID, wallet.Chain, "bw_123", shared.ChainSolana)
	}
	if want := "9kV3ZMehKVyxfHKCcaDLye3P9HHw2MP4jtQa2gKBUmCs"; wallet.Address != want {
		t.Errorf("Address = %q, want %q", wallet.Address, want)
	}
}

func TestCreateRefusesBeforeIO(t *testing.T) {
	cases := []struct {
		name       string
		customerID string
		params     wallets.CreateParams
		field      string
	}{
		{name: "blank chain", customerID: "cus_1", params: wallets.CreateParams{Chain: " "}, field: "chain"},
		{name: "blank customer id", customerID: "", params: wallets.CreateParams{Chain: shared.ChainBase}, field: "customer_id"},
		{name: "customer id with slash", customerID: "a/b", params: wallets.CreateParams{Chain: shared.ChainBase}, field: "customer_id"},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			service, server := newService(t, map[string]fakeserver.Route{})

			wallet, err := service.Create(t.Context(), testCase.customerID, testCase.params, "key-refused")
			if wallet != nil {
				t.Errorf("wallet = %v, want nil", wallet)
			}
			assertValidation(t, err, testCase.field)
			assertNoRequests(t, server)
		})
	}
}

func TestCreateSendsKeyOnce(t *testing.T) {
	service, server := newService(t, map[string]fakeserver.Route{
		routeCreate: {Status: 500, Fixture: "errors/500_unexpected.json"},
	})

	wallet, err := service.Create(t.Context(), "cus_1", wallets.CreateParams{Chain: shared.ChainBase}, "key-once")
	if wallet != nil {
		t.Errorf("wallet = %v, want nil", wallet)
	}
	if _, ok := errors.AsType[*shared.APIError](err); !ok {
		t.Errorf("err = %v, want *shared.APIError", err)
	}
	got := onlyRequest(t, server)
	assertRoute(t, got, http.MethodPost, pathCreate, "")
	assertIdempotencyKey(t, got, "key-once")
	assertJSONBody(t, got.Body, `{"chain":"base"}`)
}

func TestCreateConcurrent(t *testing.T) {
	const callers = 8
	service, server := newService(t, createRoutes(createFixture))
	params := wallets.CreateParams{Chain: shared.ChainBase}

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
	if params.Chain != shared.ChainBase {
		t.Errorf("params.Chain = %q after Create, want unchanged %q", params.Chain, shared.ChainBase)
	}
}
