package transfers_test

import (
	"encoding/json"
	"net/http"
	"testing"
	"time"

	"github.com/massigerardi/bridgexyz-sdk/internal/fakeserver"
	"github.com/massigerardi/bridgexyz-sdk/shared"
	"github.com/massigerardi/bridgexyz-sdk/transfers"
)

const listFixture = "spec/transfers/list.json"

// listRoutes serves the list fixture on GET /transfers, with no request body
// expected.
func listRoutes() map[string]fakeserver.Route {
	return map[string]fakeserver.Route{"GET /transfers": {Status: 200, Fixture: listFixture, ExpectEmptyBody: true}}
}

// listFixtureItem is what TestList reads of each fixture transfer.
type listFixtureItem struct {
	ID    string `json:"id"`
	State string `json:"state"`
}

// decodeListFixture returns the items of the list fixture and their raw JSON
// elements.
func decodeListFixture(t *testing.T) ([]listFixtureItem, []json.RawMessage) {
	t.Helper()
	var envelope struct {
		Data []json.RawMessage `json:"data"`
	}
	if err := json.Unmarshal(fixtureBytes(t, listFixture), &envelope); err != nil {
		t.Fatalf("decode %s: %v", listFixture, err)
	}
	items := make([]listFixtureItem, len(envelope.Data))
	for index, element := range envelope.Data {
		if err := json.Unmarshal(element, &items[index]); err != nil {
			t.Fatalf("decode %s item %d: %v", listFixture, index, err)
		}
	}
	return items, envelope.Data
}

func TestList(t *testing.T) {
	service, server := newService(t, listRoutes())

	page, err := service.List(t.Context(), transfers.ListParams{})
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	got := onlyRequest(t, server)
	assertRoute(t, got, http.MethodGet, "/transfers", "")
	assertIdempotencyKey(t, got, "")

	items, elements := decodeListFixture(t)
	if page.Count != 2 || len(items) != 2 || len(page.Data) != len(items) {
		t.Fatalf("Count = %d, len(Data) = %d, fixture items = %d, want 2", page.Count, len(page.Data), len(items))
	}
	for index, transfer := range page.Data {
		want := items[index]
		if transfer.ID != want.ID || string(transfer.State) != want.State {
			t.Errorf("item %d = %s %s, want %s %s", index, transfer.ID, transfer.State, want.ID, want.State)
		}
		assertJSONBody(t, transfer.RawJSON(), string(elements[index]))
	}
}

func TestListQuery(t *testing.T) {
	cases := []struct {
		name     string
		params   transfers.ListParams
		rawQuery string
	}{
		{"none", transfers.ListParams{}, ""},
		{"limit", transfers.ListParams{CursorParams: shared.CursorParams{Limit: 5}}, "limit=5"},
		{"starting after", transfers.ListParams{CursorParams: shared.CursorParams{StartingAfter: "tr_1"}}, "starting_after=tr_1"},
		{"ending before", transfers.ListParams{CursorParams: shared.CursorParams{EndingBefore: "tr_1"}}, "ending_before=tr_1"},
		{"tx hash", transfers.ListParams{TxHash: "h"}, "tx_hash=h"},
		{"state", transfers.ListParams{State: transfers.TransferStatePaymentProcessed}, "state=payment_processed"},
		{"unnamed state", transfers.ListParams{State: "kyc_required"}, "state=kyc_required"},
		{"template id", transfers.ListParams{TemplateID: "t"}, "template_id=t"},
		{"updated after", transfers.ListParams{UpdatedAfter: time.UnixMilli(1794247890144)}, "updated_after_ms=1794247890144"},
		{"updated before", transfers.ListParams{UpdatedBefore: time.UnixMilli(1794247990144)}, "updated_before_ms=1794247990144"},
		{
			name: "combined",
			params: transfers.ListParams{
				CursorParams: shared.CursorParams{Limit: 100},
				TxHash:       "h",
				State:        transfers.TransferStateAwaitingFunds,
				TemplateID:   "t",
				UpdatedAfter: time.UnixMilli(1794247890144),
			},
			rawQuery: "limit=100&state=awaiting_funds&template_id=t&tx_hash=h&updated_after_ms=1794247890144",
		},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			service, server := newService(t, listRoutes())

			if _, err := service.List(t.Context(), testCase.params); err != nil {
				t.Fatalf("List: %v", err)
			}
			got := onlyRequest(t, server)
			assertRoute(t, got, http.MethodGet, "/transfers", testCase.rawQuery)
			assertIdempotencyKey(t, got, "")
		})
	}
}

func TestListValidate(t *testing.T) {
	after := time.UnixMilli(1794247890144)
	before := time.UnixMilli(1794247990144)
	cases := []struct {
		name   string
		params transfers.ListParams
		field  string
	}{
		{
			name: "starting after and ending before", field: "starting_after",
			params: transfers.ListParams{CursorParams: shared.CursorParams{StartingAfter: "tr_1", EndingBefore: "tr_2"}},
		},
		{
			name: "starting after and updated after", field: "updated_after_ms",
			params: transfers.ListParams{CursorParams: shared.CursorParams{StartingAfter: "tr_1"}, UpdatedAfter: after},
		},
		{
			name: "starting after and updated before", field: "updated_after_ms",
			params: transfers.ListParams{CursorParams: shared.CursorParams{StartingAfter: "tr_1"}, UpdatedBefore: before},
		},
		{
			name: "ending before and updated after", field: "updated_after_ms",
			params: transfers.ListParams{CursorParams: shared.CursorParams{EndingBefore: "tr_1"}, UpdatedAfter: after},
		},
		{
			name: "ending before and updated before", field: "updated_after_ms",
			params: transfers.ListParams{CursorParams: shared.CursorParams{EndingBefore: "tr_1"}, UpdatedBefore: before},
		},
		{
			name: "updated after and updated before", field: "updated_after_ms",
			params: transfers.ListParams{UpdatedAfter: after, UpdatedBefore: before},
		},
		{
			name: "limit above 100", field: "limit",
			params: transfers.ListParams{CursorParams: shared.CursorParams{Limit: 101}},
		},
		{
			name: "negative limit", field: "limit",
			params: transfers.ListParams{CursorParams: shared.CursorParams{Limit: -1}},
		},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			assertValidation(t, testCase.params.Validate(), testCase.field)
			service, server := newService(t, listRoutes())

			page, err := service.List(t.Context(), testCase.params)
			if page != nil {
				t.Errorf("List page = %v, want nil", page)
			}
			assertValidation(t, err, testCase.field)
			assertNoRequests(t, server)
		})
	}
}
