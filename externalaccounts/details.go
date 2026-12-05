package externalaccounts

// The per-type detail objects of an ExternalAccount response. Bridge marks
// every full number (account number, IBAN, CLABE, Pix key, BR code, Bre-B
// key, legal identifier, document number) write-only, and the SDK never
// decodes one into a typed field: the details hold only last digits, masked
// previews and routing data. RawJSON is Bridge's unredacted body; do not log
// it.

// USAccount is the detail of a US account, from the spec schema
// UsBankAccount. It never prints its fields.
type USAccount struct {
	// Last4 is the last 4 digits of the account number.
	Last4 string `json:"last_4"`
	// RoutingNumber is the bank's ABA routing number.
	RoutingNumber string `json:"routing_number"`
	// CheckingOrSavings is whether the account is a checking or a savings
	// account.
	CheckingOrSavings CheckingOrSavings `json:"checking_or_savings"`
}

// IBANAccount is the detail of an IBAN account, from the spec schema
// IbanBankAccount. It never prints its fields.
type IBANAccount struct {
	// Last4 is the last 4 characters of the IBAN.
	Last4 string `json:"last_4"`
	// BIC is the Bank Identifier Code of the beneficiary bank.
	BIC string `json:"bic"`
	// Country is the ISO 3166-1 alpha-3 country of the account.
	Country string `json:"country"`
}

// SWIFTAccount is the detail of a SWIFT account, from the spec schema
// SwiftBankAccount. It never prints its fields.
type SWIFTAccount struct {
	// Last4 is the last 4 characters of the account number.
	Last4 string `json:"last_4"`
	// BIC is the Bank Identifier Code of the beneficiary bank.
	BIC string `json:"bic"`
	// Country is the ISO 3166-1 alpha-3 country of the account.
	Country string `json:"country"`
	// LocalBankCode is the beneficiary bank's local routing or branch code.
	LocalBankCode string `json:"local_bank_code"`
	// CheckingOrSavings is whether the account is a checking or a savings
	// account.
	CheckingOrSavings CheckingOrSavings `json:"checking_or_savings"`
}

// SWIFTBeneficiary is the beneficiary detail of a SWIFT account, from the
// spec schema SwiftBeneficiaryDetails. It never prints its fields.
type SWIFTBeneficiary struct {
	// LegalIdentifierLast4 is the last 4 characters of the beneficiary's tax
	// or registration number.
	LegalIdentifierLast4 string `json:"legal_identifier_last_4"`
	// LegalEntityIdentifier is the beneficiary's ISO 17442 Legal Entity
	// Identifier.
	LegalEntityIdentifier string `json:"legal_entity_identifier"`
}

// CLABEAccount is the detail of a CLABE account, from the spec schema
// ClabeBankAccount. It never prints its fields.
type CLABEAccount struct {
	// Last4 is the last 4 digits of the CLABE.
	Last4 string `json:"last_4"`
}

// PixKeyAccount is the detail of a Pix account created from a Pix key, from
// the spec schema PixKeyBankAccount. It never prints its fields.
type PixKeyAccount struct {
	// AccountPreview is a masked preview of the Pix key.
	AccountPreview string `json:"account_preview"`
	// DocumentNumberLast4 is the last 4 digits of the owner's CPF or CNPJ,
	// when Bridge has it.
	DocumentNumberLast4 string `json:"document_number_last4"`
}

// BRCodeAccount is the detail of a Pix account created from a BR code, from
// the spec schema BrCodeBankAccount. It never prints its fields.
type BRCodeAccount struct {
	// AccountPreview is a masked preview of the BR code.
	AccountPreview string `json:"account_preview"`
	// DocumentNumberLast4 is the last 4 digits of the owner's CPF or CNPJ,
	// when Bridge has it.
	DocumentNumberLast4 string `json:"document_number_last4"`
}

// GBAccount is the detail of a UK account, from the spec schema
// GbBankAccount. It never prints its fields.
type GBAccount struct {
	// Last4 is the last 4 digits of the account number.
	Last4 string `json:"last_4"`
	// SortCode is the sort code, without hyphens.
	SortCode string `json:"sort_code"`
}

// BreBAccount is the detail of a Bre-B account, from the spec schema
// BreBBankAccount. It never prints its fields.
type BreBAccount struct {
	// Last4 is the last 4 characters of the Bre-B key.
	Last4 string `json:"last_4"`
}

// COBankTransferAccount is the detail of a Colombian bank transfer account,
// the inline account object of the spec schema ExternalAccountCoBankTransfer.
// It never prints its fields.
type COBankTransferAccount struct {
	// Last4 is the last 4 digits of the account number.
	Last4 string `json:"last_4"`
	// RoutingNumber is the bank's routing number.
	RoutingNumber string `json:"routing_number"`
}
