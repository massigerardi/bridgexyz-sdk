package customers_test

import (
	"net/http"
	"slices"
	"testing"

	"github.com/massigerardi/bridgexyz-sdk/internal/fakeserver"
	"github.com/massigerardi/bridgexyz-sdk/shared"
)

const (
	deleteFixture    = "spec/customers/delete.json"
	deleteCustomerID = "cus_del1"
	routeDelete      = "DELETE /customers/" + deleteCustomerID
)

func TestDelete(t *testing.T) {
	service, server := newService(t, map[string]fakeserver.Route{
		routeDelete: {Status: 200, Fixture: deleteFixture, ExpectEmptyBody: true},
	})

	customer, err := service.Delete(t.Context(), deleteCustomerID)
	if err != nil {
		t.Fatalf("Delete: %v", err)
	}
	got := onlyRequest(t, server)
	assertRoute(t, got, http.MethodDelete, "/customers/"+deleteCustomerID, "")
	assertIdempotencyKey(t, got, "")
	assertJSONBody(t, got.Body, "")

	if want := "00000000-0000-0000-0000-000000000000"; customer.ID != want {
		t.Errorf("ID = %q, want %q", customer.ID, want)
	}
	if customer.Status != "active" {
		t.Errorf("Status = %q, want %q", customer.Status, "active")
	}
	if want := fixtureBytes(t, deleteFixture); string(customer.RawJSON()) != string(want) {
		t.Errorf("RawJSON() = %s, want the fixture bytes %s", customer.RawJSON(), want)
	}
}

func TestDeleteNotFound(t *testing.T) {
	service, server := newService(t, map[string]fakeserver.Route{
		routeDelete: {Status: 404, Fixture: "errors/404_not_found.json", ExpectEmptyBody: true},
	})

	customer, err := service.Delete(t.Context(), deleteCustomerID)
	if customer != nil {
		t.Errorf("customer = %v, want nil", customer)
	}
	if !shared.IsNotFound(err) {
		t.Errorf("IsNotFound(%v) = false, want true", err)
	}
	onlyRequest(t, server)
}

func TestDeleteRefusals(t *testing.T) {
	ids := []string{"", ".", "..", "a/b"}
	slices.Sort(ids)
	for _, id := range ids {
		t.Run("id "+id, func(t *testing.T) {
			service, server := newService(t, map[string]fakeserver.Route{})

			customer, err := service.Delete(t.Context(), id)
			if customer != nil {
				t.Errorf("customer = %v, want nil", customer)
			}
			assertValidation(t, err, "customer_id")
			assertNoRequests(t, server)
		})
	}
}
