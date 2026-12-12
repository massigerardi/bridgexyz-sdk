package webhooks_test

import (
	"errors"
	"testing"

	"github.com/massigerardi/bridgexyz-sdk/internal/sandboxtest"
	"github.com/massigerardi/bridgexyz-sdk/shared"
	"github.com/massigerardi/bridgexyz-sdk/webhooks"
)

func TestSandboxUpcomingEventsAndLogs(t *testing.T) {
	client := sandboxtest.Client(t)
	sandboxtest.RequireWrite(t)
	service := webhooks.NewService(client)
	created, err := service.Create(t.Context(), webhooks.CreateParams{
		URL:        "https://example.com/bridge-sdk-sandbox-events-logs",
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

	events, err := service.ListUpcomingEvents(t.Context(), created.ID)
	if err != nil {
		t.Fatalf("ListUpcomingEvents: %v", err)
	}
	logUpcomingEvents(t, events)
	logs, err := service.ListLogs(t.Context(), created.ID)
	if err != nil {
		t.Fatalf("ListLogs: %v", err)
	}
	logDeliveryLogs(t, logs)

	if _, err := service.Delete(t.Context(), created.ID); err != nil {
		t.Fatalf("Delete: %v", err)
	}
	deletedByTest = true
	_, err = service.ListUpcomingEvents(t.Context(), created.ID)
	logDeletedOutcome(t, "upcoming events", err)
	_, err = service.ListLogs(t.Context(), created.ID)
	logDeletedOutcome(t, "logs", err)
}

// logUpcomingEvents logs the count, id, category and type of each event, and
// fails on an event with no id.
func logUpcomingEvents(t *testing.T, page *shared.Page[webhooks.Event]) {
	t.Helper()
	t.Logf("upcoming events: count %d, %d items", page.Count, len(page.Data))
	for index, event := range page.Data {
		if event.ID == "" {
			t.Errorf("Data[%d].ID is empty", index)
		}
		t.Logf("upcoming event %s: category %s, type %s", event.ID, event.Category, event.Type)
	}
}

// logDeliveryLogs logs the count, event id and status of each delivery, and
// fails on a delivery with no event id.
func logDeliveryLogs(t *testing.T, page *shared.Page[webhooks.DeliveryLog]) {
	t.Helper()
	t.Logf("delivery logs: count %d, %d items", page.Count, len(page.Data))
	for index, log := range page.Data {
		if log.EventID == "" {
			t.Errorf("Data[%d].EventID is empty", index)
		}
		t.Logf("delivery of event %s: status %d", log.EventID, log.StatusCode)
	}
}

// logDeletedOutcome logs the outcome of reading route on a deleted endpoint
// without asserting it, because Bridge does not document it.
func logDeletedOutcome(t *testing.T, route string, err error) {
	t.Helper()
	if err == nil {
		t.Logf("%s of deleted endpoint: 2xx", route)
		return
	}
	apiError, ok := errors.AsType[*shared.APIError](err)
	if !ok {
		t.Fatalf("%s of deleted endpoint: %v", route, err)
	}
	t.Logf("%s of deleted endpoint: status %d, code %s, IsNotFound %v", route, apiError.StatusCode, apiError.Code, shared.IsNotFound(err))
}
