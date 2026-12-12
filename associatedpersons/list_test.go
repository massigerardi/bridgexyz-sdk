package associatedpersons_test

import (
	"encoding/json"
	"net/http"
	"reflect"
	"slices"
	"testing"

	"github.com/massigerardi/bridgexyz-sdk/associatedpersons"
	"github.com/massigerardi/bridgexyz-sdk/internal/fakeserver"
)

const (
	listFixture      = "sandbox/associatedpersons/list.json"
	listEmptyFixture = "spec/associatedpersons/list_empty.json"
	listCustomerID   = "cus_l1"
	listPath         = "/customers/" + listCustomerID + "/associated_persons"
	routeList        = "GET " + listPath
)

// listRoutes serves fixture on the list route of listCustomerID.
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

// personIDs returns the ids of persons in order.
func personIDs(persons []associatedpersons.AssociatedPerson) []string {
	ids := make([]string, 0, len(persons))
	for _, person := range persons {
		ids = append(ids, person.ID)
	}
	return ids
}

func TestList(t *testing.T) {
	service, server := newService(t, listRoutes(listFixture))

	page, err := service.List(t.Context(), listCustomerID)
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	got := onlyRequest(t, server)
	assertRoute(t, got, http.MethodGet, listPath, "")
	assertIdempotencyKey(t, got, "")
	assertJSONBody(t, got.Body, "")

	want := decodeListFixture(t)
	if page.Count != want.count {
		t.Errorf("Count = %d, want %d", page.Count, want.count)
	}
	if ids := personIDs(page.Data); !slices.Equal(ids, want.ids) {
		t.Fatalf("Data ids = %v, want %v", ids, want.ids)
	}
	var gotSecond, wantSecond any
	if err := json.Unmarshal(page.Data[1].RawJSON(), &gotSecond); err != nil {
		t.Fatalf("decode Data[1].RawJSON(): %v", err)
	}
	if err := json.Unmarshal(want.elements[1], &wantSecond); err != nil {
		t.Fatalf("decode fixture element 1: %v", err)
	}
	if !reflect.DeepEqual(gotSecond, wantSecond) {
		t.Error("Data[1].RawJSON() does not decode equal to the fixture's second element")
	}
}

func TestListEmpty(t *testing.T) {
	service, _ := newService(t, listRoutes(listEmptyFixture))

	page, err := service.List(t.Context(), listCustomerID)
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if page.Count != 0 || len(page.Data) != 0 {
		t.Errorf("page = Count %d, %d items, want Count 0 and no items", page.Count, len(page.Data))
	}
}

func TestListRefusals(t *testing.T) {
	for _, customerID := range []string{"", "..", "a/b"} {
		t.Run(customerID, func(t *testing.T) {
			service, server := newService(t, listRoutes(listFixture))

			page, err := service.List(t.Context(), customerID)
			if page != nil {
				t.Errorf("page = %v, want nil", page)
			}
			assertValidation(t, err, "customer_id")
			assertNoRequests(t, server)
		})
	}
}
