package virtualaccounts_test

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/massigerardi/bridgexyz-sdk/internal/fakeserver"
	"github.com/massigerardi/bridgexyz-sdk/shared"
	"github.com/massigerardi/bridgexyz-sdk/virtualaccounts"
)

const (
	historyFixture     = "sandbox/virtualaccounts/history.json"
	historySpecFixture = "spec/virtualaccounts/history.json"
	historyPath        = "/customers/cus_1/virtual_accounts/va_1/history"
)

// historyRoutes serves fixture on the history of va_1 of cus_1, with no
// request body expected.
func historyRoutes(fixture string) map[string]fakeserver.Route {
	return map[string]fakeserver.Route{"GET " + historyPath: {Status: 200, Fixture: fixture, ExpectEmptyBody: true}}
}

// historyFixtureItem holds the fields of a history fixture item the tests
// read, decoded without SDK types.
type historyFixtureItem struct {
	ID               string `json:"id"`
	Type             string `json:"type"`
	VirtualAccountID string `json:"virtual_account_id"`
}

// decodeHistoryFixture decodes the items and item bytes of the history
// fixture name, in fixture order.
func decodeHistoryFixture(t *testing.T, name string) ([]historyFixtureItem, []json.RawMessage) {
	t.Helper()
	var envelope struct {
		Data []json.RawMessage `json:"data"`
	}
	if err := json.Unmarshal(fixtureBytes(t, name), &envelope); err != nil {
		t.Fatalf("decode %s: %v", name, err)
	}
	items := make([]historyFixtureItem, len(envelope.Data))
	for index, element := range envelope.Data {
		if err := json.Unmarshal(element, &items[index]); err != nil {
			t.Fatalf("decode %s item %d: %v", name, index, err)
		}
	}
	return items, envelope.Data
}

func TestListHistory(t *testing.T) {
	service, server := newService(t, historyRoutes(historyFixture))

	page, err := service.ListHistory(t.Context(), "cus_1", "va_1", virtualaccounts.HistoryListParams{})
	if err != nil {
		t.Fatalf("ListHistory: %v", err)
	}
	got := onlyRequest(t, server)
	assertRoute(t, got, http.MethodGet, historyPath, "")
	assertIdempotencyKey(t, got, "")

	items, elements := decodeHistoryFixture(t, historyFixture)
	if len(items) != 6 || len(page.Data) != len(items) {
		t.Fatalf("len(Data) = %d, fixture items = %d, want 6", len(page.Data), len(items))
	}
	for index, event := range page.Data {
		want := items[index]
		if event.ID != want.ID || string(event.Type) != want.Type || event.VirtualAccountID != want.VirtualAccountID {
			t.Errorf("item %d = %s %s on %s, want %s %s on %s", index, event.ID, event.Type, event.VirtualAccountID,
				want.ID, want.Type, want.VirtualAccountID)
		}
		if event.ID == "" || event.Type == "" || event.VirtualAccountID == "" {
			t.Errorf("item %d has an empty ID, Type or VirtualAccountID", index)
		}
		if len(event.RawJSON()) == 0 {
			t.Errorf("item %d RawJSON() is empty", index)
		}
		assertJSONBody(t, event.RawJSON(), string(elements[index]))
	}
}

func TestListHistoryFilters(t *testing.T) {
	cases := []struct {
		name     string
		params   virtualaccounts.HistoryListParams
		rawQuery string
	}{
		{
			name: "every filter",
			params: virtualaccounts.HistoryListParams{
				CursorParams: shared.CursorParams{Limit: 5},
				HistoryFilters: virtualaccounts.HistoryFilters{
					DepositIDs: []string{"d1", "d2"}, TxHash: "h1", EventType: virtualaccounts.EventTypeFundsReceived,
				},
			},
			rawQuery: "deposit_ids%5B%5D=d1&deposit_ids%5B%5D=d2&event_type=funds_received&limit=5&tx_hash=h1",
		},
		{
			name:     "deposit id",
			params:   virtualaccounts.HistoryListParams{HistoryFilters: virtualaccounts.HistoryFilters{DepositID: "d1"}},
			rawQuery: "deposit_id=d1",
		},
		{
			name:     "event type outside the filter enum",
			params:   virtualaccounts.HistoryListParams{HistoryFilters: virtualaccounts.HistoryFilters{EventType: virtualaccounts.EventTypeFundsBelowThreshold}},
			rawQuery: "event_type=funds_below_threshold",
		},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			service, server := newService(t, historyRoutes(historyFixture))

			if _, err := service.ListHistory(t.Context(), "cus_1", "va_1", testCase.params); err != nil {
				t.Fatalf("ListHistory: %v", err)
			}
			got := onlyRequest(t, server)
			assertRoute(t, got, http.MethodGet, historyPath, testCase.rawQuery)
			assertIdempotencyKey(t, got, "")
		})
	}
}

func TestListHistoryRefusals(t *testing.T) {
	cases := []struct {
		name             string
		customerID       string
		virtualAccountID string
		params           virtualaccounts.HistoryListParams
		field            string
	}{
		{
			name: "deposit id and deposit ids", customerID: "cus_1", virtualAccountID: "va_1", field: "deposit_ids",
			params: virtualaccounts.HistoryListParams{HistoryFilters: virtualaccounts.HistoryFilters{DepositID: "d1", DepositIDs: []string{"d2"}}},
		},
		{
			name: "blank deposit ids entry", customerID: "cus_1", virtualAccountID: "va_1", field: "deposit_ids",
			params: virtualaccounts.HistoryListParams{HistoryFilters: virtualaccounts.HistoryFilters{DepositIDs: []string{"d1", ""}}},
		},
		{
			name: "limit above 100", customerID: "cus_1", virtualAccountID: "va_1", field: "limit",
			params: virtualaccounts.HistoryListParams{CursorParams: shared.CursorParams{Limit: 101}},
		},
		{
			name: "both cursors", customerID: "cus_1", virtualAccountID: "va_1", field: "starting_after",
			params: virtualaccounts.HistoryListParams{CursorParams: shared.CursorParams{StartingAfter: "ev_1", EndingBefore: "ev_2"}},
		},
		{name: "blank customer id", customerID: "", virtualAccountID: "va_1", field: "customer_id"},
		{name: "customer id with slash", customerID: "a/b", virtualAccountID: "va_1", field: "customer_id"},
		{name: "blank virtual account id", customerID: "cus_1", virtualAccountID: "", field: "virtual_account_id"},
		{name: "virtual account id with slash", customerID: "cus_1", virtualAccountID: "a/b", field: "virtual_account_id"},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			service, server := newService(t, historyRoutes(historyFixture))

			page, err := service.ListHistory(t.Context(), testCase.customerID, testCase.virtualAccountID, testCase.params)
			if page != nil {
				t.Errorf("ListHistory page = %v, want nil", page)
			}
			assertValidation(t, err, testCase.field)
			assertOneHistoryRefusal(t, service.AllHistory(t.Context(), testCase.customerID, testCase.virtualAccountID, testCase.params), testCase.field)
			assertNoRequests(t, server)
		})
	}
}

func TestHistoryFiltersValidate(t *testing.T) {
	for name, filters := range map[string]virtualaccounts.HistoryFilters{
		"none":         {},
		"deposit id":   {DepositID: "d1"},
		"deposit ids":  {DepositIDs: []string{"d1", "d2"}},
		"unknown type": {EventType: "zzz", TxHash: "h1"},
	} {
		if err := filters.Validate(); err != nil {
			t.Errorf("%s: Validate() = %v, want nil", name, err)
		}
	}
}
