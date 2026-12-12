package liquidationaddresses_test

import (
	"encoding/json"
	"iter"
	"net/http"
	"reflect"
	"testing"
	"time"

	"github.com/massigerardi/bridgexyz-sdk/internal/fakeserver"
	"github.com/massigerardi/bridgexyz-sdk/liquidationaddresses"
	"github.com/massigerardi/bridgexyz-sdk/shared"
)

const (
	listFixture    = "spec/liquidationaddresses/list.json"
	listCustomerID = "cus_1"
	listPath       = "/customers/" + listCustomerID + "/liquidation_addresses"
	listAcrossPath = "/liquidation_addresses"
)

// listRoutes serves the list fixture on the list of listCustomerID and on
// the list across customers.
func listRoutes() map[string]fakeserver.Route {
	return map[string]fakeserver.Route{
		"GET " + listPath:       {Status: 200, Fixture: listFixture},
		"GET " + listAcrossPath: {Status: 200, Fixture: listFixture},
	}
}

// listFixtureItem holds the fields of the list fixture item the tests read,
// decoded without SDK types.
type listFixtureItem struct {
	ID                  string              `json:"id"`
	CustomerID          string              `json:"customer_id"`
	ExternalAccountID   string              `json:"external_account_id"`
	Chain               string              `json:"chain"`
	Currency            string              `json:"currency"`
	State               string              `json:"state"`
	SupportedCurrencies map[string][]string `json:"supported_currencies"`
	CreatedAt           string              `json:"created_at"`
}

// assertFixturePage fails unless page holds the count and the one item of
// the list fixture, and its item's RawJSON decodes equal to the fixture
// element.
func assertFixturePage(t *testing.T, page *shared.Page[liquidationaddresses.LiquidationAddress]) {
	t.Helper()
	var envelope struct {
		Count int               `json:"count"`
		Data  []json.RawMessage `json:"data"`
	}
	if err := json.Unmarshal(fixtureBytes(t, listFixture), &envelope); err != nil {
		t.Fatalf("decode fixture: %v", err)
	}
	var want listFixtureItem
	if err := json.Unmarshal(envelope.Data[0], &want); err != nil {
		t.Fatalf("decode fixture item: %v", err)
	}
	if page.Count != envelope.Count || len(page.Data) != len(envelope.Data) {
		t.Fatalf("page = Count %d, %d items, want Count %d, %d items", page.Count, len(page.Data), envelope.Count, len(envelope.Data))
	}
	address := page.Data[0]
	if address.ID != "la_123" || address.ID != want.ID || address.CustomerID != want.CustomerID || address.ExternalAccountID != want.ExternalAccountID {
		t.Errorf("ID, CustomerID, ExternalAccountID = %q, %q, %q, want la_123, %q, %q",
			address.ID, address.CustomerID, address.ExternalAccountID, want.CustomerID, want.ExternalAccountID)
	}
	if string(address.Chain) != want.Chain || string(address.Currency) != want.Currency || string(address.State) != want.State {
		t.Errorf("Chain, Currency, State = %q, %q, %q, want %q, %q, %q",
			address.Chain, address.Currency, address.State, want.Chain, want.Currency, want.State)
	}
	gotSupported := map[string][]string{}
	for chain, currencies := range address.SupportedCurrencies {
		for _, currency := range currencies {
			gotSupported[string(chain)] = append(gotSupported[string(chain)], string(currency))
		}
	}
	if !reflect.DeepEqual(gotSupported, want.SupportedCurrencies) {
		t.Errorf("SupportedCurrencies = %v, want %v", gotSupported, want.SupportedCurrencies)
	}
	wantCreatedAt, err := time.Parse(time.RFC3339Nano, want.CreatedAt)
	if err != nil {
		t.Fatalf("parse fixture created_at: %v", err)
	}
	if !address.CreatedAt.Equal(wantCreatedAt) {
		t.Errorf("CreatedAt = %v, want %v", address.CreatedAt.Time, wantCreatedAt)
	}
	var gotElement, wantElement any
	if err := json.Unmarshal(address.RawJSON(), &gotElement); err != nil {
		t.Fatalf("decode Data[0].RawJSON(): %v", err)
	}
	if err := json.Unmarshal(envelope.Data[0], &wantElement); err != nil {
		t.Fatalf("decode fixture element: %v", err)
	}
	if !reflect.DeepEqual(gotElement, wantElement) {
		t.Error("Data[0].RawJSON() does not decode equal to the fixture element")
	}
}

func TestList(t *testing.T) {
	service, server := newService(t, listRoutes())

	page, err := service.List(t.Context(), listCustomerID, liquidationaddresses.ListParams{})
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	got := onlyRequest(t, server)
	assertRoute(t, got, http.MethodGet, listPath, "")
	assertIdempotencyKey(t, got, "")
	assertJSONBody(t, got.Body, "")
	assertFixturePage(t, page)
}

func TestListAcrossCustomers(t *testing.T) {
	service, server := newService(t, listRoutes())

	page, err := service.ListAcrossCustomers(t.Context(), liquidationaddresses.ListParams{})
	if err != nil {
		t.Fatalf("ListAcrossCustomers: %v", err)
	}
	got := onlyRequest(t, server)
	assertRoute(t, got, http.MethodGet, listAcrossPath, "")
	assertIdempotencyKey(t, got, "")
	assertJSONBody(t, got.Body, "")
	assertFixturePage(t, page)
}

func TestListQuery(t *testing.T) {
	lists := []struct {
		name string
		path string
		list func(*liquidationaddresses.Service, liquidationaddresses.ListParams) error
	}{
		{name: "List", path: listPath, list: func(service *liquidationaddresses.Service, params liquidationaddresses.ListParams) error {
			_, err := service.List(t.Context(), listCustomerID, params)
			return err
		}},
		{name: "ListAcrossCustomers", path: listAcrossPath, list: func(service *liquidationaddresses.Service, params liquidationaddresses.ListParams) error {
			_, err := service.ListAcrossCustomers(t.Context(), params)
			return err
		}},
	}
	cases := []struct {
		name   string
		cursor shared.CursorParams
		want   string
	}{
		{name: "ending_before", cursor: shared.CursorParams{Limit: 5, EndingBefore: "la_1"}, want: "ending_before=la_1&limit=5"},
		{name: "starting_after", cursor: shared.CursorParams{StartingAfter: "la_9"}, want: "starting_after=la_9"},
	}
	for _, list := range lists {
		for _, testCase := range cases {
			t.Run(list.name+"/"+testCase.name, func(t *testing.T) {
				service, server := newService(t, listRoutes())

				if err := list.list(service, liquidationaddresses.ListParams{CursorParams: testCase.cursor}); err != nil {
					t.Fatalf("%s: %v", list.name, err)
				}
				got := onlyRequest(t, server)
				assertRoute(t, got, http.MethodGet, list.path, testCase.want)
				assertIdempotencyKey(t, got, "")
				assertJSONBody(t, got.Body, "")
			})
		}
	}
}

// iterator is one of the two iterators under test, bound to listCustomerID
// where it needs a customer.
type iterator struct {
	name string
	path string
	all  func(*liquidationaddresses.Service, liquidationaddresses.ListParams) iter.Seq2[liquidationaddresses.LiquidationAddress, error]
}

// iterators returns All on listCustomerID and AllAcrossCustomers.
func iterators(t *testing.T) []iterator {
	return []iterator{
		{name: "All", path: listPath, all: func(service *liquidationaddresses.Service, params liquidationaddresses.ListParams) iter.Seq2[liquidationaddresses.LiquidationAddress, error] {
			return service.All(t.Context(), listCustomerID, params)
		}},
		{name: "AllAcrossCustomers", path: listAcrossPath, all: func(service *liquidationaddresses.Service, params liquidationaddresses.ListParams) iter.Seq2[liquidationaddresses.LiquidationAddress, error] {
			return service.AllAcrossCustomers(t.Context(), params)
		}},
	}
}
