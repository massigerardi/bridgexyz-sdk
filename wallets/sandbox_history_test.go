package wallets_test

import (
	"testing"
	"time"

	"github.com/massigerardi/bridgexyz-sdk/internal/sandboxtest"
	"github.com/massigerardi/bridgexyz-sdk/shared"
	"github.com/massigerardi/bridgexyz-sdk/wallets"
)

// Polling bounds for the history to show the test's deposit (D-14).
const (
	historyPollInterval = 2 * time.Second
	historyPollReads    = 30
)

// awaitHistory reads the history of walletID from start every
// historyPollInterval until it holds at least want events, and returns how
// long that took. It fails the test after historyPollReads reads.
func awaitHistory(t *testing.T, service *wallets.Service, walletID string, start time.Time, want int) time.Duration {
	t.Helper()
	began := time.Now()
	for read := 1; read <= historyPollReads; read++ {
		page, err := service.ListHistory(t.Context(), walletID, wallets.HistoryListParams{StartingTime: start})
		if err != nil {
			t.Fatalf("ListHistory read %d: %v", read, err)
		}
		if len(page.Data) >= want {
			return time.Since(began)
		}
		if read < historyPollReads {
			time.Sleep(historyPollInterval)
		}
	}
	t.Fatalf("wallet %s history showed fewer than %d events after %d reads %s apart", walletID, want, historyPollReads, historyPollInterval)
	return 0
}

func TestSandboxHistory(t *testing.T) {
	service := sandboxService(t)
	funded := sandboxtest.FundedWallet(t)
	start := time.Now().Add(-10 * time.Minute)

	if _, err := service.SimulateDeposit(t.Context(), funded.CustomerID, funded.ID, depositParams("1.00"), sandboxtest.IdempotencyKey(t)); err != nil {
		t.Fatalf("SimulateDeposit: %v", err)
	}
	settled := awaitHistory(t, service, funded.ID, start, 2)
	t.Logf("wallet %s history showed 2 events after %s", funded.ID, settled.Round(time.Second))

	recorder := &queryRecorder{}
	params := wallets.HistoryListParams{
		CursorParams: shared.CursorParams{Limit: 1},
		StartingTime: start,
		EndingTime:   time.Now().Add(time.Minute),
	}
	var ids []string
	for event, err := range recordingService(t, recorder).AllHistory(t.Context(), funded.ID, params) {
		if err != nil {
			t.Fatalf("AllHistory: %v", err)
		}
		t.Logf("AllHistory yielded event %s of type %s", event.ID, event.Type)
		if event.CreatedAt.Before(start) {
			t.Errorf("event %s was created before the window start", event.ID)
		}
		ids = append(ids, event.ID)
	}
	queries := recorder.recorded()
	t.Logf("AllHistory with limit 1: %d requests, %d events", len(queries), len(ids))
	if len(ids) < 2 {
		t.Fatalf("AllHistory yielded %d events, want at least 2", len(ids))
	}
	assertDistinct(t, "AllHistory", ids)
	for index, query := range queries {
		if query.Get("starting_time") == "" || query.Get("ending_time") == "" {
			t.Errorf("request %d lacks starting_time or ending_time", index)
		}
		if index > 0 && query.Get("starting_after") == "" {
			t.Errorf("request %d lacks starting_after", index)
		}
	}
}
