package webhooks_test

import (
	"testing"

	"github.com/massigerardi/bridgexyz-sdk/internal/sandboxtest"
	"github.com/massigerardi/bridgexyz-sdk/webhooks"
)

func TestSandboxList(t *testing.T) {
	client := sandboxtest.Client(t)

	page, err := webhooks.NewService(client).List(t.Context())
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	for index, endpoint := range page.Data {
		if endpoint.ID == "" {
			t.Errorf("Data[%d].ID is empty", index)
		}
		t.Logf("endpoint %s with status %s", endpoint.ID, endpoint.Status)
	}
	t.Logf("Count %d, %d items", page.Count, len(page.Data))
}

func TestSandboxListIncludesCreated(t *testing.T) {
	client := sandboxtest.Client(t)
	sandboxtest.RequireWrite(t)
	service := webhooks.NewService(client)
	params := webhooks.CreateParams{
		URL:        "https://example.com/bridge-sdk-sandbox-list",
		EventEpoch: webhooks.EventEpochWebhookCreation,
	}

	created, err := service.Create(t.Context(), params, sandboxtest.IdempotencyKey(t))
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	t.Cleanup(func() { deleteEndpoint(t, service, created.ID) })
	t.Logf("created webhook endpoint %s with status %s", created.ID, created.Status)

	page, err := service.List(t.Context())
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	index := -1
	for position, endpoint := range page.Data {
		t.Logf("listed endpoint %s with status %s", endpoint.ID, endpoint.Status)
		if endpoint.ID == created.ID {
			index = position
		}
	}
	if index < 0 {
		t.Fatalf("created endpoint %s not in the list", created.ID)
	}
	if listed := page.Data[index]; listed.URL != params.URL {
		t.Errorf("listed URL = %q, want %q", listed.URL, params.URL)
	}
}
