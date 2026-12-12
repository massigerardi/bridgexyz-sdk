package webhooks_test

import (
	"bytes"
	"net/http"
	"testing"

	"github.com/massigerardi/bridgexyz-sdk/internal/fakeserver"
	"github.com/massigerardi/bridgexyz-sdk/shared"
	"github.com/massigerardi/bridgexyz-sdk/webhooks"
)

const (
	deleteSpecFixture = "spec/webhooks/delete.json"
	deleteID          = "wep_123"
	pathDelete        = "/webhooks/wep_123"
	routeDelete       = "DELETE " + pathDelete
)

func TestDeleteSpecExample(t *testing.T) {
	service, server := newService(t, map[string]fakeserver.Route{
		routeDelete: {Status: 200, Fixture: deleteSpecFixture, ExpectEmptyBody: true},
	})

	endpoint, err := service.Delete(t.Context(), deleteID)
	if err != nil {
		t.Fatalf("Delete: %v", err)
	}
	got := onlyRequest(t, server)
	assertRoute(t, got, http.MethodDelete, pathDelete, "")
	if values := got.Header.Values("Idempotency-Key"); len(values) != 0 {
		t.Errorf("Idempotency-Key = %q, want absent", values)
	}
	assertBody(t, got.Body, "")

	if endpoint.ID != "wep_123" || endpoint.URL != "https://my_deleted_endpoint.xyz/hooks" {
		t.Errorf("ID, URL = %q, %q, want %q, %q", endpoint.ID, endpoint.URL, "wep_123", "https://my_deleted_endpoint.xyz/hooks")
	}
	if endpoint.Status != webhooks.StatusDeleted {
		t.Errorf("Status = %q, want %q", endpoint.Status, webhooks.StatusDeleted)
	}
	if endpoint.EventCategories != nil {
		t.Errorf("EventCategories = %q, want nil", endpoint.EventCategories)
	}
	if want := fixtureBytes(t, deleteSpecFixture); !bytes.Equal(endpoint.RawJSON(), want) {
		t.Errorf("RawJSON() = %s, want the fixture bytes %s", endpoint.RawJSON(), want)
	}
}

func TestDeleteRefusesBadID(t *testing.T) {
	for _, id := range []string{"", " ", ".", "..", "wep/123"} {
		t.Run(id, func(t *testing.T) {
			service, server := newService(t, map[string]fakeserver.Route{})

			endpoint, err := service.Delete(t.Context(), id)
			if endpoint != nil {
				t.Errorf("endpoint = %v, want nil", endpoint)
			}
			assertValidation(t, err, "webhook_id")
			assertNoRequests(t, server)
		})
	}
}

func TestDeleteNotFound(t *testing.T) {
	service, server := newService(t, map[string]fakeserver.Route{
		routeDelete: {Status: 404, Fixture: "errors/404_not_found.json", ExpectEmptyBody: true},
	})

	endpoint, err := service.Delete(t.Context(), deleteID)
	if endpoint != nil {
		t.Errorf("endpoint = %v, want nil", endpoint)
	}
	if !shared.IsNotFound(err) {
		t.Errorf("IsNotFound(%v) = false, want true", err)
	}
	onlyRequest(t, server)
}
