package externalaccounts

import "github.com/massigerardi/bridge-sdk/shared"

// ExternalAccount is a customer's bank account outside Bridge. It covers the
// fields every type of the spec schema ExternalAccountResponse shares. The
// per-type detail objects (account, iban, clabe, pix_key, br_code) come with
// EXT-02; until then read them from RawJSON. No field holds a full account
// number: Bridge returns only the last digits.
//
// An ExternalAccount carries PII. String, GoString, Format and LogValue show
// only ID, CustomerID, AccountType, Currency, Active, DeactivationReason and
// Last4, never the owner names, bank name, address or raw bytes. RawJSON
// returns the full, unredacted response; do not log it.
type ExternalAccount struct {
	shared.Raw
	// ID is the id of the external account.
	ID string `json:"id"`
	// CustomerID is the id of the customer the account belongs to.
	CustomerID string `json:"customer_id"`
	// AccountType is the kind of account, such as "iban".
	AccountType AccountType `json:"account_type"`
	// Currency is the currency of the account, such as "eur".
	Currency shared.Currency `json:"currency"`
	// Active reports whether the account can be used.
	Active bool `json:"active"`
	// DeactivationReason is why an inactive account was deactivated.
	DeactivationReason DeactivationReason `json:"deactivation_reason"`
	// DeactivationDetails adds detail to DeactivationReason. It is never
	// printed.
	DeactivationDetails string `json:"deactivation_details"`
	// AccountOwnerName is the name of the account holder. It is never
	// printed.
	AccountOwnerName string `json:"account_owner_name"`
	// AccountOwnerType is whether an individual or a business owns the
	// account.
	AccountOwnerType OwnerType `json:"account_owner_type"`
	// FirstName is the first name of an individual owner. It is never
	// printed.
	FirstName string `json:"first_name"`
	// LastName is the last name of an individual owner. It is never printed.
	LastName string `json:"last_name"`
	// BusinessName is the name of a business owner. It is never printed.
	BusinessName string `json:"business_name"`
	// AccountOwnerCountry is the owner's ISO 3166-1 alpha-3 country of
	// residence, set by Bridge. It is never printed.
	AccountOwnerCountry string `json:"account_owner_country"`
	// BankName is the name of the bank. It is never printed.
	BankName string `json:"bank_name"`
	// Address is the beneficiary's address. It is never printed.
	Address *shared.Address `json:"address"`
	// Last4 is the last 4 digits of the account number. Bridge sends it at the
	// top level for US accounts only, and deprecates it there in favour of
	// the detail object's last_4.
	Last4 string `json:"last_4"`
	// BeneficiaryAddressValid reports whether Bridge accepted the address of
	// a US account. It is nil when Bridge does not send it.
	BeneficiaryAddressValid *bool `json:"beneficiary_address_valid"`
	// CreatedAt is when the account was created.
	CreatedAt shared.Timestamp `json:"created_at"`
	// UpdatedAt is when the account was last updated.
	UpdatedAt shared.Timestamp `json:"updated_at"`
}
