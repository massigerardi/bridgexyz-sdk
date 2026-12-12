package prefundedaccounts_test

import (
	"fmt"
	"maps"
	"net/http"
	"slices"
	"testing"

	"github.com/massigerardi/bridgexyz-sdk/prefundedaccounts"
	"github.com/massigerardi/bridgexyz-sdk/shared"
)

// historyPageFromFixture returns the page ListHistory decodes from fixture.
func historyPageFromFixture(t *testing.T, fixture string) *shared.Page[prefundedaccounts.Event] {
	t.Helper()
	service, _ := newService(t, historyRoutes(http.StatusOK, fixture))
	page, err := service.ListHistory(t.Context(), historyAccountID, prefundedaccounts.HistoryListParams{})
	if err != nil {
		t.Fatalf("ListHistory: %v", err)
	}
	return page
}

// assertEventRedacted fails if event, its pointer, page or a struct holding
// event leaks any of sentinels. slog's JSON handler encodes a container
// without LogValue through json.Marshal, which is the unredacted wire format
// (AGENTS.md Redaction), so the containing struct is not checked under
// slog-json.
func assertEventRedacted(t *testing.T, event prefundedaccounts.Event, page *shared.Page[prefundedaccounts.Event], sentinels ...string) {
	t.Helper()
	values := map[string]any{"value": event, "pointer": &event, "page": page}
	for _, name := range slices.Sorted(maps.Keys(values)) {
		if leaking := leakingOutputs(values[name], sentinels...); len(leaking) > 0 {
			t.Errorf("%s leaks under %v", name, leaking)
		}
	}
	nested := struct{ E prefundedaccounts.Event }{E: event}
	leaking := slices.DeleteFunc(leakingOutputs(nested, sentinels...), func(key string) bool { return key == "slog-json" })
	if len(leaking) > 0 {
		t.Errorf("nested leaks under %v", leaking)
	}
}

func TestRedactHistoryEvent(t *testing.T) {
	page := historyPageFromFixture(t, historyFixture)
	event := page.Data[0]
	assertEventRedacted(t, event, page, "my_account", "500.00", "1300.31")

	want := "prefundedaccounts.Event{ID: abced012-4cdd-460c-9da3-34f7321bfa3f, Type: funding, Currency: usd, " +
		"CreatedAt: 2020-01-01T00:00:00.000Z}"
	for verb, got := range map[string]string{
		"String": event.String(), "GoString": event.GoString(),
		"%v": fmt.Sprintf("%v", event), "%#v": fmt.Sprintf("%#v", event), "%+v": fmt.Sprintf("%+v", &event),
	} {
		if got != want {
			t.Errorf("%s = %q, want %q", verb, got, want)
		}
	}
	assertLogKeys(t, event.LogValue(), "id", "type", "currency", "created_at")
}

func TestRedactHistoryEventTransferIDs(t *testing.T) {
	page := historyPageFromFixture(t, historyRefundedFixture)
	sentinels := []string{"my_account", "withdrawal_X1", "deposit_X2", "25.50", "1335.81", "1310.31"}
	for _, event := range page.Data {
		assertEventRedacted(t, event, page, sentinels...)
	}

	want := "prefundedaccounts.Event{ID: pa_event_2, Type: refunded transfer, Currency: usd, CreatedAt: 2020-01-03T00:00:00.000Z}"
	if got := page.Data[0].String(); got != want {
		t.Errorf("String = %q, want %q", got, want)
	}
}
