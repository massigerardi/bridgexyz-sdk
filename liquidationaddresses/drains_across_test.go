package liquidationaddresses_test

import (
	"net/http"
	"testing"
	"time"

	"github.com/massigerardi/bridgexyz-sdk/internal/fakeserver"
	"github.com/massigerardi/bridgexyz-sdk/liquidationaddresses"
	"github.com/massigerardi/bridgexyz-sdk/shared"
)

const (
	drainsAcrossPath  = "/liquidation_addresses/drains"
	pendingDrainsPath = "/liquidation_addresses/drains/pending"
)

// routeOn serves fixture with an empty request body expected on GET path.
func routeOn(path, fixture string) map[string]fakeserver.Route {
	return map[string]fakeserver.Route{"GET " + path: {Status: 200, Fixture: fixture, ExpectEmptyBody: true}}
}

// listAcrossFixtureDrains returns the page ListDrainsAcrossCustomers decodes
// from fixture with params, and the one request it sent.
func listAcrossFixtureDrains(t *testing.T, fixture string, params liquidationaddresses.DrainListParams) (*shared.Page[liquidationaddresses.Drain], fakeserver.Request) {
	t.Helper()
	service, server := newService(t, routeOn(drainsAcrossPath, fixture))
	page, err := service.ListDrainsAcrossCustomers(t.Context(), params)
	if err != nil {
		t.Fatalf("ListDrainsAcrossCustomers: %v", err)
	}
	return page, onlyRequest(t, server)
}

// listPendingFixtureDrains returns the page ListPendingDrains decodes from
// fixture with params, and the one request it sent.
func listPendingFixtureDrains(t *testing.T, fixture string, params liquidationaddresses.DrainListPendingParams) (*shared.Page[liquidationaddresses.Drain], fakeserver.Request) {
	t.Helper()
	service, server := newService(t, routeOn(pendingDrainsPath, fixture))
	page, err := service.ListPendingDrains(t.Context(), params)
	if err != nil {
		t.Fatalf("ListPendingDrains: %v", err)
	}
	return page, onlyRequest(t, server)
}

func TestListDrainsAcrossCustomers(t *testing.T) {
	page, got := listAcrossFixtureDrains(t, drainsCryptoFixture, liquidationaddresses.DrainListParams{
		CursorParams: shared.CursorParams{Limit: 5}, TxHash: "0xabc", DrainID: "dr_1",
	})
	assertRoute(t, got, http.MethodGet, drainsAcrossPath, "drain_id=dr_1&limit=5&tx_hash=0xabc")
	assertIdempotencyKey(t, got, "")
	assertJSONBody(t, got.Body, "")
	if drain := onlyDrain(t, page); drain.ID != "la_123" {
		t.Errorf("ID = %q, want la_123", drain.ID)
	}
}

func TestListPendingDrains(t *testing.T) {
	page, got := listPendingFixtureDrains(t, drainsCryptoFixture, liquidationaddresses.DrainListPendingParams{
		CursorParams: shared.CursorParams{Limit: 5},
	})
	assertRoute(t, got, http.MethodGet, pendingDrainsPath, "limit=5")
	assertIdempotencyKey(t, got, "")
	assertJSONBody(t, got.Body, "")
	if drain := onlyDrain(t, page); drain.ID != "la_123" || drain.State != "funds_received" {
		t.Errorf("ID, State = %q, %q, want la_123, funds_received", drain.ID, drain.State)
	}
}

func TestListDrainsAcrossCustomersQueries(t *testing.T) {
	cases := []struct {
		name     string
		params   liquidationaddresses.DrainListParams
		rawQuery string
	}{
		{name: "none", rawQuery: ""},
		{name: "limit", params: liquidationaddresses.DrainListParams{CursorParams: shared.CursorParams{Limit: 5}}, rawQuery: "limit=5"},
		{name: "starting after", params: liquidationaddresses.DrainListParams{CursorParams: shared.CursorParams{StartingAfter: "dr_1"}}, rawQuery: "starting_after=dr_1"},
		{name: "ending before", params: liquidationaddresses.DrainListParams{CursorParams: shared.CursorParams{EndingBefore: "dr_2"}}, rawQuery: "ending_before=dr_2"},
		{name: "tx hash", params: liquidationaddresses.DrainListParams{TxHash: "0xabc"}, rawQuery: "tx_hash=0xabc"},
		{name: "drain id", params: liquidationaddresses.DrainListParams{DrainID: "dr_1"}, rawQuery: "drain_id=dr_1"},
		{name: "updated after", params: liquidationaddresses.DrainListParams{UpdatedAfter: time.UnixMilli(1764979200000)}, rawQuery: "updated_after_ms=1764979200000"},
		{name: "updated before", params: liquidationaddresses.DrainListParams{UpdatedBefore: time.UnixMilli(1764979200123)}, rawQuery: "updated_before_ms=1764979200123"},
		{
			name: "all allowed together",
			params: liquidationaddresses.DrainListParams{
				CursorParams: shared.CursorParams{Limit: 5, EndingBefore: "dr_2"}, TxHash: "0xabc", DrainID: "dr_1",
			},
			rawQuery: "drain_id=dr_1&ending_before=dr_2&limit=5&tx_hash=0xabc",
		},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			_, got := listAcrossFixtureDrains(t, drainsCryptoFixture, testCase.params)
			assertRoute(t, got, http.MethodGet, drainsAcrossPath, testCase.rawQuery)
			assertIdempotencyKey(t, got, "")
			assertJSONBody(t, got.Body, "")
		})
	}
}

func TestListPendingDrainsQueries(t *testing.T) {
	cases := []struct {
		name     string
		params   liquidationaddresses.DrainListPendingParams
		rawQuery string
	}{
		{name: "none", rawQuery: ""},
		{name: "limit", params: liquidationaddresses.DrainListPendingParams{CursorParams: shared.CursorParams{Limit: 5}}, rawQuery: "limit=5"},
		{name: "starting after", params: liquidationaddresses.DrainListPendingParams{CursorParams: shared.CursorParams{StartingAfter: "dr_1"}}, rawQuery: "starting_after=dr_1"},
		{name: "ending before", params: liquidationaddresses.DrainListPendingParams{CursorParams: shared.CursorParams{EndingBefore: "dr_2"}}, rawQuery: "ending_before=dr_2"},
		{name: "updated after", params: liquidationaddresses.DrainListPendingParams{UpdatedAfter: time.UnixMilli(1764979200000)}, rawQuery: "updated_after_ms=1764979200000"},
		{name: "updated before", params: liquidationaddresses.DrainListPendingParams{UpdatedBefore: time.UnixMilli(1764979200123)}, rawQuery: "updated_before_ms=1764979200123"},
		{
			name:     "limit and updated after",
			params:   liquidationaddresses.DrainListPendingParams{CursorParams: shared.CursorParams{Limit: 5}, UpdatedAfter: time.UnixMilli(1764979200000)},
			rawQuery: "limit=5&updated_after_ms=1764979200000",
		},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			_, got := listPendingFixtureDrains(t, drainsCryptoFixture, testCase.params)
			assertRoute(t, got, http.MethodGet, pendingDrainsPath, testCase.rawQuery)
			assertIdempotencyKey(t, got, "")
			assertJSONBody(t, got.Body, "")
		})
	}
}

func TestListDrainsAcrossCustomersDecodeCrypto(t *testing.T) {
	page, _ := listAcrossFixtureDrains(t, drainsCryptoFixture, liquidationaddresses.DrainListParams{})
	drain := onlyDrain(t, page)
	if drain.ID != "la_123" || drain.CustomerID != "cust_123" || drain.LiquidationAddressID != "la_456" {
		t.Errorf("ID, CustomerID, LiquidationAddressID = %q, %q, %q, want la_123, cust_123, la_456", drain.ID, drain.CustomerID, drain.LiquidationAddressID)
	}
	assertAmount(t, "Amount", &drain.Amount, "100.25")
	if drain.Receipt == nil {
		t.Fatal("Receipt = nil, want set")
	}
	assertAmount(t, "Receipt.OutgoingAmount", &drain.Receipt.OutgoingAmount, "100.05")
}

func TestListDrainsAcrossCustomersDecodeFiat(t *testing.T) {
	page, _ := listAcrossFixtureDrains(t, drainsFiatFixture, liquidationaddresses.DrainListParams{})
	destination := onlyDrain(t, page).Destination
	if destination.ExternalAccountID != "ext_acct_789" || destination.WireMessage != "a wire message" || destination.IMAD != "123456" {
		t.Errorf("ExternalAccountID, WireMessage, IMAD = %q, %q, %q, want ext_acct_789, a wire message, 123456",
			destination.ExternalAccountID, destination.WireMessage, destination.IMAD)
	}
}

func TestListDrainsAcrossCustomersDecodeReturned(t *testing.T) {
	page, _ := listAcrossFixtureDrains(t, drainsReturnedFixture, liquidationaddresses.DrainListParams{})
	drain := onlyDrain(t, page)
	if drain.State != "refunded" {
		t.Errorf("State = %q, want refunded", drain.State)
	}
	if drain.ReturnDetails == nil || drain.ReturnDetails.RiskRejectionReason != "Exceeds Counterparty Limits" {
		t.Errorf("ReturnDetails = %+v, want RiskRejectionReason Exceeds Counterparty Limits", drain.ReturnDetails)
	}
}
