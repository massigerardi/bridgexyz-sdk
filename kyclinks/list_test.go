package kyclinks_test

import (
	"encoding/json"
	"errors"
	"net/http"
	"os"
	"reflect"
	"slices"
	"testing"

	"github.com/massigerardi/bridgexyz-sdk/internal/fakeserver"
	"github.com/massigerardi/bridgexyz-sdk/internal/testkit"
	"github.com/massigerardi/bridgexyz-sdk/kyclinks"
	"github.com/massigerardi/bridgexyz-sdk/shared"
)

const (
	listFixture      = "spec/kyclinks/list.json"
	listEmptyFixture = "spec/customers/list_empty.json"
	routeList        = "GET /kyc_links"
)

// listRoutes serves fixture on GET /kyc_links.
func listRoutes(fixture string) map[string]fakeserver.Route {
	return map[string]fakeserver.Route{routeList: {Status: 200, Fixture: fixture}}
}

// listFixtureContent is the list fixture decoded without SDK types.
type listFixtureContent struct {
	count    int
	ids      []string
	elements []json.RawMessage
}

// decodeListFixture decodes the list fixture's count, item ids and item
// bytes, in fixture order.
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
		var item struct {
			ID string `json:"id"`
		}
		if err := json.Unmarshal(element, &item); err != nil {
			t.Fatalf("decode fixture item: %v", err)
		}
		content.ids = append(content.ids, item.ID)
	}
	return content
}

// linkIDs returns the ids of items in order.
func linkIDs(items []kyclinks.KYCLink) []string {
	ids := make([]string, 0, len(items))
	for _, item := range items {
		ids = append(ids, item.ID)
	}
	return ids
}

func TestListFixtureMatchesSpec(t *testing.T) {
	content, err := os.ReadFile(testkit.Path(t, "spec", "bridge-openapi.json"))
	if err != nil {
		t.Fatal(err)
	}
	var spec struct {
		Components struct {
			Examples map[string]struct {
				Value any `json:"value"`
			} `json:"examples"`
		} `json:"components"`
	}
	if err := json.Unmarshal(content, &spec); err != nil {
		t.Fatalf("decode spec: %v", err)
	}
	var fixture any
	if err := json.Unmarshal(fixtureBytes(t, listFixture), &fixture); err != nil {
		t.Fatalf("decode fixture: %v", err)
	}
	if !reflect.DeepEqual(fixture, spec.Components.Examples["KycLinksGetResponse"].Value) {
		t.Error("fixture does not decode equal to the spec example KycLinksGetResponse")
	}
}

func TestList(t *testing.T) {
	service, server := newService(t, listRoutes(listFixture))
	params := kyclinks.ListParams{CustomerID: "cus_1", Email: "a@example.com", CursorParams: shared.CursorParams{Limit: 5}}

	page, err := service.List(t.Context(), params)
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	got := onlyRequest(t, server)
	assertRoute(t, got, http.MethodGet, "/kyc_links", "customer_id=cus_1&email=a%40example.com&limit=5")
	assertIdempotencyKey(t, got, "")
	assertJSONBody(t, got.Body, "")

	want := decodeListFixture(t)
	if page.Count != 2 || page.Count != want.count {
		t.Errorf("Count = %d, want 2 (fixture %d)", page.Count, want.count)
	}
	if ids := linkIDs(page.Data); !slices.Equal(ids, []string{"kyc_link_123", "kyc_link_456"}) || !slices.Equal(ids, want.ids) {
		t.Fatalf("Data ids = %v, want [kyc_link_123 kyc_link_456] (fixture %v)", ids, want.ids)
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

func TestListNoFilters(t *testing.T) {
	service, server := newService(t, listRoutes(listFixture))

	if _, err := service.List(t.Context(), kyclinks.ListParams{}); err != nil {
		t.Fatalf("List: %v", err)
	}
	assertRoute(t, onlyRequest(t, server), http.MethodGet, "/kyc_links", "")
}

func TestListRefusals(t *testing.T) {
	cases := []struct {
		name   string
		params kyclinks.ListParams
		field  string
	}{
		{name: "limit above 100", params: kyclinks.ListParams{CursorParams: shared.CursorParams{Limit: 101}}, field: "limit"},
		{name: "both cursors", params: kyclinks.ListParams{CursorParams: shared.CursorParams{StartingAfter: "a", EndingBefore: "b"}}, field: "starting_after"},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			service, server := newService(t, listRoutes(listFixture))

			page, err := service.List(t.Context(), testCase.params)
			if page != nil {
				t.Errorf("page = %v, want nil", page)
			}
			assertValidation(t, err, testCase.field)
			assertNoRequests(t, server)
		})
	}
}

func TestAll(t *testing.T) {
	service, server := newService(t, listRoutes(listFixture))
	want := decodeListFixture(t)
	params := kyclinks.ListParams{CustomerID: "cus_1", Email: "a@example.com", CursorParams: shared.CursorParams{Limit: len(want.ids)}}

	var ids []string
	var errs []error
	for link, err := range service.All(t.Context(), params) {
		if err != nil {
			errs = append(errs, err)
			continue
		}
		ids = append(ids, link.ID)
	}
	// The fake server answers both fetches with the same full page, so its
	// items are yielded twice before All sees the repeated cursor.
	if wantIDs := slices.Concat(want.ids, want.ids); !slices.Equal(ids, wantIDs) {
		t.Errorf("ids = %v, want %v", ids, wantIDs)
	}
	if len(errs) != 1 || !errors.Is(errs[0], shared.ErrCursorStalled) {
		t.Errorf("errors = %v, want exactly [shared.ErrCursorStalled]", errs)
	}
	recorded := server.Recorded()
	if len(recorded) != 2 {
		t.Fatalf("recorded %d requests, want 2", len(recorded))
	}
	// The sandbox proved that the customer id advances the page (CD-44).
	assertRoute(t, recorded[0], http.MethodGet, "/kyc_links", "customer_id=cus_1&email=a%40example.com&limit=2")
	assertRoute(t, recorded[1], http.MethodGet, "/kyc_links", "customer_id=cus_1&email=a%40example.com&limit=2&starting_after=cust_456")
	for _, request := range recorded {
		assertIdempotencyKey(t, request, "")
	}
}

func TestListEmpty(t *testing.T) {
	service, _ := newService(t, listRoutes(listEmptyFixture))

	page, err := service.List(t.Context(), kyclinks.ListParams{})
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if page.Count != 0 || len(page.Data) != 0 {
		t.Errorf("page = Count %d, %d items, want Count 0 and no items", page.Count, len(page.Data))
	}
}

func TestAllEmpty(t *testing.T) {
	service, server := newService(t, listRoutes(listEmptyFixture))

	for link, err := range service.All(t.Context(), kyclinks.ListParams{}) {
		t.Errorf("yielded %s, %v; want nothing", link.ID, err)
	}
	assertRoute(t, onlyRequest(t, server), http.MethodGet, "/kyc_links", "limit=100")
}

func TestAllRefusals(t *testing.T) {
	cases := []struct {
		name   string
		params kyclinks.ListParams
		field  string
	}{
		{name: "starting_after", params: kyclinks.ListParams{CursorParams: shared.CursorParams{StartingAfter: "x"}}, field: "starting_after"},
		{name: "ending_before", params: kyclinks.ListParams{CursorParams: shared.CursorParams{EndingBefore: "x"}}, field: "ending_before"},
		{name: "limit above 100", params: kyclinks.ListParams{CursorParams: shared.CursorParams{Limit: 101}}, field: "limit"},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			service, server := newService(t, listRoutes(listFixture))

			var errs []error
			for link, err := range service.All(t.Context(), testCase.params) {
				if err == nil {
					t.Errorf("yielded link %s, want only an error", link.ID)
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
