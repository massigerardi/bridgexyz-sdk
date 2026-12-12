package virtualaccounts_test

import (
	"encoding/json"
	"slices"
	"testing"

	"github.com/massigerardi/bridgexyz-sdk/shared"
	"github.com/massigerardi/bridgexyz-sdk/virtualaccounts"
)

func TestPaymentRailsForms(t *testing.T) {
	cases := []struct {
		name string
		json string
		want virtualaccounts.PaymentRails
	}{
		{name: "array", json: `{"payment_rails":["sepa"]}`, want: virtualaccounts.PaymentRails{shared.PaymentRailSEPA}},
		{name: "string", json: `{"payment_rails":"sepa"}`, want: virtualaccounts.PaymentRails{shared.PaymentRailSEPA}},
		{name: "null", json: `{"payment_rails":null}`, want: nil},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			decoded := struct {
				PaymentRails virtualaccounts.PaymentRails `json:"payment_rails"`
			}{PaymentRails: virtualaccounts.PaymentRails{shared.PaymentRailWire}}
			if err := json.Unmarshal([]byte(testCase.json), &decoded); err != nil {
				t.Fatalf("decode: %v", err)
			}
			if !slices.Equal(decoded.PaymentRails, testCase.want) || (testCase.want == nil) != (decoded.PaymentRails == nil) {
				t.Errorf("PaymentRails = %#v, want %#v", []shared.PaymentRail(decoded.PaymentRails), []shared.PaymentRail(testCase.want))
			}
		})
	}
}

func TestDecodeInstructionVariants(t *testing.T) {
	cases := []struct {
		fixture  string
		currency shared.Currency
		fields   func(virtualaccounts.DepositInstructions) []string
	}{
		{fixture: "sandbox/virtualaccounts/create_usd.json", currency: shared.CurrencyUSD,
			fields: func(i virtualaccounts.DepositInstructions) []string {
				return []string{i.BankAccountNumber, i.BankRoutingNumber}
			}},
		{fixture: "sandbox/virtualaccounts/create_eur.json", currency: shared.CurrencyEUR,
			fields: func(i virtualaccounts.DepositInstructions) []string { return []string{i.IBAN, i.BIC} }},
		{fixture: "spec/virtualaccounts/create_mx.json", currency: shared.CurrencyMXN,
			fields: func(i virtualaccounts.DepositInstructions) []string { return []string{i.CLABE} }},
		{fixture: "spec/virtualaccounts/create_gb.json", currency: shared.CurrencyGBP,
			fields: func(i virtualaccounts.DepositInstructions) []string { return []string{i.AccountNumber, i.SortCode} }},
		{fixture: "spec/virtualaccounts/create_co.json", currency: shared.CurrencyCOP,
			fields: func(i virtualaccounts.DepositInstructions) []string { return []string{i.BreBKey} }},
		{fixture: "spec/virtualaccounts/create_br.json", currency: shared.CurrencyBRL,
			fields: func(i virtualaccounts.DepositInstructions) []string { return []string{i.BRCode} }},
	}
	for _, testCase := range cases {
		t.Run(string(testCase.currency), func(t *testing.T) {
			service, _ := newService(t, createRoutes(testCase.fixture))

			account, err := service.Create(t.Context(), "cus_1", walletParams(), "key-variant")
			if err != nil {
				t.Fatalf("Create: %v", err)
			}
			instructions := account.SourceDepositInstructions
			if instructions.Currency != testCase.currency {
				t.Errorf("Currency = %q, want %q", instructions.Currency, testCase.currency)
			}
			if len(instructions.PaymentRails) == 0 {
				t.Error("PaymentRails is empty, want the fixture's rails")
			}
			for index, value := range testCase.fields(instructions) {
				if value == "" {
					t.Errorf("variant field %d is empty, want the fixture's value", index)
				}
			}
		})
	}
}
