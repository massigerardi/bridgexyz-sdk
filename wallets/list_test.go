package wallets_test

import (
	"encoding/json"
	"iter"
	"net/http"
	"reflect"
	"slices"
	"testing"

	"github.com/shopspring/decimal"

	"github.com/massigerardi/bridgexyz-sdk/internal/fakeserver"
	"github.com/massigerardi/bridgexyz-sdk/shared"
	"github.com/massigerardi/bridgexyz-sdk/wallets"
)

const (
	listFixture      = "sandbox/wallets/list.json"
	listSpecFixture  = "spec/wallets/list.json"
	listEmptyFixture = "spec/wallets/list_empty.json"
	listCustomerID   = "cus_1"
	listPath         = "/customers/" + listCustomerID + "/wallets"
	listAcrossPath   = "/wallets"
)

// listRoutes serves fixture on the list of listCustomerID and on the list
// across customers.
func listRoutes(fixture string) map[string]fakeserver.Route {
	return map[string]fakeserver.Route{
		"GET " + listPath:       {Status: 200, Fixture: fixture},
		"GET " + listAcrossPath: {Status: 200, Fixture: fixture},
	}
}

// listFixtureItem holds the fields of a list fixture item the tests read,
// decoded without SDK types.
type listFixtureItem struct {
	ID       string `json:"id"`
	Chain    string `json:"chain"`
	Balances []struct {
		Balance         string `json:"balance"`
		Currency        string `json:"currency"`
		ContractAddress string `json:"contract_address"`
	} `json:"balances"`
}

// listFixtureContent is a list fixture decoded without SDK types.
type listFixtureContent struct {
	count    int
	items    []listFixtureItem
	elements []json.RawMessage
}

// decodeListFixture decodes the count, items and item bytes of the list
// fixture name, in fixture order.
func decodeListFixture(t *testing.T, name string) listFixtureContent {
	t.Helper()
	var envelope struct {
		Count int               `json:"count"`
		Data  []json.RawMessage `json:"data"`
	}
	if err := json.Unmarshal(fixtureBytes(t, name), &envelope); err != nil {
		t.Fatalf("decode fixture: %v", err)
	}
	content := listFixtureContent{count: envelope.Count, elements: envelope.Data}
	for _, element := range envelope.Data {
		var item listFixtureItem
		if err := json.Unmarshal(element, &item); err != nil {
			t.Fatalf("decode fixture item: %v", err)
		}
		content.items = append(content.items, item)
	}
	return content
}

// assertFixturePage fails unless page holds the count, ids and chains of the
// list fixture name in order, and its first item's RawJSON decodes equal to
// the fixture's first element.
func assertFixturePage(t *testing.T, page *shared.Page[wallets.Wallet], name string) {
	t.Helper()
	want := decodeListFixture(t, name)
	if page.Count != want.count {
		t.Errorf("Count = %d, want %d", page.Count, want.count)
	}
	var ids, chains, wantIDs, wantChains []string
	for _, wallet := range page.Data {
		ids = append(ids, wallet.ID)
		chains = append(chains, string(wallet.Chain))
	}
	for _, item := range want.items {
		wantIDs = append(wantIDs, item.ID)
		wantChains = append(wantChains, item.Chain)
	}
	if !slices.Equal(ids, wantIDs) {
		t.Fatalf("Data ids = %v, want %v", ids, wantIDs)
	}
	if !slices.Equal(chains, wantChains) {
		t.Errorf("Data chains = %v, want %v", chains, wantChains)
	}
	var gotFirst, wantFirst any
	if err := json.Unmarshal(page.Data[0].RawJSON(), &gotFirst); err != nil {
		t.Fatalf("decode Data[0].RawJSON(): %v", err)
	}
	if err := json.Unmarshal(want.elements[0], &wantFirst); err != nil {
		t.Fatalf("decode fixture element 0: %v", err)
	}
	if !reflect.DeepEqual(gotFirst, wantFirst) {
		t.Error("Data[0].RawJSON() does not decode equal to the fixture's first element")
	}
}

func TestList(t *testing.T) {
	service, server := newService(t, listRoutes(listFixture))

	page, err := service.List(t.Context(), listCustomerID, wallets.ListParams{})
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	got := onlyRequest(t, server)
	assertRoute(t, got, http.MethodGet, listPath, "")
	assertIdempotencyKey(t, got, "")
	assertJSONBody(t, got.Body, "")
	assertFixturePage(t, page, listFixture)

	wantBalances := decodeListFixture(t, listFixture).items[0].Balances
	gotBalances := page.Data[0].Balances
	if len(gotBalances) != len(wantBalances) {
		t.Fatalf("Data[0] has %d balances, want %d", len(gotBalances), len(wantBalances))
	}
	for index, want := range wantBalances {
		if !gotBalances[index].Balance.Equal(decimal.RequireFromString(want.Balance)) {
			t.Errorf("balance %d = %s, want equal to %s", index, gotBalances[index].Balance.String(), want.Balance)
		}
		if string(gotBalances[index].Currency) != want.Currency {
			t.Errorf("balance %d currency = %q, want %q", index, gotBalances[index].Currency, want.Currency)
		}
	}
}

func TestListQuery(t *testing.T) {
	cases := []struct {
		name   string
		cursor shared.CursorParams
		want   string
	}{
		{name: "ending_before", cursor: shared.CursorParams{Limit: 2, EndingBefore: "wal_9"}, want: "ending_before=wal_9&limit=2"},
		{name: "starting_after", cursor: shared.CursorParams{StartingAfter: "wal_9"}, want: "starting_after=wal_9"},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			service, server := newService(t, listRoutes(listFixture))

			if _, err := service.List(t.Context(), listCustomerID, wallets.ListParams{CursorParams: testCase.cursor}); err != nil {
				t.Fatalf("List: %v", err)
			}
			assertRoute(t, onlyRequest(t, server), http.MethodGet, listPath, testCase.want)
		})
	}
}

func TestListAcrossCustomers(t *testing.T) {
	service, server := newService(t, listRoutes(listSpecFixture))

	page, err := service.ListAcrossCustomers(t.Context(), wallets.ListParams{})
	if err != nil {
		t.Fatalf("ListAcrossCustomers: %v", err)
	}
	got := onlyRequest(t, server)
	assertRoute(t, got, http.MethodGet, listAcrossPath, "")
	assertIdempotencyKey(t, got, "")
	assertJSONBody(t, got.Body, "")
	assertFixturePage(t, page, listSpecFixture)
	if page.Data[0].ID != "bw_123" || page.Data[0].Chain != shared.ChainSolana {
		t.Errorf("Data[0] = %s on %s, want bw_123 on solana", page.Data[0].ID, page.Data[0].Chain)
	}
}

// iterator is one of the two iterators under test, bound to listCustomerID
// where it needs a customer.
type iterator struct {
	name string
	path string
	all  func(*wallets.Service, wallets.ListParams) iter.Seq2[wallets.Wallet, error]
}

// iterators returns All on listCustomerID and AllAcrossCustomers.
func iterators(t *testing.T) []iterator {
	return []iterator{
		{name: "All", path: listPath, all: func(service *wallets.Service, params wallets.ListParams) iter.Seq2[wallets.Wallet, error] {
			return service.All(t.Context(), listCustomerID, params)
		}},
		{name: "AllAcrossCustomers", path: listAcrossPath, all: func(service *wallets.Service, params wallets.ListParams) iter.Seq2[wallets.Wallet, error] {
			return service.AllAcrossCustomers(t.Context(), params)
		}},
	}
}

func TestAllEmpty(t *testing.T) {
	t.Run("List", func(t *testing.T) {
		service, _ := newService(t, listRoutes(listEmptyFixture))

		page, err := service.List(t.Context(), listCustomerID, wallets.ListParams{})
		if err != nil {
			t.Fatalf("List: %v", err)
		}
		if page.Count != 0 || len(page.Data) != 0 {
			t.Errorf("page = Count %d, %d items, want Count 0 and no items", page.Count, len(page.Data))
		}
	})
	for _, iterator := range iterators(t) {
		t.Run(iterator.name, func(t *testing.T) {
			service, server := newService(t, listRoutes(listEmptyFixture))

			for wallet, err := range iterator.all(service, wallets.ListParams{}) {
				t.Errorf("yielded %s, %v; want nothing", wallet.ID, err)
			}
			assertRoute(t, onlyRequest(t, server), http.MethodGet, iterator.path, "limit=100")
		})
	}
}
