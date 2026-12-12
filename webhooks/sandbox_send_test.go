package webhooks_test

import (
	"testing"

	"github.com/massigerardi/bridgexyz-sdk/internal/sandboxtest"
	"github.com/massigerardi/bridgexyz-sdk/webhooks"
)

func TestSandboxSend(t *testing.T) {
	client := sandboxtest.Client(t)
	sandboxtest.RequireWrite(t)
	service := webhooks.NewService(client)
	created, err := service.Create(t.Context(), webhooks.CreateParams{
		URL:        "https://example.com/bridge-sdk-sandbox-send",
		EventEpoch: webhooks.EventEpochWebhookCreation,
	}, sandboxtest.IdempotencyKey(t))
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	t.Cleanup(func() { deleteEndpoint(t, service, created.ID) })
	t.Logf("created webhook endpoint %s with status %s", created.ID, created.Status)

	events, err := service.ListUpcomingEvents(t.Context(), created.ID)
	if err != nil {
		t.Fatalf("ListUpcomingEvents: %v", err)
	}
	if len(events.Data) == 0 {
		t.Skip("the new endpoint has no upcoming event to redeliver; the sandbox does not guarantee events")
	}
	eventID := events.Data[0].ID

	if _, err := service.Send(t.Context(), created.ID, webhooks.SendParams{EventID: eventID}, sandboxtest.IdempotencyKey(t)); err != nil {
		t.Fatalf("Send: %v", err)
	}
	t.Logf("sent event %s to endpoint %s: 2xx", eventID, created.ID)
}
