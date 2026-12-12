package virtualaccounts_test

import (
	"net/http"
	"slices"
	"testing"
	"time"

	"github.com/massigerardi/bridgexyz-sdk/internal/fakeserver"
	"github.com/massigerardi/bridgexyz-sdk/shared"
	"github.com/massigerardi/bridgexyz-sdk/virtualaccounts"
)

const (
	historyAcrossFixture = "sandbox/virtualaccounts/history_across.json"
	historyAcrossPath    = "/virtual_accounts/history"
)

// historyAcrossRoutes serves fixture on the all-customer history, with no
// request body expected.
func historyAcrossRoutes(fixture string) map[string]fakeserver.Route {
	return map[string]fakeserver.Route{"GET " + historyAcrossPath: {Status: 200, Fixture: fixture, ExpectEmptyBody: true}}
}

func TestListHistoryAcrossCustomers(t *testing.T) {
	service, server := newService(t, historyAcrossRoutes(historyAcrossFixture))

	page, err := service.ListHistoryAcrossCustomers(t.Context(), virtualaccounts.HistoryAcrossCustomersListParams{})
	if err != nil {
		t.Fatalf("ListHistoryAcrossCustomers: %v", err)
	}
	got := onlyRequest(t, server)
	assertRoute(t, got, http.MethodGet, historyAcrossPath, "")
	assertIdempotencyKey(t, got, "")

	items, elements := decodeHistoryFixture(t, historyAcrossFixture)
	if len(items) != 6 || len(page.Data) != len(items) {
		t.Fatalf("len(Data) = %d, fixture items = %d, want 6", len(page.Data), len(items))
	}
	for index, event := range page.Data {
		want := items[index]
		if event.ID != want.ID || string(event.Type) != want.Type || event.VirtualAccountID != want.VirtualAccountID {
			t.Errorf("item %d = %s %s on %s, want %s %s on %s", index, event.ID, event.Type, event.VirtualAccountID,
				want.ID, want.Type, want.VirtualAccountID)
		}
		assertJSONBody(t, event.RawJSON(), string(elements[index]))
	}
}

func TestListHistoryAcrossCustomersQuery(t *testing.T) {
	cases := []struct {
		name     string
		params   virtualaccounts.HistoryAcrossCustomersListParams
		rawQuery string
	}{
		{
			name: "updated after, event type and limit",
			params: virtualaccounts.HistoryAcrossCustomersListParams{
				CursorParams:   shared.CursorParams{Limit: 100},
				HistoryFilters: virtualaccounts.HistoryFilters{EventType: virtualaccounts.EventTypeFundsReceived},
				UpdatedAfter:   time.UnixMilli(1794247890144),
			},
			rawQuery: "event_type=funds_received&limit=100&updated_after_ms=1794247890144",
		},
		{
			name:     "updated before",
			params:   virtualaccounts.HistoryAcrossCustomersListParams{UpdatedBefore: time.UnixMilli(1794247990144)},
			rawQuery: "updated_before_ms=1794247990144",
		},
		{
			name:     "deposit ids",
			params:   virtualaccounts.HistoryAcrossCustomersListParams{HistoryFilters: virtualaccounts.HistoryFilters{DepositIDs: []string{"d1", "d2"}}},
			rawQuery: "deposit_ids%5B%5D=d1&deposit_ids%5B%5D=d2",
		},
		{
			name:     "deposit id",
			params:   virtualaccounts.HistoryAcrossCustomersListParams{HistoryFilters: virtualaccounts.HistoryFilters{DepositID: "d1"}},
			rawQuery: "deposit_id=d1",
		},
		{
			name:     "tx hash",
			params:   virtualaccounts.HistoryAcrossCustomersListParams{HistoryFilters: virtualaccounts.HistoryFilters{TxHash: "h1"}},
			rawQuery: "tx_hash=h1",
		},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			service, server := newService(t, historyAcrossRoutes(historyAcrossFixture))

			if _, err := service.ListHistoryAcrossCustomers(t.Context(), testCase.params); err != nil {
				t.Fatalf("ListHistoryAcrossCustomers: %v", err)
			}
			got := onlyRequest(t, server)
			assertRoute(t, got, http.MethodGet, historyAcrossPath, testCase.rawQuery)
			assertIdempotencyKey(t, got, "")
		})
	}
}

func TestHistoryAcrossCustomersValidate(t *testing.T) {
	after := time.UnixMilli(1794247890144)
	before := time.UnixMilli(1794247990144)
	accepted := []struct {
		name     string
		params   virtualaccounts.HistoryAcrossCustomersListParams
		rawQuery string
	}{
		{"starting after", virtualaccounts.HistoryAcrossCustomersListParams{CursorParams: shared.CursorParams{StartingAfter: "ev_1"}}, "starting_after=ev_1"},
		{"ending before", virtualaccounts.HistoryAcrossCustomersListParams{CursorParams: shared.CursorParams{EndingBefore: "ev_1"}}, "ending_before=ev_1"},
		{"updated after", virtualaccounts.HistoryAcrossCustomersListParams{UpdatedAfter: after}, "updated_after_ms=1794247890144"},
		{"updated before", virtualaccounts.HistoryAcrossCustomersListParams{UpdatedBefore: before}, "updated_before_ms=1794247990144"},
	}
	for _, testCase := range accepted {
		t.Run(testCase.name, func(t *testing.T) {
			if err := testCase.params.Validate(); err != nil {
				t.Fatalf("Validate() = %v, want nil", err)
			}
			service, server := newService(t, historyAcrossRoutes(historyAcrossFixture))
			if _, err := service.ListHistoryAcrossCustomers(t.Context(), testCase.params); err != nil {
				t.Fatalf("ListHistoryAcrossCustomers: %v", err)
			}
			assertRoute(t, onlyRequest(t, server), http.MethodGet, historyAcrossPath, testCase.rawQuery)
		})
	}

	refused := []struct {
		name   string
		params virtualaccounts.HistoryAcrossCustomersListParams
		field  string
	}{
		{
			name: "starting after and updated after", field: "updated_after_ms",
			params: virtualaccounts.HistoryAcrossCustomersListParams{CursorParams: shared.CursorParams{StartingAfter: "ev_1"}, UpdatedAfter: after},
		},
		{
			name: "ending before and updated before", field: "updated_after_ms",
			params: virtualaccounts.HistoryAcrossCustomersListParams{CursorParams: shared.CursorParams{EndingBefore: "ev_1"}, UpdatedBefore: before},
		},
		{
			name: "starting after and updated before", field: "updated_after_ms",
			params: virtualaccounts.HistoryAcrossCustomersListParams{CursorParams: shared.CursorParams{StartingAfter: "ev_1"}, UpdatedBefore: before},
		},
		{
			name: "updated after and updated before", field: "updated_after_ms",
			params: virtualaccounts.HistoryAcrossCustomersListParams{UpdatedAfter: after, UpdatedBefore: before},
		},
		{
			name: "starting after and ending before", field: "starting_after",
			params: virtualaccounts.HistoryAcrossCustomersListParams{CursorParams: shared.CursorParams{StartingAfter: "ev_1", EndingBefore: "ev_2"}},
		},
		{
			name: "deposit id and deposit ids", field: "deposit_ids",
			params: virtualaccounts.HistoryAcrossCustomersListParams{HistoryFilters: virtualaccounts.HistoryFilters{DepositID: "d1", DepositIDs: []string{"d2"}}},
		},
		{
			name: "limit above 100", field: "limit",
			params: virtualaccounts.HistoryAcrossCustomersListParams{CursorParams: shared.CursorParams{Limit: 101}},
		},
	}
	for _, testCase := range refused {
		t.Run(testCase.name, func(t *testing.T) {
			assertValidation(t, testCase.params.Validate(), testCase.field)
			service, server := newService(t, historyAcrossRoutes(historyAcrossFixture))

			page, err := service.ListHistoryAcrossCustomers(t.Context(), testCase.params)
			if page != nil {
				t.Errorf("ListHistoryAcrossCustomers page = %v, want nil", page)
			}
			assertValidation(t, err, testCase.field)
			assertNoRequests(t, server)
		})
	}
}

func TestAllHistoryAcrossCustomersPages(t *testing.T) {
	var recorded []pagedRequest
	service := historyPagingService(t, &recorded)
	params := virtualaccounts.HistoryAcrossCustomersListParams{
		CursorParams:   shared.CursorParams{Limit: 1},
		HistoryFilters: virtualaccounts.HistoryFilters{EventType: virtualaccounts.EventTypeFundsReceived},
	}

	var ids []string
	for event, err := range service.AllHistoryAcrossCustomers(t.Context(), params) {
		if err != nil {
			t.Fatalf("iteration error: %v", err)
		}
		ids = append(ids, event.ID)
	}
	if want := []string{"ev_3", "ev_2", "ev_1"}; !slices.Equal(ids, want) {
		t.Errorf("ids = %v, want %v", ids, want)
	}
	wantQueries := []string{
		"event_type=funds_received&limit=1",
		"event_type=funds_received&limit=1&starting_after=ev_3",
		"event_type=funds_received&limit=1&starting_after=ev_2",
		"event_type=funds_received&limit=1&starting_after=ev_1",
	}
	if len(recorded) != len(wantQueries) {
		t.Fatalf("sent %d requests, want %d", len(recorded), len(wantQueries))
	}
	for index, request := range recorded {
		if request.path != "/v0"+historyAcrossPath || request.rawQuery != wantQueries[index] {
			t.Errorf("request %d = %s?%s, want /v0%s?%s", index, request.path, request.rawQuery, historyAcrossPath, wantQueries[index])
		}
		if request.idempotencyKey {
			t.Errorf("request %d carries an Idempotency-Key, want none", index)
		}
	}
}

func TestAllHistoryAcrossCustomersRefusals(t *testing.T) {
	for field, params := range map[string]virtualaccounts.HistoryAcrossCustomersListParams{
		"starting_after":    {CursorParams: shared.CursorParams{StartingAfter: "ev_1"}},
		"ending_before":     {CursorParams: shared.CursorParams{EndingBefore: "ev_1"}},
		"updated_after_ms":  {UpdatedAfter: time.UnixMilli(1794247890144)},
		"updated_before_ms": {UpdatedBefore: time.UnixMilli(1794247990144)},
	} {
		t.Run(field, func(t *testing.T) {
			service, server := newService(t, historyAcrossRoutes(historyAcrossFixture))

			assertOneHistoryRefusal(t, service.AllHistoryAcrossCustomers(t.Context(), params), field)
			assertNoRequests(t, server)
		})
	}
}

func TestAllHistoryAcrossCustomersEmpty(t *testing.T) {
	service, server := newService(t, historyAcrossRoutes(listEmptyFixture))

	for event, err := range service.AllHistoryAcrossCustomers(t.Context(), virtualaccounts.HistoryAcrossCustomersListParams{}) {
		t.Errorf("yielded %v, %v, want nothing", event, err)
	}
	got := onlyRequest(t, server)
	assertRoute(t, got, http.MethodGet, historyAcrossPath, "limit=100")
	assertIdempotencyKey(t, got, "")
}
