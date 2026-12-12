package prefundedaccounts_test

import (
	"encoding/json"
	"errors"
	"net/http"
	"reflect"
	"testing"
	"time"

	"github.com/shopspring/decimal"

	"github.com/massigerardi/bridgexyz-sdk/internal/fakeserver"
	"github.com/massigerardi/bridgexyz-sdk/prefundedaccounts"
	"github.com/massigerardi/bridgexyz-sdk/shared"
)

const (
	historyFixture         = "spec/prefundedaccounts/history.json"
	historyRefundedFixture = "spec/prefundedaccounts/history_refunded_transfer.json"
	historyAccountID       = "pa_1"
	historyPath            = "/prefunded_accounts/" + historyAccountID + "/history"
	routeHistory           = "GET " + historyPath
)

// historyRoutes serves fixture with status on the history of
// historyAccountID, with no request body expected.
func historyRoutes(status int, fixture string) map[string]fakeserver.Route {
	return map[string]fakeserver.Route{routeHistory: {Status: status, Fixture: fixture, ExpectEmptyBody: true}}
}

// historyFixtureEvent is the history fixture's one event decoded without SDK
// types, and its bytes.
type historyFixtureEvent struct {
	createdAt time.Time
	element   json.RawMessage
}

// decodeHistoryFixture decodes the history fixture's one event.
func decodeHistoryFixture(t *testing.T) historyFixtureEvent {
	t.Helper()
	var envelope struct {
		Data []json.RawMessage `json:"data"`
	}
	if err := json.Unmarshal(fixtureBytes(t, historyFixture), &envelope); err != nil {
		t.Fatalf("decode fixture: %v", err)
	}
	if len(envelope.Data) != 1 {
		t.Fatalf("fixture has %d events, want 1", len(envelope.Data))
	}
	var item struct {
		CreatedAt time.Time `json:"created_at"`
	}
	if err := json.Unmarshal(envelope.Data[0], &item); err != nil {
		t.Fatalf("decode fixture item: %v", err)
	}
	return historyFixtureEvent{createdAt: item.CreatedAt, element: envelope.Data[0]}
}

// assertDecimal fails unless got equals want.
func assertDecimal(t *testing.T, name string, got shared.Amount, want string) {
	t.Helper()
	if wantValue := decimal.RequireFromString(want); !got.Equal(wantValue) {
		t.Errorf("%s = %s, want %s", name, got.String(), want)
	}
}

func TestListHistory(t *testing.T) {
	for _, testCase := range []struct {
		name     string
		params   prefundedaccounts.HistoryListParams
		rawQuery string
	}{
		{name: "zero params", rawQuery: ""},
		{name: "starting after", params: prefundedaccounts.HistoryListParams{CursorParams: shared.CursorParams{Limit: 5, StartingAfter: "e1"}}, rawQuery: "limit=5&starting_after=e1"},
		{name: "ending before", params: prefundedaccounts.HistoryListParams{CursorParams: shared.CursorParams{Limit: 5, EndingBefore: "e1"}}, rawQuery: "ending_before=e1&limit=5"},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			service, server := newService(t, historyRoutes(http.StatusOK, historyFixture))

			page, err := service.ListHistory(t.Context(), historyAccountID, testCase.params)
			if err != nil {
				t.Fatalf("ListHistory: %v", err)
			}
			got := onlyRequest(t, server)
			assertRoute(t, got, http.MethodGet, historyPath, testCase.rawQuery)
			assertIdempotencyKey(t, got, "")
			assertJSONBody(t, got.Body, "")
			assertHistoryFixturePage(t, page)
		})
	}
}

// assertHistoryFixturePage fails unless page holds every field of the
// history fixture's one event.
func assertHistoryFixturePage(t *testing.T, page *shared.Page[prefundedaccounts.Event]) {
	t.Helper()
	if page.Count != 1 || len(page.Data) != 1 {
		t.Fatalf("page = Count %d, %d items, want Count 1 and 1 item", page.Count, len(page.Data))
	}
	event := page.Data[0]
	want := decodeHistoryFixture(t)
	if event.ID != "abced012-4cdd-460c-9da3-34f7321bfa3f" {
		t.Errorf("ID = %q, want the fixture id", event.ID)
	}
	if event.Type != prefundedaccounts.EventTypeFunding {
		t.Errorf("Type = %q, want %q", event.Type, prefundedaccounts.EventTypeFunding)
	}
	assertDecimal(t, "Amount", event.Amount, "500.00")
	assertDecimal(t, "AvailableBalance", event.AvailableBalance, "1300.31")
	if event.Currency != shared.CurrencyUSD || event.Name != "my_account" {
		t.Errorf("Currency, Name = %q, %q, want usd, my_account", event.Currency, event.Name)
	}
	if event.DepositID != "" || event.WithdrawalID != "" {
		t.Errorf("DepositID, WithdrawalID = %q, %q, want both empty", event.DepositID, event.WithdrawalID)
	}
	if !event.CreatedAt.Equal(want.createdAt) {
		t.Errorf("CreatedAt = %v, want %v", event.CreatedAt.Time, want.createdAt)
	}
	var gotRaw, wantRaw any
	if err := json.Unmarshal(event.RawJSON(), &gotRaw); err != nil {
		t.Fatalf("decode Data[0].RawJSON(): %v", err)
	}
	if err := json.Unmarshal(want.element, &wantRaw); err != nil {
		t.Fatalf("decode fixture element: %v", err)
	}
	if !reflect.DeepEqual(gotRaw, wantRaw) {
		t.Error("Data[0].RawJSON() does not decode equal to the fixture element")
	}
}

func TestListHistoryRefundedTransfer(t *testing.T) {
	service, _ := newService(t, historyRoutes(http.StatusOK, historyRefundedFixture))

	page, err := service.ListHistory(t.Context(), historyAccountID, prefundedaccounts.HistoryListParams{})
	if err != nil {
		t.Fatalf("ListHistory: %v", err)
	}
	if page.Count != 2 || len(page.Data) != 2 {
		t.Fatalf("page = Count %d, %d items, want Count 2 and 2 items", page.Count, len(page.Data))
	}

	refunded := page.Data[0]
	if refunded.ID != "pa_event_2" || refunded.Type != prefundedaccounts.EventTypeRefundedTransfer || !refunded.Type.IsKnown() {
		t.Errorf("Data[0] = %s %q (known %v), want pa_event_2 %q known", refunded.ID, refunded.Type, refunded.Type.IsKnown(), prefundedaccounts.EventTypeRefundedTransfer)
	}
	if refunded.WithdrawalID != "withdrawal_X1" || refunded.DepositID != "" {
		t.Errorf("Data[0] WithdrawalID, DepositID = %q, %q, want withdrawal_X1, empty", refunded.WithdrawalID, refunded.DepositID)
	}
	assertDecimal(t, "Data[0].Amount", refunded.Amount, "25.50")

	unknown := page.Data[1]
	if unknown.ID != "pa_event_1" || unknown.Type != "refunded_transfer" || unknown.Type.IsKnown() {
		t.Errorf("Data[1] = %s %q (known %v), want pa_event_1 %q unknown", unknown.ID, unknown.Type, unknown.Type.IsKnown(), "refunded_transfer")
	}
	if unknown.DepositID != "deposit_X2" || unknown.WithdrawalID != "" {
		t.Errorf("Data[1] DepositID, WithdrawalID = %q, %q, want deposit_X2, empty", unknown.DepositID, unknown.WithdrawalID)
	}
	if !unknown.CreatedAt.Equal(time.Date(2020, 1, 2, 0, 0, 0, 0, time.UTC)) {
		t.Errorf("Data[1].CreatedAt = %v, want 2020-01-02T00:00:00Z", unknown.CreatedAt.Time)
	}
}

func TestListHistoryAPIError(t *testing.T) {
	service, server := newService(t, historyRoutes(http.StatusNotFound, "errors/404_not_found.json"))

	page, err := service.ListHistory(t.Context(), historyAccountID, prefundedaccounts.HistoryListParams{})
	if page != nil {
		t.Errorf("page = %v, want nil", page)
	}
	apiError, ok := errors.AsType[*shared.APIError](err)
	if !ok {
		t.Fatalf("err = %v, want *shared.APIError", err)
	}
	if apiError.StatusCode != http.StatusNotFound || apiError.Code != "not_found" {
		t.Errorf("StatusCode, Code = %d, %q, want 404, not_found", apiError.StatusCode, apiError.Code)
	}
	assertRoute(t, onlyRequest(t, server), http.MethodGet, historyPath, "")
}

func TestListHistoryEscapesID(t *testing.T) {
	const escapedPath = "/prefunded_accounts/pa%201/history"
	service, server := newService(t, map[string]fakeserver.Route{
		"GET " + escapedPath: {Status: http.StatusOK, Fixture: historyFixture, ExpectEmptyBody: true},
	})

	if _, err := service.ListHistory(t.Context(), "pa 1", prefundedaccounts.HistoryListParams{}); err != nil {
		t.Fatalf("ListHistory: %v", err)
	}
	assertRoute(t, onlyRequest(t, server), http.MethodGet, escapedPath, "")
}
