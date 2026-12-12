package associatedpersons_test

import (
	"encoding/json"
	"net/http"
	"reflect"
	"testing"

	"github.com/massigerardi/bridgexyz-sdk/associatedpersons"
	"github.com/massigerardi/bridgexyz-sdk/internal/fakeserver"
)

const (
	getFixture    = "spec/associatedpersons/get.json"
	getCustomerID = "cus_g1"
	getPersonID   = "ap_g1"
	getPath       = "/customers/" + getCustomerID + "/associated_persons/" + getPersonID
	getByIDPath   = "/associated_persons/" + getPersonID
)

// getRoutes serves the get fixture on both get routes of getPersonID.
func getRoutes() map[string]fakeserver.Route {
	return map[string]fakeserver.Route{
		"GET " + getPath:     {Status: 200, Fixture: getFixture},
		"GET " + getByIDPath: {Status: 200, Fixture: getFixture},
	}
}

// assertGetResult fails unless person carries the get fixture's id and its
// RawJSON() decodes equal to the fixture.
func assertGetResult(t *testing.T, person *associatedpersons.AssociatedPerson) {
	t.Helper()
	fixture := fixtureBytes(t, getFixture)
	var wantID struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal(fixture, &wantID); err != nil {
		t.Fatalf("decode fixture id: %v", err)
	}
	if person.ID != wantID.ID {
		t.Errorf("ID = %q, want %q", person.ID, wantID.ID)
	}
	var gotValue, wantValue any
	if err := json.Unmarshal(person.RawJSON(), &gotValue); err != nil {
		t.Fatalf("decode RawJSON(): %v", err)
	}
	if err := json.Unmarshal(fixture, &wantValue); err != nil {
		t.Fatalf("decode fixture: %v", err)
	}
	if !reflect.DeepEqual(gotValue, wantValue) {
		t.Error("RawJSON() does not decode equal to the fixture")
	}
}

func TestGet(t *testing.T) {
	service, server := newService(t, getRoutes())

	person, err := service.Get(t.Context(), getCustomerID, getPersonID)
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	got := onlyRequest(t, server)
	assertRoute(t, got, http.MethodGet, getPath, "")
	assertIdempotencyKey(t, got, "")
	assertJSONBody(t, got.Body, "")
	assertGetResult(t, person)
}

func TestGetByID(t *testing.T) {
	service, server := newService(t, getRoutes())

	person, err := service.GetByID(t.Context(), getPersonID)
	if err != nil {
		t.Fatalf("GetByID: %v", err)
	}
	got := onlyRequest(t, server)
	assertRoute(t, got, http.MethodGet, getByIDPath, "")
	assertIdempotencyKey(t, got, "")
	assertJSONBody(t, got.Body, "")
	assertGetResult(t, person)
}

func TestGetRefusals(t *testing.T) {
	tests := []struct {
		name  string
		get   func(*associatedpersons.Service) (*associatedpersons.AssociatedPerson, error)
		field string
	}{
		{
			name: "Get blank customer",
			get: func(service *associatedpersons.Service) (*associatedpersons.AssociatedPerson, error) {
				return service.Get(t.Context(), "", getPersonID)
			},
			field: "customer_id",
		},
		{
			name: "Get slash person",
			get: func(service *associatedpersons.Service) (*associatedpersons.AssociatedPerson, error) {
				return service.Get(t.Context(), getCustomerID, "a/b")
			},
			field: "associated_person_id",
		},
		{
			name: "Get blank person",
			get: func(service *associatedpersons.Service) (*associatedpersons.AssociatedPerson, error) {
				return service.Get(t.Context(), getCustomerID, "")
			},
			field: "associated_person_id",
		},
		{
			name: "GetByID dot dot",
			get: func(service *associatedpersons.Service) (*associatedpersons.AssociatedPerson, error) {
				return service.GetByID(t.Context(), "..")
			},
			field: "associated_person_id",
		},
		{
			name: "GetByID blank",
			get: func(service *associatedpersons.Service) (*associatedpersons.AssociatedPerson, error) {
				return service.GetByID(t.Context(), "")
			},
			field: "associated_person_id",
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			service, server := newService(t, getRoutes())

			person, err := test.get(service)
			if person != nil {
				t.Errorf("person = %v, want nil", person)
			}
			assertValidation(t, err, test.field)
			assertNoRequests(t, server)
		})
	}
}
