package webhooks_test

import (
	"encoding/json"
	"errors"
	"net/http"
	"reflect"
	"slices"
	"testing"
	"time"

	"github.com/massigerardi/bridgexyz-sdk/internal/fakeserver"
	"github.com/massigerardi/bridgexyz-sdk/shared"
	"github.com/massigerardi/bridgexyz-sdk/webhooks"
)

const (
	logsFixture      = "spec/webhooks/logs.json"
	logsEmptyFixture = "spec/webhooks/logs_empty.json"
	logsPath         = "/webhooks/wep_123/logs"
	routeLogs        = "GET " + logsPath
)

// logsRoutes serves fixture with status on the logs route of wep_123.
func logsRoutes(status int, fixture string) map[string]fakeserver.Route {
	return map[string]fakeserver.Route{routeLogs: {Status: status, Fixture: fixture, ExpectEmptyBody: true}}
}

// deliveryEventIDs returns the event ids of logs in order.
func deliveryEventIDs(logs []webhooks.DeliveryLog) []string {
	ids := make([]string, 0, len(logs))
	for _, log := range logs {
		ids = append(ids, log.EventID)
	}
	return ids
}

func TestListLogs(t *testing.T) {
	service, server := newService(t, logsRoutes(http.StatusOK, logsFixture))

	page, err := service.ListLogs(t.Context(), "wep_123")
	if err != nil {
		t.Fatalf("ListLogs: %v", err)
	}
	got := onlyRequest(t, server)
	assertRoute(t, got, http.MethodGet, logsPath, "")
	if values := got.Header.Values("Idempotency-Key"); len(values) != 0 {
		t.Errorf("Idempotency-Key = %q, want absent", values)
	}
	assertBody(t, got.Body, "")

	if page.Count != 2 {
		t.Errorf("Count = %d, want 2", page.Count)
	}
	if ids, want := deliveryEventIDs(page.Data), []string{"wh_event_id_123", "wh_event_id_456"}; !slices.Equal(ids, want) {
		t.Fatalf("Data event ids = %v, want %v", ids, want)
	}
	wantCreatedAt := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
	for index, log := range page.Data {
		if log.StatusCode != http.StatusOK {
			t.Errorf("Data[%d].StatusCode = %d, want 200", index, log.StatusCode)
		}
		if log.ResponseBody != `{"message":"OK"}` {
			t.Errorf("Data[%d].ResponseBody = %q, want %q", index, log.ResponseBody, `{"message":"OK"}`)
		}
		if !log.CreatedAt.Equal(wantCreatedAt) {
			t.Errorf("Data[%d].CreatedAt = %v, want %v", index, log.CreatedAt.Time, wantCreatedAt)
		}
	}

	var gotFirst any
	if err := json.Unmarshal(page.Data[0].RawJSON(), &gotFirst); err != nil {
		t.Fatalf("decode Data[0].RawJSON(): %v", err)
	}
	if !reflect.DeepEqual(gotFirst, firstFixtureElement(t, logsFixture)) {
		t.Error("Data[0].RawJSON() does not decode equal to the fixture's first element")
	}
}

func TestListLogsEmpty(t *testing.T) {
	service, _ := newService(t, logsRoutes(http.StatusOK, logsEmptyFixture))

	page, err := service.ListLogs(t.Context(), "wep_123")
	if err != nil {
		t.Fatalf("ListLogs: %v", err)
	}
	if page == nil {
		t.Fatal("page = nil, want a page")
	}
	if page.Count != 0 || len(page.Data) != 0 {
		t.Errorf("page = Count %d, %d items, want Count 0 and no items", page.Count, len(page.Data))
	}
}

func TestListLogsRefusesBadID(t *testing.T) {
	for _, id := range []string{"", " ", ".", "..", "wep/123"} {
		t.Run(id, func(t *testing.T) {
			service, server := newService(t, map[string]fakeserver.Route{})

			page, err := service.ListLogs(t.Context(), id)
			if page != nil {
				t.Errorf("page = %v, want nil", page)
			}
			assertValidation(t, err, "webhook_id")
			assertNoRequests(t, server)
		})
	}
}

func TestListLogsAPIError(t *testing.T) {
	service, server := newService(t, logsRoutes(http.StatusUnauthorized, "errors/401_not_allowed.json"))

	page, err := service.ListLogs(t.Context(), "wep_123")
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
	assertRoute(t, onlyRequest(t, server), http.MethodGet, logsPath, "")
}
