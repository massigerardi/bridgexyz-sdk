package webhooks_test

import (
	"encoding/json"
	"errors"
	"net/http"
	"reflect"
	"testing"
	"time"

	"github.com/massigerardi/bridgexyz-sdk/internal/fakeserver"
	"github.com/massigerardi/bridgexyz-sdk/shared"
	"github.com/massigerardi/bridgexyz-sdk/webhooks"
)

const (
	upcomingEventsFixture      = "spec/webhooks/upcoming_events.json"
	upcomingEventsEmptyFixture = "spec/webhooks/upcoming_events_empty.json"
	upcomingEventsPath         = "/webhooks/wep_123/events"
	routeUpcomingEvents        = "GET " + upcomingEventsPath
)

// upcomingEventsRoutes serves fixture with status on the upcoming events
// route of wep_123.
func upcomingEventsRoutes(status int, fixture string) map[string]fakeserver.Route {
	return map[string]fakeserver.Route{routeUpcomingEvents: {Status: status, Fixture: fixture, ExpectEmptyBody: true}}
}

// firstFixtureElement returns the first data element of fixture, decoded
// without SDK types.
func firstFixtureElement(t *testing.T, fixture string) any {
	t.Helper()
	var envelope struct {
		Data []any `json:"data"`
	}
	if err := json.Unmarshal(fixtureBytes(t, fixture), &envelope); err != nil {
		t.Fatalf("decode fixture: %v", err)
	}
	return envelope.Data[0]
}

func TestListUpcomingEvents(t *testing.T) {
	service, server := newService(t, upcomingEventsRoutes(http.StatusOK, upcomingEventsFixture))

	page, err := service.ListUpcomingEvents(t.Context(), "wep_123")
	if err != nil {
		t.Fatalf("ListUpcomingEvents: %v", err)
	}
	got := onlyRequest(t, server)
	assertRoute(t, got, http.MethodGet, upcomingEventsPath, "")
	if values := got.Header.Values("Idempotency-Key"); len(values) != 0 {
		t.Errorf("Idempotency-Key = %q, want absent", values)
	}
	assertBody(t, got.Body, "")

	if page.Count != 0 {
		t.Errorf("Count = %d, want 0", page.Count)
	}
	if len(page.Data) != 1 {
		t.Fatalf("len(Data) = %d, want 1", len(page.Data))
	}
	event := page.Data[0]
	if event.ID != "wh_tmneA3b1rTv1q4gkvmPU53n" || event.Sequence != 1 || event.APIVersion != "v0" {
		t.Errorf("ID, Sequence, APIVersion = %q, %d, %q, want wh_tmneA3b1rTv1q4gkvmPU53n, 1, v0", event.ID, event.Sequence, event.APIVersion)
	}
	if event.Category != webhooks.EventCategoryTransfer || event.Type != "transfer.deleted" {
		t.Errorf("Category, Type = %q, %q, want %q, transfer.deleted", event.Category, event.Type, webhooks.EventCategoryTransfer)
	}
	if event.ObjectStatus != "" {
		t.Errorf("ObjectStatus = %q, want empty", event.ObjectStatus)
	}
	if len(event.Object) == 0 || len(event.ObjectChanges) == 0 {
		t.Errorf("len(Object), len(ObjectChanges) = %d, %d, want both non-zero", len(event.Object), len(event.ObjectChanges))
	}
	if want := time.Date(2024, 5, 2, 17, 48, 19, 465_000_000, time.UTC); !event.CreatedAt.Equal(want) {
		t.Errorf("CreatedAt = %v, want %v", event.CreatedAt.Time, want)
	}

	var gotFirst any
	if err := json.Unmarshal(event.RawJSON(), &gotFirst); err != nil {
		t.Fatalf("decode Data[0].RawJSON(): %v", err)
	}
	if !reflect.DeepEqual(gotFirst, firstFixtureElement(t, upcomingEventsFixture)) {
		t.Error("Data[0].RawJSON() does not decode equal to the fixture's first element")
	}
}

func TestListUpcomingEventsEmpty(t *testing.T) {
	service, _ := newService(t, upcomingEventsRoutes(http.StatusOK, upcomingEventsEmptyFixture))

	page, err := service.ListUpcomingEvents(t.Context(), "wep_123")
	if err != nil {
		t.Fatalf("ListUpcomingEvents: %v", err)
	}
	if page == nil {
		t.Fatal("page = nil, want a page")
	}
	if page.Count != 0 || len(page.Data) != 0 {
		t.Errorf("page = Count %d, %d items, want Count 0 and no items", page.Count, len(page.Data))
	}
}

func TestListUpcomingEventsRefusesBadID(t *testing.T) {
	for _, id := range []string{"", " ", ".", "..", "wep/123"} {
		t.Run(id, func(t *testing.T) {
			service, server := newService(t, map[string]fakeserver.Route{})

			page, err := service.ListUpcomingEvents(t.Context(), id)
			if page != nil {
				t.Errorf("page = %v, want nil", page)
			}
			assertValidation(t, err, "webhook_id")
			assertNoRequests(t, server)
		})
	}
}

func TestListUpcomingEventsAPIError(t *testing.T) {
	service, server := newService(t, upcomingEventsRoutes(http.StatusUnauthorized, "errors/401_not_allowed.json"))

	page, err := service.ListUpcomingEvents(t.Context(), "wep_123")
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
	assertRoute(t, onlyRequest(t, server), http.MethodGet, upcomingEventsPath, "")
}
