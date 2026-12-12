package externalaccounts

import "github.com/massigerardi/bridgexyz-sdk/shared"

// IBANParams creates an account identified by its IBAN, used for SEPA. It
// covers the spec schema CreateExternalAccountIbanInput; the SDK sends
// account_type "iban" and currency "eur". AccountOwnerName,
// OwnerDetails.AccountOwnerType and IBAN are required.
//
// IBANParams carries PII. Every fmt verb prints
// externalaccounts.IBANParams{[REDACTED]} and slog prints the same. Its JSON
// encoding is the request body and is not redacted.
type IBANParams struct {
	// AccountOwnerName is the name of the account holder.
	AccountOwnerName string `json:"account_owner_name"`
	// BankName is the optional name of the bank.
	BankName string `json:"bank_name,omitempty"`
	// Address is the optional address of the beneficiary.
	Address *shared.Address `json:"address,omitempty"`
	// OwnerDetails says who owns the account. Its AccountOwnerType is
	// required.
	OwnerDetails
	// IBAN holds the IBAN, BIC and country.
	IBAN IBANInput `json:"iban"`
}

// IBANInput is the iban of an IBANParams. It covers the writable fields of the
// spec schema IbanBankAccount. Every fmt verb prints
// externalaccounts.IBANInput{[REDACTED]}.
type IBANInput struct {
	// AccountNumber is the IBAN.
	AccountNumber string `json:"account_number"`
	// BIC is the optional BIC (SWIFT code) of the bank. Bridge says it may
	// improve payment success rates.
	BIC string `json:"bic,omitempty"`
	// Country is the ISO 3166-1 alpha-3 code of the account's country.
	Country string `json:"country"`
}

// Validate returns a *shared.ValidationError for the first missing or
// malformed field, and nil otherwise. A nil p is refused as "params". It
// checks, in order, account_owner_name, account_owner_type, the owner names
// the owner type requires, iban.account_number, the alpha-3 iban.country and,
// when set, the format of iban.bic. Error messages never contain the value.
func (p *IBANParams) Validate() error {
	if p == nil {
		return &shared.ValidationError{Field: "params", Message: messageRequired}
	}
	err := firstError(
		requireString("account_owner_name", p.AccountOwnerName),
		p.validate(true),
		requireString("iban.account_number", p.IBAN.AccountNumber),
		requireCountryCode("iban.country", p.IBAN.Country),
	)
	if err != nil || p.IBAN.BIC == "" {
		return err
	}
	return requireBIC("iban.bic", p.IBAN.BIC)
}

// createBody returns the wire body with account_type "iban" and currency
// "eur", sharing p rather than copying or changing it.
func (p *IBANParams) createBody() any {
	return struct {
		AccountType AccountType     `json:"account_type"`
		Currency    shared.Currency `json:"currency"`
		*IBANParams
	}{AccountTypeIBAN, shared.CurrencyEUR, p}
}
