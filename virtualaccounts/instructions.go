package virtualaccounts

import (
	"bytes"
	"encoding/json"

	"github.com/massigerardi/bridgexyz-sdk/shared"
)

// PaymentRails lists the payment rails deposit instructions accept. The spec
// types payment_rails as a single string on the EUR and GBP variants and as
// an array elsewhere. An array arrived on every currency tried, observed in
// sandbox on 2026-11-09 (CD-4). PaymentRails decodes both forms, and null,
// into a list.
type PaymentRails []shared.PaymentRail

// UnmarshalJSON decodes a JSON array of rails, a single rail string as a
// one-element list, or null as nil.
func (r *PaymentRails) UnmarshalJSON(data []byte) error {
	trimmed := bytes.TrimSpace(data)
	if len(trimmed) > 0 && trimmed[0] == '"' {
		var rail shared.PaymentRail
		if err := json.Unmarshal(trimmed, &rail); err != nil {
			return err
		}
		*r = PaymentRails{rail}
		return nil
	}
	var rails []shared.PaymentRail
	if err := json.Unmarshal(trimmed, &rails); err != nil {
		return err
	}
	*r = rails
	return nil
}

// DepositInstructions says where a customer sends fiat to a virtual account.
// It is one union of the six variants of the spec schema
// VirtualAccountSourceDepositInstructions (US, EU, MX, BR, GB and CO): switch
// on Currency and read that variant's fields. Fields of the other variants
// stay empty.
//
// Every fmt verb prints virtualaccounts.DepositInstructions{[REDACTED]} and
// slog prints the same.
type DepositInstructions struct {
	// Currency is the fiat currency of the deposits, and selects the
	// variant: usd, eur, mxn, brl, gbp or cop.
	Currency shared.Currency `json:"currency"`
	// PaymentRails lists the rails the instructions accept (CD-4).
	PaymentRails PaymentRails `json:"payment_rails"`
	// PaymentRail is the single rail Bridge still sends on US instructions.
	//
	// Deprecated: Bridge deprecated payment_rail; read PaymentRails instead.
	PaymentRail shared.PaymentRail `json:"payment_rail"`
	// BankName is the name of the receiving bank.
	BankName string `json:"bank_name"`
	// BankAddress is the address of the receiving bank.
	BankAddress string `json:"bank_address"`
	// BankBeneficiaryName is the beneficiary name to send to (US, EU, GB).
	BankBeneficiaryName string `json:"bank_beneficiary_name"`
	// BankBeneficiaryAddress is the beneficiary address (US, EU, GB).
	BankBeneficiaryAddress string `json:"bank_beneficiary_address"`
	// BankAccountNumber is the US account number.
	BankAccountNumber string `json:"bank_account_number"`
	// BankRoutingNumber is the US routing number.
	BankRoutingNumber string `json:"bank_routing_number"`
	// IBAN is the EU IBAN.
	IBAN string `json:"iban"`
	// BIC is the EU BIC.
	BIC string `json:"bic"`
	// AccountHolderName is the account holder name (EU, MX, BR, GB, CO).
	AccountHolderName string `json:"account_holder_name"`
	// CLABE is the MX CLABE.
	CLABE string `json:"clabe"`
	// BRCode is the BR code a BRL deposit is sent to.
	BRCode string `json:"br_code"`
	// AccountNumber is the GB account number.
	AccountNumber string `json:"account_number"`
	// SortCode is the GB sort code.
	SortCode string `json:"sort_code"`
	// BreBKey is the CO Bre-B key.
	BreBKey string `json:"bre_b_key"`
}
