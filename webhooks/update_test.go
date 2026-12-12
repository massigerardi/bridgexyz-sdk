package webhooks_test

import (
	"bytes"
	"errors"
	"net/http"
	"strings"
	"testing"

	"github.com/massigerardi/bridgexyz-sdk/internal/fakeserver"
	"github.com/massigerardi/bridgexyz-sdk/shared"
	"github.com/massigerardi/bridgexyz-sdk/webhooks"
)

const (
	updateSpecFixture = "spec/webhooks/update.json"
	updateID          = "wep_123"
	pathUpdate        = "/webhooks/wep_123"
	routeUpdate       = "PUT " + pathUpdate
)

// updateRoutes serves the spec example with 200 on the update route.
func updateRoutes() map[string]fakeserver.Route {
	return map[string]fakeserver.Route{routeUpdate: {Status: 200, Fixture: updateSpecFixture}}
}

// assertUpdateRequest fails unless server recorded exactly one keyless PUT to
// the update path with no query and body want.
func assertUpdateRequest(t *testing.T, server *fakeserver.Server, want string) {
	t.Helper()
	got := onlyRequest(t, server)
	assertRoute(t, got, http.MethodPut, pathUpdate, "")
	if values := got.Header.Values("Idempotency-Key"); len(values) != 0 {
		t.Errorf("Idempotency-Key = %q, want absent", values)
	}
	assertBody(t, got.Body, want)
}

func TestUpdateBodies(t *testing.T) {
	tests := map[string]struct {
		params webhooks.UpdateParams
		body   string
	}{
		"all fields": {
			params: webhooks.UpdateParams{
				URL:             "https://example.com/hooks",
				Status:          webhooks.StatusActive,
				EventCategories: []webhooks.EventCategory{webhooks.EventCategoryTransfer, webhooks.EventCategoryCustomer},
			},
			body: `{"url":"https://example.com/hooks","status":"active","event_categories":["transfer","customer"]}`,
		},
		"empty categories": {
			params: webhooks.UpdateParams{EventCategories: []webhooks.EventCategory{}},
			body:   `{"event_categories":[]}`,
		},
		"status only": {
			params: webhooks.UpdateParams{Status: webhooks.StatusDisabled},
			body:   `{"status":"disabled"}`,
		},
		"unknown values": {
			params: webhooks.UpdateParams{Status: "sdk_unnamed_status", EventCategories: []webhooks.EventCategory{"sdk_unnamed_category"}},
			body:   `{"status":"sdk_unnamed_status","event_categories":["sdk_unnamed_category"]}`,
		},
	}
	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			service, server := newService(t, updateRoutes())

			if _, err := service.Update(t.Context(), updateID, test.params); err != nil {
				t.Fatalf("Update: %v", err)
			}
			assertUpdateRequest(t, server, test.body)
		})
	}
}

func TestUpdateSpecExample(t *testing.T) {
	service, _ := newService(t, updateRoutes())

	endpoint, err := service.Update(t.Context(), updateID, webhooks.UpdateParams{Status: webhooks.StatusActive})
	if err != nil {
		t.Fatalf("Update: %v", err)
	}
	if endpoint.ID != "wep_123" || endpoint.URL != "https://my_updated_endpoint.xyz/hooks" {
		t.Errorf("ID, URL = %q, %q, want %q, %q", endpoint.ID, endpoint.URL, "wep_123", "https://my_updated_endpoint.xyz/hooks")
	}
	if endpoint.Status != webhooks.StatusActive {
		t.Errorf("Status = %q, want %q", endpoint.Status, webhooks.StatusActive)
	}
	assertSpecCategories(t, endpoint.EventCategories)
	if want := fixtureBytes(t, updateSpecFixture); !bytes.Equal(endpoint.RawJSON(), want) {
		t.Errorf("RawJSON() = %s, want the fixture bytes %s", endpoint.RawJSON(), want)
	}
}

func TestUpdateRefusesBadID(t *testing.T) {
	for _, id := range []string{"", " ", ".", "..", "wep/123"} {
		t.Run(id, func(t *testing.T) {
			service, server := newService(t, updateRoutes())

			endpoint, err := service.Update(t.Context(), id, webhooks.UpdateParams{Status: webhooks.StatusActive})
			if endpoint != nil {
				t.Errorf("endpoint = %v, want nil", endpoint)
			}
			assertValidation(t, err, "webhook_id")
			assertNoRequests(t, server)
		})
	}
}

func TestUpdateRefusesEmptyParams(t *testing.T) {
	service, server := newService(t, updateRoutes())

	endpoint, err := service.Update(t.Context(), updateID, webhooks.UpdateParams{})
	if endpoint != nil {
		t.Errorf("endpoint = %v, want nil", endpoint)
	}
	assertValidation(t, err, "params")
	assertNoRequests(t, server)
}

func TestUpdateRefusesBadURL(t *testing.T) {
	for _, bad := range []string{" ", "http://example.com/hooks", "https:///hooks", "/hooks"} {
		t.Run(bad, func(t *testing.T) {
			service, server := newService(t, updateRoutes())

			endpoint, err := service.Update(t.Context(), updateID, webhooks.UpdateParams{URL: bad})
			if endpoint != nil {
				t.Errorf("endpoint = %v, want nil", endpoint)
			}
			assertValidation(t, err, "url")
			if strings.TrimSpace(bad) != "" && strings.Contains(err.Error(), bad) {
				t.Errorf("error %q contains the URL", err)
			}
			assertNoRequests(t, server)
		})
	}
}

func TestUpdateNotFound(t *testing.T) {
	service, _ := newService(t, map[string]fakeserver.Route{routeUpdate: {Status: 404, Fixture: "errors/404_not_found.json"}})

	endpoint, err := service.Update(t.Context(), updateID, webhooks.UpdateParams{Status: webhooks.StatusActive})
	if endpoint != nil {
		t.Errorf("endpoint = %v, want nil", endpoint)
	}
	apiError, ok := errors.AsType[*shared.APIError](err)
	if !ok {
		t.Fatalf("err = %v, want *shared.APIError", err)
	}
	if apiError.StatusCode != http.StatusNotFound {
		t.Errorf("StatusCode = %d, want 404", apiError.StatusCode)
	}
}
