package externalaccounts

import "github.com/massigerardi/bridgexyz-sdk/shared"

// USParams creates a US bank account reached over ACH or wire. It covers the
// spec schema CreateExternalAccountUsInput; the SDK sends account_type "us"
// and currency "usd". AccountOwnerName, Address and Account are required.
//
// The spec also accepts top-level account_number and routing_number, which it
// deprecates in favour of Account. USParams leaves them out, so the numbers go
// only in Account (D-03).
//
// USParams carries PII. Every fmt verb prints
// externalaccounts.USParams{[REDACTED]} and slog prints the same. Its JSON
// encoding is the request body and is not redacted.
type USParams struct {
	// AccountOwnerName is the name of the account holder.
	AccountOwnerName string `json:"account_owner_name"`
	// BankName is the optional name of the bank, such as "Chase". Bridge
	// requires it when it cannot name the bank from the routing number:
	// observed in sandbox on 2026-12-05 for routing number 021000021, refused
	// with 400 invalid_parameters on bank_name (CD-48).
	BankName string `json:"bank_name,omitempty"`
	// Address is the beneficiary's address. It is required: Bridge refuses a
	// US account without one. Street line 1, city and country are checked.
	Address *shared.Address `json:"address"`
	// OwnerDetails says who owns the account. It is optional.
	OwnerDetails
	// Account holds the account and routing numbers.
	Account USAccountInput `json:"account"`
}

// USAccountInput is the account of a USParams. It covers the writable fields
// of the spec schema UsBankAccount. Every fmt verb prints
// externalaccounts.USAccountInput{[REDACTED]}.
type USAccountInput struct {
	// AccountNumber is the bank account number.
	AccountNumber string `json:"account_number"`
	// RoutingNumber is the 9-character bank routing number.
	RoutingNumber string `json:"routing_number"`
	// CheckingOrSavings is the optional account kind. Bridge treats a US
	// account as checking by default.
	CheckingOrSavings CheckingOrSavings `json:"checking_or_savings,omitempty"`
}

// Validate returns a *shared.ValidationError for the first missing or
// malformed field, and nil otherwise. A nil p is refused as "params". It
// checks, in order, account_owner_name, the owner names the owner type
// requires, address and its street_line_1, city and alpha-3 country, then
// account.account_number and the 9-character account.routing_number. Error
// messages never contain the value.
func (p *USParams) Validate() error {
	if p == nil {
		return &shared.ValidationError{Field: "params", Message: messageRequired}
	}
	return firstError(
		requireString("account_owner_name", p.AccountOwnerName),
		p.validate(false),
		validateUSAddress(p.Address),
		requireString("account.account_number", p.Account.AccountNumber),
		requireLength("account.routing_number", p.Account.RoutingNumber, 9),
	)
}

// validateUSAddress refuses a missing address, then a blank street line 1 or
// city, then a country that is not an alpha-3 code.
func validateUSAddress(address *shared.Address) error {
	if address == nil {
		return &shared.ValidationError{Field: "address", Message: messageRequired}
	}
	return firstError(
		requireString("address.street_line_1", address.StreetLine1),
		requireString("address.city", address.City),
		requireCountryCode("address.country", address.Country),
	)
}

// createBody returns the wire body with account_type "us" and currency "usd",
// sharing p rather than copying or changing it.
func (p *USParams) createBody() any {
	return struct {
		AccountType AccountType     `json:"account_type"`
		Currency    shared.Currency `json:"currency"`
		*USParams
	}{AccountTypeUS, shared.CurrencyUSD, p}
}
