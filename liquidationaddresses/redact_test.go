package liquidationaddresses_test

import (
	"fmt"
	"log/slog"
	"maps"
	"slices"
	"testing"

	"github.com/massigerardi/bridgexyz-sdk/liquidationaddresses"
	"github.com/massigerardi/bridgexyz-sdk/shared"
)

// destinationSentinels are the destination addresses, memo and references of
// sentinelParams and sentinelAddress.
var destinationSentinels = []string{
	"DESTINATION-ADDRESS-SENTINEL", "DESTINATION-MEMO-SENTINEL", "WIRE-SENTINEL", "SEPA-SENTINEL",
	"ACH-SENTINEL", "SPEI-SENTINEL", "SWIFT-REFERENCE-SENTINEL", "REFERENCE-SENTINEL",
}

// swiftSentinels are the fields of sentinelSWIFTDetails.
var swiftSentinels = []string{"INSTRUCTED-SENTINEL", "PURPOSE-SENTINEL", "CATEGORY-SENTINEL"}

// returnSentinels are the address and memo of sentinelReturnInstructions.
var returnSentinels = []string{"RETURN-ADDRESS-SENTINEL", "RETURN-MEMO-SENTINEL"}

// feeSentinels are the custom and global fee percents of sentinelAddress, the
// first also of sentinelParams.
var feeSentinels = []string{"11.111", "22.222"}

// assertRedacted fails if value, pointer or zero leaks any of secrets, or if
// a struct holding value leaks one anywhere but slog-json. slog's JSON
// handler encodes a container without LogValue through json.Marshal, which is
// the unredacted wire format (AGENTS.md Redaction).
func assertRedacted(t *testing.T, value, pointer, zero, nested any, secrets ...string) {
	t.Helper()
	values := map[string]any{"value": value, "pointer": pointer, "zero": zero}
	for _, name := range slices.Sorted(maps.Keys(values)) {
		if leaking := leakingOutputs(values[name], secrets...); len(leaking) > 0 {
			t.Errorf("%s leaks under %v", name, leaking)
		}
	}
	leaking := slices.DeleteFunc(leakingOutputs(nested, secrets...), func(key string) bool { return key == "slog-json" })
	if len(leaking) > 0 {
		t.Errorf("nested leaks under %v", leaking)
	}
}

// assertLogKeys fails unless value is a slog group with exactly keys, in
// order.
func assertLogKeys(t *testing.T, value slog.Value, keys ...string) {
	t.Helper()
	if value.Kind() != slog.KindGroup {
		t.Fatalf("LogValue().Kind() = %v, want Group", value.Kind())
	}
	var got []string
	for _, attr := range value.Group() {
		got = append(got, attr.Key)
	}
	if !slices.Equal(got, keys) {
		t.Errorf("LogValue() keys = %v, want %v", got, keys)
	}
}

// assertConstantForm fails unless every fmt verb and slog print want for
// value, whose LogValue is logValue.
func assertConstantForm(t *testing.T, value any, logValue slog.Value, want string) {
	t.Helper()
	for _, verb := range []string{"%v", "%+v", "%#v", "%s"} {
		if got := fmt.Sprintf(verb, value); got != want {
			t.Errorf("%s = %q, want %q", verb, got, want)
		}
	}
	if logValue.Kind() != slog.KindString || logValue.String() != want {
		t.Errorf("LogValue() = %v %q, want String %q", logValue.Kind(), logValue.String(), want)
	}
}

func sentinelSWIFTDetails() *liquidationaddresses.SWIFTDetails {
	return &liquidationaddresses.SWIFTDetails{InstructedCurrency: "INSTRUCTED-SENTINEL", Purpose: "PURPOSE-SENTINEL", CategoryPurposeCode: "CATEGORY-SENTINEL"}
}

func sentinelReturnInstructions() liquidationaddresses.ReturnInstructions {
	return liquidationaddresses.ReturnInstructions{Address: "RETURN-ADDRESS-SENTINEL", Memo: "RETURN-MEMO-SENTINEL"}
}

func sentinelParams() liquidationaddresses.CreateParams {
	instructions := sentinelReturnInstructions()
	return liquidationaddresses.CreateParams{
		Chain: shared.ChainBase, Currency: shared.CurrencyUSDC,
		DestinationAddress: "DESTINATION-ADDRESS-SENTINEL", DestinationBlockchainMemo: "DESTINATION-MEMO-SENTINEL",
		DestinationPaymentRail: shared.PaymentRailSWIFT, DestinationCurrency: shared.CurrencyUSD,
		DestinationWireMessage: "WIRE-SENTINEL", DestinationSEPAReference: "SEPA-SENTINEL", DestinationACHReference: "ACH-SENTINEL",
		DestinationSPEIReference: "SPEI-SENTINEL", DestinationSWIFTReference: "SWIFT-REFERENCE-SENTINEL", DestinationReference: "REFERENCE-SENTINEL",
		DestinationChargeBearer:   shared.ChargeBearerOUR,
		DestinationSWIFTDetails:   sentinelSWIFTDetails(),
		CustomDeveloperFeePercent: newAmount("11.111"),
		ReturnInstructions:        &instructions,
	}
}

func sentinelAddress(t *testing.T) liquidationaddresses.LiquidationAddress {
	t.Helper()
	address := liquidationaddresses.LiquidationAddress{
		ID: "la_1", CustomerID: "cus_1", Chain: shared.ChainBase, Currency: shared.CurrencyUSDC, State: "active",
		Address: "ADDRESS-SENTINEL", MemolessAddress: "MEMOLESS-SENTINEL", BlockchainMemo: "MEMO-SENTINEL",
		ExternalAccountID: "ea_1", DestinationAddress: "DESTINATION-ADDRESS-SENTINEL", DestinationBlockchainMemo: "DESTINATION-MEMO-SENTINEL",
		DestinationPaymentRail: shared.PaymentRailSWIFT, DestinationCurrency: shared.CurrencyUSD,
		DestinationWireMessage: "WIRE-SENTINEL", DestinationSEPAReference: "SEPA-SENTINEL", DestinationACHReference: "ACH-SENTINEL",
		DestinationSPEIReference: "SPEI-SENTINEL", DestinationSWIFTReference: "SWIFT-REFERENCE-SENTINEL", DestinationReference: "REFERENCE-SENTINEL",
		DestinationChargeBearer:   shared.ChargeBearerOUR,
		DestinationSWIFTDetails:   sentinelSWIFTDetails(),
		CustomDeveloperFeePercent: newAmount("11.111"),
		GlobalDeveloperFeePercent: &liquidationaddresses.GlobalDeveloperFee{Percent: newAmount("22.222")},
		ReturnAddress:             "RETURN-ADDRESS-SENTINEL",
		ReturnMemo:                "RETURN-MEMO-SENTINEL",
	}
	if !shared.AttachRawJSON(&address, []byte(`{"unmodelled":"RAW-SENTINEL"}`)) {
		t.Fatal("AttachRawJSON(&address) = false, want true")
	}
	return address
}

func TestRedactLiquidationAddress(t *testing.T) {
	address := sentinelAddress(t)
	sentinels := slices.Concat(destinationSentinels, swiftSentinels, returnSentinels, feeSentinels,
		[]string{"ADDRESS-SENTINEL", "MEMOLESS-SENTINEL", "MEMO-SENTINEL", "RAW-SENTINEL"})
	nested := struct {
		A liquidationaddresses.LiquidationAddress
	}{A: address}
	assertRedacted(t, address, &address, liquidationaddresses.LiquidationAddress{}, nested, sentinels...)

	// A list page logs each item through its own LogValue, so no output
	// leaks, slog-json included.
	page := shared.Page[liquidationaddresses.LiquidationAddress]{Count: 1, Data: []liquidationaddresses.LiquidationAddress{address}}
	if leaking := leakingOutputs(page, sentinels...); len(leaking) > 0 {
		t.Errorf("page leaks under %v", leaking)
	}

	want := "liquidationaddresses.LiquidationAddress{ID: la_1, CustomerID: cus_1, State: active, Chain: base, " +
		"Currency: usdc, DestinationPaymentRail: swift, DestinationCurrency: usd}"
	for verb, got := range map[string]string{
		"String": address.String(), "GoString": address.GoString(),
		"%v": fmt.Sprintf("%v", address), "%#v": fmt.Sprintf("%#v", address), "%+v": fmt.Sprintf("%+v", &address),
	} {
		if got != want {
			t.Errorf("%s = %q, want %q", verb, got, want)
		}
	}
	assertLogKeys(t, address.LogValue(), "id", "customer_id", "state", "chain", "currency",
		"destination_payment_rail", "destination_currency")
}

func TestRedactParts(t *testing.T) {
	t.Run("CreateParams", func(t *testing.T) {
		params := sentinelParams()
		assertRedacted(t, params, &params, liquidationaddresses.CreateParams{},
			struct {
				P liquidationaddresses.CreateParams
			}{P: params},
			slices.Concat(destinationSentinels, swiftSentinels, returnSentinels, feeSentinels[:1])...)
		assertConstantForm(t, params, params.LogValue(), "liquidationaddresses.CreateParams{[REDACTED]}")
	})
	t.Run("ReturnInstructions", func(t *testing.T) {
		instructions := sentinelReturnInstructions()
		assertRedacted(t, instructions, &instructions, liquidationaddresses.ReturnInstructions{},
			struct {
				R liquidationaddresses.ReturnInstructions
			}{R: instructions}, returnSentinels...)
		assertConstantForm(t, instructions, instructions.LogValue(), "liquidationaddresses.ReturnInstructions{[REDACTED]}")
	})
}
