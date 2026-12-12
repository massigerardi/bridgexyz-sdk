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
	drainsCryptoFixture   = "spec/liquidationaddresses/list_drains_crypto.json"
	drainsFiatFixture     = "spec/liquidationaddresses/list_drains_fiat.json"
	drainsReturnedFixture = "spec/liquidationaddresses/list_drains_returned.json"
	drainsUnknownFixture  = "spec/liquidationaddresses/list_drains_unknown_state.json"
	drainsAddressID       = "la_1"
	drainsPath            = "/customers/" + listCustomerID + "/liquidation_addresses/" + drainsAddressID + "/drains"
)

// drainRoutes serves fixture on the drain list of drainsAddressID.
func drainRoutes(fixture string) map[string]fakeserver.Route {
	return map[string]fakeserver.Route{"GET " + drainsPath: {Status: 200, Fixture: fixture, ExpectEmptyBody: true}}
}

// listFixtureDrains returns the page ListDrains decodes from fixture with
// params, and the one request it sent.
func listFixtureDrains(t *testing.T, fixture string, params liquidationaddresses.DrainListParams) (*shared.Page[liquidationaddresses.Drain], fakeserver.Request) {
	t.Helper()
	service, server := newService(t, drainRoutes(fixture))
	page, err := service.ListDrains(t.Context(), listCustomerID, drainsAddressID, params)
	if err != nil {
		t.Fatalf("ListDrains: %v", err)
	}
	return page, onlyRequest(t, server)
}

// onlyDrain returns the one drain of page, and fails the test unless page
// holds Count 1 and one drain with raw bytes.
func onlyDrain(t *testing.T, page *shared.Page[liquidationaddresses.Drain]) liquidationaddresses.Drain {
	t.Helper()
	if page.Count != 1 || len(page.Data) != 1 {
		t.Fatalf("page = Count %d, %d items, want Count 1, 1 item", page.Count, len(page.Data))
	}
	if len(page.Data[0].RawJSON()) == 0 {
		t.Error("Data[0].RawJSON() is empty")
	}
	return page.Data[0]
}

func TestListDrains(t *testing.T) {
	page, got := listFixtureDrains(t, drainsCryptoFixture, liquidationaddresses.DrainListParams{
		CursorParams: shared.CursorParams{Limit: 5}, TxHash: "0xabc", DrainID: "dr_1",
	})
	assertRoute(t, got, http.MethodGet, drainsPath, "drain_id=dr_1&limit=5&tx_hash=0xabc")
	assertIdempotencyKey(t, got, "")
	assertJSONBody(t, got.Body, "")
	if drain := onlyDrain(t, page); drain.ID != "la_123" {
		t.Errorf("ID = %q, want la_123", drain.ID)
	}
}

func TestListDrainsTimeFilters(t *testing.T) {
	cases := []struct {
		name     string
		params   liquidationaddresses.DrainListParams
		rawQuery string
	}{
		{name: "none", rawQuery: ""},
		{name: "updated after", params: liquidationaddresses.DrainListParams{UpdatedAfter: time.UnixMilli(1764979200000)}, rawQuery: "updated_after_ms=1764979200000"},
		{name: "updated before", params: liquidationaddresses.DrainListParams{UpdatedBefore: time.UnixMilli(1764979200123)}, rawQuery: "updated_before_ms=1764979200123"},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			_, got := listFixtureDrains(t, drainsCryptoFixture, testCase.params)
			assertRoute(t, got, http.MethodGet, drainsPath, testCase.rawQuery)
			assertIdempotencyKey(t, got, "")
		})
	}
}

func TestListDrainsDecodeCrypto(t *testing.T) {
	page, _ := listFixtureDrains(t, drainsCryptoFixture, liquidationaddresses.DrainListParams{})
	drain := onlyDrain(t, page)
	if drain.ID != "la_123" || drain.CustomerID != "cust_123" || drain.LiquidationAddressID != "la_456" {
		t.Errorf("ID, CustomerID, LiquidationAddressID = %q, %q, %q, want la_123, cust_123, la_456", drain.ID, drain.CustomerID, drain.LiquidationAddressID)
	}
	assertAmount(t, "Amount", &drain.Amount, "100.25")
	if drain.Currency != shared.CurrencyUSDC || drain.State != liquidationaddresses.DrainStateFundsReceived || !drain.State.IsKnown() {
		t.Errorf("Currency, State = %q, %q (IsKnown %v), want usdc, %q and known",
			drain.Currency, drain.State, drain.State.IsKnown(), liquidationaddresses.DrainStateFundsReceived)
	}
	if !drain.CreatedAt.Equal(time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC)) {
		t.Errorf("CreatedAt = %v, want 2020-01-01T00:00:00Z", drain.CreatedAt.Time)
	}
	if drain.DepositTxHash != "0xc13d7905be5c989378a945487cd2a1193627ae606009e28e296d48ddaec66162" || drain.DestinationTxHash != "0xdeadbeef" {
		t.Errorf("DepositTxHash, DestinationTxHash = %q, %q, want the fixture's hashes", drain.DepositTxHash, drain.DestinationTxHash)
	}
	destination := drain.Destination
	if destination.PaymentRail != shared.PaymentRailEthereum || destination.Currency != shared.CurrencyUSDT {
		t.Errorf("Destination rail, currency = %q, %q, want ethereum, usdt", destination.PaymentRail, destination.Currency)
	}
	if destination.ToAddress != "0xb794f5ea0ba39494ce839613fffba74279579268" {
		t.Errorf("Destination.ToAddress = %q, want the fixture's address", destination.ToAddress)
	}
	receipt := drain.Receipt
	if receipt == nil {
		t.Fatal("Receipt = nil, want set")
	}
	assertAmount(t, "Receipt.InitialAmount", &receipt.InitialAmount, "100.25")
	assertAmount(t, "Receipt.DeveloperFee", &receipt.DeveloperFee, "0.2")
	assertAmount(t, "Receipt.SubtotalAmount", &receipt.SubtotalAmount, "100.05")
	assertAmount(t, "Receipt.ExchangeRate", receipt.ExchangeRate, "1")
	assertAmount(t, "Receipt.ConvertedAmount", &receipt.ConvertedAmount, "100.05")
	assertAmount(t, "Receipt.OutgoingAmount", &receipt.OutgoingAmount, "100.05")
	if receipt.GasFee != nil || receipt.DestinationCurrency != shared.CurrencyUSD || receipt.URL == "" {
		t.Errorf("Receipt GasFee set %v, DestinationCurrency %q, URL set %v, want nil, usd, set", receipt.GasFee != nil, receipt.DestinationCurrency, receipt.URL != "")
	}
	if drain.ReturnDetails != nil || drain.ExchangeDetails != nil {
		t.Errorf("ReturnDetails set %v, ExchangeDetails set %v, want neither", drain.ReturnDetails != nil, drain.ExchangeDetails != nil)
	}
}

func TestListDrainsDecodeFiat(t *testing.T) {
	page, _ := listFixtureDrains(t, drainsFiatFixture, liquidationaddresses.DrainListParams{})
	destination := onlyDrain(t, page).Destination
	if destination.PaymentRail != shared.PaymentRailWire || destination.Currency != shared.CurrencyUSD {
		t.Errorf("Destination rail, currency = %q, %q, want wire, usd", destination.PaymentRail, destination.Currency)
	}
	if destination.ExternalAccountID != "ext_acct_789" || destination.WireMessage != "a wire message" || destination.IMAD != "123456" {
		t.Errorf("ExternalAccountID, WireMessage, IMAD = %q, %q, %q, want ext_acct_789, a wire message, 123456",
			destination.ExternalAccountID, destination.WireMessage, destination.IMAD)
	}
}

func TestListDrainsDecodeReturned(t *testing.T) {
	page, _ := listFixtureDrains(t, drainsReturnedFixture, liquidationaddresses.DrainListParams{})
	drain := onlyDrain(t, page)
	if drain.ID != "la_789" || drain.State != liquidationaddresses.DrainStateRefunded || !drain.State.IsKnown() || drain.RefundTxHash != "0xdeadbeef" {
		t.Errorf("ID, State, RefundTxHash = %q, %q (IsKnown %v), %q, want la_789, %q and known, 0xdeadbeef",
			drain.ID, drain.State, drain.State.IsKnown(), drain.RefundTxHash, liquidationaddresses.DrainStateRefunded)
	}
	if drain.ReturnDetails == nil || drain.ReturnDetails.RiskRejectionReason != "Exceeds Counterparty Limits" || drain.ReturnDetails.Reason != "" {
		t.Errorf("ReturnDetails = %+v, want RiskRejectionReason Exceeds Counterparty Limits and no Reason", drain.ReturnDetails)
	}
	if drain.Receipt != nil {
		t.Error("Receipt set, want nil")
	}
	if !drain.UpdatedAt.Equal(time.Date(2020, 1, 2, 0, 0, 0, 0, time.UTC)) {
		t.Errorf("UpdatedAt = %v, want 2020-01-02T00:00:00Z", drain.UpdatedAt.Time)
	}
}

func TestListDrainsUnknownState(t *testing.T) {
	page, _ := listFixtureDrains(t, drainsUnknownFixture, liquidationaddresses.DrainListParams{})
	drain := onlyDrain(t, page)
	if drain.State != "sdk_unnamed_state" || drain.State.IsKnown() || drain.State.IsTerminal() {
		t.Errorf("State = %q (IsKnown %v, IsTerminal %v), want %q, unknown and not terminal",
			drain.State, drain.State.IsKnown(), drain.State.IsTerminal(), "sdk_unnamed_state")
	}
}
