package transfers_test

import (
	"bytes"
	"errors"
	"net/http"
	"testing"

	"github.com/massigerardi/bridgexyz-sdk/internal/fakeserver"
	"github.com/massigerardi/bridgexyz-sdk/shared"
)

const (
	routeDelete = "DELETE /transfers/trf_1"
	pathDelete  = "/transfers/trf_1"
)

// deleteRoutes serves fixture with status on the delete route of transfer
// trf_1, which expects an empty request body. An empty fixture serves an
// empty response body.
func deleteRoutes(status int, fixture string) map[string]fakeserver.Route {
	return map[string]fakeserver.Route{routeDelete: {Status: status, Fixture: fixture, ExpectEmptyBody: true}}
}

func TestDeleteEmptyBody(t *testing.T) {
	service, server := newService(t, deleteRoutes(200, ""))

	transfer, err := service.Delete(t.Context(), "trf_1")
	if err != nil {
		t.Fatalf("Delete: %v", err)
	}
	got := onlyRequest(t, server)
	assertRoute(t, got, http.MethodDelete, pathDelete, "")
	assertIdempotencyKey(t, got, "")
	assertJSONBody(t, got.Body, "")

	if transfer == nil {
		t.Fatal("transfer = nil, want a zero-valued transfer")
	}
	if transfer.ID != "" {
		t.Errorf("ID = %q, want empty", transfer.ID)
	}
	if raw := transfer.RawJSON(); len(raw) != 0 {
		t.Errorf("RawJSON() has %d bytes, want empty", len(raw))
	}
}

func TestDeleteWithBody(t *testing.T) {
	service, server := newService(t, deleteRoutes(200, wireOnrampFixture))

	transfer, err := service.Delete(t.Context(), "trf_1")
	if err != nil {
		t.Fatalf("Delete: %v", err)
	}
	got := onlyRequest(t, server)
	assertRoute(t, got, http.MethodDelete, pathDelete, "")
	assertIdempotencyKey(t, got, "")
	assertJSONBody(t, got.Body, "")

	if transfer.ID != "X1" {
		t.Errorf("ID = %q, want %q", transfer.ID, "X1")
	}
	if want := fixtureBytes(t, wireOnrampFixture); !bytes.Equal(transfer.RawJSON(), want) {
		t.Error("RawJSON() does not equal the fixture bytes")
	}
}

func TestDeleteNotFound(t *testing.T) {
	service, _ := newService(t, deleteRoutes(404, "errors/404_not_found.json"))

	transfer, err := service.Delete(t.Context(), "trf_1")
	if transfer != nil {
		t.Errorf("transfer = %v, want nil", transfer)
	}
	if _, ok := errors.AsType[*shared.APIError](err); !ok {
		t.Fatalf("err = %v, want *shared.APIError", err)
	}
	if !shared.IsNotFound(err) {
		t.Errorf("IsNotFound(%v) = false, want true", err)
	}
}

func TestDeleteRefusesBadIDs(t *testing.T) {
	badIDs := map[string]string{"blank": "", "dot": ".", "dot dot": "..", "slash": "a/b"}
	for name, badID := range badIDs {
		t.Run(name, func(t *testing.T) {
			service, server := newService(t, map[string]fakeserver.Route{})
			transfer, err := service.Delete(t.Context(), badID)
			if transfer != nil {
				t.Errorf("transfer = %v, want nil", transfer)
			}
			assertValidation(t, err, "transfer_id")
			assertNoRequests(t, server)
		})
	}
}
