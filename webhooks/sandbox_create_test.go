package webhooks_test

import (
	"context"
	"slices"
	"testing"

	"github.com/massigerardi/bridge-sdk/internal/sandboxtest"
	"github.com/massigerardi/bridge-sdk/internal/transport"
	"github.com/massigerardi/bridge-sdk/webhook"
	"github.com/massigerardi/bridge-sdk/webhooks"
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
	t.Cleanup(func() { deleteEndpoint(t, client, endpoint.ID) })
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

// deleteEndpoint deletes the webhook endpoint id through the transport,
// because an account holds at most five endpoints and the service's Delete is
// a later requirement.
func deleteEndpoint(t *testing.T, client *transport.Client, id string) {
	t.Helper()
	if id == "" {
		return
	}
	if err := client.Delete(context.Background(), "/webhooks/"+id, nil); err != nil {
		t.Errorf("delete webhook endpoint %s: %v", id, err)
		return
	}
	t.Logf("deleted webhook endpoint %s", id)
}
