package staticmemos_test

import (
	"net/http"
	"testing"
	"time"

	"github.com/massigerardi/bridgexyz-sdk/internal/fakeserver"
	"github.com/massigerardi/bridgexyz-sdk/shared"
	"github.com/massigerardi/bridgexyz-sdk/staticmemos"
)

const (
	historyFixture    = "spec/staticmemos/history.json"
	historyCustomerID = "cus_1"
	historyMemoID     = "sm_1"
	historyPath       = "/customers/" + historyCustomerID + "/static_memos/" + historyMemoID + "/history"
	historyAcrossPath = "/static_memos/history"
)

// historyRoutes serves fixture on the history of historyMemoID and on the
// history across customers, with no request body expected.
func historyRoutes(fixture string) map[string]fakeserver.Route {
	return map[string]fakeserver.Route{
		"GET " + historyPath:       {Status: 200, Fixture: fixture, ExpectEmptyBody: true},
		"GET " + historyAcrossPath: {Status: 200, Fixture: fixture, ExpectEmptyBody: true},
	}
}

// historyPage is one of the two history page methods under test, bound to
// historyCustomerID and historyMemoID where it needs them.
type historyPage struct {
	name string
	path string
	list func(*staticmemos.Service, staticmemos.HistoryListParams) (*shared.Page[staticmemos.Event], error)
}

// historyPages returns ListHistory on historyMemoID and
// ListHistoryAcrossCustomers.
func historyPages(t *testing.T) []historyPage {
	return []historyPage{
		{name: "ListHistory", path: historyPath, list: func(service *staticmemos.Service, params staticmemos.HistoryListParams) (*shared.Page[staticmemos.Event], error) {
			return service.ListHistory(t.Context(), historyCustomerID, historyMemoID, params)
		}},
		{name: "ListHistoryAcrossCustomers", path: historyAcrossPath, list: func(service *staticmemos.Service, params staticmemos.HistoryListParams) (*shared.Page[staticmemos.Event], error) {
			return service.ListHistoryAcrossCustomers(t.Context(), params)
		}},
	}
}

// fixtureEvent is what the history fixture holds for one event, apart from
// the values every event shares.
type fixtureEvent struct {
	id                                                  string
	eventType                                           staticmemos.EventType
	currency                                            shared.Currency
	amount, developerFee, exchangeFee, subtotal, gasFee string
	txHash                                              string
	source                                              staticmemos.EventSource
}

// achSource and wireSource are the two sources of the history fixture.
var (
	achSource  = staticmemos.EventSource{PaymentRail: shared.PaymentRailACHPush, Description: "ACH description, if available"}
	wireSource = staticmemos.EventSource{
		PaymentRail: shared.PaymentRailWire, BankBeneficiaryName: "Bank beneficiary", BankBeneficiaryAddress: "Bank beneficiary address",
		OriginatorName: "Originator Name", OriginatorAddress: "Originator Address", BankRoutingNumber: "1234567890",
		BankName: "Bank name", IMAD: "IMAD of incoming wire, if available", WireMessage: "Memo of incoming wire, if available",
	}
)

// fixtureEvents are the 4 events of the history fixture, in fixture order.
var fixtureEvents = []fixtureEvent{
	{"sm_event_456", staticmemos.EventTypePaymentSubmitted, shared.CurrencyUSDC, "120.0", "1.25", "2.2", "120.0", "0.0", "0xdeadbeef", achSource},
	{"sm_event_123", staticmemos.EventTypeFundsReceived, shared.CurrencyUSD, "123.45", "0.0", "0.0", "123.45", "0.0", "", achSource},
	{"sm_event_457", staticmemos.EventTypePaymentSubmitted, shared.CurrencyUSDC, "120.0", "1.25", "2.2", "120.0", "0.0", "0xdeadbeef", wireSource},
	{"sm_event_124", staticmemos.EventTypeFundsReceived, shared.CurrencyUSD, "123.45", "0.0", "0.0", "123.45", "0.0", "", wireSource},
}

// assertAmount fails unless got is non-nil and equal to want.
func assertAmount(t *testing.T, name string, got *shared.Amount, want string) {
	t.Helper()
	if got == nil || !got.Equal(newAmount(want).Decimal) {
		t.Errorf("%s = %v, want %s", name, got, want)
	}
}

// assertHistoryFixturePage fails unless page holds every field of the 4
// events of the history fixture.
func assertHistoryFixturePage(t *testing.T, page *shared.Page[staticmemos.Event]) {
	t.Helper()
	if page.Count != 4 || len(page.Data) != len(fixtureEvents) {
		t.Fatalf("page = Count %d, %d items, want Count 4 and 4 items", page.Count, len(page.Data))
	}
	createdAt := time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC)
	for index, event := range page.Data {
		want := fixtureEvents[index]
		if event.ID != want.id || event.Type != want.eventType || event.Currency != want.currency {
			t.Errorf("item %d = %s %s in %s, want %s %s in %s", index, event.ID, event.Type, event.Currency, want.id, want.eventType, want.currency)
		}
		if event.CustomerID != "cust_alice" || event.StaticMemoID != "sm_123" || event.DepositID != "deposit_123" {
			t.Errorf("item %d CustomerID, StaticMemoID, DepositID = %q, %q, %q, want cust_alice, sm_123, deposit_123",
				index, event.CustomerID, event.StaticMemoID, event.DepositID)
		}
		assertAmount(t, "Amount", &event.Amount, want.amount)
		assertAmount(t, "DeveloperFeeAmount", event.DeveloperFeeAmount, want.developerFee)
		assertAmount(t, "ExchangeFeeAmount", event.ExchangeFeeAmount, want.exchangeFee)
		assertAmount(t, "SubtotalAmount", event.SubtotalAmount, want.subtotal)
		assertAmount(t, "GasFee", event.GasFee, want.gasFee)
		if event.DestinationTxHash != want.txHash || event.DestinationPaymentRail != "" {
			t.Errorf("item %d DestinationTxHash, DestinationPaymentRail = %q, %q, want %q, empty",
				index, event.DestinationTxHash, event.DestinationPaymentRail, want.txHash)
		}
		if event.SourceDepositInstructions == nil || event.SourceDepositInstructions.DepositMessage != "BVI7depositmessage" {
			t.Errorf("item %d SourceDepositInstructions = %v, want deposit message BVI7depositmessage", index, event.SourceDepositInstructions)
		}
		if event.Source == nil || *event.Source != want.source {
			t.Errorf("item %d Source does not match the fixture", index)
		}
		if !event.CreatedAt.Equal(createdAt) || event.DeveloperRejection != nil {
			t.Errorf("item %d CreatedAt, DeveloperRejection = %v, %v, want %v, nil", index, event.CreatedAt, event.DeveloperRejection, createdAt)
		}
		if len(event.RawJSON()) == 0 {
			t.Errorf("item %d RawJSON() is empty, want the item bytes", index)
		}
	}
}

func TestListHistoryFixture(t *testing.T) {
	for _, page := range historyPages(t) {
		t.Run(page.name, func(t *testing.T) {
			service, server := newService(t, historyRoutes(historyFixture))

			got, err := page.list(service, staticmemos.HistoryListParams{})
			if err != nil {
				t.Fatalf("%s: %v", page.name, err)
			}
			request := onlyRequest(t, server)
			assertRoute(t, request, http.MethodGet, page.path, "")
			assertIdempotencyKey(t, request, "")
			assertBody(t, request.Body, "")
			assertHistoryFixturePage(t, got)
		})
	}
}

func TestListHistoryQuery(t *testing.T) {
	cases := []struct {
		name   string
		params staticmemos.HistoryListParams
		want   string
	}{
		{
			name: "every filter",
			params: staticmemos.HistoryListParams{
				CursorParams: shared.CursorParams{Limit: 5, StartingAfter: "sm_event_1"},
				DepositIDs:   []string{"d1", "d2"}, TxHash: "h1", EventType: staticmemos.EventTypeFundsReceived,
			},
			want: "deposit_ids%5B%5D=d1&deposit_ids%5B%5D=d2&event_type=funds_received&limit=5&starting_after=sm_event_1&tx_hash=h1",
		},
		{name: "deposit id", params: staticmemos.HistoryListParams{DepositID: "d1"}, want: "deposit_id=d1"},
		{
			name:   "ending_before",
			params: staticmemos.HistoryListParams{CursorParams: shared.CursorParams{EndingBefore: "sm_event_1"}},
			want:   "ending_before=sm_event_1",
		},
		{name: "event type outside the filter enum", params: staticmemos.HistoryListParams{EventType: staticmemos.EventTypeRefunded}, want: "event_type=refunded"},
	}
	for _, page := range historyPages(t) {
		for _, testCase := range cases {
			t.Run(page.name+"/"+testCase.name, func(t *testing.T) {
				service, server := newService(t, historyRoutes(historyFixture))

				if _, err := page.list(service, testCase.params); err != nil {
					t.Fatalf("%s: %v", page.name, err)
				}
				request := onlyRequest(t, server)
				assertRoute(t, request, http.MethodGet, page.path, testCase.want)
				assertIdempotencyKey(t, request, "")
			})
		}
	}
}
