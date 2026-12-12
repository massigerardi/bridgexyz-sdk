package transfers_test

import (
	"net/http"
	"testing"
	"time"

	"github.com/massigerardi/bridgexyz-sdk/internal/fakeserver"
	"github.com/massigerardi/bridgexyz-sdk/shared"
	"github.com/massigerardi/bridgexyz-sdk/transfers"
)

// customerListPath is the customer transfer list route of the customer cus_1.
const customerListPath = "/customers/cus_1/transfers"

// customerListRoutes serves the list fixture on GET
// /customers/cus_1/transfers, with no request body expected.
func customerListRoutes() map[string]fakeserver.Route {
	return map[string]fakeserver.Route{"GET " + customerListPath: {Status: 200, Fixture: listFixture, ExpectEmptyBody: true}}
}

func TestListForCustomer(t *testing.T) {
	service, server := newService(t, customerListRoutes())

	page, err := service.ListForCustomer(t.Context(), "cus_1", transfers.ListParams{})
	if err != nil {
		t.Fatalf("ListForCustomer: %v", err)
	}
	got := onlyRequest(t, server)
	assertRoute(t, got, http.MethodGet, customerListPath, "")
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

func TestListForCustomerQuery(t *testing.T) {
	service, server := newService(t, customerListRoutes())
	params := transfers.ListParams{
		CursorParams: shared.CursorParams{Limit: 100},
		TxHash:       "h",
		State:        transfers.TransferStateAwaitingFunds,
		TemplateID:   "t",
		UpdatedAfter: time.UnixMilli(1794247890144),
	}

	if _, err := service.ListForCustomer(t.Context(), "cus_1", params); err != nil {
		t.Fatalf("ListForCustomer: %v", err)
	}
	got := onlyRequest(t, server)
	assertRoute(t, got, http.MethodGet, customerListPath, "limit=100&state=awaiting_funds&template_id=t&tx_hash=h&updated_after_ms=1794247890144")
	assertIdempotencyKey(t, got, "")
}

func TestListForCustomerRefusals(t *testing.T) {
	after := time.UnixMilli(1794247890144)
	before := time.UnixMilli(1794247990144)
	cases := []struct {
		name       string
		customerID string
		params     transfers.ListParams
		field      string
	}{
		{name: "blank customer id", customerID: "", field: "customer_id"},
		{name: "dot dot customer id", customerID: "..", field: "customer_id"},
		{name: "customer id with slash", customerID: "a/b", field: "customer_id"},
		{
			name: "starting after and ending before", customerID: "cus_1", field: "starting_after",
			params: transfers.ListParams{CursorParams: shared.CursorParams{StartingAfter: "tr_1", EndingBefore: "tr_2"}},
		},
		{
			name: "starting after and updated after", customerID: "cus_1", field: "updated_after_ms",
			params: transfers.ListParams{CursorParams: shared.CursorParams{StartingAfter: "tr_1"}, UpdatedAfter: after},
		},
		{
			name: "starting after and updated before", customerID: "cus_1", field: "updated_after_ms",
			params: transfers.ListParams{CursorParams: shared.CursorParams{StartingAfter: "tr_1"}, UpdatedBefore: before},
		},
		{
			name: "ending before and updated after", customerID: "cus_1", field: "updated_after_ms",
			params: transfers.ListParams{CursorParams: shared.CursorParams{EndingBefore: "tr_1"}, UpdatedAfter: after},
		},
		{
			name: "ending before and updated before", customerID: "cus_1", field: "updated_after_ms",
			params: transfers.ListParams{CursorParams: shared.CursorParams{EndingBefore: "tr_1"}, UpdatedBefore: before},
		},
		{
			name: "updated after and updated before", customerID: "cus_1", field: "updated_after_ms",
			params: transfers.ListParams{UpdatedAfter: after, UpdatedBefore: before},
		},
		{
			name: "limit above 100", customerID: "cus_1", field: "limit",
			params: transfers.ListParams{CursorParams: shared.CursorParams{Limit: 101}},
		},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			service, server := newService(t, customerListRoutes())

			page, err := service.ListForCustomer(t.Context(), testCase.customerID, testCase.params)
			if page != nil {
				t.Errorf("ListForCustomer page = %v, want nil", page)
			}
			assertValidation(t, err, testCase.field)
			assertNoRequests(t, server)
		})
	}
}
