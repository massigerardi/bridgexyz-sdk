package wallets_test

import (
	"encoding/json"
	"net/http"
	"testing"
	"time"

	"github.com/shopspring/decimal"

	"github.com/massigerardi/bridgexyz-sdk/internal/fakeserver"
	"github.com/massigerardi/bridgexyz-sdk/shared"
	"github.com/massigerardi/bridgexyz-sdk/wallets"
)

const (
	historyFixture      = "sandbox/wallets/history.json"
	historyPageFixture  = "sandbox/wallets/history_page.json"
	historyDrainFixture = "spec/wallets/history_deposit_drain.json"
	historyPath         = "/wallets/wal_1/history"
)

// historyRoutes serves fixture on the history of wal_1, with no request body
// expected.
func historyRoutes(fixture string) map[string]fakeserver.Route {
	return map[string]fakeserver.Route{"GET " + historyPath: {Status: 200, Fixture: fixture, ExpectEmptyBody: true}}
}

// historyFixtureItem holds the fields of a history fixture item the tests
// read, decoded without SDK types.
type historyFixtureItem struct {
	ID               string `json:"id"`
	BridgeWalletID   string `json:"bridge_wallet_id"`
	Amount           string `json:"amount"`
	AvailableBalance string `json:"available_balance"`
}

// decodeHistoryFixture decodes the items and item bytes of the history
// fixture name, in fixture order.
func decodeHistoryFixture(t *testing.T, name string) ([]historyFixtureItem, []json.RawMessage) {
	t.Helper()
	var envelope struct {
		Data []json.RawMessage `json:"data"`
	}
	if err := json.Unmarshal(fixtureBytes(t, name), &envelope); err != nil {
		t.Fatalf("decode %s: %v", name, err)
	}
	items := make([]historyFixtureItem, len(envelope.Data))
	for index, element := range envelope.Data {
		if err := json.Unmarshal(element, &items[index]); err != nil {
			t.Fatalf("decode %s item %d: %v", name, index, err)
		}
	}
	return items, envelope.Data
}

func TestListHistory(t *testing.T) {
	service, server := newService(t, historyRoutes(historyFixture))
	start := time.Date(2026, 11, 9, 18, 21, 30, 144_000_000, time.UTC)

	page, err := service.ListHistory(t.Context(), "wal_1", wallets.HistoryListParams{
		CursorParams: shared.CursorParams{Limit: 1},
		StartingTime: start,
	})
	if err != nil {
		t.Fatalf("ListHistory: %v", err)
	}
	got := onlyRequest(t, server)
	assertRoute(t, got, http.MethodGet, historyPath, "limit=1&starting_time=2026-11-09T18%3A21%3A30.144Z")
	assertIdempotencyKey(t, got, "")

	items, elements := decodeHistoryFixture(t, historyFixture)
	if len(page.Data) != len(items) {
		t.Fatalf("len(Data) = %d, want %d", len(page.Data), len(items))
	}
	for index, event := range page.Data {
		want := items[index]
		if event.ID != want.ID || event.BridgeWalletID != want.BridgeWalletID {
			t.Errorf("item %d = %s on %s, want %s on %s", index, event.ID, event.BridgeWalletID, want.ID, want.BridgeWalletID)
		}
		if event.Type != wallets.EventTypeDirectDeposit || !event.Type.IsKnown() {
			t.Errorf("item %d Type = %q (known %v), want known %q", index, event.Type, event.Type.IsKnown(), wallets.EventTypeDirectDeposit)
		}
		if !event.Amount.Equal(decimal.RequireFromString(want.Amount)) {
			t.Errorf("item %d Amount does not equal %s", index, want.Amount)
		}
		if !event.AvailableBalance.Equal(decimal.RequireFromString(want.AvailableBalance)) {
			t.Errorf("item %d AvailableBalance does not equal %s", index, want.AvailableBalance)
		}
		if event.PaymentRoute != nil {
			t.Errorf("item %d PaymentRoute = %v, want nil", index, event.PaymentRoute)
		}
		assertSameJSON(t, event.RawJSON(), elements[index])
	}
}

func TestListHistoryWindowAndCursor(t *testing.T) {
	service, server := newService(t, historyRoutes(historyPageFixture))
	items, _ := decodeHistoryFixture(t, historyFixture)

	_, err := service.ListHistory(t.Context(), "wal_1", wallets.HistoryListParams{
		CursorParams: shared.CursorParams{Limit: 1, StartingAfter: items[0].ID},
		StartingTime: time.Date(2026, 11, 9, 10, 0, 0, 0, time.UTC),
		EndingTime:   time.Date(2026, 11, 9, 13, 30, 0, 0, time.FixedZone("X", 2*3600)),
	})
	if err != nil {
		t.Fatalf("ListHistory: %v", err)
	}
	got := onlyRequest(t, server)
	assertRoute(t, got, http.MethodGet, historyPath,
		"ending_time=2026-11-09T11%3A30%3A00.000Z&limit=1&starting_after="+items[0].ID+"&starting_time=2026-11-09T10%3A00%3A00.000Z")
	assertIdempotencyKey(t, got, "")
}

func TestListHistoryPaymentRoute(t *testing.T) {
	service, _ := newService(t, historyRoutes(historyDrainFixture))

	page, err := service.ListHistory(t.Context(), "wal_1", wallets.HistoryListParams{})
	if err != nil {
		t.Fatalf("ListHistory: %v", err)
	}
	if len(page.Data) != 1 {
		t.Fatalf("len(Data) = %d, want 1", len(page.Data))
	}
	event := page.Data[0]
	if event.Type != wallets.EventTypeDeposit {
		t.Errorf("Type = %q, want %q", event.Type, wallets.EventTypeDeposit)
	}
	route := event.PaymentRoute
	if route == nil {
		t.Fatal("PaymentRoute = nil, want the drain route")
	}
	if route.Type != wallets.PaymentRouteTypeDrain || !route.Type.IsKnown() {
		t.Errorf("PaymentRoute.Type = %q (known %v), want known %q", route.Type, route.Type.IsKnown(), wallets.PaymentRouteTypeDrain)
	}
	for name, ids := range map[string][2]string{
		"DrainID":              {route.DrainID, "drain_123"},
		"LiquidationAddressID": {route.LiquidationAddressID, "la_123"},
		"CustomerID":           {route.CustomerID, "cust_123"},
		"Destination.TxHash":   {event.Destination.TxHash, "0xdeadbeef"},
	} {
		if ids[0] != ids[1] {
			t.Errorf("%s = %q, want %q", name, ids[0], ids[1])
		}
	}
	if event.Source.PaymentRail != shared.PaymentRailACH {
		t.Errorf("Source.PaymentRail = %q, want %q", event.Source.PaymentRail, shared.PaymentRailACH)
	}
}

func TestEventEnumsIsKnown(t *testing.T) {
	for _, eventType := range []wallets.EventType{
		wallets.EventTypeDeposit, wallets.EventTypeDirectDeposit, wallets.EventTypeWithdrawal, wallets.EventTypeReturn,
		wallets.EventTypeUndeliverable, wallets.EventTypeCardSpend, wallets.EventTypeCardRefund,
	} {
		if !eventType.IsKnown() {
			t.Errorf("EventType(%q).IsKnown() = false, want true", eventType)
		}
	}
	for _, routeType := range []wallets.PaymentRouteType{
		wallets.PaymentRouteTypeTransfer, wallets.PaymentRouteTypeLiquidationAddress, wallets.PaymentRouteTypeVirtualAccount,
		wallets.PaymentRouteTypeCardSpend, wallets.PaymentRouteTypeDrain, wallets.PaymentRouteTypeStaticMemoEvent,
		wallets.PaymentRouteTypeVirtualAccountEvent,
	} {
		if !routeType.IsKnown() {
			t.Errorf("PaymentRouteType(%q).IsKnown() = false, want true", routeType)
		}
	}
	if wallets.EventType("zzz").IsKnown() || wallets.PaymentRouteType("zzz").IsKnown() {
		t.Error(`IsKnown() = true for "zzz", want false`)
	}

	var event wallets.Event
	if err := json.Unmarshal([]byte(`{"id":"ev_1","type":"zzz","payment_route":{"type":"zzz"}}`), &event); err != nil {
		t.Fatalf("decode unknown types: %v", err)
	}
	if event.Type != "zzz" || event.PaymentRoute == nil || event.PaymentRoute.Type != "zzz" {
		t.Errorf("decoded types = %q and %v, want zzz for both", event.Type, event.PaymentRoute == nil)
	}
}

func TestHistoryValidate(t *testing.T) {
	start := time.Date(2026, 11, 9, 10, 0, 0, 0, time.UTC)
	for _, end := range []time.Time{start.Add(-time.Hour), start} {
		params := wallets.HistoryListParams{StartingTime: start, EndingTime: end}
		assertValidation(t, params.Validate(), "ending_time")
	}
	for name, params := range map[string]wallets.HistoryListParams{
		"window":        {StartingTime: start, EndingTime: start.Add(time.Minute)},
		"starting only": {StartingTime: start},
		"ending only":   {EndingTime: start},
	} {
		if err := params.Validate(); err != nil {
			t.Errorf("%s: Validate() = %v, want nil", name, err)
		}
	}

	service, server := newService(t, historyRoutes(historyFixture))
	_, err := service.ListHistory(t.Context(), "wal_1", wallets.HistoryListParams{StartingTime: start, EndingTime: start.Add(-time.Hour)})
	assertValidation(t, err, "ending_time")
	assertNoRequests(t, server)
}

func TestListHistoryRefusesWalletID(t *testing.T) {
	for _, walletID := range []string{"", "..", "wal/1"} {
		service, server := newService(t, historyRoutes(historyFixture))
		_, err := service.ListHistory(t.Context(), walletID, wallets.HistoryListParams{})
		assertValidation(t, err, "wallet_id")
		assertOneHistoryRefusal(t, service.AllHistory(t.Context(), walletID, wallets.HistoryListParams{}), "wallet_id")
		assertNoRequests(t, server)
	}
}
