package virtualaccounts

import "github.com/massigerardi/bridgexyz-sdk/shared"

// VirtualAccount is a Bridge virtual account: bank deposit instructions for a
// customer, and the crypto destination Bridge sends the deposits to. It covers
// the spec schema VirtualAccountResponse.
//
// String, GoString, Format and LogValue show only ID, CustomerID, Status, the
// source and destination currencies and the payment rails, never the deposit
// instructions, the destination address or memo, the fees or the raw bytes.
// RawJSON returns the unredacted response; do not log it.
type VirtualAccount struct {
	shared.Raw
	// ID is the id of the virtual account.
	ID string `json:"id"`
	// Status is the activation status of the account.
	Status shared.VirtualAccountActivationStatus `json:"status"`
	// DeveloperFeePercent is the developer fee as a base 100 percentage, such
	// as "0.1". Bridge sets its own scale: an account created without a fee
	// reported "0.0", observed in sandbox on 2026-12-05 (CD-62).
	DeveloperFeePercent *shared.Amount `json:"developer_fee_percent"`
	// FeeConfig is the per-rail developer fee configuration. Bridge returns
	// it only to developers with the feature enabled.
	FeeConfig *FeeConfig `json:"fee_config"`
	// CustomerID is the id of the customer that owns the account.
	CustomerID string `json:"customer_id"`
	// CreatedAt is when the account was created.
	CreatedAt shared.Timestamp `json:"created_at"`
	// SourceDepositInstructions says where the customer sends fiat deposits.
	SourceDepositInstructions DepositInstructions `json:"source_deposit_instructions"`
	// Destination is where Bridge sends the funds. Bridge echoes the
	// address, not bridge_wallet_id (CD-62).
	Destination Destination `json:"destination"`
}
