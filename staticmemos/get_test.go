package staticmemos_test

import (
	"net/http"
	"testing"

	"github.com/massigerardi/bridgexyz-sdk/internal/fakeserver"
)

const (
	routeGet = "GET /customers/cus_1/static_memos/sm_1"
	pathGet  = "/customers/cus_1/static_memos/sm_1"
)

func TestGet(t *testing.T) {
	service, server := newService(t, map[string]fakeserver.Route{routeGet: {Status: 200, Fixture: createFixture}})

	memo, err := service.Get(t.Context(), "cus_1", "sm_1")
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	got := onlyRequest(t, server)
	assertRoute(t, got, http.MethodGet, pathGet, "")
	assertIdempotencyKey(t, got, "")
	assertBody(t, got.Body, "")
	assertDecodedFixture(t, memo)
}

func TestGetRefusesBadIDs(t *testing.T) {
	badIDs := map[string]string{"blank": "", "slash": "a/b"}
	for name, badID := range badIDs {
		t.Run("customer "+name, func(t *testing.T) {
			service, server := newService(t, map[string]fakeserver.Route{})
			_, err := service.Get(t.Context(), badID, "sm_1")
			assertValidation(t, err, "customer_id")
			assertNoRequests(t, server)
		})
		t.Run("static memo "+name, func(t *testing.T) {
			service, server := newService(t, map[string]fakeserver.Route{})
			_, err := service.Get(t.Context(), "cus_1", badID)
			assertValidation(t, err, "static_memo_id")
			assertNoRequests(t, server)
		})
	}
}
