package transfers

import "github.com/massigerardi/bridgexyz-sdk/shared"

// DepositInstructions says where a customer sends the funds that start a
// transfer. It is one union of the two variants of the spec schema
// DepositInstructions, FiatDepositInstructions and
// CryptoDepositInstructions: switch on PaymentRail, where a chain means
// crypto instructions and a bank rail means fiat instructions, and read that
// variant's fields. Fields of the other variant stay empty.
//
// Every fmt verb prints transfers.DepositInstructions{[REDACTED]} and slog
// prints the same.
type DepositInstructions struct {
	// PaymentRail is the rail or chain Bridge expects the funds on, and
	// selects the variant.
	PaymentRail shared.PaymentRail `json:"payment_rail"`
	// Amount is the amount to deposit, nil on a flexible amount transfer.
	Amount *shared.Amount `json:"amount"`
	// Currency is the source currency.
	Currency shared.Currency `json:"currency"`

	// DepositMessage is the message the customer must include in the wire
	// memo, ACH description or SEPA reference (fiat).
	DepositMessage string `json:"deposit_message"`
	// BankName is the name of the receiving bank (fiat).
	BankName string `json:"bank_name"`
	// BankAddress is the address of the receiving bank (fiat).
	BankAddress string `json:"bank_address"`
	// BankRoutingNumber is the routing number of the receiving bank (fiat).
	BankRoutingNumber string `json:"bank_routing_number"`
	// BankAccountNumber is the receiving account number (fiat).
	BankAccountNumber string `json:"bank_account_number"`
	// BankBeneficiaryName is the beneficiary of the receiving account (fiat).
	BankBeneficiaryName string `json:"bank_beneficiary_name"`
	// BankBeneficiaryAddress is the beneficiary's address (fiat).
	BankBeneficiaryAddress string `json:"bank_beneficiary_address"`
	// IntermediaryBankName is the intermediary correspondent bank (USD
	// SWIFT).
	IntermediaryBankName string `json:"intermediary_bank_name"`
	// IntermediaryBankBIC is the intermediary bank's BIC (USD SWIFT).
	IntermediaryBankBIC string `json:"intermediary_bank_bic"`
	// IntermediaryBankRoutingNumber is the intermediary bank's ABA routing
	// number (USD SWIFT).
	IntermediaryBankRoutingNumber string `json:"intermediary_bank_routing_number"`
	// IBAN is the IBAN to send to (SEPA, SWIFT).
	IBAN string `json:"iban"`
	// BIC is the BIC to send to (SEPA, SWIFT).
	BIC string `json:"bic"`
	// AccountNumber is the account number to send to (Faster Payments).
	AccountNumber string `json:"account_number"`
	// SortCode is the sort code to send to (Faster Payments).
	SortCode string `json:"sort_code"`
	// CLABE is the CLABE to send to (SPEI).
	CLABE string `json:"clabe"`
	// BRCode is the BR Code to send to (Pix).
	BRCode string `json:"br_code"`
	// QRCode is a base64-encoded PNG of the Pix QR code (Pix).
	QRCode string `json:"qr_code"`
	// AccountHolderName is the name of the receiving account holder (SEPA,
	// SWIFT, SPEI, Pix, Bre-B, co_bank_transfer).
	AccountHolderName string `json:"account_holder_name"`
	// BreBKey is the Bre-B key to send to (Bre-B).
	BreBKey string `json:"bre_b_key"`
	// StartURL is the URL that starts the bank transfer (co_bank_transfer).
	StartURL string `json:"start_url"`
	// RedirectURL is where the customer returns after the bank transfer
	// (co_bank_transfer).
	RedirectURL string `json:"redirect_url"`
	// ExpiresAt is when the payment session expires (co_bank_transfer).
	ExpiresAt shared.Timestamp `json:"expires_at"`

	// ToAddress is the address the customer sends funds to (crypto).
	ToAddress string `json:"to_address"`
	// FromAddress is the address the customer must send from, empty when any
	// address may be used (crypto).
	FromAddress string `json:"from_address"`
	// BlockchainMemo is the memo the customer must include on chain
	// (crypto, memo chains such as Stellar and Tron).
	BlockchainMemo string `json:"blockchain_memo"`
	// MemolessToAddress is an address that encodes the memo, so the customer
	// can send without one (crypto, Stellar).
	MemolessToAddress string `json:"memoless_to_address"`
}
