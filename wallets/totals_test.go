package wallets_test

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"reflect"
	"strings"
	"testing"

	"github.com/shopspring/decimal"

	"github.com/massigerardi/bridgexyz-sdk/internal/fakeserver"
	"github.com/massigerardi/bridgexyz-sdk/internal/transport"
	"github.com/massigerardi/bridgexyz-sdk/shared"
	"github.com/massigerardi/bridgexyz-sdk/wallets"
)

const (
	routeTotalBalances      = "GET /wallets/total_balances"
	pathTotalBalances       = "/wallets/total_balances"
	totalBalancesFixture    = "spec/wallets/total_balances.json"
	totalBalancesTwoChains  = "spec/wallets/total_balances_two_chains.json"
	totalBalancesEmpty      = "spec/wallets/total_balances_empty.json"
	exampleContractAddress  = "ENL66PGy8d8j5KNqLtCcg4uidDUac5ibt45wbjH9REzB"
	undecodableTotalBalance = `[{"balance":"","currency":"usdc","chain":"base"}]`
)

// totalBalancesService returns a Service whose fake server answers the total
// balances route with fixture, and the server.
func totalBalancesService(t *testing.T, fixture string) (*wallets.Service, *fakeserver.Server) {
	t.Helper()
	return newService(t, map[string]fakeserver.Route{
		routeTotalBalances: {Status: 200, Fixture: fixture, ExpectEmptyBody: true},
	})
}

// fixtureElements returns the elements of the JSON array fixture name.
func fixtureElements(t *testing.T, name string) []json.RawMessage {
	t.Helper()
	var elements []json.RawMessage
	if err := json.Unmarshal(fixtureBytes(t, name), &elements); err != nil {
		t.Fatalf("decode fixture %s: %v", name, err)
	}
	return elements
}

// assertSameJSON fails unless got and want decode to equal JSON values.
func assertSameJSON(t *testing.T, got, want []byte) {
	t.Helper()
	var gotValue, wantValue any
	if err := json.Unmarshal(got, &gotValue); err != nil {
		t.Fatalf("decode got %s: %v", got, err)
	}
	if err := json.Unmarshal(want, &wantValue); err != nil {
		t.Fatalf("decode want %s: %v", want, err)
	}
	if !reflect.DeepEqual(gotValue, wantValue) {
		t.Errorf("RawJSON() = %s, want %s", got, want)
	}
}

// assertTotal fails unless total is amount of currency on chain.
func assertTotal(t *testing.T, total wallets.TotalBalance, amount string, currency shared.Currency, chain shared.Chain) {
	t.Helper()
	if want := decimal.RequireFromString(amount); !total.Balance.Equal(want) {
		t.Errorf("Balance = %s, want equal to %s", total.Balance.String(), want)
	}
	if total.Currency != currency || total.Chain != chain {
		t.Errorf("total = %s on %s, want %s on %s", total.Currency, total.Chain, currency, chain)
	}
}

func TestGetTotalBalances(t *testing.T) {
	service, server := totalBalancesService(t, totalBalancesFixture)

	totals, err := service.GetTotalBalances(t.Context())
	if err != nil {
		t.Fatalf("GetTotalBalances: %v", err)
	}
	got := onlyRequest(t, server)
	assertRoute(t, got, http.MethodGet, pathTotalBalances, "")
	assertIdempotencyKey(t, got, "")

	if len(totals) != 1 {
		t.Fatalf("len(totals) = %d, want 1", len(totals))
	}
	assertTotal(t, totals[0], "100.25", shared.CurrencyUSDB, shared.ChainSolana)
	if totals[0].ContractAddress != exampleContractAddress {
		t.Errorf("ContractAddress = %q, want %q", totals[0].ContractAddress, exampleContractAddress)
	}
	assertSameJSON(t, totals[0].RawJSON(), fixtureElements(t, totalBalancesFixture)[0])
}

func TestGetTotalBalancesSameCurrencyTwoChains(t *testing.T) {
	service, _ := totalBalancesService(t, totalBalancesTwoChains)

	totals, err := service.GetTotalBalances(t.Context())
	if err != nil {
		t.Fatalf("GetTotalBalances: %v", err)
	}
	if len(totals) != 2 {
		t.Fatalf("len(totals) = %d, want 2", len(totals))
	}
	assertTotal(t, totals[0], "1.50", shared.CurrencyUSDC, shared.ChainBase)
	assertTotal(t, totals[1], "2", shared.CurrencyUSDC, shared.ChainEthereum)
	elements := fixtureElements(t, totalBalancesTwoChains)
	for index, total := range totals {
		assertSameJSON(t, total.RawJSON(), elements[index])
		if total.ContractAddress != "" {
			t.Errorf("totals[%d].ContractAddress = %q, want empty", index, total.ContractAddress)
		}
	}
}

func TestGetTotalBalancesEmpty(t *testing.T) {
	service, _ := totalBalancesService(t, totalBalancesEmpty)

	totals, err := service.GetTotalBalances(t.Context())
	if err != nil {
		t.Fatalf("GetTotalBalances: %v", err)
	}
	if totals == nil {
		t.Error("totals = nil, want a non-nil empty slice")
	}
	if len(totals) != 0 {
		t.Errorf("len(totals) = %d, want 0", len(totals))
	}
}

func TestGetTotalBalancesUndecodable(t *testing.T) {
	httpClient := &http.Client{Transport: roundTripFunc(func(request *http.Request) (*http.Response, error) {
		return &http.Response{
			StatusCode: http.StatusOK,
			Body:       io.NopCloser(strings.NewReader(undecodableTotalBalance)),
			Request:    request,
		}, nil
	})}
	client, err := transport.New(fakeserver.APIKey, true, httpClient)
	if err != nil {
		t.Fatalf("transport.New: %v", err)
	}

	totals, err := wallets.NewService(client).GetTotalBalances(t.Context())
	if totals != nil {
		t.Errorf("totals = %v, want nil", totals)
	}
	if _, ok := errors.AsType[*shared.UnreadableResponseError](err); !ok {
		t.Errorf("err = %v, want *shared.UnreadableResponseError", err)
	}
}

func TestRedactTotalBalance(t *testing.T) {
	total := wallets.TotalBalance{
		Balance:         shared.Amount{Decimal: decimal.RequireFromString("123.456789")},
		Currency:        shared.CurrencyUSDC,
		Chain:           shared.ChainBase,
		ContractAddress: "CONTRACT-SENTINEL",
	}
	if !shared.AttachRawJSON(&total, []byte(`{"unmodelled":"RAW-SENTINEL"}`)) {
		t.Fatal("AttachRawJSON(&total) = false, want true")
	}
	nested := struct{ T wallets.TotalBalance }{T: total}
	assertRedacted(t, total, &total, wallets.TotalBalance{}, nested, "123.456789", "CONTRACT-SENTINEL", "RAW-SENTINEL")

	want := "wallets.TotalBalance{Currency: usdc, Chain: base}"
	for verb, got := range map[string]string{
		"String": total.String(), "GoString": total.GoString(),
		"%v": fmt.Sprintf("%v", total), "%#v": fmt.Sprintf("%#v", total),
	} {
		if got != want {
			t.Errorf("%s = %q, want %q", verb, got, want)
		}
	}
	assertLogKeys(t, total.LogValue(), "currency", "chain")
}
