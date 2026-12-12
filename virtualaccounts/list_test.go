package virtualaccounts_test

import (
	"encoding/json"
	"iter"
	"net/http"
	"slices"
	"testing"

	"github.com/massigerardi/bridgexyz-sdk/internal/fakeserver"
	"github.com/massigerardi/bridgexyz-sdk/shared"
	"github.com/massigerardi/bridgexyz-sdk/virtualaccounts"
)

const (
	listFixture      = "sandbox/virtualaccounts/list.json"
	listEmptyFixture = "spec/virtualaccounts/list_empty.json"
	listCustomerID   = "cus_1"
	listPath         = "/customers/" + listCustomerID + "/virtual_accounts"
	listAcrossPath   = "/virtual_accounts"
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
	ID          string `json:"id"`
	Status      string `json:"status"`
	Destination struct {
		Address string `json:"address"`
	} `json:"destination"`
	SourceDepositInstructions struct {
		BankAccountNumber string `json:"bank_account_number"`
		BankRoutingNumber string `json:"bank_routing_number"`
		IBAN              string `json:"iban"`
	} `json:"source_deposit_instructions"`
}

// listFixtureContent is the list fixture decoded without SDK types.
type listFixtureContent struct {
	count int
	items []listFixtureItem
}

// decodeListFixture decodes the list fixture's count and items, in fixture
// order.
func decodeListFixture(t *testing.T) listFixtureContent {
	t.Helper()
	var envelope struct {
		Count int               `json:"count"`
		Data  []listFixtureItem `json:"data"`
	}
	if err := json.Unmarshal(fixtureBytes(t, listFixture), &envelope); err != nil {
		t.Fatalf("decode fixture: %v", err)
	}
	return listFixtureContent{count: envelope.Count, items: envelope.Data}
}

// assertFixturePage fails unless page holds the list fixture's count, ids
// and statuses in fixture order, each item with non-empty RawJSON.
func assertFixturePage(t *testing.T, page *shared.Page[virtualaccounts.VirtualAccount]) {
	t.Helper()
	want := decodeListFixture(t)
	if page.Count != want.count {
		t.Errorf("Count = %d, want %d", page.Count, want.count)
	}
	var wantIDs, wantStatuses, ids, statuses []string
	for _, item := range want.items {
		wantIDs = append(wantIDs, item.ID)
		wantStatuses = append(wantStatuses, item.Status)
	}
	for _, account := range page.Data {
		ids = append(ids, account.ID)
		statuses = append(statuses, string(account.Status))
		if len(account.RawJSON()) == 0 {
			t.Errorf("account %s has empty RawJSON()", account.ID)
		}
	}
	if !slices.Equal(ids, wantIDs) {
		t.Errorf("Data ids = %v, want %v", ids, wantIDs)
	}
	if !slices.Equal(statuses, wantStatuses) {
		t.Errorf("Data statuses = %v, want %v", statuses, wantStatuses)
	}
}

func TestList(t *testing.T) {
	service, server := newService(t, listRoutes(listFixture))

	page, err := service.List(t.Context(), listCustomerID, virtualaccounts.ListParams{})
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
	service, server := newService(t, listRoutes(listFixture))

	page, err := service.ListAcrossCustomers(t.Context(), virtualaccounts.ListParams{})
	if err != nil {
		t.Fatalf("ListAcrossCustomers: %v", err)
	}
	got := onlyRequest(t, server)
	assertRoute(t, got, http.MethodGet, listAcrossPath, "")
	assertIdempotencyKey(t, got, "")
	assertJSONBody(t, got.Body, "")
	assertFixturePage(t, page)
}

// listPage is one of the two page methods under test, bound to
// listCustomerID where it needs a customer.
type listPage struct {
	name string
	path string
	list func(*virtualaccounts.Service, virtualaccounts.ListParams) (*shared.Page[virtualaccounts.VirtualAccount], error)
}

// listPages returns List on listCustomerID and ListAcrossCustomers.
func listPages(t *testing.T) []listPage {
	return []listPage{
		{name: "List", path: listPath, list: func(service *virtualaccounts.Service, params virtualaccounts.ListParams) (*shared.Page[virtualaccounts.VirtualAccount], error) {
			return service.List(t.Context(), listCustomerID, params)
		}},
		{name: "ListAcrossCustomers", path: listAcrossPath, list: func(service *virtualaccounts.Service, params virtualaccounts.ListParams) (*shared.Page[virtualaccounts.VirtualAccount], error) {
			return service.ListAcrossCustomers(t.Context(), params)
		}},
	}
}

func TestListQuery(t *testing.T) {
	cases := []struct {
		name   string
		params virtualaccounts.ListParams
		want   string
	}{
		{
			name:   "starting_after",
			params: virtualaccounts.ListParams{Status: shared.VirtualAccountActivationStatusActivated, CursorParams: shared.CursorParams{Limit: 2, StartingAfter: "va_1"}},
			want:   "limit=2&starting_after=va_1&status=activated",
		},
		{
			name:   "ending_before",
			params: virtualaccounts.ListParams{Status: shared.VirtualAccountActivationStatusActivated, CursorParams: shared.CursorParams{Limit: 2, EndingBefore: "va_1"}},
			want:   "ending_before=va_1&limit=2&status=activated",
		},
		{
			name:   "unknown status",
			params: virtualaccounts.ListParams{Status: "paused"},
			want:   "status=paused",
		},
	}
	for _, page := range listPages(t) {
		for _, testCase := range cases {
			t.Run(page.name+"/"+testCase.name, func(t *testing.T) {
				service, server := newService(t, listRoutes(listFixture))

				if _, err := page.list(service, testCase.params); err != nil {
					t.Fatalf("%s: %v", page.name, err)
				}
				got := onlyRequest(t, server)
				assertRoute(t, got, http.MethodGet, page.path, testCase.want)
				assertIdempotencyKey(t, got, "")
			})
		}
	}
}

// listIterator is one of the two iterators under test, bound to
// listCustomerID where it needs a customer.
type listIterator struct {
	name string
	path string
	all  func(*virtualaccounts.Service, virtualaccounts.ListParams) iter.Seq2[virtualaccounts.VirtualAccount, error]
}

// listIterators returns All on listCustomerID and AllAcrossCustomers.
func listIterators(t *testing.T) []listIterator {
	return []listIterator{
		{name: "All", path: listPath, all: func(service *virtualaccounts.Service, params virtualaccounts.ListParams) iter.Seq2[virtualaccounts.VirtualAccount, error] {
			return service.All(t.Context(), listCustomerID, params)
		}},
		{name: "AllAcrossCustomers", path: listAcrossPath, all: func(service *virtualaccounts.Service, params virtualaccounts.ListParams) iter.Seq2[virtualaccounts.VirtualAccount, error] {
			return service.AllAcrossCustomers(t.Context(), params)
		}},
	}
}

func TestListEmpty(t *testing.T) {
	for _, page := range listPages(t) {
		t.Run(page.name, func(t *testing.T) {
			service, _ := newService(t, listRoutes(listEmptyFixture))

			got, err := page.list(service, virtualaccounts.ListParams{})
			if err != nil {
				t.Fatalf("%s: %v", page.name, err)
			}
			if got.Count != 0 || len(got.Data) != 0 {
				t.Errorf("page = Count %d, %d items, want Count 0 and no items", got.Count, len(got.Data))
			}
		})
	}
	for _, iterator := range listIterators(t) {
		t.Run(iterator.name, func(t *testing.T) {
			service, server := newService(t, listRoutes(listEmptyFixture))

			for account, err := range iterator.all(service, virtualaccounts.ListParams{}) {
				t.Errorf("yielded %s, %v; want nothing", account.ID, err)
			}
			assertRoute(t, onlyRequest(t, server), http.MethodGet, iterator.path, "limit=100")
		})
	}
}
