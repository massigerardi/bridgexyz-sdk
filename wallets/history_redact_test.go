package wallets_test

import (
	"fmt"
	"log/slog"
	"testing"
	"time"

	"github.com/shopspring/decimal"

	"github.com/massigerardi/bridgexyz-sdk/shared"
	"github.com/massigerardi/bridgexyz-sdk/wallets"
)

func TestRedactEvent(t *testing.T) {
	event := wallets.Event{
		ID:               "ev_1",
		BridgeWalletID:   "wal_1",
		Amount:           shared.Amount{Decimal: decimal.RequireFromString("123.456789")},
		AvailableBalance: shared.Amount{Decimal: decimal.RequireFromString("987.654321")},
		Currency:         shared.CurrencyUSDC,
		Type:             wallets.EventTypeDeposit,
		Source:           wallets.EventSource{Currency: shared.CurrencyUSDC, PaymentRail: shared.PaymentRailACH, FromAddress: "FROM-SENTINEL"},
		Destination:      wallets.EventDestination{Currency: shared.CurrencyUSDC, TxHash: "TXHASH-SENTINEL", FromAddress: "DESTFROM-SENTINEL"},
		PaymentRoute:     &wallets.PaymentRoute{Type: wallets.PaymentRouteTypeTransfer, TransferID: "TRANSFER-SENTINEL", CustomerID: "CUSTOMER-SENTINEL"},
		// 20:21:30.144 at UTC+2 is 18:21:30.144Z.
		CreatedAt: shared.Timestamp{Time: time.Date(2026, 11, 9, 20, 21, 30, 144_000_000, time.FixedZone("X", 2*3600))},
	}
	if !shared.AttachRawJSON(&event, []byte(`{"unmodelled":"RAW-SENTINEL"}`)) {
		t.Fatal("AttachRawJSON(&event) = false, want true")
	}
	sentinels := []string{
		"123.456789", "987.654321", "FROM-SENTINEL", "TXHASH-SENTINEL", "DESTFROM-SENTINEL",
		"TRANSFER-SENTINEL", "CUSTOMER-SENTINEL", "RAW-SENTINEL",
	}
	nested := struct{ E wallets.Event }{E: event}
	assertRedacted(t, event, &event, wallets.Event{}, nested, sentinels...)

	// A list page logs each item through its own LogValue, so no output
	// leaks, slog-json included.
	page := shared.Page[wallets.Event]{Count: 1, Data: []wallets.Event{event}}
	if leaking := leakingOutputs(page, sentinels...); len(leaking) > 0 {
		t.Errorf("page leaks under %v", leaking)
	}

	want := "wallets.Event{ID: ev_1, Type: deposit, Currency: usdc, CreatedAt: 2026-11-09T18:21:30.144Z}"
	for verb, got := range map[string]string{
		"String": event.String(), "GoString": event.GoString(),
		"%v": fmt.Sprintf("%v", event), "%#v": fmt.Sprintf("%#v", event),
	} {
		if got != want {
			t.Errorf("%s = %q, want %q", verb, got, want)
		}
	}
	assertLogKeys(t, event.LogValue(), "id", "type", "currency", "created_at")

	for want, value := range map[string]interface {
		fmt.Stringer
		slog.LogValuer
	}{
		"wallets.EventSource{[REDACTED]}":      event.Source,
		"wallets.EventDestination{[REDACTED]}": event.Destination,
		"wallets.PaymentRoute{[REDACTED]}":     *event.PaymentRoute,
	} {
		if got := fmt.Sprintf("%v", value); got != want {
			t.Errorf("%%v = %q, want %q", got, want)
		}
		if got := fmt.Sprintf("%#v", value); got != want {
			t.Errorf("%%#v = %q, want %q", got, want)
		}
		if got := value.LogValue(); got.Kind() != slog.KindString || got.String() != want {
			t.Errorf("LogValue() = %v %q, want String %q", got.Kind(), got.String(), want)
		}
	}
}
