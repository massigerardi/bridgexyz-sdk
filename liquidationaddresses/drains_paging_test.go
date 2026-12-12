package liquidationaddresses_test

import (
	"errors"
	"slices"
	"testing"
	"time"

	"github.com/massigerardi/bridgexyz-sdk/liquidationaddresses"
	"github.com/massigerardi/bridgexyz-sdk/shared"
)

// oneDrainPerCursor maps each starting_after value to the page that answers
// it: three one-drain pages, then an empty page after the third drain.
var oneDrainPerCursor = map[string]string{
	"":     `{"count":1,"data":[{"id":"dr_1","state":"payment_processed"}]}`,
	"dr_1": `{"count":1,"data":[{"id":"dr_2","state":"funds_received"}]}`,
	"dr_2": `{"count":1,"data":[{"id":"dr_3","state":"refunded"}]}`,
	"dr_3": `{"count":0,"data":[]}`,
}

// ignoredDrainCursor maps each starting_after value to the same one-drain
// page, as a list that ignores the cursor would answer.
var ignoredDrainCursor = map[string]string{
	"":     `{"count":1,"data":[{"id":"dr_1"}]}`,
	"dr_1": `{"count":1,"data":[{"id":"dr_1"}]}`,
}

// numericRatePage is a drain page whose receipt sends exchange_rate and
// gas_fee as JSON numbers and whose drain carries exchange details.
var numericRatePage = map[string]string{
	"": `{"count":1,"data":[{"id":"dr_1","receipt":{"initial_amount":"10.00","developer_fee":"0","subtotal_amount":"10.00",` +
		`"gas_fee":0.25,"converted_amount":"9.20","exchange_rate":0.92,"outgoing_amount":"8.95","destination_currency":"eur"},` +
		`"exchange_details":{"fixed_rate":"0.93","estimated_market_rate":"0.921","traded_market_rate":"0.92","trade_at_market":true,` +
		`"updated_at":"2026-12-07T10:00:00.000Z"}}]}`,
}

func TestAllDrainsPages(t *testing.T) {
	var recorded []pagedRequest
	service := pagingService(t, oneDrainPerCursor, &recorded)

	var ids []string
	params := liquidationaddresses.DrainListParams{CursorParams: shared.CursorParams{Limit: 1}, TxHash: "0xabc"}
	for drain, err := range service.AllDrains(t.Context(), listCustomerID, drainsAddressID, params) {
		if err != nil {
			t.Fatalf("iteration error: %v", err)
		}
		ids = append(ids, drain.ID)
	}
	if want := []string{"dr_1", "dr_2", "dr_3"}; !slices.Equal(ids, want) {
		t.Errorf("ids = %v, want %v", ids, want)
	}
	assertPagedRequests(t, recorded, drainsPath, []string{
		"limit=1&tx_hash=0xabc",
		"limit=1&starting_after=dr_1&tx_hash=0xabc",
		"limit=1&starting_after=dr_2&tx_hash=0xabc",
		"limit=1&starting_after=dr_3&tx_hash=0xabc",
	})
}

func TestAllDrainsDrainID(t *testing.T) {
	var recorded []pagedRequest
	service := pagingService(t, oneDrainPerCursor, &recorded)

	for _, err := range service.AllDrains(t.Context(), listCustomerID, drainsAddressID, liquidationaddresses.DrainListParams{DrainID: "dr_1"}) {
		if err != nil {
			t.Fatalf("iteration error: %v", err)
		}
	}
	// The first page holds 1 item, fewer than the limit of 100, so it is
	// the last page.
	assertPagedRequests(t, recorded, drainsPath, []string{"drain_id=dr_1&limit=100"})
}

func TestAllDrainsStalledCursor(t *testing.T) {
	var recorded []pagedRequest
	service := pagingService(t, ignoredDrainCursor, &recorded)

	var ids []string
	var errs []error
	for drain, err := range service.AllDrains(t.Context(), listCustomerID, drainsAddressID, liquidationaddresses.DrainListParams{CursorParams: shared.CursorParams{Limit: 1}}) {
		if err != nil {
			errs = append(errs, err)
			continue
		}
		ids = append(ids, drain.ID)
	}
	// The repeated page is yielded before the iterator sees the repeated
	// cursor.
	if want := []string{"dr_1", "dr_1"}; !slices.Equal(ids, want) {
		t.Errorf("ids = %v, want %v", ids, want)
	}
	if len(errs) != 1 || !errors.Is(errs[0], shared.ErrCursorStalled) {
		t.Errorf("errors = %v, want exactly [shared.ErrCursorStalled]", errs)
	}
	assertPagedRequests(t, recorded, drainsPath, []string{"limit=1", "limit=1&starting_after=dr_1"})
}

func TestListDrainsDecodeNumericRates(t *testing.T) {
	var recorded []pagedRequest
	service := pagingService(t, numericRatePage, &recorded)

	page, err := service.ListDrains(t.Context(), listCustomerID, drainsAddressID, liquidationaddresses.DrainListParams{})
	if err != nil {
		t.Fatalf("ListDrains: %v", err)
	}
	drain := onlyDrain(t, page)
	if drain.Receipt == nil || drain.ExchangeDetails == nil {
		t.Fatalf("Receipt set %v, ExchangeDetails set %v, want both", drain.Receipt != nil, drain.ExchangeDetails != nil)
	}
	assertAmount(t, "Receipt.ExchangeRate", drain.Receipt.ExchangeRate, "0.92")
	assertAmount(t, "Receipt.GasFee", drain.Receipt.GasFee, "0.25")
	assertAmount(t, "Receipt.OutgoingAmount", &drain.Receipt.OutgoingAmount, "8.95")
	details := drain.ExchangeDetails
	assertAmount(t, "ExchangeDetails.FixedRate", details.FixedRate, "0.93")
	assertAmount(t, "ExchangeDetails.EstimatedMarketRate", details.EstimatedMarketRate, "0.921")
	assertAmount(t, "ExchangeDetails.TradedMarketRate", details.TradedMarketRate, "0.92")
	if !details.TradeAtMarket || !details.UpdatedAt.Equal(time.Date(2026, 12, 7, 10, 0, 0, 0, time.UTC)) {
		t.Errorf("TradeAtMarket, UpdatedAt = %v, %v, want true, 2026-12-07T10:00:00Z", details.TradeAtMarket, details.UpdatedAt.Time)
	}
}
