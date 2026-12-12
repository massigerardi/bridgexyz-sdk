package webhooks_test

import (
	"context"
	"slices"
	"testing"

	"github.com/massigerardi/bridgexyz-sdk/internal/sandboxtest"
	"github.com/massigerardi/bridgexyz-sdk/webhook"
	"github.com/massigerardi/bridgexyz-sdk/webhooks"
)

func TestSandboxCreate(t *testing.T) {
	client := sandboxtest.Client(t)
	sandboxtest.RequireWrite(t)
	service := webhooks.NewService(client)
	params := webhooks.CreateParams{
		URL:             "https://example.com/bridge-sdk-sandbox-hooks",
		EventEpoch:      webhooks.EventEpochWebhookCreation,
		EventCategories: []webhooks.EventCategory{webhooks.EventCategoryTransfer, webhooks.EventCategoryCustomer},
	}

	endpoint, err := service.Create(t.Context(), params, sandboxtest.IdempotencyKey(t))
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	t.Cleanup(func() { deleteEndpoint(t, service, endpoint.ID) })
	t.Logf("created webhook endpoint %s with status %s", endpoint.ID, endpoint.Status)
	if endpoint.ID == "" {
		t.Error("ID is empty")
	}
	if endpoint.Status != webhooks.StatusDisabled {
		t.Logf("status %q differs from the spec's disabled", endpoint.Status)
	}
	if endpoint.URL != params.URL {
		t.Errorf("URL = %q, want %q", endpoint.URL, params.URL)
	}
	if !slices.Equal(endpoint.EventCategories, params.EventCategories) {
		t.Errorf("EventCategories = %q, want %q", endpoint.EventCategories, params.EventCategories)
	}
	if _, err := webhook.ParsePublicKey(endpoint.PublicKey); err != nil {
		t.Errorf("webhook.ParsePublicKey(endpoint.PublicKey): %v", err)
	}
}

// deleteEndpoint deletes the webhook endpoint id through service, because an
// account holds at most five endpoints (CD-99).
func deleteEndpoint(t *testing.T, service *webhooks.Service, id string) {
	t.Helper()
	if id == "" {
		return
	}
	if _, err := service.Delete(context.Background(), id); err != nil {
		t.Errorf("delete webhook endpoint %s: %v", id, err)
		return
	}
	t.Logf("deleted webhook endpoint %s", id)
}
