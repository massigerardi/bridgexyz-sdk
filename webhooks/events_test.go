package webhooks_test

import (
	"encoding/json"
	"errors"
	"net/http"
	"reflect"
	"slices"
	"testing"

	"github.com/massigerardi/bridgexyz-sdk/internal/fakeserver"
	"github.com/massigerardi/bridgexyz-sdk/shared"
	"github.com/massigerardi/bridgexyz-sdk/webhooks"
)

const (
	webhookEventsPath  = "/webhook_events"
	routeWebhookEvents = "GET " + webhookEventsPath
	fixtureEventID     = "wh_tmneA3b1rTv1q4gkvmPU53n"
)

// webhookEventsRoutes serves fixture with status on GET /webhook_events.
func webhookEventsRoutes(status int, fixture string) map[string]fakeserver.Route {
	return map[string]fakeserver.Route{routeWebhookEvents: {Status: status, Fixture: fixture, ExpectEmptyBody: true}}
}

// assertNoIdempotencyKey fails unless got carries no Idempotency-Key.
func assertNoIdempotencyKey(t *testing.T, got fakeserver.Request) {
	t.Helper()
	if values := got.Header.Values("Idempotency-Key"); len(values) != 0 {
		t.Errorf("Idempotency-Key = %q, want absent", values)
	}
}

func TestListEvents(t *testing.T) {
	service, server := newService(t, webhookEventsRoutes(http.StatusOK, upcomingEventsFixture))

	page, err := service.ListEvents(t.Context(), webhooks.EventListParams{})
	if err != nil {
		t.Fatalf("ListEvents: %v", err)
	}
	got := onlyRequest(t, server)
	assertRoute(t, got, http.MethodGet, webhookEventsPath, "")
	assertNoIdempotencyKey(t, got)
	assertBody(t, got.Body, "")

	if page.Count != 0 {
		t.Errorf("Count = %d, want 0", page.Count)
	}
	if len(page.Data) != 1 {
		t.Fatalf("len(Data) = %d, want 1", len(page.Data))
	}
	event := page.Data[0]
	if event.ID != fixtureEventID || event.Sequence != 1 {
		t.Errorf("ID, Sequence = %q, %d, want %s, 1", event.ID, event.Sequence, fixtureEventID)
	}
	if event.Category != webhooks.EventCategoryTransfer || event.Type != "transfer.deleted" {
		t.Errorf("Category, Type = %q, %q, want %q, transfer.deleted", event.Category, event.Type, webhooks.EventCategoryTransfer)
	}
	var gotFirst any
	if err := json.Unmarshal(event.RawJSON(), &gotFirst); err != nil {
		t.Fatalf("decode Data[0].RawJSON(): %v", err)
	}
	if !reflect.DeepEqual(gotFirst, firstFixtureElement(t, upcomingEventsFixture)) {
		t.Error("Data[0].RawJSON() does not decode equal to the fixture's first element")
	}
}

func TestListEventsQuery(t *testing.T) {
	cases := []struct {
		name     string
		params   webhooks.EventListParams
		rawQuery string
	}{
		{
			name:     "category and cursor",
			params:   webhooks.EventListParams{Category: webhooks.EventCategoryTransfer, CursorParams: shared.CursorParams{Limit: 2, StartingAfter: "wh_a"}},
			rawQuery: "category=transfer&limit=2&starting_after=wh_a",
		},
		{
			name:     "unknown category",
			params:   webhooks.EventListParams{Category: webhooks.EventCategory("indexed_deposit")},
			rawQuery: "category=indexed_deposit",
		},
		{
			name:     "ending_before",
			params:   webhooks.EventListParams{CursorParams: shared.CursorParams{EndingBefore: "wh_b"}},
			rawQuery: "ending_before=wh_b",
		},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			service, server := newService(t, webhookEventsRoutes(http.StatusOK, upcomingEventsEmptyFixture))

			if _, err := service.ListEvents(t.Context(), testCase.params); err != nil {
				t.Fatalf("ListEvents: %v", err)
			}
			got := onlyRequest(t, server)
			assertRoute(t, got, http.MethodGet, webhookEventsPath, testCase.rawQuery)
			assertNoIdempotencyKey(t, got)
		})
	}
}

func TestListEventsRefusals(t *testing.T) {
	cases := []struct {
		name   string
		params webhooks.EventListParams
		field  string
	}{
		{name: "negative limit", params: webhooks.EventListParams{CursorParams: shared.CursorParams{Limit: -1}}, field: "limit"},
		{name: "limit above 100", params: webhooks.EventListParams{CursorParams: shared.CursorParams{Limit: 101}}, field: "limit"},
		{name: "both cursors", params: webhooks.EventListParams{CursorParams: shared.CursorParams{StartingAfter: "wh_a", EndingBefore: "wh_b"}}, field: "starting_after"},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			service, server := newService(t, webhookEventsRoutes(http.StatusOK, upcomingEventsFixture))

			page, err := service.ListEvents(t.Context(), testCase.params)
			if page != nil {
				t.Errorf("page = %v, want nil", page)
			}
			assertValidation(t, err, testCase.field)
			assertNoRequests(t, server)
		})
	}
}

func TestListEventsAPIError(t *testing.T) {
	service, server := newService(t, webhookEventsRoutes(http.StatusUnauthorized, "errors/401_not_allowed.json"))

	page, err := service.ListEvents(t.Context(), webhooks.EventListParams{})
	if page != nil {
		t.Errorf("page = %v, want nil", page)
	}
	apiError, ok := errors.AsType[*shared.APIError](err)
	if !ok {
		t.Fatalf("err = %v, want *shared.APIError", err)
	}
	if apiError.StatusCode != http.StatusUnauthorized {
		t.Errorf("StatusCode = %d, want 401", apiError.StatusCode)
	}
	assertRoute(t, onlyRequest(t, server), http.MethodGet, webhookEventsPath, "")
}

func TestAllEvents(t *testing.T) {
	service, server := newService(t, webhookEventsRoutes(http.StatusOK, upcomingEventsFixture))
	params := webhooks.EventListParams{Category: webhooks.EventCategoryTransfer, CursorParams: shared.CursorParams{Limit: 1}}

	var ids []string
	var errs []error
	for event, err := range service.AllEvents(t.Context(), params) {
		if err != nil {
			errs = append(errs, err)
			continue
		}
		ids = append(ids, event.ID)
	}
	// The fake server answers both fetches with the same full page, so its
	// event is yielded twice before AllEvents sees the repeated cursor.
	if wantIDs := []string{fixtureEventID, fixtureEventID}; !slices.Equal(ids, wantIDs) {
		t.Errorf("ids = %v, want %v", ids, wantIDs)
	}
	if len(errs) != 1 || !errors.Is(errs[0], shared.ErrCursorStalled) {
		t.Errorf("errors = %v, want exactly [shared.ErrCursorStalled]", errs)
	}
	recorded := server.Recorded()
	if len(recorded) != 2 {
		t.Fatalf("recorded %d requests, want 2", len(recorded))
	}
	assertRoute(t, recorded[0], http.MethodGet, webhookEventsPath, "category=transfer&limit=1")
	assertRoute(t, recorded[1], http.MethodGet, webhookEventsPath, "category=transfer&limit=1&starting_after="+fixtureEventID)
	for _, request := range recorded {
		assertNoIdempotencyKey(t, request)
	}
}

func TestAllEventsEmpty(t *testing.T) {
	service, server := newService(t, webhookEventsRoutes(http.StatusOK, upcomingEventsEmptyFixture))

	for event, err := range service.AllEvents(t.Context(), webhooks.EventListParams{}) {
		t.Errorf("yielded %s, %v; want nothing", event.ID, err)
	}
	assertRoute(t, onlyRequest(t, server), http.MethodGet, webhookEventsPath, "limit=100")
}

func TestAllEventsRefusals(t *testing.T) {
	cases := []struct {
		name   string
		params webhooks.EventListParams
		field  string
	}{
		{name: "starting_after", params: webhooks.EventListParams{CursorParams: shared.CursorParams{StartingAfter: "wh_a"}}, field: "starting_after"},
		{name: "ending_before", params: webhooks.EventListParams{CursorParams: shared.CursorParams{EndingBefore: "wh_b"}}, field: "ending_before"},
		{name: "limit above 100", params: webhooks.EventListParams{CursorParams: shared.CursorParams{Limit: 101}}, field: "limit"},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			service, server := newService(t, webhookEventsRoutes(http.StatusOK, upcomingEventsFixture))

			var errs []error
			for event, err := range service.AllEvents(t.Context(), testCase.params) {
				if err == nil {
					t.Errorf("yielded event %s, want only an error", event.ID)
					continue
				}
				errs = append(errs, err)
			}
			if len(errs) != 1 {
				t.Fatalf("yielded %d errors, want 1", len(errs))
			}
			assertValidation(t, errs[0], testCase.field)
			assertNoRequests(t, server)
		})
	}
}
