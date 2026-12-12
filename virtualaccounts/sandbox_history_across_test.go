package virtualaccounts_test

import (
	"errors"
	"net/http"
	"net/url"
	"strconv"
	"testing"
	"time"

	"github.com/massigerardi/bridgexyz-sdk/internal/sandboxtest"
	"github.com/massigerardi/bridgexyz-sdk/shared"
	"github.com/massigerardi/bridgexyz-sdk/virtualaccounts"
)

func TestSandboxHistoryAcrossCustomers(t *testing.T) {
	service := sandboxService(t)
	account := newSandboxVirtualAccount(t)
	since := time.Now().Add(-time.Minute)
	if _, err := service.SimulateDeposit(t.Context(), account.CustomerID, account.ID, depositParams("25.00"), sandboxtest.IdempotencyKey(t)); err != nil {
		t.Fatalf("SimulateDeposit: %v", err)
	}
	awaited := awaitEvents(t, account.CustomerID, account.ID, string(virtualaccounts.EventTypeFundsReceived), 1)

	received := virtualaccounts.HistoryFilters{EventType: virtualaccounts.EventTypeFundsReceived}
	page, err := service.ListHistoryAcrossCustomers(t.Context(), virtualaccounts.HistoryAcrossCustomersListParams{
		CursorParams: shared.CursorParams{Limit: 100}, HistoryFilters: received, UpdatedAfter: since,
	})
	if err != nil {
		t.Fatalf("ListHistoryAcrossCustomers: %v", err)
	}
	t.Logf("sandbox test: ListHistoryAcrossCustomers updated in the last minute returned %d funds_received events", page.Count)
	found := false
	for _, event := range page.Data {
		if event.ID == awaited[0] {
			found = true
		}
	}
	if !found {
		t.Errorf("ListHistoryAcrossCustomers did not return the awaited event %s", awaited[0])
	}

	seen := map[string]bool{}
	for event, err := range service.AllHistoryAcrossCustomers(t.Context(), virtualaccounts.HistoryAcrossCustomersListParams{
		CursorParams: shared.CursorParams{Limit: 1}, HistoryFilters: received,
	}) {
		if err != nil {
			t.Fatalf("AllHistoryAcrossCustomers: %v", err)
		}
		if seen[event.ID] {
			t.Errorf("AllHistoryAcrossCustomers yielded %s twice", event.ID)
		}
		seen[event.ID] = true
		if len(seen) == 3 {
			break
		}
	}
	t.Logf("sandbox test: AllHistoryAcrossCustomers with limit 1 yielded %d distinct funds_received events", len(seen))
}

// TestSandboxHistoryWindowProbe records whether Bridge accepts
// updated_after_ms with updated_before_ms on the all-customer history
// (CD-69). It sends the request raw, because Validate refuses the pair.
func TestSandboxHistoryWindowProbe(t *testing.T) {
	client := sandboxtest.Client(t)
	now := time.Now()
	query := url.Values{
		"updated_after_ms":  {strconv.FormatInt(now.Add(-time.Minute).UnixMilli(), 10)},
		"updated_before_ms": {strconv.FormatInt(now.UnixMilli(), 10)},
		"limit":             {"1"},
	}
	var page struct {
		Count int `json:"count"`
	}
	err := client.Get(t.Context(), "/virtual_accounts/history", query, &page)
	apiErr, ok := errors.AsType[*shared.APIError](err)
	if !ok {
		t.Fatalf("window probe err = %v, want *shared.APIError", err)
	}
	t.Logf("sandbox test: window probe answered %d %s", apiErr.StatusCode, apiErr.Code)
	if apiErr.StatusCode != http.StatusBadRequest || apiErr.Code != "invalid_parameters" {
		t.Errorf("window probe = %d %s, want 400 invalid_parameters", apiErr.StatusCode, apiErr.Code)
	}
}
