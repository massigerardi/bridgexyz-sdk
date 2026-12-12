package transfers_test

import (
	"fmt"
	"log/slog"
	"maps"
	"slices"
	"testing"

	"github.com/massigerardi/bridgexyz-sdk/shared"
	"github.com/massigerardi/bridgexyz-sdk/transfers"
)

// sentinels are the PII values the sentinel parts carry.
var sentinels = []string{
	"TO-ADDRESS-SENTINEL", "FROM-ADDRESS-SENTINEL", "WIRE-MESSAGE-SENTINEL", "SEPA-REFERENCE-SENTINEL",
	"RETURN-ADDRESS-SENTINEL", "ACCOUNT-NUMBER-SENTINEL", "IBAN-SENTINEL", "DEPOSIT-MESSAGE-SENTINEL",
	"CLIENT-REFERENCE-SENTINEL",
}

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

func sentinelSource() transfers.Source {
	return transfers.Source{
		Currency: shared.CurrencyUSDC, PaymentRail: shared.PaymentRailEthereum, FromAddress: "FROM-ADDRESS-SENTINEL",
	}
}

func sentinelDestination() transfers.Destination {
	return transfers.Destination{
		Currency: shared.CurrencyUSD, PaymentRail: shared.PaymentRailWire, ToAddress: "TO-ADDRESS-SENTINEL",
		WireMessage: "WIRE-MESSAGE-SENTINEL", SEPAReference: "SEPA-REFERENCE-SENTINEL",
	}
}

func sentinelInstructions() transfers.DepositInstructions {
	return transfers.DepositInstructions{
		PaymentRail: shared.PaymentRailWire, Currency: shared.CurrencyUSD,
		BankAccountNumber: "ACCOUNT-NUMBER-SENTINEL", IBAN: "IBAN-SENTINEL", DepositMessage: "DEPOSIT-MESSAGE-SENTINEL",
		ToAddress: "TO-ADDRESS-SENTINEL", FromAddress: "FROM-ADDRESS-SENTINEL",
	}
}

func sentinelReturnInstructions() *transfers.ReturnInstructions {
	return &transfers.ReturnInstructions{Address: "RETURN-ADDRESS-SENTINEL"}
}

func TestRedactTransfer(t *testing.T) {
	instructions := sentinelInstructions()
	transfer := transfers.Transfer{
		ID: "tr_1", OnBehalfOf: "cus_1", State: transfers.TransferStateInReview,
		ClientReferenceID:         "CLIENT-REFERENCE-SENTINEL",
		Source:                    sentinelSource(),
		Destination:               sentinelDestination(),
		SourceDepositInstructions: &instructions,
		ReturnInstructions:        sentinelReturnInstructions(),
	}
	if !shared.AttachRawJSON(&transfer, []byte(`{"unmodelled":"RAW-SENTINEL"}`)) {
		t.Fatal("AttachRawJSON(&transfer) = false, want true")
	}
	secrets := append(slices.Clone(sentinels), "RAW-SENTINEL")
	nested := struct{ T transfers.Transfer }{T: transfer}
	assertRedacted(t, transfer, &transfer, transfers.Transfer{}, nested, secrets...)

	want := "transfers.Transfer{ID: tr_1, OnBehalfOf: cus_1, State: in_review, SourceCurrency: usdc, " +
		"SourcePaymentRail: ethereum, DestinationCurrency: usd, DestinationPaymentRail: wire}"
	for verb, got := range map[string]string{
		"String": transfer.String(), "GoString": transfer.GoString(),
		"%v": fmt.Sprintf("%v", transfer), "%#v": fmt.Sprintf("%#v", transfer), "%+v": fmt.Sprintf("%+v", &transfer),
	} {
		if got != want {
			t.Errorf("%s = %q, want %q", verb, got, want)
		}
	}
	logValue := transfer.LogValue()
	if logValue.Kind() != slog.KindGroup {
		t.Fatalf("LogValue().Kind() = %v, want Group", logValue.Kind())
	}
	var keys []string
	for _, attr := range logValue.Group() {
		keys = append(keys, attr.Key)
	}
	wantKeys := []string{"id", "on_behalf_of", "state", "source_currency", "source_payment_rail",
		"destination_currency", "destination_payment_rail"}
	if !slices.Equal(keys, wantKeys) {
		t.Errorf("LogValue() keys = %v, want %v", keys, wantKeys)
	}
}

func TestRedactParts(t *testing.T) {
	t.Run("CreateParams", func(t *testing.T) {
		params := transfers.CreateParams{
			OnBehalfOf: "cus_1", ClientReferenceID: "CLIENT-REFERENCE-SENTINEL",
			Source: sentinelSource(), Destination: sentinelDestination(), ReturnInstructions: sentinelReturnInstructions(),
		}
		assertRedacted(t, params, &params, transfers.CreateParams{},
			struct{ P transfers.CreateParams }{P: params}, sentinels...)
		assertConstantForm(t, params, params.LogValue(), "transfers.CreateParams{[REDACTED]}")
	})
	t.Run("UpdateParams", func(t *testing.T) {
		params := transfers.UpdateParams{Amount: newAmount("20.00"), ReturnInstructions: sentinelReturnInstructions()}
		assertRedacted(t, params, &params, transfers.UpdateParams{},
			struct{ P transfers.UpdateParams }{P: params}, sentinels...)
		assertConstantForm(t, params, params.LogValue(), "transfers.UpdateParams{[REDACTED]}")
	})
	t.Run("Source", func(t *testing.T) {
		source := sentinelSource()
		assertRedacted(t, source, &source, transfers.Source{},
			struct{ S transfers.Source }{S: source}, sentinels...)
		assertConstantForm(t, source, source.LogValue(), "transfers.Source{[REDACTED]}")
	})
	t.Run("Destination", func(t *testing.T) {
		destination := sentinelDestination()
		assertRedacted(t, destination, &destination, transfers.Destination{},
			struct{ D transfers.Destination }{D: destination}, sentinels...)
		assertConstantForm(t, destination, destination.LogValue(), "transfers.Destination{[REDACTED]}")
	})
	t.Run("SWIFTDetails", func(t *testing.T) {
		details := transfers.SWIFTDetails{InstructedCurrency: "sgd", Purpose: "PURPOSE-SENTINEL"}
		assertRedacted(t, details, &details, transfers.SWIFTDetails{},
			struct{ D transfers.SWIFTDetails }{D: details}, "PURPOSE-SENTINEL")
		assertConstantForm(t, details, details.LogValue(), "transfers.SWIFTDetails{[REDACTED]}")
	})
	t.Run("ReturnInstructions", func(t *testing.T) {
		instructions := *sentinelReturnInstructions()
		assertRedacted(t, instructions, &instructions, transfers.ReturnInstructions{},
			struct{ R transfers.ReturnInstructions }{R: instructions}, sentinels...)
		assertConstantForm(t, instructions, instructions.LogValue(), "transfers.ReturnInstructions{[REDACTED]}")
	})
	t.Run("DepositInstructions", func(t *testing.T) {
		instructions := sentinelInstructions()
		assertRedacted(t, instructions, &instructions, transfers.DepositInstructions{},
			struct{ I transfers.DepositInstructions }{I: instructions}, sentinels...)
		assertConstantForm(t, instructions, instructions.LogValue(), "transfers.DepositInstructions{[REDACTED]}")
	})
}
