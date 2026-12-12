package staticmemos_test

import (
	"fmt"
	"log/slog"
	"maps"
	"slices"
	"testing"

	"github.com/massigerardi/bridgexyz-sdk/shared"
	"github.com/massigerardi/bridgexyz-sdk/staticmemos"
)

// instructionSentinels are the values of sentinelInstructions' string fields.
var instructionSentinels = []string{
	"DEPOSIT-MESSAGE-SENTINEL", "BANK-NAME-SENTINEL", "BANK-ADDRESS-SENTINEL", "ROUTING-SENTINEL",
	"ACCOUNT-NUMBER-SENTINEL", "BENEFICIARY-NAME-SENTINEL", "BENEFICIARY-ADDRESS-SENTINEL",
}

// destinationSentinels are the address, memo and wallet id of
// sentinelDestination.
var destinationSentinels = []string{"ADDRESS-SENTINEL", "MEMO-SENTINEL", "WALLET-SENTINEL"}

// feeSentinel is the developer fee percent of the sentinel memo and params.
const feeSentinel = "55.555"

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

func sentinelInstructions() staticmemos.DepositInstructions {
	return staticmemos.DepositInstructions{
		Currency: shared.CurrencyUSD, PaymentRails: []shared.PaymentRail{shared.PaymentRailACHPush, shared.PaymentRailWire},
		DepositMessage: "DEPOSIT-MESSAGE-SENTINEL", BankName: "BANK-NAME-SENTINEL", BankAddress: "BANK-ADDRESS-SENTINEL",
		BankRoutingNumber: "ROUTING-SENTINEL", BankAccountNumber: "ACCOUNT-NUMBER-SENTINEL",
		BankBeneficiaryName: "BENEFICIARY-NAME-SENTINEL", BankBeneficiaryAddress: "BENEFICIARY-ADDRESS-SENTINEL",
	}
}

func sentinelDestination() staticmemos.Destination {
	return staticmemos.Destination{
		Currency: shared.CurrencyUSDC, PaymentRail: shared.PaymentRailBase,
		Address: "ADDRESS-SENTINEL", BlockchainMemo: "MEMO-SENTINEL", BridgeWalletID: "WALLET-SENTINEL",
	}
}

func TestRedactStaticMemo(t *testing.T) {
	memo := staticmemos.StaticMemo{
		ID: "sm_1", CustomerID: "cus_1", Status: shared.VirtualAccountActivationStatusActivated,
		DeveloperFeePercent:       newAmount(feeSentinel),
		SourceDepositInstructions: sentinelInstructions(),
		Destination:               sentinelDestination(),
	}
	if !shared.AttachRawJSON(&memo, []byte(`{"unmodelled":"RAW-SENTINEL"}`)) {
		t.Fatal("AttachRawJSON(&memo) = false, want true")
	}
	sentinels := slices.Concat(instructionSentinels, destinationSentinels, []string{feeSentinel, "RAW-SENTINEL"})
	nested := struct {
		M staticmemos.StaticMemo
	}{M: memo}
	assertRedacted(t, memo, &memo, staticmemos.StaticMemo{}, nested, sentinels...)

	// A list page logs each item through its own LogValue, so no output
	// leaks, slog-json included.
	page := shared.Page[staticmemos.StaticMemo]{Count: 1, Data: []staticmemos.StaticMemo{memo}}
	if leaking := leakingOutputs(page, sentinels...); len(leaking) > 0 {
		t.Errorf("page leaks under %v", leaking)
	}

	want := "staticmemos.StaticMemo{ID: sm_1, CustomerID: cus_1, Status: activated, SourceCurrency: usd, " +
		"DestinationCurrency: usdc, SourcePaymentRails: [ach_push wire], DestinationPaymentRail: base}"
	for verb, got := range map[string]string{
		"String": memo.String(), "GoString": memo.GoString(),
		"%v": fmt.Sprintf("%v", memo), "%#v": fmt.Sprintf("%#v", memo), "%+v": fmt.Sprintf("%+v", &memo),
	} {
		if got != want {
			t.Errorf("%s = %q, want %q", verb, got, want)
		}
	}
	assertLogKeys(t, memo.LogValue(), "id", "customer_id", "status", "source_currency",
		"destination_currency", "source_payment_rails", "destination_payment_rail")
}

func TestRedactParts(t *testing.T) {
	t.Run("DepositInstructions", func(t *testing.T) {
		instructions := sentinelInstructions()
		assertRedacted(t, instructions, &instructions, staticmemos.DepositInstructions{},
			struct {
				I staticmemos.DepositInstructions
			}{I: instructions}, instructionSentinels...)
		assertConstantForm(t, instructions, instructions.LogValue(), "staticmemos.DepositInstructions{[REDACTED]}")
	})
	t.Run("Destination", func(t *testing.T) {
		destination := sentinelDestination()
		assertRedacted(t, destination, &destination, staticmemos.Destination{},
			struct{ D staticmemos.Destination }{D: destination}, destinationSentinels...)
		assertConstantForm(t, destination, destination.LogValue(), "staticmemos.Destination{[REDACTED]}")
	})
	t.Run("CreateParams", func(t *testing.T) {
		params := staticmemos.CreateParams{
			Source:              staticmemos.Source{Currency: shared.CurrencyUSD},
			Destination:         sentinelDestination(),
			DeveloperFeePercent: newAmount(feeSentinel),
		}
		assertRedacted(t, params, &params, staticmemos.CreateParams{},
			struct{ P staticmemos.CreateParams }{P: params}, slices.Concat(destinationSentinels, []string{feeSentinel})...)
		assertConstantForm(t, params, params.LogValue(), "staticmemos.CreateParams{[REDACTED]}")
	})
}
