package transfers_test

import (
	"net/http"
	"slices"
	"testing"

	"github.com/massigerardi/bridgexyz-sdk/internal/fakeserver"
	"github.com/massigerardi/bridgexyz-sdk/shared"
	"github.com/massigerardi/bridgexyz-sdk/transfers"
)

// pendingListPath is the route of the list of transfers with pending trades.
const pendingListPath = "/transfers/pending"

// pendingListRoutes serves the list fixture on GET /transfers/pending, with
// no request body expected.
func pendingListRoutes() map[string]fakeserver.Route {
	return map[string]fakeserver.Route{"GET " + pendingListPath: {Status: 200, Fixture: listFixture, ExpectEmptyBody: true}}
}

func TestListPending(t *testing.T) {
	service, server := newService(t, pendingListRoutes())

	page, err := service.ListPending(t.Context(), transfers.ListPendingParams{})
	if err != nil {
		t.Fatalf("ListPending: %v", err)
	}
	got := onlyRequest(t, server)
	assertRoute(t, got, http.MethodGet, pendingListPath, "")
	assertIdempotencyKey(t, got, "")

	items, elements := decodeListFixture(t)
	if page.Count != 2 || len(items) != 2 || len(page.Data) != len(items) {
		t.Fatalf("Count = %d, len(Data) = %d, fixture items = %d, want 2", page.Count, len(page.Data), len(items))
	}
	for index, transfer := range page.Data {
		want := items[index]
		if transfer.ID != want.ID || string(transfer.State) != want.State {
			t.Errorf("item %d = %s %s, want %s %s", index, transfer.ID, transfer.State, want.ID, want.State)
		}
		assertJSONBody(t, transfer.RawJSON(), string(elements[index]))
	}
}

func TestListPendingQuery(t *testing.T) {
	cases := []struct {
		name     string
		params   shared.CursorParams
		rawQuery string
	}{
		{"none", shared.CursorParams{}, ""},
		{"limit", shared.CursorParams{Limit: 5}, "limit=5"},
		{"starting after", shared.CursorParams{StartingAfter: "tr_1"}, "starting_after=tr_1"},
		{"ending before", shared.CursorParams{EndingBefore: "tr_1"}, "ending_before=tr_1"},
		{"limit and starting after", shared.CursorParams{Limit: 5, StartingAfter: "tr_1"}, "limit=5&starting_after=tr_1"},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			service, server := newService(t, pendingListRoutes())

			if _, err := service.ListPending(t.Context(), transfers.ListPendingParams{CursorParams: testCase.params}); err != nil {
				t.Fatalf("ListPending: %v", err)
			}
			got := onlyRequest(t, server)
			assertRoute(t, got, http.MethodGet, pendingListPath, testCase.rawQuery)
			assertIdempotencyKey(t, got, "")
		})
	}
}

func TestListPendingRefusals(t *testing.T) {
	cases := []struct {
		name   string
		params shared.CursorParams
		field  string
	}{
		{"limit above 100", shared.CursorParams{Limit: 101}, "limit"},
		{"negative limit", shared.CursorParams{Limit: -1}, "limit"},
		{"starting after and ending before", shared.CursorParams{StartingAfter: "tr_1", EndingBefore: "tr_2"}, "starting_after"},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			service, server := newService(t, pendingListRoutes())

			page, err := service.ListPending(t.Context(), transfers.ListPendingParams{CursorParams: testCase.params})
			if page != nil {
				t.Errorf("ListPending page = %v, want nil", page)
			}
			assertValidation(t, err, testCase.field)
			assertNoRequests(t, server)
		})
	}
}

func TestAllPending(t *testing.T) {
	var recorded []pagedRequest
	service := pagingService(t, &recorded)

	var ids []string
	for transfer, err := range service.AllPending(t.Context(), transfers.ListPendingParams{CursorParams: shared.CursorParams{Limit: 2}}) {
		if err != nil {
			t.Fatalf("iteration error: %v", err)
		}
		ids = append(ids, transfer.ID)
	}
	if want := []string{"tr_5", "tr_4", "tr_3"}; !slices.Equal(ids, want) {
		t.Errorf("ids = %v, want %v", ids, want)
	}
	wantQueries := []string{"limit=2", "limit=2&starting_after=tr_4"}
	if len(recorded) != len(wantQueries) {
		t.Fatalf("sent %d requests, want %d", len(recorded), len(wantQueries))
	}
	const wantPath = "/v0/transfers/pending"
	for index, request := range recorded {
		if request.path != wantPath || request.rawQuery != wantQueries[index] {
			t.Errorf("request %d = %s?%s, want %s?%s", index, request.path, request.rawQuery, wantPath, wantQueries[index])
		}
		if request.idempotencyKey {
			t.Errorf("request %d carries an Idempotency-Key, want none", index)
		}
	}
}

func TestAllPendingRefusals(t *testing.T) {
	for field, params := range map[string]shared.CursorParams{
		"starting_after": {StartingAfter: "tr_1"},
		"ending_before":  {EndingBefore: "tr_1"},
		"limit":          {Limit: 101},
	} {
		t.Run(field, func(t *testing.T) {
			service, server := newService(t, pendingListRoutes())

			yielded := 0
			for _, err := range service.AllPending(t.Context(), transfers.ListPendingParams{CursorParams: params}) {
				yielded++
				assertValidation(t, err, field)
			}
			if yielded != 1 {
				t.Errorf("yielded %d times, want 1", yielded)
			}
			assertNoRequests(t, server)
		})
	}
}
