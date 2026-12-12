package externalaccounts_test

import (
	"encoding/json"
	"errors"
	"iter"
	"net/http"
	"reflect"
	"slices"
	"strconv"
	"testing"

	"github.com/massigerardi/bridgexyz-sdk/externalaccounts"
	"github.com/massigerardi/bridgexyz-sdk/internal/fakeserver"
	"github.com/massigerardi/bridgexyz-sdk/shared"
)

const (
	listFixture      = "sandbox/externalaccounts/list.json"
	listEmptyFixture = "spec/externalaccounts/list_empty.json"
	listCustomerID   = "cus_1"
	listPath         = "/customers/" + listCustomerID + "/external_accounts"
	listAcrossPath   = "/external_accounts"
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
	ID               string `json:"id"`
	AccountType      string `json:"account_type"`
	AccountOwnerName string `json:"account_owner_name"`
	BusinessName     string `json:"business_name"`
	Address          *struct {
		StreetLine1 string `json:"street_line_1"`
	} `json:"address"`
}

// listFixtureContent is the list fixture decoded without SDK types.
type listFixtureContent struct {
	count    int
	items    []listFixtureItem
	elements []json.RawMessage
}

// ids returns the fixture's item ids in order.
func (c listFixtureContent) ids() []string {
	ids := make([]string, 0, len(c.items))
	for _, item := range c.items {
		ids = append(ids, item.ID)
	}
	return ids
}

// decodeListFixture decodes the list fixture's count, items and item bytes,
// in fixture order.
func decodeListFixture(t *testing.T) listFixtureContent {
	t.Helper()
	var envelope struct {
		Count int               `json:"count"`
		Data  []json.RawMessage `json:"data"`
	}
	if err := json.Unmarshal(fixtureBytes(t, listFixture), &envelope); err != nil {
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

// accountIDs returns the ids of accounts in order.
func accountIDs(accounts []externalaccounts.ExternalAccount) []string {
	ids := make([]string, 0, len(accounts))
	for _, account := range accounts {
		ids = append(ids, account.ID)
	}
	return ids
}

// accountTypes returns the account types of accounts in order.
func accountTypes(accounts []externalaccounts.ExternalAccount) []string {
	types := make([]string, 0, len(accounts))
	for _, account := range accounts {
		types = append(types, string(account.AccountType))
	}
	return types
}

// assertFixturePage fails unless page holds the list fixture's count, ids
// and account types in order, and its first item's RawJSON decodes equal to
// the fixture's first element.
func assertFixturePage(t *testing.T, page *shared.Page[externalaccounts.ExternalAccount]) {
	t.Helper()
	want := decodeListFixture(t)
	if page.Count != want.count {
		t.Errorf("Count = %d, want %d", page.Count, want.count)
	}
	if ids := accountIDs(page.Data); !slices.Equal(ids, want.ids()) {
		t.Fatalf("Data ids = %v, want %v", ids, want.ids())
	}
	var wantTypes []string
	for _, item := range want.items {
		wantTypes = append(wantTypes, item.AccountType)
	}
	if types := accountTypes(page.Data); !slices.Equal(types, wantTypes) {
		t.Errorf("Data account types = %v, want %v", types, wantTypes)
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

	page, err := service.List(t.Context(), listCustomerID, externalaccounts.ListParams{})
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	got := onlyRequest(t, server)
	assertRoute(t, got, http.MethodGet, listPath, "")
	assertIdempotencyKey(t, got, "")
	assertJSONBody(t, got.Body, "")
	assertFixturePage(t, page)
}

func TestListQuery(t *testing.T) {
	cases := []struct {
		name   string
		cursor shared.CursorParams
		want   string
	}{
		{name: "starting_after", cursor: shared.CursorParams{Limit: 2, StartingAfter: "ea_1"}, want: "limit=2&starting_after=ea_1"},
		{name: "ending_before", cursor: shared.CursorParams{Limit: 2, EndingBefore: "ea_1"}, want: "ending_before=ea_1&limit=2"},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			service, server := newService(t, listRoutes(listFixture))

			if _, err := service.List(t.Context(), listCustomerID, externalaccounts.ListParams{CursorParams: testCase.cursor}); err != nil {
				t.Fatalf("List: %v", err)
			}
			assertRoute(t, onlyRequest(t, server), http.MethodGet, listPath, testCase.want)
		})
	}
}

func TestListAcrossCustomers(t *testing.T) {
	cases := []struct {
		name   string
		cursor shared.CursorParams
		want   string
	}{
		{name: "no params", want: ""},
		{name: "starting_after", cursor: shared.CursorParams{Limit: 2, StartingAfter: "ea_1"}, want: "limit=2&starting_after=ea_1"},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			service, server := newService(t, listRoutes(listFixture))

			page, err := service.ListAcrossCustomers(t.Context(), externalaccounts.ListParams{CursorParams: testCase.cursor})
			if err != nil {
				t.Fatalf("ListAcrossCustomers: %v", err)
			}
			got := onlyRequest(t, server)
			assertRoute(t, got, http.MethodGet, listAcrossPath, testCase.want)
			assertIdempotencyKey(t, got, "")
			assertJSONBody(t, got.Body, "")
			assertFixturePage(t, page)
		})
	}
}

// iterator is one of the two iterators under test, bound to listCustomerID
// where it needs a customer.
type iterator struct {
	name string
	path string
	all  func(*externalaccounts.Service, externalaccounts.ListParams) iter.Seq2[externalaccounts.ExternalAccount, error]
}

// iterators returns All on listCustomerID and AllAcrossCustomers.
func iterators(t *testing.T) []iterator {
	return []iterator{
		{name: "All", path: listPath, all: func(service *externalaccounts.Service, params externalaccounts.ListParams) iter.Seq2[externalaccounts.ExternalAccount, error] {
			return service.All(t.Context(), listCustomerID, params)
		}},
		{name: "AllAcrossCustomers", path: listAcrossPath, all: func(service *externalaccounts.Service, params externalaccounts.ListParams) iter.Seq2[externalaccounts.ExternalAccount, error] {
			return service.AllAcrossCustomers(t.Context(), params)
		}},
	}
}

func TestAll(t *testing.T) {
	want := decodeListFixture(t)
	for _, iterator := range iterators(t) {
		t.Run(iterator.name, func(t *testing.T) {
			service, server := newService(t, listRoutes(listFixture))
			params := externalaccounts.ListParams{CursorParams: shared.CursorParams{Limit: len(want.items)}}

			var ids []string
			var errs []error
			for account, err := range iterator.all(service, params) {
				if err != nil {
					errs = append(errs, err)
					continue
				}
				ids = append(ids, account.ID)
			}
			// The fake server answers both fetches with the same full page,
			// so its items are yielded twice before the iterator sees the
			// repeated cursor.
			if wantIDs := slices.Concat(want.ids(), want.ids()); !slices.Equal(ids, wantIDs) {
				t.Errorf("ids = %v, want %v", ids, wantIDs)
			}
			if len(errs) != 1 || !errors.Is(errs[0], shared.ErrCursorStalled) {
				t.Errorf("errors = %v, want exactly [shared.ErrCursorStalled]", errs)
			}
			recorded := server.Recorded()
			if len(recorded) != 2 {
				t.Fatalf("recorded %d requests, want 2", len(recorded))
			}
			limit := "limit=" + strconv.Itoa(len(want.items))
			assertRoute(t, recorded[0], http.MethodGet, iterator.path, limit)
			assertRoute(t, recorded[1], http.MethodGet, iterator.path, limit+"&starting_after="+want.items[len(want.items)-1].ID)
			for _, request := range recorded {
				assertIdempotencyKey(t, request, "")
			}
		})
	}
}

func TestAllEmpty(t *testing.T) {
	t.Run("List", func(t *testing.T) {
		service, _ := newService(t, listRoutes(listEmptyFixture))

		page, err := service.List(t.Context(), listCustomerID, externalaccounts.ListParams{})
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

			for account, err := range iterator.all(service, externalaccounts.ListParams{}) {
				t.Errorf("yielded %s, %v; want nothing", account.ID, err)
			}
			assertRoute(t, onlyRequest(t, server), http.MethodGet, iterator.path, "limit=100")
		})
	}
}
