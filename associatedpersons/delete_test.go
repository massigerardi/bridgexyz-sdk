package associatedpersons_test

import (
	"net/http"
	"testing"

	"github.com/massigerardi/bridgexyz-sdk/associatedpersons"
	"github.com/massigerardi/bridgexyz-sdk/internal/fakeserver"
	"github.com/massigerardi/bridgexyz-sdk/shared"
)

const (
	deleteFixture    = "spec/associatedpersons/delete.json"
	deleteCustomerID = "cus_del1"
	deletePersonID   = "ap_del1"
	deletePath       = "/customers/" + deleteCustomerID + "/associated_persons/" + deletePersonID
	deleteByIDPath   = "/associated_persons/" + deletePersonID
)

// deleteRoutes serves status and fixture on both delete routes of
// deletePersonID.
func deleteRoutes(status int, fixture string) map[string]fakeserver.Route {
	return map[string]fakeserver.Route{
		"DELETE " + deletePath:     {Status: status, Fixture: fixture, ExpectEmptyBody: true},
		"DELETE " + deleteByIDPath: {Status: status, Fixture: fixture, ExpectEmptyBody: true},
	}
}

// assertDeleteResult fails unless person carries the delete fixture's id and
// its RawJSON() equals the fixture bytes.
func assertDeleteResult(t *testing.T, person *associatedpersons.AssociatedPerson) {
	t.Helper()
	if want := "associated_person_1234567890"; person.ID != want {
		t.Errorf("ID = %q, want %q", person.ID, want)
	}
	if want := fixtureBytes(t, deleteFixture); string(person.RawJSON()) != string(want) {
		t.Error("RawJSON() does not equal the fixture bytes")
	}
}

func TestDelete(t *testing.T) {
	service, server := newService(t, deleteRoutes(200, deleteFixture))

	person, err := service.Delete(t.Context(), deleteCustomerID, deletePersonID)
	if err != nil {
		t.Fatalf("Delete: %v", err)
	}
	got := onlyRequest(t, server)
	assertRoute(t, got, http.MethodDelete, deletePath, "")
	assertIdempotencyKey(t, got, "")
	assertJSONBody(t, got.Body, "")
	assertDeleteResult(t, person)
}

func TestDeleteByID(t *testing.T) {
	service, server := newService(t, deleteRoutes(200, deleteFixture))

	person, err := service.DeleteByID(t.Context(), deletePersonID)
	if err != nil {
		t.Fatalf("DeleteByID: %v", err)
	}
	got := onlyRequest(t, server)
	assertRoute(t, got, http.MethodDelete, deleteByIDPath, "")
	assertIdempotencyKey(t, got, "")
	assertJSONBody(t, got.Body, "")
	assertDeleteResult(t, person)
}

// deleteCall calls one of the delete methods on a service.
type deleteCall func(*associatedpersons.Service) (*associatedpersons.AssociatedPerson, error)

func TestDeleteNotFound(t *testing.T) {
	calls := map[string]deleteCall{
		"Delete": func(service *associatedpersons.Service) (*associatedpersons.AssociatedPerson, error) {
			return service.Delete(t.Context(), deleteCustomerID, deletePersonID)
		},
		"DeleteByID": func(service *associatedpersons.Service) (*associatedpersons.AssociatedPerson, error) {
			return service.DeleteByID(t.Context(), deletePersonID)
		},
	}
	for name, call := range calls {
		t.Run(name, func(t *testing.T) {
			service, server := newService(t, deleteRoutes(404, "errors/404_not_found.json"))

			person, err := call(service)
			if person != nil {
				t.Errorf("person = %v, want nil", person)
			}
			if !shared.IsNotFound(err) {
				t.Errorf("IsNotFound(%v) = false, want true", err)
			}
			onlyRequest(t, server)
		})
	}
}

func TestDeleteRefusals(t *testing.T) {
	type refusal struct {
		name  string
		call  deleteCall
		field string
	}
	var refusals []refusal
	for _, id := range []string{"", ".", "..", "a/b"} {
		refusals = append(refusals,
			refusal{
				name: "Delete customer " + id,
				call: func(service *associatedpersons.Service) (*associatedpersons.AssociatedPerson, error) {
					return service.Delete(t.Context(), id, deletePersonID)
				},
				field: "customer_id",
			},
			refusal{
				name: "Delete person " + id,
				call: func(service *associatedpersons.Service) (*associatedpersons.AssociatedPerson, error) {
					return service.Delete(t.Context(), deleteCustomerID, id)
				},
				field: "associated_person_id",
			},
			refusal{
				name: "DeleteByID " + id,
				call: func(service *associatedpersons.Service) (*associatedpersons.AssociatedPerson, error) {
					return service.DeleteByID(t.Context(), id)
				},
				field: "associated_person_id",
			},
		)
	}
	for _, test := range refusals {
		t.Run(test.name, func(t *testing.T) {
			service, server := newService(t, deleteRoutes(200, deleteFixture))

			person, err := test.call(service)
			if person != nil {
				t.Errorf("person = %v, want nil", person)
			}
			assertValidation(t, err, test.field)
			assertNoRequests(t, server)
		})
	}
}
