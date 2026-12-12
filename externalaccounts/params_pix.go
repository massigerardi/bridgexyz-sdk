package externalaccounts

import "github.com/massigerardi/bridgexyz-sdk/shared"

// PixKeyParams creates a Brazilian Pix account from a Pix key. It covers the
// spec schema CreateExternalAccountPixKeyInput; the SDK sends account_type
// "pix" and currency "brl". AccountOwnerName and PixKey are required. Bridge
// refuses the create with 403 missing_required_endorsements unless the
// customer has the pix_offramp endorsement, observed in sandbox on 2026-12-05
// (CD-49).
//
// PixKeyParams carries PII. Every fmt verb prints
// externalaccounts.PixKeyParams{[REDACTED]} and slog prints the same. Its
// JSON encoding is the request body and is not redacted.
type PixKeyParams struct {
	// AccountOwnerName is the name of the account holder.
	AccountOwnerName string `json:"account_owner_name"`
	// BankName is the optional name of the bank.
	BankName string `json:"bank_name,omitempty"`
	// Address is the optional address of the beneficiary.
	Address *shared.Address `json:"address,omitempty"`
	// OwnerDetails says who owns the account. It is optional.
	OwnerDetails
	// PixKey holds the Pix key.
	PixKey PixKeyInput `json:"pix_key"`
}

// PixKeyInput is the pix_key of a PixKeyParams. It covers the writable fields
// of the spec schema PixKeyBankAccount. Every fmt verb prints
// externalaccounts.PixKeyInput{[REDACTED]}.
type PixKeyInput struct {
	// PixKey is the Pix key: a random key, CPF, CNPJ, phone number or email
	// address. Bridge checks its format.
	PixKey string `json:"pix_key"`
	// DocumentNumber is the optional CPF or CNPJ behind the key, digits only.
	DocumentNumber string `json:"document_number,omitempty"`
}

// Validate returns a *shared.ValidationError for the first missing or
// malformed field, and nil otherwise. A nil p is refused as "params". It
// checks, in order, account_owner_name, the owner names the owner type
// requires, pix_key.pix_key and, when set, that pix_key.document_number holds
// only digits. Error messages never contain the value.
func (p *PixKeyParams) Validate() error {
	if p == nil {
		return &shared.ValidationError{Field: "params", Message: messageRequired}
	}
	return firstError(
		requireString("account_owner_name", p.AccountOwnerName),
		p.validate(false),
		requireString("pix_key.pix_key", p.PixKey.PixKey),
		optionalDigits("pix_key.document_number", p.PixKey.DocumentNumber),
	)
}

// createBody returns the wire body with account_type "pix" and currency
// "brl", sharing p rather than copying or changing it.
func (p *PixKeyParams) createBody() any {
	return struct {
		AccountType AccountType     `json:"account_type"`
		Currency    shared.Currency `json:"currency"`
		*PixKeyParams
	}{AccountTypePix, shared.CurrencyBRL, p}
}

// PixBRCodeParams creates a Brazilian Pix account from a BR code (Pix copia e
// cola). It covers the spec schema CreateExternalAccountBrCodeInput; the SDK
// sends account_type "pix" and currency "brl". AccountOwnerName and BRCode
// are required. Like PixKeyParams it needs the pix_offramp endorsement, and
// Bridge refuses a BR code with a fixed transaction amount, such as the spec's
// own example, with 400 invalid_parameters on br_code, observed in sandbox on
// 2026-12-05 (CD-49).
//
// PixBRCodeParams carries PII. Every fmt verb prints
// externalaccounts.PixBRCodeParams{[REDACTED]} and slog prints the same. Its
// JSON encoding is the request body and is not redacted.
type PixBRCodeParams struct {
	// AccountOwnerName is the name of the account holder.
	AccountOwnerName string `json:"account_owner_name"`
	// BankName is the optional name of the bank.
	BankName string `json:"bank_name,omitempty"`
	// Address is the optional address of the beneficiary.
	Address *shared.Address `json:"address,omitempty"`
	// OwnerDetails says who owns the account. It is optional.
	OwnerDetails
	// BRCode holds the BR code.
	BRCode BRCodeInput `json:"br_code"`
}

// BRCodeInput is the br_code of a PixBRCodeParams. It covers the writable
// fields of the spec schema BrCodeBankAccount. Every fmt verb prints
// externalaccounts.BRCodeInput{[REDACTED]}.
type BRCodeInput struct {
	// BRCode is the Pix copia e cola code.
	BRCode string `json:"br_code"`
	// DocumentNumber is the optional CPF or CNPJ behind the code, digits only.
	DocumentNumber string `json:"document_number,omitempty"`
}

// Validate returns a *shared.ValidationError for the first missing or
// malformed field, and nil otherwise. A nil p is refused as "params". It
// checks, in order, account_owner_name, the owner names the owner type
// requires, br_code.br_code and, when set, that br_code.document_number holds
// only digits. Error messages never contain the value.
func (p *PixBRCodeParams) Validate() error {
	if p == nil {
		return &shared.ValidationError{Field: "params", Message: messageRequired}
	}
	return firstError(
		requireString("account_owner_name", p.AccountOwnerName),
		p.validate(false),
		requireString("br_code.br_code", p.BRCode.BRCode),
		optionalDigits("br_code.document_number", p.BRCode.DocumentNumber),
	)
}

// createBody returns the wire body with account_type "pix" and currency
// "brl", sharing p rather than copying or changing it.
func (p *PixBRCodeParams) createBody() any {
	return struct {
		AccountType AccountType     `json:"account_type"`
		Currency    shared.Currency `json:"currency"`
		*PixBRCodeParams
	}{AccountTypePix, shared.CurrencyBRL, p}
}
