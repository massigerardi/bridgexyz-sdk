package externalaccounts

import "github.com/massigerardi/bridgexyz-sdk/shared"

// COBankTransferParams creates a Colombian bank account reached by CO bank
// transfer. It covers the spec schema
// CreateExternalAccountCoBankTransferInput; the SDK sends account_type
// "co_bank_transfer" and currency "cop". AccountOwnerName and every field of
// Account are required. Bridge refuses the create with 403
// missing_required_endorsements unless the customer has the cop endorsement,
// as the spec says, observed in sandbox on 2026-12-05 (CD-49).
//
// COBankTransferParams carries PII. Every fmt verb prints
// externalaccounts.COBankTransferParams{[REDACTED]} and slog prints the same.
// Its JSON encoding is the request body and is not redacted.
type COBankTransferParams struct {
	// AccountOwnerName is the name of the account holder.
	AccountOwnerName string `json:"account_owner_name"`
	// BankName is the optional name of the bank.
	BankName string `json:"bank_name,omitempty"`
	// Address is the optional address of the beneficiary.
	Address *shared.Address `json:"address,omitempty"`
	// OwnerDetails says who owns the account. It is optional.
	OwnerDetails
	// Account holds the bank account and the holder's document and phone.
	Account COBankTransferAccountInput `json:"account"`
}

// COBankTransferAccountInput is the account of a COBankTransferParams. It
// covers the writable fields of the spec schema CoBankTransferBankAccount.
// Every fmt verb prints externalaccounts.COBankTransferAccountInput{[REDACTED]}.
type COBankTransferAccountInput struct {
	// AccountNumber is the bank account number.
	AccountNumber string `json:"account_number"`
	// BankCode is the code of the holder's bank, such as "1007". Validate
	// checks only that it is set.
	BankCode ColombianBankCode `json:"bank_code"`
	// AccountType is the bank account kind, such as "savings". It is not the
	// external account type, which the SDK writes itself.
	AccountType COAccountType `json:"account_type"`
	// DocumentType is the kind of the holder's identity document, such as
	// "cc".
	DocumentType shared.CoBankTransferDocumentType `json:"document_type"`
	// DocumentNumber is the number of the holder's identity document.
	DocumentNumber string `json:"document_number"`
	// PhoneNumber is the holder's phone number in E.164 format, such as
	// "+573001234567".
	PhoneNumber string `json:"phone_number"`
}

// Validate returns a *shared.ValidationError for the first missing field, and
// nil otherwise. A nil p is refused as "params". It checks, in order,
// account_owner_name, the owner names the owner type requires, then that
// account.account_number, account.bank_code, account.account_type,
// account.document_type, account.document_number and account.phone_number
// are set. Bridge checks their values. Error messages never contain the
// value.
func (p *COBankTransferParams) Validate() error {
	if p == nil {
		return &shared.ValidationError{Field: "params", Message: messageRequired}
	}
	return firstError(
		requireString("account_owner_name", p.AccountOwnerName),
		p.validate(false),
		requireString("account.account_number", p.Account.AccountNumber),
		requireString("account.bank_code", string(p.Account.BankCode)),
		requireString("account.account_type", string(p.Account.AccountType)),
		requireString("account.document_type", string(p.Account.DocumentType)),
		requireString("account.document_number", p.Account.DocumentNumber),
		requireString("account.phone_number", p.Account.PhoneNumber),
	)
}

// createBody returns the wire body with account_type "co_bank_transfer" and
// currency "cop", sharing p rather than copying or changing it.
func (p *COBankTransferParams) createBody() any {
	return struct {
		AccountType AccountType     `json:"account_type"`
		Currency    shared.Currency `json:"currency"`
		*COBankTransferParams
	}{AccountTypeCOBankTransfer, shared.CurrencyCOP, p}
}
