package webhooks_test

import (
	"errors"
	"net/http"
	"slices"
	"testing"

	"github.com/massigerardi/bridgexyz-sdk/internal/sandboxtest"
	"github.com/massigerardi/bridgexyz-sdk/shared"
	"github.com/massigerardi/bridgexyz-sdk/webhooks"
)

func TestSandboxUpdate(t *testing.T) {
	client := sandboxtest.Client(t)
	sandboxtest.RequireWrite(t)
	service := webhooks.NewService(client)
	created, err := service.Create(t.Context(), webhooks.CreateParams{
		URL:             "https://example.com/bridge-sdk-sandbox-update",
		EventEpoch:      webhooks.EventEpochWebhookCreation,
		EventCategories: []webhooks.EventCategory{webhooks.EventCategoryTransfer},
	}, sandboxtest.IdempotencyKey(t))
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	t.Cleanup(func() { deleteEndpoint(t, service, created.ID) })
	t.Logf("created webhook endpoint %s with status %s", created.ID, created.Status)

	activate := webhooks.UpdateParams{
		URL:             "https://example.com/bridge-sdk-sandbox-updated",
		Status:          webhooks.StatusActive,
		EventCategories: []webhooks.EventCategory{webhooks.EventCategoryCustomer, webhooks.EventCategoryRFI},
	}
	updated, err := service.Update(t.Context(), created.ID, activate)
	if err != nil {
		t.Fatalf("Update all fields: %v", err)
	}
	t.Logf("updated webhook endpoint %s to status %s", updated.ID, updated.Status)
	if updated.ID != created.ID || updated.URL != activate.URL || updated.Status != activate.Status {
		t.Errorf("ID, URL, Status = %q, %q, %q, want %q, %q, %q", updated.ID, updated.URL, updated.Status, created.ID, activate.URL, activate.Status)
	}
	if !slices.Equal(updated.EventCategories, activate.EventCategories) {
		t.Errorf("EventCategories = %q, want %q", updated.EventCategories, activate.EventCategories)
	}

	assertEmptyCategoriesRefused(t, service, created.ID)

	disabled, err := service.Update(t.Context(), created.ID, webhooks.UpdateParams{Status: webhooks.StatusDisabled})
	if err != nil {
		t.Fatalf("Update status: %v", err)
	}
	t.Logf("updated webhook endpoint %s to status %s", disabled.ID, disabled.Status)
	if disabled.Status != webhooks.StatusDisabled {
		t.Errorf("Status = %q, want %q", disabled.Status, webhooks.StatusDisabled)
	}
	if !slices.Equal(disabled.EventCategories, activate.EventCategories) {
		t.Errorf("EventCategories = %q, want unchanged %q", disabled.EventCategories, activate.EventCategories)
	}
}

// assertEmptyCategoriesRefused fails unless Bridge refuses an update of id
// with an empty category list with 400 invalid_parameters on
// event_categories, although the spec allows it (CD-101).
func assertEmptyCategoriesRefused(t *testing.T, service *webhooks.Service, id string) {
	t.Helper()
	_, err := service.Update(t.Context(), id, webhooks.UpdateParams{EventCategories: []webhooks.EventCategory{}})
	apiError, ok := errors.AsType[*shared.APIError](err)
	if !ok {
		t.Fatalf("Update empty categories: err = %v, want *shared.APIError", err)
	}
	t.Logf("Bridge refused empty categories with status %d", apiError.StatusCode)
	if apiError.StatusCode != http.StatusBadRequest || apiError.Code != "invalid_parameters" || !slices.Equal(apiError.Fields, []string{"event_categories"}) {
		t.Errorf("StatusCode, Code, Fields = %d, %q, %q, want 400, %q, [event_categories]", apiError.StatusCode, apiError.Code, apiError.Fields, "invalid_parameters")
	}
}
