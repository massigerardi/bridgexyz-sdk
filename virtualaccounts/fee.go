package virtualaccounts

import (
	"bytes"
	"encoding/json"
	"maps"
	"slices"

	"github.com/shopspring/decimal"

	"github.com/massigerardi/bridgexyz-sdk/shared"
)

// keyDefault is the fee_config source key of the catch-all fee.
const keyDefault = "default"

// maximumDeveloperFeePercent is the exclusive upper bound of
// developer_fee_percent.
var maximumDeveloperFeePercent = decimal.NewFromInt(100)

// feeParamKeys are the FeeParams keys that may sit directly under a
// fee_config source as a shorthand for its default.
var feeParamKeys = []string{"fee_percent", "fee_amount", "minimum_fee", "maximum_fee"}

// FeeParams is one developer fee. It covers the spec schema
// FeeConfigFeeParams. Every fmt verb prints virtualaccounts.FeeParams{[REDACTED]}
// and slog prints the same.
type FeeParams struct {
	// FeePercent is the fee as a base 100 percentage, such as "0.5".
	FeePercent *shared.Amount `json:"fee_percent,omitempty"`
	// FeeAmount is a flat fee amount, such as "10.00".
	FeeAmount *shared.Amount `json:"fee_amount,omitempty"`
	// MinimumFee is the lowest fee charged.
	MinimumFee *shared.Amount `json:"minimum_fee,omitempty"`
	// MaximumFee is the highest fee charged.
	MaximumFee *shared.Amount `json:"maximum_fee,omitempty"`
}

// isEmpty reports whether p sets no field.
func (p FeeParams) isEmpty() bool {
	return p.FeePercent == nil && p.FeeAmount == nil && p.MinimumFee == nil && p.MaximumFee == nil
}

// FeeConfig is the developer fee configuration of a virtual account, by
// payment rail. It covers the spec schemas FeeConfigRequest and
// FeeConfigResponse. It is available by request only: Bridge enables it per
// developer account. An RTP deposit uses the rtp rail's fee if there is one,
// else the fednow rail's.
//
// Every fmt verb prints virtualaccounts.FeeConfig{[REDACTED]} and slog prints
// the same.
type FeeConfig struct {
	// Default is the fee for every rail without its own entry.
	Default *FeeParams
	// Rails holds the fee of each rail with its own entry, such as ach_push
	// or wire.
	Rails map[shared.PaymentRail]FeeParams
}

// MarshalJSON encodes c as {"source":{"default":{...},"<rail>":{...}}}, the
// explicit default form Bridge renders in responses. It omits default when
// Default is nil and writes the rails in sorted order, so the bytes are
// stable.
func (c FeeConfig) MarshalJSON() ([]byte, error) {
	var buffer bytes.Buffer
	buffer.WriteString(`{"source":{`)
	separator := ""
	writeEntry := func(key string, params FeeParams) error {
		encodedKey, err := json.Marshal(key)
		if err != nil {
			return err
		}
		encodedParams, err := json.Marshal(params)
		if err != nil {
			return err
		}
		buffer.WriteString(separator)
		buffer.Write(encodedKey)
		buffer.WriteByte(':')
		buffer.Write(encodedParams)
		separator = ","
		return nil
	}
	if c.Default != nil {
		if err := writeEntry(keyDefault, *c.Default); err != nil {
			return nil, err
		}
	}
	for _, rail := range slices.Sorted(maps.Keys(c.Rails)) {
		if err := writeEntry(string(rail), c.Rails[rail]); err != nil {
			return nil, err
		}
	}
	buffer.WriteString("}}")
	return buffer.Bytes(), nil
}

// UnmarshalJSON decodes every form the spec gives for source: fee params
// directly under source and a default key both go to Default, and every
// other key goes to Rails. So the direct, keyed and mixed default plus rail
// forms all decode.
func (c *FeeConfig) UnmarshalJSON(data []byte) error {
	var envelope struct {
		Source json.RawMessage `json:"source"`
	}
	if err := json.Unmarshal(data, &envelope); err != nil {
		return err
	}
	var entries map[string]json.RawMessage
	if len(envelope.Source) > 0 {
		if err := json.Unmarshal(envelope.Source, &entries); err != nil {
			return err
		}
	}
	var decoded FeeConfig
	hasDirectParams := false
	for key, value := range entries {
		if slices.Contains(feeParamKeys, key) {
			hasDirectParams = true
			continue
		}
		var params FeeParams
		if err := json.Unmarshal(value, &params); err != nil {
			return err
		}
		if key == keyDefault {
			decoded.Default = &params
			continue
		}
		if decoded.Rails == nil {
			decoded.Rails = map[shared.PaymentRail]FeeParams{}
		}
		decoded.Rails[shared.PaymentRail(key)] = params
	}
	if hasDirectParams {
		if decoded.Default == nil {
			decoded.Default = &FeeParams{}
		}
		// FeeParams ignores the default and rail keys, so only the direct
		// params are read here.
		if err := json.Unmarshal(envelope.Source, decoded.Default); err != nil {
			return err
		}
	}
	*c = decoded
	return nil
}

// Validate returns a *shared.ValidationError with Field "fee_config" when c
// sets neither Default nor any rail, or when Default or a rail sets no fee
// field, and nil otherwise. It checks structure only and leaves the fee
// values to Bridge.
func (c FeeConfig) Validate() error {
	if c.Default == nil && len(c.Rails) == 0 {
		return &shared.ValidationError{Field: "fee_config", Message: "must set a default or at least one rail"}
	}
	if c.Default != nil && c.Default.isEmpty() {
		return &shared.ValidationError{Field: "fee_config", Message: "default must set at least one fee"}
	}
	for _, params := range c.Rails {
		if params.isEmpty() {
			return &shared.ValidationError{Field: "fee_config", Message: "each rail must set at least one fee"}
		}
	}
	return nil
}

// validateFees returns a *shared.ValidationError for the first problem with
// the developer fee fields of a create or update body, and nil otherwise. It
// refuses, in order, a developerFeePercent below 0 or at least 100, a
// feeConfig set together with developerFeePercent, and a feeConfig that fails
// FeeConfig.Validate.
func validateFees(developerFeePercent *shared.Amount, feeConfig *FeeConfig) error {
	if fee := developerFeePercent; fee != nil && (fee.IsNegative() || fee.GreaterThanOrEqual(maximumDeveloperFeePercent)) {
		return &shared.ValidationError{Field: "developer_fee_percent", Message: "must be at least 0 and below 100"}
	}
	if feeConfig == nil {
		return nil
	}
	if developerFeePercent != nil {
		return &shared.ValidationError{Field: "fee_config", Message: "cannot be combined with developer_fee_percent"}
	}
	return feeConfig.Validate()
}
