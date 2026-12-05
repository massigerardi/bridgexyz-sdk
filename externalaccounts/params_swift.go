package externalaccounts

import (
	"unicode/utf8"

	"github.com/massigerardi/bridge-sdk/shared"
)

// messageLegalIdentifierLength is the validation message for a legal
// identifier of the wrong length.
const messageLegalIdentifierLength = "must be 4 to 35 characters"

// SWIFTParams creates a bank account anywhere in the world reached over SWIFT.
// It covers the spec schema CreateExternalAccountSwiftInput; the SDK sends
// account_type "swift" and currency "usd". AccountOwnerName,
// OwnerDetails.AccountOwnerType and Account are required. Bridge enables SWIFT
// per developer account: the sandbox refused every swift create with 400
// invalid_parameters on account_type, observed in sandbox on 2026-12-05
// (CD-70).
//
// SWIFTParams carries PII. Every fmt verb prints
// externalaccounts.SWIFTParams{[REDACTED]} and slog prints the same. Its JSON
// encoding is the request body and is not redacted.
type SWIFTParams struct {
	// AccountOwnerName is the name of the account holder.
	AccountOwnerName string `json:"account_owner_name"`
	// BankName is the optional name of the bank.
	BankName string `json:"bank_name,omitempty"`
	// Address is the address of the beneficiary. The spec marks it optional,
	// but Bridge refused a swift create without one with 400
	// invalid_parameters on address, observed in sandbox on 2026-12-05
	// (CD-48). Validate does not check it.
	Address *shared.Address `json:"address,omitempty"`
	// OwnerDetails says who owns the account. Its AccountOwnerType is
	// required.
	OwnerDetails
	// Account holds the account number, BIC and country.
	Account SWIFTAccountInput `json:"account"`
	// BeneficiaryDetails holds the optional facts about the beneficiary that
	// some destination countries require.
	BeneficiaryDetails *SWIFTBeneficiaryInput `json:"beneficiary_details,omitempty"`
}

// SWIFTAccountInput is the account of a SWIFTParams. It covers the writable
// fields of the spec schema SwiftBankAccount. Every fmt verb prints
// externalaccounts.SWIFTAccountInput{[REDACTED]}.
type SWIFTAccountInput struct {
	// AccountNumber is the beneficiary's IBAN or domestic account number.
	AccountNumber string `json:"account_number"`
	// BIC is the BIC (SWIFT code) of the beneficiary's bank.
	BIC string `json:"bic"`
	// Country is the ISO 3166-1 alpha-3 code of the account's country.
	Country string `json:"country"`
	// LocalBankCorrespondentAccountNumber is the optional account the
	// beneficiary's bank holds at its correspondent bank, where the
	// destination country requires it.
	LocalBankCorrespondentAccountNumber string `json:"local_bank_correspondent_account_number,omitempty"`
	// LocalBankCode is the optional local routing or branch code of the
	// beneficiary's bank, where the destination country requires it.
	LocalBankCode string `json:"local_bank_code,omitempty"`
	// CheckingOrSavings is the optional account kind, where the destination
	// country requires it.
	CheckingOrSavings CheckingOrSavings `json:"checking_or_savings,omitempty"`
}

// SWIFTBeneficiaryInput is the beneficiary_details of a SWIFTParams. It covers
// the writable fields of the spec schema SwiftBeneficiaryDetails. Every fmt
// verb prints externalaccounts.SWIFTBeneficiaryInput{[REDACTED]}.
type SWIFTBeneficiaryInput struct {
	// LegalIdentifier is the optional tax or registration number of the
	// beneficiary, 4 to 35 characters.
	LegalIdentifier string `json:"legal_identifier,omitempty"`
	// LegalEntityIdentifier is the optional 20-character ISO 17442 Legal
	// Entity Identifier of the beneficiary.
	LegalEntityIdentifier string `json:"legal_entity_identifier,omitempty"`
}

// Validate returns a *shared.ValidationError for the first missing or
// malformed field, and nil otherwise. A nil p is refused as "params". It
// checks, in order, account_owner_name, account_owner_type, the owner names
// the owner type requires, account.account_number, the format of account.bic,
// the alpha-3 account.country and, when set, the 4 to 35 characters of
// beneficiary_details.legal_identifier. Error messages never contain the
// value.
func (p *SWIFTParams) Validate() error {
	if p == nil {
		return &shared.ValidationError{Field: "params", Message: messageRequired}
	}
	err := firstError(
		requireString("account_owner_name", p.AccountOwnerName),
		p.validate(true),
		requireString("account.account_number", p.Account.AccountNumber),
		requireBIC("account.bic", p.Account.BIC),
		requireCountryCode("account.country", p.Account.Country),
	)
	if err != nil || p.BeneficiaryDetails == nil || p.BeneficiaryDetails.LegalIdentifier == "" {
		return err
	}
	if length := utf8.RuneCountInString(p.BeneficiaryDetails.LegalIdentifier); length < 4 || length > 35 {
		return &shared.ValidationError{Field: "beneficiary_details.legal_identifier", Message: messageLegalIdentifierLength}
	}
	return nil
}

// createBody returns the wire body with account_type "swift" and currency
// "usd", sharing p rather than copying or changing it.
func (p *SWIFTParams) createBody() any {
	return struct {
		AccountType AccountType     `json:"account_type"`
		Currency    shared.Currency `json:"currency"`
		*SWIFTParams
	}{AccountTypeSWIFT, shared.CurrencyUSD, p}
}
