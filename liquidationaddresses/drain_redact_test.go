package liquidationaddresses_test

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/massigerardi/bridgexyz-sdk/liquidationaddresses"
	"github.com/massigerardi/bridgexyz-sdk/shared"
)

// drainDestinationSentinels are the fields of sentinelDrainDestination.
var drainDestinationSentinels = []string{
	"TO-ADDRESS-SENTINEL", "DRAIN-MEMO-SENTINEL", "EXTERNAL-ACCOUNT-SENTINEL", "DRAIN-WIRE-SENTINEL",
	"DRAIN-SEPA-SENTINEL", "DRAIN-SWIFT-SENTINEL", "DRAIN-SPEI-SENTINEL", "DRAIN-REFERENCE-SENTINEL",
	"DRAIN-ACH-SENTINEL", "IMAD-SENTINEL", "TRACE-SENTINEL", "TRACKING-SENTINEL", "TRANSACTION-SENTINEL",
	"INSTITUTION-SENTINEL", "UETR-SENTINEL",
}

// drainReceiptSentinels are the amounts and URL of sentinelDrainReceipt.
var drainReceiptSentinels = []string{"31.313", "32.323", "33.333", "34.343", "35.353", "36.363", "37.373", "RECEIPT-URL-SENTINEL"}

// drainSentinels are the fields of sentinelDrain outside its destination
// and receipt.
var drainSentinels = []string{
	"88.888", "DEPOSIT-HASH-SENTINEL", "FROM-ADDRESS-SENTINEL", "DESTINATION-HASH-SENTINEL", "REFUND-HASH-SENTINEL",
	"RETURN-REASON-SENTINEL", "RISK-REASON-SENTINEL", "DRAIN-RAW-SENTINEL",
}

func sentinelDrainDestination() liquidationaddresses.DrainDestination {
	return liquidationaddresses.DrainDestination{
		PaymentRail: shared.PaymentRailWire, Currency: shared.CurrencyUSD,
		ToAddress: "TO-ADDRESS-SENTINEL", BlockchainMemo: "DRAIN-MEMO-SENTINEL", ExternalAccountID: "EXTERNAL-ACCOUNT-SENTINEL",
		WireMessage: "DRAIN-WIRE-SENTINEL", SEPAReference: "DRAIN-SEPA-SENTINEL", SWIFTReference: "DRAIN-SWIFT-SENTINEL",
		SPEIReference: "DRAIN-SPEI-SENTINEL", Reference: "DRAIN-REFERENCE-SENTINEL", ACHReference: "DRAIN-ACH-SENTINEL",
		ChargeBearer: shared.ChargeBearerOUR, SWIFTDetails: sentinelSWIFTDetails(),
		IMAD: "IMAD-SENTINEL", TraceNumber: "TRACE-SENTINEL", TrackingNumber: "TRACKING-SENTINEL",
		TransactionID: "TRANSACTION-SENTINEL", SendingInstitutionName: "INSTITUTION-SENTINEL", UETR: "UETR-SENTINEL",
	}
}

func sentinelDrainReceipt() *liquidationaddresses.DrainReceipt {
	return &liquidationaddresses.DrainReceipt{
		InitialAmount: *newAmount("31.313"), DeveloperFee: *newAmount("32.323"), SubtotalAmount: *newAmount("33.333"),
		GasFee: newAmount("34.343"), ConvertedAmount: *newAmount("35.353"), ExchangeRate: newAmount("36.363"),
		OutgoingAmount: *newAmount("37.373"), DestinationCurrency: shared.CurrencyUSD, URL: "RECEIPT-URL-SENTINEL",
	}
}

func sentinelDrain(t *testing.T) liquidationaddresses.Drain {
	t.Helper()
	drain := liquidationaddresses.Drain{
		ID: "dr_1", CustomerID: "cus_1", LiquidationAddressID: "la_1", Amount: *newAmount("88.888"),
		Currency: shared.CurrencyUSDC, State: "payment_processed",
		DepositTxHash: "DEPOSIT-HASH-SENTINEL", FromAddress: "FROM-ADDRESS-SENTINEL", SourcePaymentRail: shared.PaymentRailBase,
		Destination: sentinelDrainDestination(), DestinationTxHash: "DESTINATION-HASH-SENTINEL", RefundTxHash: "REFUND-HASH-SENTINEL",
		ReturnDetails: &liquidationaddresses.DrainReturnDetails{Reason: "RETURN-REASON-SENTINEL", RiskRejectionReason: "RISK-REASON-SENTINEL"},
		Receipt:       sentinelDrainReceipt(),
	}
	if !shared.AttachRawJSON(&drain, []byte(`{"unmodelled":"DRAIN-RAW-SENTINEL"}`)) {
		t.Fatal("AttachRawJSON(&drain) = false, want true")
	}
	return drain
}

func TestRedactDrain(t *testing.T) {
	drain := sentinelDrain(t)
	sentinels := slices.Concat(drainSentinels, drainDestinationSentinels, drainReceiptSentinels, swiftSentinels)
	nested := struct {
		D liquidationaddresses.Drain
	}{D: drain}
	assertRedacted(t, drain, &drain, liquidationaddresses.Drain{}, nested, sentinels...)

	// A list page logs each item through its own LogValue, so no output
	// leaks, slog-json included.
	page := shared.Page[liquidationaddresses.Drain]{Count: 1, Data: []liquidationaddresses.Drain{drain}}
	if leaking := leakingOutputs(page, sentinels...); len(leaking) > 0 {
		t.Errorf("page leaks under %v", leaking)
	}

	want := "liquidationaddresses.Drain{ID: dr_1, CustomerID: cus_1, LiquidationAddressID: la_1, State: payment_processed, " +
		"Currency: usdc, DestinationPaymentRail: wire, DestinationCurrency: usd}"
	for verb, got := range map[string]string{
		"String": drain.String(), "GoString": drain.GoString(),
		"%v": fmt.Sprintf("%v", drain), "%#v": fmt.Sprintf("%#v", drain), "%+v": fmt.Sprintf("%+v", &drain), "%s": fmt.Sprintf("%s", nested),
	} {
		if !strings.Contains(got, want) {
			t.Errorf("%s = %q, want it to contain %q", verb, got, want)
		}
	}
	assertLogKeys(t, drain.LogValue(), "id", "customer_id", "liquidation_address_id", "state", "currency",
		"destination_payment_rail", "destination_currency")
}

func TestRedactDrainParts(t *testing.T) {
	t.Run("DrainDestination", func(t *testing.T) {
		destination := sentinelDrainDestination()
		assertRedacted(t, destination, &destination, liquidationaddresses.DrainDestination{},
			struct {
				D liquidationaddresses.DrainDestination
			}{D: destination},
			slices.Concat(drainDestinationSentinels, swiftSentinels)...)
		assertConstantForm(t, destination, destination.LogValue(), "liquidationaddresses.DrainDestination{[REDACTED]}")
	})
	t.Run("DrainReceipt", func(t *testing.T) {
		receipt := *sentinelDrainReceipt()
		assertRedacted(t, receipt, &receipt, liquidationaddresses.DrainReceipt{},
			struct {
				R liquidationaddresses.DrainReceipt
			}{R: receipt}, drainReceiptSentinels...)
		assertConstantForm(t, receipt, receipt.LogValue(), "liquidationaddresses.DrainReceipt{[REDACTED]}")
	})
}
