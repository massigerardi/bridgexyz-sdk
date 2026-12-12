package externalaccounts

import (
	"encoding/json"

	"github.com/massigerardi/bridgexyz-sdk/shared"
)

// ExternalAccount is a customer's bank account outside Bridge. It covers the
// fields every type of the spec schema ExternalAccountResponse shares, plus
// one detail pointer chosen by AccountType: US for "us", IBAN for "iban",
// SWIFT (and BeneficiaryDetails when Bridge sends it) for "swift", CLABE for
// "clabe", PixKey or BRCode for "pix", GB for "gb", BreB for "bre_b" and
// COBankTransfer for "co_bank_transfer". The others stay nil, and an unknown
// AccountType keeps the shared fields with every detail nil (CD-50). No field
// holds a full account number: Bridge returns only the last digits.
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
	// the detail object's last_4. When Bridge omits it, the SDK copies the
	// Last4 of the US, IBAN, SWIFT, CLABE, GB, BreB or COBankTransfer
	// detail. It stays empty for Pix accounts, which have no last 4 digits.
	Last4 string `json:"last_4"`
	// BeneficiaryAddressValid reports whether Bridge accepted the address of
	// a US account. It is nil when Bridge does not send it.
	BeneficiaryAddressValid *bool `json:"beneficiary_address_valid"`
	// CreatedAt is when the account was created.
	CreatedAt shared.Timestamp `json:"created_at"`
	// UpdatedAt is when the account was last updated.
	UpdatedAt shared.Timestamp `json:"updated_at"`
	// AccountVerification is the state of the account name check. It is set
	// once a check has started, through Verify or, for clabe, pix and bre_b
	// accounts, by Bridge itself at create (CD-1). It is never printed.
	AccountVerification *AccountVerification `json:"account_verification,omitempty"`
	// US is the detail of a "us" account.
	US *USAccount `json:"-"`
	// IBAN is the detail of an "iban" account.
	IBAN *IBANAccount `json:"iban,omitempty"`
	// SWIFT is the detail of a "swift" account.
	SWIFT *SWIFTAccount `json:"-"`
	// BeneficiaryDetails is the beneficiary detail of a "swift" account.
	BeneficiaryDetails *SWIFTBeneficiary `json:"beneficiary_details,omitempty"`
	// CLABE is the detail of a "clabe" account.
	CLABE *CLABEAccount `json:"clabe,omitempty"`
	// PixKey is the detail of a "pix" account created from a Pix key.
	PixKey *PixKeyAccount `json:"pix_key,omitempty"`
	// BRCode is the detail of a "pix" account created from a BR code.
	BRCode *BRCodeAccount `json:"br_code,omitempty"`
	// GB is the detail of a "gb" account.
	GB *GBAccount `json:"-"`
	// BreB is the detail of a "bre_b" account.
	BreB *BreBAccount `json:"-"`
	// COBankTransfer is the detail of a "co_bank_transfer" account.
	COBankTransfer *COBankTransferAccount `json:"-"`
}

// UnmarshalJSON decodes an external account. Bridge sends the detail of the
// us, swift, gb, bre_b and co_bank_transfer types under the same "account"
// key, so it is decoded into the pointer AccountType chooses and ignored for
// any other type. A null account leaves every pointer nil. Last4 falls back
// to the detail's last 4 digits.
func (a *ExternalAccount) UnmarshalJSON(data []byte) error {
	type plain ExternalAccount
	var wire struct {
		plain
		Account json.RawMessage `json:"account"`
	}
	if err := json.Unmarshal(data, &wire); err != nil {
		return err
	}
	*a = ExternalAccount(wire.plain)
	if err := a.decodeAccount(wire.Account); err != nil {
		return err
	}
	if a.Last4 == "" {
		a.Last4 = a.detailLast4()
	}
	return nil
}

// decodeAccount decodes the "account" object account into the detail pointer
// that AccountType chooses. It ignores an absent or null account and every
// type whose detail has its own key.
func (a *ExternalAccount) decodeAccount(account json.RawMessage) error {
	if len(account) == 0 || string(account) == "null" {
		return nil
	}
	var target any
	switch a.AccountType {
	case AccountTypeUS:
		a.US = new(USAccount)
		target = a.US
	case AccountTypeSWIFT:
		a.SWIFT = new(SWIFTAccount)
		target = a.SWIFT
	case AccountTypeGB:
		a.GB = new(GBAccount)
		target = a.GB
	case AccountTypeBreB:
		a.BreB = new(BreBAccount)
		target = a.BreB
	case AccountTypeCOBankTransfer:
		a.COBankTransfer = new(COBankTransferAccount)
		target = a.COBankTransfer
	default:
		return nil
	}
	return json.Unmarshal(account, target)
}

// detailLast4 returns the Last4 of the detail that is set, or "" when none
// with last 4 digits is. Pix details have only a masked preview.
func (a *ExternalAccount) detailLast4() string {
	switch {
	case a.US != nil:
		return a.US.Last4
	case a.IBAN != nil:
		return a.IBAN.Last4
	case a.SWIFT != nil:
		return a.SWIFT.Last4
	case a.CLABE != nil:
		return a.CLABE.Last4
	case a.GB != nil:
		return a.GB.Last4
	case a.BreB != nil:
		return a.BreB.Last4
	case a.COBankTransfer != nil:
		return a.COBankTransfer.Last4
	}
	return ""
}
