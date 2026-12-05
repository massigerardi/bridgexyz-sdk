package externalaccounts

// AccountType is the kind of an external account, such as "iban". It is an
// open set: unknown values decode unchanged and are never normalized, and
// IsKnown reports whether the SDK names the value. Values come from the
// account_type of the spec schema ExternalAccount's variants.
type AccountType string

// External account types the SDK names.
const (
	// AccountTypeUS is a US bank account reached over ACH or wire.
	AccountTypeUS AccountType = "us"
	// AccountTypeIBAN is an account identified by its IBAN.
	AccountTypeIBAN AccountType = "iban"
	// AccountTypeSWIFT is an account reached over SWIFT.
	AccountTypeSWIFT AccountType = "swift"
	// AccountTypeCLABE is a Mexican CLABE account reached over SPEI.
	AccountTypeCLABE AccountType = "clabe"
	// AccountTypePix is a Brazilian Pix account, by Pix key or BR code.
	AccountTypePix AccountType = "pix"
	// AccountTypeGB is a UK account reached over Faster Payments.
	AccountTypeGB AccountType = "gb"
	// AccountTypeBreB is a Colombian Bre-B account.
	AccountTypeBreB AccountType = "bre_b"
	// AccountTypeCOBankTransfer is a Colombian bank account reached by CO
	// bank transfer.
	AccountTypeCOBankTransfer AccountType = "co_bank_transfer"
)

// IsKnown reports whether t is one of the AccountType constants.
func (t AccountType) IsKnown() bool {
	switch t {
	case AccountTypeUS, AccountTypeIBAN, AccountTypeSWIFT, AccountTypeCLABE,
		AccountTypePix, AccountTypeGB, AccountTypeBreB, AccountTypeCOBankTransfer:
		return true
	default:
		return false
	}
}

// OwnerType is whether an individual or a business owns an external account.
// It is an open set: unknown values decode unchanged and are never
// normalized, and IsKnown reports whether the SDK names the value. Values
// come from the spec schema BankAccountOwnerType.
type OwnerType string

// Owner types the SDK names.
const (
	// OwnerTypeIndividual is an account owned by a person.
	OwnerTypeIndividual OwnerType = "individual"
	// OwnerTypeBusiness is an account owned by a business.
	OwnerTypeBusiness OwnerType = "business"
)

// IsKnown reports whether t is one of the OwnerType constants.
func (t OwnerType) IsKnown() bool {
	switch t {
	case OwnerTypeIndividual, OwnerTypeBusiness:
		return true
	default:
		return false
	}
}

// DeactivationReason is why an external account was deactivated, such as
// "deleted_by_developer". It is an open set: unknown values decode unchanged
// and are never normalized, and IsKnown reports whether the SDK names the
// value. Values come from the spec schema ExternalAccountDeactivationReason.
type DeactivationReason string

// Deactivation reasons the SDK names.
const (
	// DeactivationReasonPlaidItemError is a broken Plaid link.
	DeactivationReasonPlaidItemError DeactivationReason = "plaid_item_error"
	// DeactivationReasonDeactivatedDueToBounceback is a payment returned by
	// the bank.
	DeactivationReasonDeactivatedDueToBounceback DeactivationReason = "deactivated_due_to_bounceback"
	// DeactivationReasonDeletedByDeveloper is a delete by the developer.
	DeactivationReasonDeletedByDeveloper DeactivationReason = "deleted_by_developer"
	// DeactivationReasonRequestedByDeveloper is a deactivation the developer
	// requested.
	DeactivationReasonRequestedByDeveloper DeactivationReason = "requested_by_developer"
	// DeactivationReasonInvalidAccountNumber is an account number the bank
	// does not know.
	DeactivationReasonInvalidAccountNumber DeactivationReason = "invalid_account_number"
	// DeactivationReasonInvalidBankValidation is a failed bank validation.
	DeactivationReasonInvalidBankValidation DeactivationReason = "invalid_bank_validation"
	// DeactivationReasonRejectedByBankProvider is a rejection by the bank
	// provider.
	DeactivationReasonRejectedByBankProvider DeactivationReason = "rejected_by_bank_provider"
)

// IsKnown reports whether r is one of the DeactivationReason constants.
func (r DeactivationReason) IsKnown() bool {
	switch r {
	case DeactivationReasonPlaidItemError, DeactivationReasonDeactivatedDueToBounceback,
		DeactivationReasonDeletedByDeveloper, DeactivationReasonRequestedByDeveloper,
		DeactivationReasonInvalidAccountNumber, DeactivationReasonInvalidBankValidation,
		DeactivationReasonRejectedByBankProvider:
		return true
	default:
		return false
	}
}

// CheckingOrSavings is whether a US or SWIFT account is a checking or a
// savings account. It is an open set: unknown values are sent unchanged, and
// IsKnown reports whether the SDK names the value. Values come from the spec
// schema CheckingOrSavingsType.
type CheckingOrSavings string

// Account kinds the SDK names.
const (
	// CheckingOrSavingsChecking is a checking account, Bridge's default for
	// US accounts.
	CheckingOrSavingsChecking CheckingOrSavings = "checking"
	// CheckingOrSavingsSavings is a savings account.
	CheckingOrSavingsSavings CheckingOrSavings = "savings"
)

// IsKnown reports whether c is one of the CheckingOrSavings constants.
func (c CheckingOrSavings) IsKnown() bool {
	switch c {
	case CheckingOrSavingsChecking, CheckingOrSavingsSavings:
		return true
	default:
		return false
	}
}

// COAccountType is the kind of a Colombian bank account, such as "savings".
// It is an open set: unknown values are sent unchanged, and IsKnown reports
// whether the SDK names the value. Values come from account_type of the spec
// schema CoBankTransferBankAccount.
type COAccountType string

// Colombian bank account kinds the SDK names.
const (
	// COAccountTypeChecking is a checking account.
	COAccountTypeChecking COAccountType = "checking"
	// COAccountTypeSavings is a savings account.
	COAccountTypeSavings COAccountType = "savings"
	// COAccountTypeElectronicDeposit is an electronic deposit account.
	COAccountTypeElectronicDeposit COAccountType = "electronic_deposit"
)

// IsKnown reports whether t is one of the COAccountType constants.
func (t COAccountType) IsKnown() bool {
	switch t {
	case COAccountTypeChecking, COAccountTypeSavings, COAccountTypeElectronicDeposit:
		return true
	default:
		return false
	}
}
