package webhooks_test

import (
	"errors"
	"testing"

	"github.com/massigerardi/bridgexyz-sdk/internal/sandboxtest"
	"github.com/massigerardi/bridgexyz-sdk/shared"
	"github.com/massigerardi/bridgexyz-sdk/webhooks"
)

func TestSandboxDelete(t *testing.T) {
	client := sandboxtest.Client(t)
	sandboxtest.RequireWrite(t)
	service := webhooks.NewService(client)
	created, err := service.Create(t.Context(), webhooks.CreateParams{
		URL:        "https://example.com/bridge-sdk-sandbox-delete",
		EventEpoch: webhooks.EventEpochWebhookCreation,
	}, sandboxtest.IdempotencyKey(t))
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	deletedByTest := false
	t.Cleanup(func() {
		if !deletedByTest {
			deleteEndpoint(t, service, created.ID)
		}
	})
	t.Logf("created webhook endpoint %s with status %s", created.ID, created.Status)

	deleted, err := service.Delete(t.Context(), created.ID)
	if err != nil {
		t.Fatalf("Delete: %v", err)
	}
	deletedByTest = true
	t.Logf("deleted webhook endpoint %s with status %s", deleted.ID, deleted.Status)
	if deleted.ID != created.ID || deleted.Status != webhooks.StatusDeleted {
		t.Errorf("ID, Status = %q, %q, want %q, %q", deleted.ID, deleted.Status, created.ID, webhooks.StatusDeleted)
	}

	assertNotListed(t, service, created.ID)
	logRepeatDelete(t, service, created.ID)
}

// assertNotListed fails unless List no longer holds the endpoint id.
func assertNotListed(t *testing.T, service *webhooks.Service, id string) {
	t.Helper()
	page, err := service.List(t.Context())
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	for _, endpoint := range page.Data {
		if endpoint.ID == id {
			t.Errorf("deleted endpoint %s still listed with status %s", id, endpoint.Status)
		}
	}
}

// logRepeatDelete deletes the already deleted endpoint id again and logs the
// outcome without asserting it, because Bridge does not document it.
func logRepeatDelete(t *testing.T, service *webhooks.Service, id string) {
	t.Helper()
	repeated, err := service.Delete(t.Context(), id)
	if err != nil {
		apiError, ok := errors.AsType[*shared.APIError](err)
		if !ok {
			t.Fatalf("repeat Delete: %v", err)
		}
		t.Logf("repeat delete: status %d, code %s, IsNotFound %v", apiError.StatusCode, apiError.Code, shared.IsNotFound(err))
		return
	}
	t.Logf("repeat delete: 2xx, endpoint %s with status %s", repeated.ID, repeated.Status)
}
