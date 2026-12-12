package externalaccounts

import "github.com/massigerardi/bridgexyz-sdk/shared"

// GBParams creates a UK bank account reached over Faster Payments. It covers
// the spec schema CreateExternalAccountFPSInput; the SDK sends account_type
// "gb" and currency "gbp". AccountOwnerName and Account are required. Bridge
// refuses the create with 403 missing_required_endorsements unless the
// customer has the faster_payments endorsement, and with 400
// invalid_parameters when OwnerDetails.AccountOwnerType is missing, though the
// spec marks it optional; both observed in sandbox on 2026-12-05 (CD-49).
// Validate does not require AccountOwnerType here.
//
// GBParams carries PII. Every fmt verb prints
// externalaccounts.GBParams{[REDACTED]} and slog prints the same. Its JSON
// encoding is the request body and is not redacted.
type GBParams struct {
	// AccountOwnerName is the name of the account holder.
	AccountOwnerName string `json:"account_owner_name"`
	// BankName is the optional name of the bank.
	BankName string `json:"bank_name,omitempty"`
	// Address is the optional address of the beneficiary.
	Address *shared.Address `json:"address,omitempty"`
	// OwnerDetails says who owns the account. Bridge requires its
	// AccountOwnerType (CD-49).
	OwnerDetails
	// Account holds the account number and sort code.
	Account GBAccountInput `json:"account"`
}

// GBAccountInput is the account of a GBParams. It covers the writable fields
// of the spec schema GbBankAccount. Every fmt verb prints
// externalaccounts.GBAccountInput{[REDACTED]}.
type GBAccountInput struct {
	// AccountNumber is the 8-character account number.
	AccountNumber string `json:"account_number"`
	// SortCode is the 6-character sort code, without hyphens.
	SortCode string `json:"sort_code"`
}

// Validate returns a *shared.ValidationError for the first missing or
// malformed field, and nil otherwise. A nil p is refused as "params". It
// checks, in order, account_owner_name, the owner names the owner type
// requires, the 8 characters of account.account_number and the 6 characters
// of account.sort_code. Error messages never contain the value.
func (p *GBParams) Validate() error {
	if p == nil {
		return &shared.ValidationError{Field: "params", Message: messageRequired}
	}
	return firstError(
		requireString("account_owner_name", p.AccountOwnerName),
		p.validate(false),
		requireLength("account.account_number", p.Account.AccountNumber, 8),
		requireLength("account.sort_code", p.Account.SortCode, 6),
	)
}

// createBody returns the wire body with account_type "gb" and currency "gbp",
// sharing p rather than copying or changing it.
func (p *GBParams) createBody() any {
	return struct {
		AccountType AccountType     `json:"account_type"`
		Currency    shared.Currency `json:"currency"`
		*GBParams
	}{AccountTypeGB, shared.CurrencyGBP, p}
}
