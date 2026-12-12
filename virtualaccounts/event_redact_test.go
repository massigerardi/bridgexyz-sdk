package virtualaccounts_test

import (
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/shopspring/decimal"

	"github.com/massigerardi/bridgexyz-sdk/internal/testkit"
	"github.com/massigerardi/bridgexyz-sdk/shared"
	"github.com/massigerardi/bridgexyz-sdk/virtualaccounts"
)

// eventSourceSentinels are the values of sentinelEventSource's string
// fields.
var eventSourceSentinels = []string{
	"SRC-ACCOUNT-SENTINEL", "SRC-BENEFICIARY-ADDRESS-SENTINEL", "SRC-BENEFICIARY-NAME-SENTINEL",
	"SRC-BANK-CODE-SENTINEL", "SRC-BANK-NAME-SENTINEL", "SRC-BANK-ROUTING-SENTINEL", "SRC-BIC-SENTINEL",
	"SRC-CHARGE-BEARER-SENTINEL", "SRC-CLABE-SENTINEL", "SRC-DESCRIPTION-SENTINEL", "SRC-END-TO-END-SENTINEL",
	"SRC-IBAN-SENTINEL", "SRC-IBAN-LAST4-SENTINEL", "SRC-IMAD-SENTINEL", "SRC-ORIGINATOR-ADDRESS-SENTINEL",
	"SRC-ORIGINATOR-NAME-SENTINEL", "SRC-PAYMENT-SCHEME-SENTINEL", "SRC-RECIPIENT-SENTINEL",
	"SRC-REFERENCE-SENTINEL", "SRC-SENDER-ROUTING-SENTINEL", "SRC-SENDER-NAME-SENTINEL",
	"SRC-TRACE-SENTINEL", "SRC-TRACKING-SENTINEL", "SRC-UETR-SENTINEL", "SRC-WIRE-MESSAGE-SENTINEL",
}

// eventSentinels are the event values sentinelEvent sets outside its
// source: amounts, deposit id, transaction hash, combined ids, refund,
// receipt and raw bytes.
var eventSentinels = []string{
	"101.101", "202.202", "303.303", "404.404", "505.505", "606.606", "707.707",
	"DEPOSIT-SENTINEL", "TXHASH-SENTINEL", "COMBINED-SENTINEL", "REFUND-CODE-SENTINEL", "REFUND-REASON-SENTINEL",
	"REFUNDED-AT-SENTINEL", "RISK-SENTINEL", "808.808", "RAW-SENTINEL",
}

func sentinelEventSource() *virtualaccounts.EventSource {
	return &virtualaccounts.EventSource{
		AccountNumber: "SRC-ACCOUNT-SENTINEL", BankBeneficiaryAddress: "SRC-BENEFICIARY-ADDRESS-SENTINEL",
		BankBeneficiaryName: "SRC-BENEFICIARY-NAME-SENTINEL", BankCode: "SRC-BANK-CODE-SENTINEL",
		BankName: "SRC-BANK-NAME-SENTINEL", BankRoutingNumber: "SRC-BANK-ROUTING-SENTINEL", BIC: "SRC-BIC-SENTINEL",
		ChargeBearer: "SRC-CHARGE-BEARER-SENTINEL", CLABE: "SRC-CLABE-SENTINEL", Description: "SRC-DESCRIPTION-SENTINEL",
		EndToEndID: "SRC-END-TO-END-SENTINEL", IBAN: "SRC-IBAN-SENTINEL", IBANLast4: "SRC-IBAN-LAST4-SENTINEL",
		IMAD: "SRC-IMAD-SENTINEL", OriginatorAddress: "SRC-ORIGINATOR-ADDRESS-SENTINEL",
		OriginatorName: "SRC-ORIGINATOR-NAME-SENTINEL", PaymentRail: shared.PaymentRailWire,
		PaymentScheme: "SRC-PAYMENT-SCHEME-SENTINEL", RecipientName: "SRC-RECIPIENT-SENTINEL",
		Reference: "SRC-REFERENCE-SENTINEL", SenderBankRoutingNumber: "SRC-SENDER-ROUTING-SENTINEL",
		SenderName: "SRC-SENDER-NAME-SENTINEL", TraceNumber: "SRC-TRACE-SENTINEL", TrackingNumber: "SRC-TRACKING-SENTINEL",
		UETR: "SRC-UETR-SENTINEL", WireMessage: "SRC-WIRE-MESSAGE-SENTINEL",
	}
}

// sentinelEvent returns an event whose every unprinted field holds a
// sentinel, with raw bytes attached.
func sentinelEvent(t *testing.T) virtualaccounts.Event {
	t.Helper()
	event := virtualaccounts.Event{
		ID: "ev_1", Type: virtualaccounts.EventTypePaymentProcessed, CustomerID: "cus_1", VirtualAccountID: "va_1",
		Amount: shared.Amount{Decimal: decimal.RequireFromString("101.101")}, Currency: shared.CurrencyUSDC,
		DeveloperFeeAmount: newAmount("202.202"), ExchangeFeeAmount: newAmount("303.303"),
		SubtotalAmount: newAmount("404.404"), AccruedFundsAmount: newAmount("505.505"),
		CombinedFrom: []string{"COMBINED-SENTINEL"}, CombinedSubtotalAmount: newAmount("606.606"),
		GasFee: newAmount("707.707"), DepositID: "DEPOSIT-SENTINEL", DestinationTxHash: "TXHASH-SENTINEL",
		DestinationPaymentRail: shared.PaymentRailBase, Source: sentinelEventSource(),
		// 20:21:30.144 at UTC+2 is 18:21:30.144Z.
		CreatedAt: shared.Timestamp{Time: time.Date(2026, 11, 9, 20, 21, 30, 144_000_000, time.FixedZone("X", 2*3600))},
		Receipt:   &shared.Receipt{InitialAmount: shared.Amount{Decimal: decimal.RequireFromString("808.808")}},
		Refund: &virtualaccounts.Refund{
			Code: "REFUND-CODE-SENTINEL", Reason: "REFUND-REASON-SENTINEL",
			RefundedAt: "REFUNDED-AT-SENTINEL", RiskRejectionReason: "RISK-SENTINEL",
		},
	}
	if !shared.AttachRawJSON(&event, []byte(`{"unmodelled":"RAW-SENTINEL"}`)) {
		t.Fatal("AttachRawJSON(&event) = false, want true")
	}
	return event
}

func TestRedactHistoryEvent(t *testing.T) {
	event := sentinelEvent(t)
	sentinels := slices.Concat(eventSourceSentinels, eventSentinels)
	nested := struct{ E virtualaccounts.Event }{E: event}
	assertRedacted(t, event, &event, virtualaccounts.Event{}, nested, sentinels...)

	want := "virtualaccounts.Event{ID: ev_1, Type: payment_processed, CustomerID: cus_1, VirtualAccountID: va_1, " +
		"Currency: usdc, CreatedAt: 2026-11-09T18:21:30.144Z}"
	for verb, got := range map[string]string{
		"String": event.String(), "GoString": event.GoString(),
		"%v": fmt.Sprintf("%v", event), "%#v": fmt.Sprintf("%#v", event), "%+v": fmt.Sprintf("%+v", &event),
	} {
		if got != want {
			t.Errorf("%s = %q, want %q", verb, got, want)
		}
	}
	assertLogKeys(t, event.LogValue(), "id", "type", "customer_id", "virtual_account_id", "currency", "created_at")
	assertConstantForm(t, *event.Source, event.Source.LogValue(), "virtualaccounts.EventSource{[REDACTED]}")
	assertConstantForm(t, *event.Refund, event.Refund.LogValue(), "virtualaccounts.Refund{[REDACTED]}")
}

func TestRedactHistoryPage(t *testing.T) {
	event := sentinelEvent(t)
	sentinels := slices.Concat(eventSourceSentinels, eventSentinels)
	page := shared.Page[virtualaccounts.Event]{Count: 1, Data: []virtualaccounts.Event{event}}
	if leaking := leakingOutputs(page, sentinels...); len(leaking) > 0 {
		t.Errorf("page leaks under %v", leaking)
	}
	if leaking := leakingOutputs(&page, sentinels...); len(leaking) > 0 {
		t.Errorf("page pointer leaks under %v", leaking)
	}

	logged := testkit.RedactionOutputs(page)["slog-json"]
	for _, key := range []string{"id", "type", "customer_id", "virtual_account_id", "currency", "created_at"} {
		if !strings.Contains(logged, `"`+key+`":`) {
			t.Errorf("slog-json output %s has no %q key", logged, key)
		}
	}
	for _, key := range []string{"amount", "deposit_id", "source", "receipt", "refund", "destination_tx_hash", "gas_fee"} {
		if strings.Contains(logged, `"`+key) {
			t.Errorf("slog-json output %s has the unsafe key %q", logged, key)
		}
	}
}
