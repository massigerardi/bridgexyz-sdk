package staticmemos_test

import (
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/massigerardi/bridgexyz-sdk/internal/testkit"
	"github.com/massigerardi/bridgexyz-sdk/shared"
	"github.com/massigerardi/bridgexyz-sdk/staticmemos"
)

// eventSourceSentinels are the values of sentinelEventSource's string
// fields.
var eventSourceSentinels = []string{
	"SRC-DESCRIPTION-SENTINEL", "SRC-SENDER-NAME-SENTINEL", "SRC-SENDER-ROUTING-SENTINEL", "SRC-TRACE-SENTINEL",
	"SRC-BANK-ROUTING-SENTINEL", "SRC-BANK-NAME-SENTINEL", "SRC-BENEFICIARY-NAME-SENTINEL",
	"SRC-BENEFICIARY-ADDRESS-SENTINEL", "SRC-ORIGINATOR-NAME-SENTINEL", "SRC-ORIGINATOR-ADDRESS-SENTINEL",
	"SRC-WIRE-MESSAGE-SENTINEL", "SRC-IMAD-SENTINEL",
}

// eventSentinels are the event values sentinelEvent sets outside its source
// and deposit instructions: amounts, deposit id, transaction hash and raw
// bytes.
var eventSentinels = []string{
	"101.101", "202.202", "303.303", "404.404", "505.505", "DEPOSIT-SENTINEL", "TXHASH-SENTINEL", "RAW-SENTINEL",
}

func sentinelEventSource() *staticmemos.EventSource {
	return &staticmemos.EventSource{
		PaymentRail: shared.PaymentRailWire, Description: "SRC-DESCRIPTION-SENTINEL", SenderName: "SRC-SENDER-NAME-SENTINEL",
		SenderBankRoutingNumber: "SRC-SENDER-ROUTING-SENTINEL", TraceNumber: "SRC-TRACE-SENTINEL",
		BankRoutingNumber: "SRC-BANK-ROUTING-SENTINEL", BankName: "SRC-BANK-NAME-SENTINEL",
		BankBeneficiaryName: "SRC-BENEFICIARY-NAME-SENTINEL", BankBeneficiaryAddress: "SRC-BENEFICIARY-ADDRESS-SENTINEL",
		OriginatorName: "SRC-ORIGINATOR-NAME-SENTINEL", OriginatorAddress: "SRC-ORIGINATOR-ADDRESS-SENTINEL",
		WireMessage: "SRC-WIRE-MESSAGE-SENTINEL", IMAD: "SRC-IMAD-SENTINEL",
	}
}

// sentinelEvent returns an event whose every unprinted field holds a
// sentinel, with raw bytes attached.
func sentinelEvent(t *testing.T) staticmemos.Event {
	t.Helper()
	instructions := sentinelInstructions()
	event := staticmemos.Event{
		ID: "sm_event_1", Type: staticmemos.EventTypePaymentProcessed, CustomerID: "cus_1", StaticMemoID: "sm_1",
		Amount: *newAmount("101.101"), Currency: shared.CurrencyUSDC,
		DeveloperFeeAmount: newAmount("202.202"), ExchangeFeeAmount: newAmount("303.303"),
		SubtotalAmount: newAmount("404.404"), GasFee: newAmount("505.505"),
		DepositID: "DEPOSIT-SENTINEL", DestinationTxHash: "TXHASH-SENTINEL", DestinationPaymentRail: shared.PaymentRailBase,
		SourceDepositInstructions: &instructions, Source: sentinelEventSource(),
		// 20:21:30.144 at UTC+2 is 18:21:30.144Z.
		CreatedAt: shared.Timestamp{Time: time.Date(2026, 11, 9, 20, 21, 30, 144_000_000, time.FixedZone("X", 2*3600))},
	}
	if !shared.AttachRawJSON(&event, []byte(`{"unmodelled":"RAW-SENTINEL"}`)) {
		t.Fatal("AttachRawJSON(&event) = false, want true")
	}
	return event
}

func TestRedactHistoryEvent(t *testing.T) {
	event := sentinelEvent(t)
	sentinels := slices.Concat(eventSourceSentinels, eventSentinels, instructionSentinels)
	nested := struct{ E staticmemos.Event }{E: event}
	assertRedacted(t, event, &event, staticmemos.Event{}, nested, sentinels...)

	want := "staticmemos.Event{ID: sm_event_1, Type: payment_processed, CustomerID: cus_1, StaticMemoID: sm_1, " +
		"Currency: usdc, CreatedAt: 2026-11-09T18:21:30.144Z}"
	for verb, got := range map[string]string{
		"String": event.String(), "GoString": event.GoString(),
		"%v": fmt.Sprintf("%v", event), "%#v": fmt.Sprintf("%#v", event), "%+v": fmt.Sprintf("%+v", &event),
	} {
		if got != want {
			t.Errorf("%s = %q, want %q", verb, got, want)
		}
	}
	assertLogKeys(t, event.LogValue(), "id", "type", "customer_id", "static_memo_id", "currency", "created_at")
}

func TestRedactHistoryEventSource(t *testing.T) {
	source := *sentinelEventSource()
	assertRedacted(t, source, &source, staticmemos.EventSource{},
		struct{ S staticmemos.EventSource }{S: source}, eventSourceSentinels...)
	assertConstantForm(t, source, source.LogValue(), "staticmemos.EventSource{[REDACTED]}")
}

func TestRedactHistoryPage(t *testing.T) {
	event := sentinelEvent(t)
	sentinels := slices.Concat(eventSourceSentinels, eventSentinels, instructionSentinels)
	page := shared.Page[staticmemos.Event]{Count: 1, Data: []staticmemos.Event{event}}
	if leaking := leakingOutputs(page, sentinels...); len(leaking) > 0 {
		t.Errorf("page leaks under %v", leaking)
	}
	if leaking := leakingOutputs(&page, sentinels...); len(leaking) > 0 {
		t.Errorf("page pointer leaks under %v", leaking)
	}

	logged := testkit.RedactionOutputs(page)["slog-json"]
	for _, key := range []string{"id", "type", "customer_id", "static_memo_id", "currency", "created_at"} {
		if !strings.Contains(logged, `"`+key+`":`) {
			t.Errorf("slog-json output %s has no %q key", logged, key)
		}
	}
	for _, key := range []string{"amount", "deposit_id", "source", "destination_tx_hash", "gas_fee"} {
		if strings.Contains(logged, `"`+key) {
			t.Errorf("slog-json output %s has the unsafe key %q", logged, key)
		}
	}
}
