package externalaccounts

import "github.com/massigerardi/bridgexyz-sdk/shared"

// BreBParams creates a Colombian Bre-B account. It covers the spec schema
// CreateExternalAccountBreBInput; the SDK sends account_type "bre_b" and
// currency "cop". AccountOwnerName and Account are required. Bridge refuses
// the create with 403 missing_required_endorsements unless the customer has
// the cop endorsement, as the spec says, observed in sandbox on 2026-12-05
// (CD-49).
//
// BreBParams carries PII. Every fmt verb prints
// externalaccounts.BreBParams{[REDACTED]} and slog prints the same. Its JSON
// encoding is the request body and is not redacted.
type BreBParams struct {
	// AccountOwnerName is the name of the account holder.
	AccountOwnerName string `json:"account_owner_name"`
	// BankName is the optional name of the bank.
	BankName string `json:"bank_name,omitempty"`
	// Address is the optional address of the beneficiary.
	Address *shared.Address `json:"address,omitempty"`
	// OwnerDetails says who owns the account. It is optional.
	OwnerDetails
	// Account holds the Bre-B key.
	Account BreBAccountInput `json:"account"`
}

// BreBAccountInput is the account of a BreBParams. It covers the writable
// fields of the spec schema BreBBankAccount. Every fmt verb prints
// externalaccounts.BreBAccountInput{[REDACTED]}.
type BreBAccountInput struct {
	// BreBKey is the Bre-B key of the account. Bridge refuses virtual account
	// numbers.
	BreBKey string `json:"bre_b_key"`
}

// Validate returns a *shared.ValidationError for the first missing or
// malformed field, and nil otherwise. A nil p is refused as "params". It
// checks, in order, account_owner_name, the owner names the owner type
// requires and account.bre_b_key. Error messages never contain the value.
func (p *BreBParams) Validate() error {
	if p == nil {
		return &shared.ValidationError{Field: "params", Message: messageRequired}
	}
	return firstError(
		requireString("account_owner_name", p.AccountOwnerName),
		p.validate(false),
		requireString("account.bre_b_key", p.Account.BreBKey),
	)
}

// createBody returns the wire body with account_type "bre_b" and currency
// "cop", sharing p rather than copying or changing it.
func (p *BreBParams) createBody() any {
	return struct {
		AccountType AccountType     `json:"account_type"`
		Currency    shared.Currency `json:"currency"`
		*BreBParams
	}{AccountTypeBreB, shared.CurrencyCOP, p}
}
