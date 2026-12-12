package virtualaccounts_test

import (
	"testing"

	"github.com/massigerardi/bridgexyz-sdk/internal/sandboxtest"
	"github.com/massigerardi/bridgexyz-sdk/shared"
	"github.com/massigerardi/bridgexyz-sdk/virtualaccounts"
)

func TestSandboxHistory(t *testing.T) {
	service := sandboxService(t)
	account := newSandboxVirtualAccount(t)
	for _, amount := range []string{"25.00", "10.00"} {
		if _, err := service.SimulateDeposit(t.Context(), account.CustomerID, account.ID, depositParams(amount), sandboxtest.IdempotencyKey(t)); err != nil {
			t.Fatalf("SimulateDeposit %s: %v", amount, err)
		}
	}
	awaited := awaitEvents(t, account.CustomerID, account.ID, string(virtualaccounts.EventTypeFundsReceived), 2)

	received := virtualaccounts.HistoryFilters{EventType: virtualaccounts.EventTypeFundsReceived}
	seen := map[string]int{}
	for event, err := range service.AllHistory(t.Context(), account.CustomerID, account.ID, virtualaccounts.HistoryListParams{
		CursorParams: shared.CursorParams{Limit: 1}, HistoryFilters: received,
	}) {
		if err != nil {
			t.Fatalf("AllHistory: %v", err)
		}
		seen[event.ID]++
	}
	t.Logf("sandbox test: AllHistory with limit 1 yielded %d distinct funds_received events on %s", len(seen), account.ID)
	for _, id := range awaited {
		if seen[id] != 1 {
			t.Errorf("AllHistory yielded %s %d times, want 1", id, seen[id])
		}
	}

	depositIDs := receivedDepositIDs(t, service, account, received)
	if len(depositIDs) != 2 || depositIDs[0] == depositIDs[1] {
		t.Fatalf("funds_received deposit ids = %v, want two different ids", depositIDs)
	}
	first, second := depositIDs[0], depositIDs[1]

	byOne := historyDepositIDs(t, service, account, virtualaccounts.HistoryFilters{DepositID: first})
	t.Logf("sandbox test: deposit_id %s returned events of deposits %v", first, byOne)
	if len(byOne) != 1 || byOne[first] == 0 {
		t.Errorf("deposit_id %s returned events of deposits %v, want only %s", first, byOne, first)
	}

	// The account holds only these two deposits, so only a one-entry
	// deposit_ids[] shows that Bridge applies the filter rather than
	// ignoring it.
	byList := historyDepositIDs(t, service, account, virtualaccounts.HistoryFilters{DepositIDs: []string{first}})
	t.Logf("sandbox test: deposit_ids[] %s returned events of deposits %v", first, byList)
	if len(byList) != 1 || byList[first] == 0 {
		t.Errorf("deposit_ids[] %s returned events of deposits %v, want only %s", first, byList, first)
	}

	byBoth := historyDepositIDs(t, service, account, virtualaccounts.HistoryFilters{DepositIDs: []string{first, second}})
	t.Logf("sandbox test: deposit_ids[] %s,%s returned events of deposits %v", first, second, byBoth)
	if len(byBoth) != 2 || byBoth[first] == 0 || byBoth[second] == 0 {
		t.Errorf("deposit_ids[] %s,%s returned events of deposits %v, want both and only those", first, second, byBoth)
	}
}

// receivedDepositIDs returns the deposit ids of the events ListHistory
// returns for account with filters, in Bridge's order.
func receivedDepositIDs(t *testing.T, service *virtualaccounts.Service, account *virtualaccounts.VirtualAccount, filters virtualaccounts.HistoryFilters) []string {
	t.Helper()
	page, err := service.ListHistory(t.Context(), account.CustomerID, account.ID, virtualaccounts.HistoryListParams{HistoryFilters: filters})
	if err != nil {
		t.Fatalf("ListHistory: %v", err)
	}
	t.Logf("sandbox test: ListHistory event_type %s returned %d events on %s", filters.EventType, page.Count, account.ID)
	var depositIDs []string
	for _, event := range page.Data {
		depositIDs = append(depositIDs, event.DepositID)
	}
	return depositIDs
}

// historyDepositIDs returns how many events ListHistory returns for account
// with filters, per deposit id.
func historyDepositIDs(t *testing.T, service *virtualaccounts.Service, account *virtualaccounts.VirtualAccount, filters virtualaccounts.HistoryFilters) map[string]int {
	t.Helper()
	page, err := service.ListHistory(t.Context(), account.CustomerID, account.ID, virtualaccounts.HistoryListParams{HistoryFilters: filters})
	if err != nil {
		t.Fatalf("ListHistory: %v", err)
	}
	counts := map[string]int{}
	for _, event := range page.Data {
		counts[event.DepositID]++
	}
	return counts
}
