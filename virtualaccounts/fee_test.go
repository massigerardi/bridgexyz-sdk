package virtualaccounts_test

import (
	"encoding/json"
	"maps"
	"slices"
	"testing"

	"github.com/shopspring/decimal"

	"github.com/massigerardi/bridgexyz-sdk/shared"
	"github.com/massigerardi/bridgexyz-sdk/virtualaccounts"
)

// assertAmount fails unless got is set and equal to want.
func assertAmount(t *testing.T, name string, got *shared.Amount, want string) {
	t.Helper()
	if got == nil {
		t.Errorf("%s = nil, want %s", name, want)
		return
	}
	if !got.Equal(decimal.RequireFromString(want)) {
		t.Errorf("%s = %s, want %s", name, got.String(), want)
	}
}

// decodeFeeConfig decodes data into a FeeConfig.
func decodeFeeConfig(t *testing.T, data string) virtualaccounts.FeeConfig {
	t.Helper()
	var config virtualaccounts.FeeConfig
	if err := json.Unmarshal([]byte(data), &config); err != nil {
		t.Fatalf("decode %s: %v", data, err)
	}
	return config
}

// assertRails fails unless config has exactly the rails want.
func assertRails(t *testing.T, config virtualaccounts.FeeConfig, want ...shared.PaymentRail) {
	t.Helper()
	got := slices.Sorted(maps.Keys(config.Rails))
	if !slices.Equal(got, want) {
		t.Errorf("Rails keys = %v, want %v", got, want)
	}
}

func TestFeeConfigEncode(t *testing.T) {
	config := virtualaccounts.FeeConfig{
		Default: &virtualaccounts.FeeParams{FeePercent: newAmount("0.5"), MinimumFee: newAmount("1.00")},
		Rails:   map[shared.PaymentRail]virtualaccounts.FeeParams{shared.PaymentRailWire: {FeeAmount: newAmount("5.00")}},
	}

	encoded, err := json.Marshal(config)
	if err != nil {
		t.Fatalf("Marshal: %v", err)
	}
	want := `{"source":{"default":{"fee_percent":"0.5","minimum_fee":"1.00"},"wire":{"fee_amount":"5.00"}}}`
	if string(encoded) != want {
		t.Errorf("Marshal = %s, want %s", encoded, want)
	}
}

func TestFeeConfigDecode(t *testing.T) {
	t.Run("direct", func(t *testing.T) {
		config := decodeFeeConfig(t, `{"source":{"fee_percent":"0.5"}}`)
		if config.Default == nil {
			t.Fatal("Default = nil, want the direct params")
		}
		assertAmount(t, "Default.FeePercent", config.Default.FeePercent, "0.5")
		assertRails(t, config)
	})
	t.Run("keyed", func(t *testing.T) {
		config := decodeFeeConfig(t, `{"source":{"default":{"fee_percent":"0.5"},"ach_push":{"fee_amount":"1"}}}`)
		if config.Default == nil {
			t.Fatal("Default = nil, want the default params")
		}
		assertAmount(t, "Default.FeePercent", config.Default.FeePercent, "0.5")
		assertRails(t, config, shared.PaymentRailACHPush)
		assertAmount(t, "Rails[ach_push].FeeAmount", config.Rails[shared.PaymentRailACHPush].FeeAmount, "1")
	})
	t.Run("mixed", func(t *testing.T) {
		config := decodeFeeConfig(t, `{"source":{"fee_percent":"0.5","minimum_fee":"1.00","wire":{"fee_amount":"10.00","fee_percent":"1.0"}}}`)
		if config.Default == nil {
			t.Fatal("Default = nil, want the direct params")
		}
		assertAmount(t, "Default.FeePercent", config.Default.FeePercent, "0.5")
		assertAmount(t, "Default.MinimumFee", config.Default.MinimumFee, "1.00")
		assertRails(t, config, shared.PaymentRailWire)
		wire := config.Rails[shared.PaymentRailWire]
		assertAmount(t, "Rails[wire].FeeAmount", wire.FeeAmount, "10.00")
		assertAmount(t, "Rails[wire].FeePercent", wire.FeePercent, "1.0")
	})
	t.Run("spec response", func(t *testing.T) {
		// The fee_config object of the spec's us_fee_config_request_only
		// response example.
		config := decodeFeeConfig(t, `{
			"source": {
				"ach_push": {"fee_percent": "0.5", "minimum_fee": "1.00"},
				"fednow": {"fee_percent": "1.0", "minimum_fee": "1.00"},
				"wire": {"fee_amount": "10.00", "fee_percent": "1.0"}
			}
		}`)
		if config.Default != nil {
			t.Errorf("Default = %v, want nil", config.Default)
		}
		assertRails(t, config, shared.PaymentRailACHPush, shared.PaymentRailFedNow, shared.PaymentRailWire)
		assertAmount(t, "Rails[ach_push].MinimumFee", config.Rails[shared.PaymentRailACHPush].MinimumFee, "1.00")
		assertAmount(t, "Rails[fednow].FeePercent", config.Rails[shared.PaymentRailFedNow].FeePercent, "1.0")
		assertAmount(t, "Rails[wire].FeeAmount", config.Rails[shared.PaymentRailWire].FeeAmount, "10.00")
	})
}
