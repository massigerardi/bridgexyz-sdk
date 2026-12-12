package staticmemos

import "github.com/massigerardi/bridgexyz-sdk/shared"

// StaticMemo is a Bridge static memo: bank deposit instructions with a memo
// that identifies the customer, and the crypto destination Bridge sends the
// deposits to. It covers the spec schema StaticMemoResponse.
//
// String, GoString, Format and LogValue show only ID, CustomerID, Status, the
// source and destination currencies and the payment rails, never the deposit
// message, the bank details, the destination address or memo, the bridge
// wallet id, the fee or the raw bytes. RawJSON returns the unredacted
// response; do not log it.
type StaticMemo struct {
	shared.Raw
	// ID is the id of the static memo.
	ID string `json:"id"`
	// CustomerID is the id of the customer that owns the memo. It is not in
	// the spec's StaticMemoResponse, but Bridge sent it on create, observed in
	// sandbox on 2026-12-06 (CD-72).
	CustomerID string `json:"customer_id"`
	// Status is the activation status of the memo. It is not in the spec's
	// StaticMemoResponse, but Bridge sent activated on create, observed in
	// sandbox on 2026-12-06 (CD-72).
	Status shared.VirtualAccountActivationStatus `json:"status"`
	// DeveloperFeePercent is the developer fee as a base 100 percentage, such
	// as "0.1". Bridge sets its own scale: a memo created without a fee
	// reported "0.0", observed in sandbox on 2026-12-06 (CD-72).
	DeveloperFeePercent *shared.Amount `json:"developer_fee_percent"`
	// CreatedAt is when the memo was created.
	CreatedAt shared.Timestamp `json:"created_at"`
	// SourceDepositInstructions says where the customer sends fiat deposits
	// and which message they must include.
	SourceDepositInstructions DepositInstructions `json:"source_deposit_instructions"`
	// Destination is where Bridge sends the funds. Bridge echoed currency,
	// payment_rail and address, observed in sandbox on 2026-12-06 (CD-72).
	Destination Destination `json:"destination"`
}

// DepositInstructions says where a customer sends fiat to a static memo. It
// covers the spec schema StaticMemoSourceDepositInstructions.
//
// Every fmt verb prints staticmemos.DepositInstructions{[REDACTED]} and slog
// prints the same, hiding the deposit message and the bank details.
type DepositInstructions struct {
	// Currency is the fiat currency of the deposits, such as usd.
	Currency shared.Currency `json:"currency"`
	// PaymentRails lists the rails the instructions accept, such as ach_push
	// and wire. Bridge sent ach_push, fednow and wire for usd, observed in
	// sandbox on 2026-12-06 (CD-72).
	PaymentRails []shared.PaymentRail `json:"payment_rails"`
	// DepositMessage is the message the customer must include in the wire
	// memo or ACH description, so Bridge can match the deposit to the memo.
	DepositMessage string `json:"deposit_message"`
	// BankName is the name of the receiving bank.
	BankName string `json:"bank_name"`
	// BankAddress is the address of the receiving bank.
	BankAddress string `json:"bank_address"`
	// BankRoutingNumber is the routing number of the receiving bank.
	BankRoutingNumber string `json:"bank_routing_number"`
	// BankAccountNumber is the account number to send to.
	BankAccountNumber string `json:"bank_account_number"`
	// BankBeneficiaryName is the beneficiary name of the account.
	BankBeneficiaryName string `json:"bank_beneficiary_name"`
	// BankBeneficiaryAddress is the beneficiary address of the account.
	BankBeneficiaryAddress string `json:"bank_beneficiary_address"`
}
