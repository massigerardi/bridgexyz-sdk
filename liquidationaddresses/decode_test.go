package liquidationaddresses_test

import (
	"encoding/json"
	"slices"
	"testing"

	"github.com/shopspring/decimal"

	"github.com/massigerardi/bridgexyz-sdk/liquidationaddresses"
	"github.com/massigerardi/bridgexyz-sdk/shared"
)

// fixtureFields holds the fixture fields TestDecodeFixtures compares, read
// without the SDK's types.
type fixtureFields struct {
	Chain                     string              `json:"chain"`
	Currency                  string              `json:"currency"`
	SupportedCurrencies       map[string][]string `json:"supported_currencies"`
	DestinationPaymentRail    string              `json:"destination_payment_rail"`
	DestinationCurrency       string              `json:"destination_currency"`
	DestinationSEPAReference  string              `json:"destination_sepa_reference"`
	DestinationSWIFTReference string              `json:"destination_swift_reference"`
	DestinationChargeBearer   string              `json:"destination_charge_bearer"`
	DestinationSWIFTDetails   map[string]string   `json:"destination_swift_details"`
	CustomDeveloperFeePercent string              `json:"custom_developer_fee_percent"`
	GlobalDeveloperFeePercent struct {
		Percent string `json:"percent"`
	} `json:"global_developer_fee_percent"`
	ReturnMemo string `json:"return_memo"`
}

// decodeFixture returns the address Create decodes from fixture, and the
// fixture's fields read through fixtureFields.
func decodeFixture(t *testing.T, fixture string) (*liquidationaddresses.LiquidationAddress, fixtureFields) {
	t.Helper()
	service, _ := newService(t, createRoutes(fixture))
	address, err := service.Create(t.Context(), "cus_1", externalAccountParams(), "key-decode")
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	var want fixtureFields
	if err := json.Unmarshal(fixtureBytes(t, fixture), &want); err != nil {
		t.Fatalf("decode fixture: %v", err)
	}
	return address, want
}

// assertAmount fails unless got is set and equals want.
func assertAmount(t *testing.T, name string, got *shared.Amount, want string) {
	t.Helper()
	if got == nil || !got.Equal(decimal.RequireFromString(want)) {
		t.Errorf("%s = %v, want %s", name, got, want)
	}
}

func TestDecodeFixtures(t *testing.T) {
	t.Run("create", func(t *testing.T) {
		address, want := decodeFixture(t, createFixture)
		if string(address.Chain) != want.Chain || string(address.Currency) != want.Currency {
			t.Errorf("Chain, Currency = %q, %q, want %q, %q", address.Chain, address.Currency, want.Chain, want.Currency)
		}
		if got := address.SupportedCurrencies[shared.ChainEthereum]; !slices.Equal(got, []shared.Currency{shared.CurrencyUSDC}) {
			t.Errorf("SupportedCurrencies[ethereum] = %v, want [usdc]", got)
		}
	})
	t.Run("create_sepa", func(t *testing.T) {
		address, want := decodeFixture(t, "spec/liquidationaddresses/create_sepa.json")
		if address.DestinationSEPAReference == "" || address.DestinationSEPAReference != want.DestinationSEPAReference {
			t.Errorf("DestinationSEPAReference = %q, want %q", address.DestinationSEPAReference, want.DestinationSEPAReference)
		}
		if address.DestinationPaymentRail != shared.PaymentRailSEPA || address.DestinationCurrency != shared.CurrencyEUR {
			t.Errorf("DestinationPaymentRail, DestinationCurrency = %q, %q, want sepa, eur", address.DestinationPaymentRail, address.DestinationCurrency)
		}
	})
	t.Run("create_multichain", func(t *testing.T) {
		address, want := decodeFixture(t, "spec/liquidationaddresses/create_multichain.json")
		if address.Chain != "evm" || address.Chain.IsKnown() {
			t.Errorf("Chain = %q (IsKnown %v), want evm and unknown", address.Chain, address.Chain.IsKnown())
		}
		if address.Currency != "all_supported" || string(address.Currency) != want.Currency {
			t.Errorf("Currency = %q, want all_supported", address.Currency)
		}
		if len(address.SupportedCurrencies) != 3 || len(want.SupportedCurrencies) != 3 {
			t.Errorf("SupportedCurrencies = %v, want 3 chains", address.SupportedCurrencies)
		}
		wantEthereum := []shared.Currency{shared.CurrencyUSDC, shared.CurrencyEURC}
		if got := address.SupportedCurrencies[shared.ChainEthereum]; !slices.Equal(got, wantEthereum) {
			t.Errorf("SupportedCurrencies[ethereum] = %v, want %v", got, wantEthereum)
		}
		for chain, currencies := range want.SupportedCurrencies {
			if got := address.SupportedCurrencies[shared.Chain(chain)]; len(got) != len(currencies) {
				t.Errorf("SupportedCurrencies[%s] = %v, want %v", chain, got, currencies)
			}
		}
	})
	t.Run("create_swift", testDecodeSWIFT)
}

func testDecodeSWIFT(t *testing.T) {
	address, want := decodeFixture(t, "spec/liquidationaddresses/create_swift.json")
	if address.DestinationPaymentRail != shared.PaymentRailSWIFT || string(address.DestinationCurrency) != want.DestinationCurrency {
		t.Errorf("DestinationPaymentRail, DestinationCurrency = %q, %q, want swift, %q", address.DestinationPaymentRail, address.DestinationCurrency, want.DestinationCurrency)
	}
	if address.DestinationSWIFTReference != want.DestinationSWIFTReference {
		t.Errorf("DestinationSWIFTReference = %q, want %q", address.DestinationSWIFTReference, want.DestinationSWIFTReference)
	}
	if address.DestinationChargeBearer != shared.ChargeBearerOUR || string(address.DestinationChargeBearer) != want.DestinationChargeBearer {
		t.Errorf("DestinationChargeBearer = %q, want our", address.DestinationChargeBearer)
	}
	details := address.DestinationSWIFTDetails
	if details == nil {
		t.Fatal("DestinationSWIFTDetails = nil, want set")
	}
	wantDetails := want.DestinationSWIFTDetails
	if string(details.InstructedCurrency) != wantDetails["instructed_currency"] || details.Purpose != wantDetails["purpose"] ||
		details.CategoryPurposeCode != wantDetails["category_purpose_code"] || len(wantDetails) != 3 {
		t.Errorf("DestinationSWIFTDetails = %+v, want %v", *details, wantDetails)
	}
	assertAmount(t, "CustomDeveloperFeePercent", address.CustomDeveloperFeePercent, "0.5")
	assertAmount(t, "CustomDeveloperFeePercent (fixture)", address.CustomDeveloperFeePercent, want.CustomDeveloperFeePercent)
	if address.GlobalDeveloperFeePercent == nil {
		t.Fatal("GlobalDeveloperFeePercent = nil, want set")
	}
	assertAmount(t, "GlobalDeveloperFeePercent.Percent", address.GlobalDeveloperFeePercent.Percent, "0.2")
	assertAmount(t, "GlobalDeveloperFeePercent.Percent (fixture)", address.GlobalDeveloperFeePercent.Percent, want.GlobalDeveloperFeePercent.Percent)
	if address.ReturnAddress != "" {
		t.Errorf("ReturnAddress = %q, want empty from null", address.ReturnAddress)
	}
	if address.ReturnMemo == "" || address.ReturnMemo != want.ReturnMemo {
		t.Errorf("ReturnMemo = %q, want %q", address.ReturnMemo, want.ReturnMemo)
	}
	if address.UpdatedAt.IsZero() {
		t.Error("UpdatedAt is zero, want set")
	}
}
