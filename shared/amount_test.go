package shared

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/shopspring/decimal"
)

func TestAmountMarshal(t *testing.T) {
	amountAssertEncodings(t)
}

func TestAmountGlobalImmunity(t *testing.T) {
	withoutQuotes := &decimal.MarshalJSONWithoutQuotes //nolint:forbidigo // proves Amount ignores the decimal global (CD-18)
	previous := *withoutQuotes
	t.Cleanup(func() { *withoutQuotes = previous })
	*withoutQuotes = true
	if bare, err := json.Marshal(decimal.RequireFromString("1.5")); err != nil || string(bare) != `1.5` {
		t.Fatalf("bare decimal.Decimal = %s, %v; want 1.5 unquoted, so the global took effect", bare, err)
	}
	amountAssertEncodings(t)
}

// amountAssertEncodings checks that each decimal input encodes byte for byte
// as its expected JSON string.
func amountAssertEncodings(t *testing.T) {
	t.Helper()
	encodings := []struct {
		input string
		want  string
	}{
		{input: "1.50", want: `"1.50"`},
		{input: "-0.10", want: `"-0.10"`},
		{input: "1e3", want: `"1000"`},
		{input: "0", want: `"0"`},
		{input: "20.100251", want: `"20.100251"`},
		{input: "0.000000000000000001", want: `"0.000000000000000001"`},
	}
	for _, test := range encodings {
		amount := Amount{decimal.RequireFromString(test.input)}
		got, err := json.Marshal(amount)
		if err != nil {
			t.Fatalf("Marshal(%s): %v", test.input, err)
		}
		if string(got) != test.want {
			t.Errorf("Marshal(%s) = %s, want %s", test.input, got, test.want)
		}
	}
}

func TestAmountUnmarshal(t *testing.T) {
	valid := []struct {
		input string
		want  string
	}{
		{input: `"20.00025"`, want: "20.00025"},
		{input: `20.00025`, want: "20.00025"},
		{input: `"1e10000"`, want: "1e10000"},
	}
	for _, test := range valid {
		var amount Amount
		if err := json.Unmarshal([]byte(test.input), &amount); err != nil {
			t.Fatalf("Unmarshal(%s): %v", test.input, err)
		}
		if want := decimal.RequireFromString(test.want); !amount.Equal(want) {
			t.Errorf("Unmarshal(%s) = %s, want %s", test.input, amount.String(), want.String())
		}
	}

	amount := Amount{decimal.RequireFromString("5")}
	if err := json.Unmarshal([]byte(`null`), &amount); err != nil {
		t.Fatalf("Unmarshal(null): %v", err)
	}
	if !amount.IsZero() {
		t.Errorf("Unmarshal(null) = %s, want zero", amount.String())
	}

	for _, input := range []string{`""`, `"abc"`, `"1e10001"`} {
		var amount Amount
		err := json.Unmarshal([]byte(input), &amount)
		if err == nil {
			t.Fatalf("Unmarshal(%s) succeeded, want an error", input)
		}
		if strings.Contains(err.Error(), "abc") {
			t.Errorf("Unmarshal(%s) error echoes the input", input)
		}
	}
}

func TestAmountOptional(t *testing.T) {
	type optional struct {
		A *Amount `json:"a,omitempty"`
	}
	tests := []struct {
		name  string
		value optional
		want  string
	}{
		{name: "nil", value: optional{}, want: `{}`},
		{name: "zero", value: optional{A: new(Amount{})}, want: `{"a":"0"}`},
	}
	for _, test := range tests {
		got, err := json.Marshal(test.value)
		if err != nil {
			t.Fatalf("%s: Marshal: %v", test.name, err)
		}
		if string(got) != test.want {
			t.Errorf("%s: Marshal = %s, want %s", test.name, got, test.want)
		}
	}
}
