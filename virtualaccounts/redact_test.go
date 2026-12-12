package virtualaccounts_test

import (
	"fmt"
	"log/slog"
	"maps"
	"slices"
	"testing"

	"github.com/massigerardi/bridgexyz-sdk/shared"
	"github.com/massigerardi/bridgexyz-sdk/virtualaccounts"
)

// instructionSentinels are the values of sentinelInstructions' string fields.
var instructionSentinels = []string{
	"BANK-NAME-SENTINEL", "BANK-ADDRESS-SENTINEL", "BENEFICIARY-NAME-SENTINEL", "BENEFICIARY-ADDRESS-SENTINEL",
	"ACCOUNT-NUMBER-SENTINEL", "ROUTING-SENTINEL", "IBAN-SENTINEL", "BIC-SENTINEL", "HOLDER-SENTINEL",
	"CLABE-SENTINEL", "BR-CODE-SENTINEL", "GB-ACCOUNT-SENTINEL", "SORT-CODE-SENTINEL", "BRE-B-SENTINEL",
}

// feeSentinels are the amounts of sentinelFeeConfig and the fee percent of
// sentinelParams.
var feeSentinels = []string{"11.111", "22.222", "33.333", "44.444", "55.555"}

// destinationSentinels are the address and memo of sentinelDestination.
var destinationSentinels = []string{"ADDRESS-SENTINEL", "MEMO-SENTINEL"}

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

func sentinelInstructions() virtualaccounts.DepositInstructions {
	return virtualaccounts.DepositInstructions{
		Currency: shared.CurrencyUSD, PaymentRails: virtualaccounts.PaymentRails{shared.PaymentRailACHPush, shared.PaymentRailWire},
		BankName: "BANK-NAME-SENTINEL", BankAddress: "BANK-ADDRESS-SENTINEL",
		BankBeneficiaryName: "BENEFICIARY-NAME-SENTINEL", BankBeneficiaryAddress: "BENEFICIARY-ADDRESS-SENTINEL",
		BankAccountNumber: "ACCOUNT-NUMBER-SENTINEL", BankRoutingNumber: "ROUTING-SENTINEL",
		IBAN: "IBAN-SENTINEL", BIC: "BIC-SENTINEL", AccountHolderName: "HOLDER-SENTINEL", CLABE: "CLABE-SENTINEL",
		BRCode: "BR-CODE-SENTINEL", AccountNumber: "GB-ACCOUNT-SENTINEL", SortCode: "SORT-CODE-SENTINEL", BreBKey: "BRE-B-SENTINEL",
	}
}

func sentinelDestination() virtualaccounts.Destination {
	return virtualaccounts.Destination{
		Currency: shared.CurrencyUSDC, PaymentRail: shared.PaymentRailBase,
		Address: "ADDRESS-SENTINEL", BlockchainMemo: "MEMO-SENTINEL",
	}
}

func sentinelFeeConfig() virtualaccounts.FeeConfig {
	return virtualaccounts.FeeConfig{
		Default: &virtualaccounts.FeeParams{FeePercent: newAmount("11.111"), MaximumFee: newAmount("22.222")},
		Rails: map[shared.PaymentRail]virtualaccounts.FeeParams{
			shared.PaymentRailWire: {FeeAmount: newAmount("33.333"), MinimumFee: newAmount("44.444")},
		},
	}
}

func TestRedactVirtualAccount(t *testing.T) {
	feeConfig := sentinelFeeConfig()
	account := virtualaccounts.VirtualAccount{
		ID: "va_1", CustomerID: "cus_1", Status: shared.VirtualAccountActivationStatusActivated,
		DeveloperFeePercent:       newAmount("55.555"),
		FeeConfig:                 &feeConfig,
		SourceDepositInstructions: sentinelInstructions(),
		Destination:               sentinelDestination(),
	}
	if !shared.AttachRawJSON(&account, []byte(`{"unmodelled":"RAW-SENTINEL"}`)) {
		t.Fatal("AttachRawJSON(&account) = false, want true")
	}
	sentinels := slices.Concat(instructionSentinels, destinationSentinels, feeSentinels, []string{"RAW-SENTINEL"})
	nested := struct {
		A virtualaccounts.VirtualAccount
	}{A: account}
	assertRedacted(t, account, &account, virtualaccounts.VirtualAccount{}, nested, sentinels...)

	// A list page logs each item through its own LogValue, so no output
	// leaks, slog-json included.
	page := shared.Page[virtualaccounts.VirtualAccount]{Count: 1, Data: []virtualaccounts.VirtualAccount{account}}
	if leaking := leakingOutputs(page, sentinels...); len(leaking) > 0 {
		t.Errorf("page leaks under %v", leaking)
	}

	want := "virtualaccounts.VirtualAccount{ID: va_1, CustomerID: cus_1, Status: activated, SourceCurrency: usd, " +
		"DestinationCurrency: usdc, SourcePaymentRails: [ach_push wire], DestinationPaymentRail: base}"
	for verb, got := range map[string]string{
		"String": account.String(), "GoString": account.GoString(),
		"%v": fmt.Sprintf("%v", account), "%#v": fmt.Sprintf("%#v", account), "%+v": fmt.Sprintf("%+v", &account),
	} {
		if got != want {
			t.Errorf("%s = %q, want %q", verb, got, want)
		}
	}
	assertLogKeys(t, account.LogValue(), "id", "customer_id", "status", "source_currency",
		"destination_currency", "source_payment_rails", "destination_payment_rail")
}

func TestRedactParts(t *testing.T) {
	t.Run("DepositInstructions", func(t *testing.T) {
		instructions := sentinelInstructions()
		assertRedacted(t, instructions, &instructions, virtualaccounts.DepositInstructions{},
			struct {
				I virtualaccounts.DepositInstructions
			}{I: instructions}, instructionSentinels...)
		assertConstantForm(t, instructions, instructions.LogValue(), "virtualaccounts.DepositInstructions{[REDACTED]}")
	})
	t.Run("Destination", func(t *testing.T) {
		destination := sentinelDestination()
		assertRedacted(t, destination, &destination, virtualaccounts.Destination{},
			struct{ D virtualaccounts.Destination }{D: destination}, destinationSentinels...)
		assertConstantForm(t, destination, destination.LogValue(), "virtualaccounts.Destination{[REDACTED]}")
	})
	t.Run("CreateParams", func(t *testing.T) {
		feeConfig := sentinelFeeConfig()
		params := virtualaccounts.CreateParams{
			Source:              virtualaccounts.Source{Currency: shared.CurrencyUSD},
			Destination:         sentinelDestination(),
			DeveloperFeePercent: newAmount("55.555"),
			FeeConfig:           &feeConfig,
		}
		assertRedacted(t, params, &params, virtualaccounts.CreateParams{},
			struct{ P virtualaccounts.CreateParams }{P: params}, slices.Concat(destinationSentinels, feeSentinels)...)
		assertConstantForm(t, params, params.LogValue(), "virtualaccounts.CreateParams{[REDACTED]}")
	})
	t.Run("FeeConfig", func(t *testing.T) {
		feeConfig := sentinelFeeConfig()
		assertRedacted(t, feeConfig, &feeConfig, virtualaccounts.FeeConfig{},
			struct{ C virtualaccounts.FeeConfig }{C: feeConfig}, feeSentinels[:4]...)
		assertConstantForm(t, feeConfig, feeConfig.LogValue(), "virtualaccounts.FeeConfig{[REDACTED]}")
	})
	t.Run("FeeParams", func(t *testing.T) {
		params := virtualaccounts.FeeParams{FeePercent: newAmount("11.111"), FeeAmount: newAmount("33.333")}
		assertRedacted(t, params, &params, virtualaccounts.FeeParams{},
			struct{ F virtualaccounts.FeeParams }{F: params}, "11.111", "33.333")
		assertConstantForm(t, params, params.LogValue(), "virtualaccounts.FeeParams{[REDACTED]}")
	})
}
