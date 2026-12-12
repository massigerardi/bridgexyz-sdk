package staticmemos_test

import (
	"iter"
	"net/http"
	"testing"

	"github.com/shopspring/decimal"

	"github.com/massigerardi/bridgexyz-sdk/internal/fakeserver"
	"github.com/massigerardi/bridgexyz-sdk/shared"
	"github.com/massigerardi/bridgexyz-sdk/staticmemos"
)

const (
	listFixture      = "spec/staticmemos/list.json"
	listEmptyFixture = "spec/staticmemos/list_empty.json"
	listCustomerID   = "cus_1"
	listPath         = "/customers/" + listCustomerID + "/static_memos"
	listAcrossPath   = "/static_memos"
)

// listRoutes serves fixture on the list of listCustomerID and on the list
// across customers.
func listRoutes(fixture string) map[string]fakeserver.Route {
	return map[string]fakeserver.Route{
		"GET " + listPath:       {Status: 200, Fixture: fixture},
		"GET " + listAcrossPath: {Status: 200, Fixture: fixture},
	}
}

// assertFixturePage fails unless page holds the list fixture: count 1 and
// the one memo of the create fixture, with non-empty RawJSON.
func assertFixturePage(t *testing.T, page *shared.Page[staticmemos.StaticMemo]) {
	t.Helper()
	if page.Count != 1 || len(page.Data) != 1 {
		t.Fatalf("page = Count %d, %d items, want Count 1 and 1 item", page.Count, len(page.Data))
	}
	memo := page.Data[0]
	if memo.ID != "59waova4hbt1vhabj3jo7don6j1mj5peq8i8rhc5l1" {
		t.Errorf("ID = %q, want the fixture id", memo.ID)
	}
	if memo.CustomerID != "" || memo.Status != "" {
		t.Errorf("CustomerID, Status = %q, %q, want both empty as in the fixture", memo.CustomerID, memo.Status)
	}
	instructions := memo.SourceDepositInstructions
	if instructions.Currency != shared.CurrencyUSD || instructions.DepositMessage != "EXAMPLE_MEMO_MESSAGE" {
		t.Errorf("instructions = %q with message %q, want usd with EXAMPLE_MEMO_MESSAGE", instructions.Currency, instructions.DepositMessage)
	}
	if instructions.BankAccountNumber != "X1" || instructions.BankRoutingNumber != "X2" {
		t.Errorf("BankAccountNumber, BankRoutingNumber = %q, %q, want X1, X2", instructions.BankAccountNumber, instructions.BankRoutingNumber)
	}
	destination := memo.Destination
	if destination.Currency != shared.CurrencyUSDC || destination.PaymentRail != shared.PaymentRailPolygon || destination.Address != "0xdeadbeef" {
		t.Errorf("Destination = %s on %s to %q, want usdc on polygon to 0xdeadbeef", destination.Currency, destination.PaymentRail, destination.Address)
	}
	if memo.DeveloperFeePercent == nil || !memo.DeveloperFeePercent.Equal(decimal.RequireFromString("0.1")) {
		t.Errorf("DeveloperFeePercent = %v, want 0.1", memo.DeveloperFeePercent)
	}
	if memo.CreatedAt.IsZero() {
		t.Error("CreatedAt is zero, want the fixture time")
	}
	if len(memo.RawJSON()) == 0 {
		t.Error("RawJSON() is empty, want the item bytes")
	}
}

func TestList(t *testing.T) {
	service, server := newService(t, listRoutes(listFixture))

	page, err := service.List(t.Context(), listCustomerID, staticmemos.ListParams{})
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	got := onlyRequest(t, server)
	assertRoute(t, got, http.MethodGet, listPath, "")
	assertIdempotencyKey(t, got, "")
	assertBody(t, got.Body, "")
	assertFixturePage(t, page)
}

func TestListAcrossCustomers(t *testing.T) {
	service, server := newService(t, listRoutes(listFixture))

	page, err := service.ListAcrossCustomers(t.Context(), staticmemos.ListParams{})
	if err != nil {
		t.Fatalf("ListAcrossCustomers: %v", err)
	}
	got := onlyRequest(t, server)
	assertRoute(t, got, http.MethodGet, listAcrossPath, "")
	assertIdempotencyKey(t, got, "")
	assertBody(t, got.Body, "")
	assertFixturePage(t, page)
}

// listPage is one of the two page methods under test, bound to
// listCustomerID where it needs a customer.
type listPage struct {
	name string
	path string
	list func(*staticmemos.Service, staticmemos.ListParams) (*shared.Page[staticmemos.StaticMemo], error)
}

// listPages returns List on listCustomerID and ListAcrossCustomers.
func listPages(t *testing.T) []listPage {
	return []listPage{
		{name: "List", path: listPath, list: func(service *staticmemos.Service, params staticmemos.ListParams) (*shared.Page[staticmemos.StaticMemo], error) {
			return service.List(t.Context(), listCustomerID, params)
		}},
		{name: "ListAcrossCustomers", path: listAcrossPath, list: func(service *staticmemos.Service, params staticmemos.ListParams) (*shared.Page[staticmemos.StaticMemo], error) {
			return service.ListAcrossCustomers(t.Context(), params)
		}},
	}
}

func TestListQuery(t *testing.T) {
	cases := []struct {
		name   string
		params staticmemos.ListParams
		want   string
	}{
		{name: "nothing set", params: staticmemos.ListParams{}, want: ""},
		{name: "limit", params: staticmemos.ListParams{CursorParams: shared.CursorParams{Limit: 2}}, want: "limit=2"},
		{
			name:   "starting_after",
			params: staticmemos.ListParams{Status: shared.VirtualAccountActivationStatusActivated, CursorParams: shared.CursorParams{Limit: 2, StartingAfter: "sm_1"}},
			want:   "limit=2&starting_after=sm_1&status=activated",
		},
		{
			name:   "ending_before",
			params: staticmemos.ListParams{Status: shared.VirtualAccountActivationStatusDeactivated, CursorParams: shared.CursorParams{EndingBefore: "sm_1"}},
			want:   "ending_before=sm_1&status=deactivated",
		},
		{name: "unknown status", params: staticmemos.ListParams{Status: "paused"}, want: "status=paused"},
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
				assertBody(t, got.Body, "")
			})
		}
	}
}

// listIterator is one of the two iterators under test, bound to
// listCustomerID where it needs a customer.
type listIterator struct {
	name string
	path string
	all  func(*staticmemos.Service, staticmemos.ListParams) iter.Seq2[staticmemos.StaticMemo, error]
}

// listIterators returns All on listCustomerID and AllAcrossCustomers.
func listIterators(t *testing.T) []listIterator {
	return []listIterator{
		{name: "All", path: listPath, all: func(service *staticmemos.Service, params staticmemos.ListParams) iter.Seq2[staticmemos.StaticMemo, error] {
			return service.All(t.Context(), listCustomerID, params)
		}},
		{name: "AllAcrossCustomers", path: listAcrossPath, all: func(service *staticmemos.Service, params staticmemos.ListParams) iter.Seq2[staticmemos.StaticMemo, error] {
			return service.AllAcrossCustomers(t.Context(), params)
		}},
	}
}

func TestListEmpty(t *testing.T) {
	for _, page := range listPages(t) {
		t.Run(page.name, func(t *testing.T) {
			service, _ := newService(t, listRoutes(listEmptyFixture))

			got, err := page.list(service, staticmemos.ListParams{})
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

			for memo, err := range iterator.all(service, staticmemos.ListParams{}) {
				t.Errorf("yielded %s, %v; want nothing", memo.ID, err)
			}
			assertRoute(t, onlyRequest(t, server), http.MethodGet, iterator.path, "limit=100")
		})
	}
}
