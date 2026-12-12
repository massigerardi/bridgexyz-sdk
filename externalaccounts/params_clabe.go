package externalaccounts

import "github.com/massigerardi/bridgexyz-sdk/shared"

// CLABEParams creates a Mexican CLABE account reached over SPEI. It covers the
// spec schema CreateExternalAccountClabeInput; the SDK sends account_type
// "clabe" and currency "mxn". AccountOwnerName and CLABE are required. Bridge
// refuses the create with 403 missing_required_endorsements unless the
// customer has the spei endorsement, observed in sandbox on 2026-12-05
// (CD-49).
//
// CLABEParams carries PII. Every fmt verb prints
// externalaccounts.CLABEParams{[REDACTED]} and slog prints the same. Its JSON
// encoding is the request body and is not redacted.
type CLABEParams struct {
	// AccountOwnerName is the name of the account holder.
	AccountOwnerName string `json:"account_owner_name"`
	// BankName is the optional name of the bank.
	BankName string `json:"bank_name,omitempty"`
	// Address is the optional address of the beneficiary.
	Address *shared.Address `json:"address,omitempty"`
	// OwnerDetails says who owns the account. It is optional.
	OwnerDetails
	// CLABE holds the CLABE number.
	CLABE CLABEInput `json:"clabe"`
}

// CLABEInput is the clabe of a CLABEParams. It covers the writable fields of
// the spec schema ClabeBankAccount. Every fmt verb prints
// externalaccounts.CLABEInput{[REDACTED]}.
type CLABEInput struct {
	// AccountNumber is the 18-character CLABE number.
	AccountNumber string `json:"account_number"`
}

// Validate returns a *shared.ValidationError for the first missing or
// malformed field, and nil otherwise. A nil p is refused as "params". It
// checks, in order, account_owner_name, the owner names the owner type
// requires and the 18 characters of clabe.account_number. Error messages
// never contain the value.
func (p *CLABEParams) Validate() error {
	if p == nil {
		return &shared.ValidationError{Field: "params", Message: messageRequired}
	}
	return firstError(
		requireString("account_owner_name", p.AccountOwnerName),
		p.validate(false),
		requireLength("clabe.account_number", p.CLABE.AccountNumber, 18),
	)
}

// createBody returns the wire body with account_type "clabe" and currency
// "mxn", sharing p rather than copying or changing it.
func (p *CLABEParams) createBody() any {
	return struct {
		AccountType AccountType     `json:"account_type"`
		Currency    shared.Currency `json:"currency"`
		*CLABEParams
	}{AccountTypeCLABE, shared.CurrencyMXN, p}
}
