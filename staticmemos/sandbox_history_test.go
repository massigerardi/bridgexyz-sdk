package staticmemos_test

import (
	"errors"
	"net/http"
	"testing"

	"github.com/massigerardi/bridgexyz-sdk/internal/sandboxtest"
	"github.com/massigerardi/bridgexyz-sdk/shared"
	"github.com/massigerardi/bridgexyz-sdk/staticmemos"
)

// Bridge has no static memo deposit simulation, so a fresh memo's history
// may be empty and these tests check the shape, the cursor and that Bridge
// accepts the filters, not what the filters keep (CD-95).

func TestSandboxHistory(t *testing.T) {
	service := sandboxService(t)
	customerID := sandboxtest.ApprovedCustomer(t)
	memoID := newSandboxMemo(t, service, customerID)

	page, err := service.ListHistory(t.Context(), customerID, memoID, staticmemos.HistoryListParams{})
	if err != nil {
		t.Fatalf("ListHistory: %v", err)
	}
	t.Logf("sandbox test: ListHistory on %s: count %d, %d events", memoID, page.Count, len(page.Data))
	for _, event := range page.Data {
		if event.StaticMemoID != memoID {
			t.Errorf("event %s has StaticMemoID %s, want %s", event.ID, event.StaticMemoID, memoID)
		}
	}

	var ids []string
	for event, err := range service.AllHistory(t.Context(), customerID, memoID, staticmemos.HistoryListParams{CursorParams: shared.CursorParams{Limit: 1}}) {
		if err != nil {
			t.Fatalf("AllHistory: %v", err)
		}
		ids = append(ids, event.ID)
	}
	t.Logf("sandbox test: AllHistory with limit 1 on %s: ids %v", memoID, ids)
	assertDistinct(t, ids)

	filtered, err := service.ListHistory(t.Context(), customerID, memoID, staticmemos.HistoryListParams{
		EventType: staticmemos.EventTypeFundsReceived, DepositIDs: []string{"deposit_placeholder_1", "deposit_placeholder_2"},
	})
	if err != nil {
		t.Fatalf("ListHistory with event_type and deposit_ids[]: %v", err)
	}
	t.Logf("sandbox test: ListHistory with event_type funds_received and two deposit_ids[]: count %d, %d events", filtered.Count, len(filtered.Data))
}

func TestSandboxHistoryAcrossCustomers(t *testing.T) {
	service := sandboxService(t)
	limitOne := staticmemos.HistoryListParams{CursorParams: shared.CursorParams{Limit: 1}}

	page, err := service.ListHistoryAcrossCustomers(t.Context(), limitOne)
	if err != nil {
		t.Fatalf("ListHistoryAcrossCustomers: %v", err)
	}
	t.Logf("sandbox test: ListHistoryAcrossCustomers with limit 1: count %d, %d events", page.Count, len(page.Data))
	if len(page.Data) > 1 {
		t.Errorf("ListHistoryAcrossCustomers with limit 1 returned %d events, want at most 1", len(page.Data))
	}

	var ids []string
	for event, err := range service.AllHistoryAcrossCustomers(t.Context(), limitOne) {
		if err != nil {
			t.Fatalf("AllHistoryAcrossCustomers: %v", err)
		}
		ids = append(ids, event.ID)
		if len(ids) == acrossItems {
			break
		}
	}
	t.Logf("sandbox test: AllHistoryAcrossCustomers with limit 1: ids %v", ids)
	assertDistinct(t, ids)

	recent, err := service.ListHistoryAcrossCustomers(t.Context(), staticmemos.HistoryListParams{CursorParams: shared.CursorParams{Limit: 100}})
	if err != nil {
		t.Fatalf("ListHistoryAcrossCustomers with limit 100: %v", err)
	}
	if len(recent.Data) == 0 {
		t.Log("sandbox test: no static memo event exists, so the per-memo cursor cannot be checked on a populated history")
		return
	}
	busiest := busiestMemo(recent.Data)
	assertMemoHistoryPages(t, service, busiest.CustomerID, busiest.StaticMemoID)
}

// busiestMemo returns an event of the static memo with the most
// events, so its history spans the most one-event pages.
func busiestMemo(events []staticmemos.Event) staticmemos.Event {
	counts := map[string]int{}
	busiest := events[0]
	for _, event := range events {
		counts[event.StaticMemoID]++
		if counts[event.StaticMemoID] > counts[busiest.StaticMemoID] {
			busiest = event
		}
	}
	return busiest
}

// assertMemoHistoryPages ranges over AllHistory with limit 1 on the static
// memo staticMemoID of customerID, and fails unless it yields at least one
// event, every event belongs to the memo and no id comes twice.
func assertMemoHistoryPages(t *testing.T, service *staticmemos.Service, customerID, staticMemoID string) {
	t.Helper()
	var ids []string
	for event, err := range service.AllHistory(t.Context(), customerID, staticMemoID, staticmemos.HistoryListParams{CursorParams: shared.CursorParams{Limit: 1}}) {
		if err != nil {
			t.Fatalf("AllHistory: %v", err)
		}
		if event.StaticMemoID != staticMemoID {
			t.Errorf("event %s has StaticMemoID %s, want %s", event.ID, event.StaticMemoID, staticMemoID)
		}
		ids = append(ids, event.ID)
	}
	t.Logf("sandbox test: AllHistory with limit 1 on %s: %d ids %v", staticMemoID, len(ids), ids)
	if len(ids) == 0 {
		t.Errorf("AllHistory on %s yielded no event, want at least the one the global history listed", staticMemoID)
	}
	assertDistinct(t, ids)
}

// TestSandboxHistoryFilterProbe records which event_type values Bridge
// accepts on the all-customer history (CD-95): refund, from the spec's filter
// enum, and not refunded, from the StaticMemoEvent type enum.
func TestSandboxHistoryFilterProbe(t *testing.T) {
	service := sandboxService(t)

	page, err := service.ListHistoryAcrossCustomers(t.Context(), staticmemos.HistoryListParams{EventType: "refund"})
	if err != nil {
		t.Fatalf("ListHistoryAcrossCustomers with event_type refund: %v", err)
	}
	t.Logf("sandbox test: event_type refund: count %d", page.Count)

	_, err = service.ListHistoryAcrossCustomers(t.Context(), staticmemos.HistoryListParams{EventType: staticmemos.EventTypeRefunded})
	apiErr, ok := errors.AsType[*shared.APIError](err)
	if !ok {
		t.Fatalf("event_type refunded err = %v, want *shared.APIError", err)
	}
	t.Logf("sandbox test: event_type refunded answered %d %s", apiErr.StatusCode, apiErr.Code)
	if apiErr.StatusCode != http.StatusBadRequest || apiErr.Code != "invalid_parameters" {
		t.Errorf("event_type refunded = %d %s, want 400 invalid_parameters", apiErr.StatusCode, apiErr.Code)
	}
}
