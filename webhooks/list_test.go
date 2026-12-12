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
	listFixture      = "spec/webhooks/list.json"
	listEmptyFixture = "spec/webhooks/list_empty.json"
	listPath         = "/webhooks"
	routeList        = "GET " + listPath
)

// listRoutes serves fixture with status on the list route.
func listRoutes(status int, fixture string) map[string]fakeserver.Route {
	return map[string]fakeserver.Route{routeList: {Status: status, Fixture: fixture}}
}

// endpointIDs returns the ids of endpoints in order.
func endpointIDs(endpoints []webhooks.Endpoint) []string {
	ids := make([]string, 0, len(endpoints))
	for _, endpoint := range endpoints {
		ids = append(ids, endpoint.ID)
	}
	return ids
}

// listFixtureElements returns the list fixture's data elements, in fixture
// order, decoded without SDK types.
func listFixtureElements(t *testing.T) []json.RawMessage {
	t.Helper()
	var envelope struct {
		Data []json.RawMessage `json:"data"`
	}
	if err := json.Unmarshal(fixtureBytes(t, listFixture), &envelope); err != nil {
		t.Fatalf("decode fixture: %v", err)
	}
	return envelope.Data
}

func TestList(t *testing.T) {
	service, server := newService(t, listRoutes(http.StatusOK, listFixture))

	page, err := service.List(t.Context())
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	got := onlyRequest(t, server)
	assertRoute(t, got, http.MethodGet, listPath, "")
	if values := got.Header.Values("Idempotency-Key"); len(values) > 0 {
		t.Errorf("Idempotency-Key present: %d values, want none", len(values))
	}
	assertBody(t, got.Body, "")

	if page.Count != 0 {
		t.Errorf("Count = %d, want 0", page.Count)
	}
	if ids, want := endpointIDs(page.Data), []string{"wep_123", "wep_456"}; !slices.Equal(ids, want) {
		t.Fatalf("Data ids = %v, want %v", ids, want)
	}
	for index, endpoint := range page.Data {
		if endpoint.Status != webhooks.StatusActive {
			t.Errorf("Data[%d].Status = %q, want %q", index, endpoint.Status, webhooks.StatusActive)
		}
		if endpoint.URL != "https://my_endpoint.xyz/hooks" {
			t.Errorf("Data[%d].URL = %q, want https://my_endpoint.xyz/hooks", index, endpoint.URL)
		}
		if endpoint.EventCategories != nil {
			t.Errorf("Data[%d].EventCategories = %q, want nil", index, endpoint.EventCategories)
		}
	}

	var gotFirst, wantFirst any
	if err := json.Unmarshal(page.Data[0].RawJSON(), &gotFirst); err != nil {
		t.Fatalf("decode Data[0].RawJSON(): %v", err)
	}
	if err := json.Unmarshal(listFixtureElements(t)[0], &wantFirst); err != nil {
		t.Fatalf("decode fixture element 0: %v", err)
	}
	if !reflect.DeepEqual(gotFirst, wantFirst) {
		t.Error("Data[0].RawJSON() does not decode equal to the fixture's first element")
	}
}

func TestListEmpty(t *testing.T) {
	service, _ := newService(t, listRoutes(http.StatusOK, listEmptyFixture))

	page, err := service.List(t.Context())
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if page == nil {
		t.Fatal("page = nil, want a page")
	}
	if page.Count != 0 || len(page.Data) != 0 {
		t.Errorf("page = Count %d, %d items, want Count 0 and no items", page.Count, len(page.Data))
	}
}

func TestListAPIError(t *testing.T) {
	service, server := newService(t, listRoutes(http.StatusUnauthorized, "errors/401_not_allowed.json"))

	page, err := service.List(t.Context())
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
	assertRoute(t, onlyRequest(t, server), http.MethodGet, listPath, "")
}
