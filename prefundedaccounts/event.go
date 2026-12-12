package prefundedaccounts

import "github.com/massigerardi/bridgexyz-sdk/shared"

// Event is one entry of a prefunded account's funding history: a funding or
// a refunded transfer. It covers the spec schema PrefundedAccountHistory.
//
// String, GoString, Format and LogValue show only ID, Type, Currency and
// CreatedAt, never the amount, available balance, name, deposit id,
// withdrawal id or raw bytes. RawJSON returns the unredacted element; do not
// log it.
type Event struct {
	shared.Raw
	// ID is the id of the event, the cursor of ListHistory.
	ID string `json:"id"`
	// Type is the kind of event.
	Type EventType `json:"type"`
	// Amount is the amount of the transaction, decoded exactly as Bridge
	// sends it. It is never printed.
	Amount shared.Amount `json:"amount"`
	// AvailableBalance is the amount available for spending after the
	// event. It is never printed.
	AvailableBalance shared.Amount `json:"available_balance"`
	// Currency is the fiat currency of the account.
	Currency shared.Currency `json:"currency"`
	// Name is the serialized name of the account, which identifies the
	// counterparty. It is never printed.
	Name string `json:"name"`
	// DepositID is the id of the transfer that created the event, "" when
	// Bridge omits it. It is exclusive with WithdrawalID. It is never
	// printed.
	DepositID string `json:"deposit_id"`
	// WithdrawalID is the id of the transfer that created the event, ""
	// when Bridge omits it. It is exclusive with DepositID. It is never
	// printed.
	WithdrawalID string `json:"withdrawal_id"`
	// CreatedAt is when the event happened.
	CreatedAt shared.Timestamp `json:"created_at"`
}
