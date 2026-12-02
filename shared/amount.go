// Package shared holds the value types, errors and enums every Bridge service
// package uses. It imports no other package of this module.
package shared

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/shopspring/decimal"
)

// maxAmountExponent bounds the decimal exponent magnitude an Amount accepts on
// decode, independently of the decimal package's own decode limit.
const maxAmountExponent = 10000

// Amount is a decimal money value. It wraps shopspring/decimal so amounts
// never pass through float64.
//
// Amount encodes as a JSON string that keeps the caller's scale ("1.50" stays
// "1.50") and ignores the decimal package's global settings (CD-18). It
// decodes a JSON string or a JSON number holding a decimal, and JSON null
// decodes to zero. An empty string is a decode error, and so is a value whose
// exponent magnitude exceeds 10000.
//
// Optional amounts are *Amount with omitempty, never omitzero: the promoted
// IsZero would drop a genuine zero amount. Compare amounts with Equal, never
// with == or reflect.DeepEqual.
type Amount struct{ decimal.Decimal }

// MarshalJSON encodes the amount as a JSON string with its own scale and
// without scientific notation.
func (a Amount) MarshalJSON() ([]byte, error) {
	return json.Marshal(a.StringFixed(max(0, -a.Exponent())))
}

// UnmarshalJSON decodes a JSON string holding a decimal, a JSON number, or
// null (zero). Errors never echo the input.
func (a *Amount) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		*a = Amount{}
		return nil
	}
	text := string(data)
	if bytes.HasPrefix(data, []byte(`"`)) {
		// The decoder's error is dropped because its text can quote the input.
		if err := json.Unmarshal(data, &text); err != nil {
			return errors.New("bridge: invalid amount: malformed JSON string")
		}
	}
	if text == "" {
		return errors.New("bridge: invalid amount: empty string")
	}
	value, err := decimal.NewFromString(text)
	if err != nil {
		// decimal's error text quotes the input, so it is not wrapped.
		return errors.New("bridge: invalid amount: not a decimal")
	}
	if exponent := value.Exponent(); exponent > maxAmountExponent || exponent < -maxAmountExponent {
		return fmt.Errorf("bridge: invalid amount: exponent exceeds %d", maxAmountExponent)
	}
	a.Decimal = value
	return nil
}
