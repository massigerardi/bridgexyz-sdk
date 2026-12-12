package webhooks_test

import (
	"testing"

	"github.com/massigerardi/bridgexyz-sdk/internal/sandboxtest"
	"github.com/massigerardi/bridgexyz-sdk/shared"
	"github.com/massigerardi/bridgexyz-sdk/webhooks"
)

// sandboxEventsCategory is the category AllEvents filters on.
const sandboxEventsCategory = webhooks.EventCategoryCustomer

// sandboxEventsMaxItems bounds how many events AllEvents yields before the
// test stops ranging.
const sandboxEventsMaxItems = 10

func TestSandboxListEvents(t *testing.T) {
	service := webhooks.NewService(sandboxtest.Client(t))

	page, err := service.ListEvents(t.Context(), webhooks.EventListParams{CursorParams: shared.CursorParams{Limit: 5}})
	if err != nil {
		t.Fatalf("ListEvents: %v", err)
	}
	t.Logf("events: count %d, %d items", page.Count, len(page.Data))
	for _, event := range page.Data {
		t.Logf("event %s: category %s, sequence %d", event.ID, event.Category, event.Sequence)
	}

	params := webhooks.EventListParams{Category: sandboxEventsCategory, CursorParams: shared.CursorParams{Limit: 2}}
	yielded := 0
	var previousSequence int64
	for event, err := range service.AllEvents(t.Context(), params) {
		if err != nil {
			t.Fatalf("AllEvents after %d events: %v", yielded, err)
		}
		assertSandboxEvent(t, event, previousSequence)
		previousSequence = event.Sequence
		yielded++
		if yielded == sandboxEventsMaxItems {
			break
		}
	}
	if yielded == 0 {
		t.Logf("AllEvents with category %s yielded no events", sandboxEventsCategory)
		return
	}
	t.Logf("AllEvents with category %s yielded %d events in ascending sequence", sandboxEventsCategory, yielded)
}

// assertSandboxEvent logs event's id, category and sequence, and fails
// unless it has an id, the filter category and a sequence above
// previousSequence.
func assertSandboxEvent(t *testing.T, event webhooks.Event, previousSequence int64) {
	t.Helper()
	t.Logf("all events %s: category %s, sequence %d", event.ID, event.Category, event.Sequence)
	if event.ID == "" {
		t.Error("event ID is empty")
	}
	if event.Category != sandboxEventsCategory {
		t.Errorf("Category = %q, want %q", event.Category, sandboxEventsCategory)
	}
	if event.Sequence <= previousSequence {
		t.Errorf("Sequence = %d, want above the previous %d", event.Sequence, previousSequence)
	}
}
