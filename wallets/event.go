package wallets

import "github.com/massigerardi/bridgexyz-sdk/shared"

// EventType is the kind of a wallet history event. It is an open enum:
// values the SDK does not name decode without error and report IsKnown
// false. Values come from the spec schema BridgeWalletEventResponse.
type EventType string

// Event types the SDK names.
const (
	// EventTypeDeposit is a deposit routed to the wallet, such as a
	// liquidation address drain or a transfer.
	EventTypeDeposit EventType = "deposit"
	// EventTypeDirectDeposit is a deposit sent straight to the wallet's
	// address, with no payment route.
	EventTypeDirectDeposit EventType = "direct_deposit"
	// EventTypeWithdrawal is a withdrawal from the wallet.
	EventTypeWithdrawal EventType = "withdrawal"
	// EventTypeReturn is funds returned to the wallet.
	EventTypeReturn EventType = "return"
	// EventTypeUndeliverable is funds that could not be delivered.
	EventTypeUndeliverable EventType = "undeliverable"
	// EventTypeCardSpend is a card purchase funded by the wallet.
	EventTypeCardSpend EventType = "card_spend"
	// EventTypeCardRefund is a card refund credited to the wallet.
	EventTypeCardRefund EventType = "card_refund"
)

// IsKnown reports whether t is one of the EventType constants, matched
// exactly.
func (t EventType) IsKnown() bool {
	switch t {
	case EventTypeDeposit, EventTypeDirectDeposit, EventTypeWithdrawal, EventTypeReturn,
		EventTypeUndeliverable, EventTypeCardSpend, EventTypeCardRefund:
		return true
	}
	return false
}

// PaymentRouteType is the kind of payment route that moved a wallet history
// event's funds. It is an open enum: values the SDK does not name decode
// without error and report IsKnown false.
//
// The spec's payment_route.type enum lists transfer, liquidation_address,
// virtual_account and card_spend, while the spec's own examples use drain,
// static_memo_event and virtual_account_event. The SDK names the union of
// both (CD-60).
type PaymentRouteType string

// Payment route types the SDK names.
const (
	// PaymentRouteTypeTransfer is a transfer.
	PaymentRouteTypeTransfer PaymentRouteType = "transfer"
	// PaymentRouteTypeLiquidationAddress is a liquidation address.
	PaymentRouteTypeLiquidationAddress PaymentRouteType = "liquidation_address"
	// PaymentRouteTypeVirtualAccount is a virtual account.
	PaymentRouteTypeVirtualAccount PaymentRouteType = "virtual_account"
	// PaymentRouteTypeCardSpend is a card purchase.
	PaymentRouteTypeCardSpend PaymentRouteType = "card_spend"
	// PaymentRouteTypeDrain is a liquidation address drain. It appears in
	// the spec's examples only (CD-60).
	PaymentRouteTypeDrain PaymentRouteType = "drain"
	// PaymentRouteTypeStaticMemoEvent is a static memo event. It appears in
	// the spec's examples only (CD-60).
	PaymentRouteTypeStaticMemoEvent PaymentRouteType = "static_memo_event"
	// PaymentRouteTypeVirtualAccountEvent is a virtual account event. It
	// appears in the spec's examples only (CD-60).
	PaymentRouteTypeVirtualAccountEvent PaymentRouteType = "virtual_account_event"
)

// IsKnown reports whether t is one of the PaymentRouteType constants,
// matched exactly.
func (t PaymentRouteType) IsKnown() bool {
	switch t {
	case PaymentRouteTypeTransfer, PaymentRouteTypeLiquidationAddress, PaymentRouteTypeVirtualAccount,
		PaymentRouteTypeCardSpend, PaymentRouteTypeDrain, PaymentRouteTypeStaticMemoEvent,
		PaymentRouteTypeVirtualAccountEvent:
		return true
	}
	return false
}

// Event is one entry of a wallet's history: a deposit, withdrawal, return
// or card movement. It covers the spec schema BridgeWalletEventResponse.
//
// String, GoString, Format and LogValue show only ID, Type, Currency and
// CreatedAt, never the amounts, source, destination, payment route or raw
// bytes (D-07). RawJSON returns the unredacted element; do not log it.
type Event struct {
	shared.Raw
	// ID is the id of the event, the cursor of ListHistory.
	ID string `json:"id"`
	// BridgeWalletID is the id of the wallet the event belongs to.
	BridgeWalletID string `json:"bridge_wallet_id"`
	// Amount is the amount the event moved, such as "7.25". It is never
	// printed.
	Amount shared.Amount `json:"amount"`
	// AvailableBalance is the wallet's available balance after the event.
	// It is never printed.
	AvailableBalance shared.Amount `json:"available_balance"`
	// Currency is the currency of the event.
	Currency shared.Currency `json:"currency"`
	// Type is the kind of event.
	Type EventType `json:"type"`
	// Source is where the funds came from. It is never printed.
	Source EventSource `json:"source"`
	// Destination is where the funds went. It is never printed.
	Destination EventDestination `json:"destination"`
	// PaymentRoute is the route that moved the funds. It is nil when Bridge
	// omits it or sends null, as on a direct deposit. It is never printed.
	PaymentRoute *PaymentRoute `json:"payment_route"`
	// CreatedAt is when the event happened.
	CreatedAt shared.Timestamp `json:"created_at"`
}

// EventSource is where a wallet history event's funds came from. Every fmt
// verb and slog print wallets.EventSource{[REDACTED]}.
type EventSource struct {
	// Currency is the source currency.
	Currency shared.Currency `json:"currency"`
	// PaymentRail is the rail the funds came on.
	PaymentRail shared.PaymentRail `json:"payment_rail"`
	// FromAddress is the sending blockchain address. Bridge omits it for
	// fiat sources, which decodes to "".
	FromAddress string `json:"from_address"`
}

// EventDestination is where a wallet history event's funds went. Every fmt
// verb and slog print wallets.EventDestination{[REDACTED]}.
type EventDestination struct {
	// Currency is the destination currency.
	Currency shared.Currency `json:"currency"`
	// PaymentRail is the rail the funds went on.
	PaymentRail shared.PaymentRail `json:"payment_rail"`
	// TxHash is the blockchain transaction hash. Bridge omits it when there
	// is none, which decodes to "".
	TxHash string `json:"tx_hash"`
	// FromAddress is the sending blockchain address, when Bridge sends one.
	FromAddress string `json:"from_address"`
}

// PaymentRoute links a wallet history event to the Bridge object that moved
// its funds. Each id is "" when Bridge omits it or sends null. Every fmt verb
// and slog print wallets.PaymentRoute{[REDACTED]}.
//
// CustomerID, TransferID, CardCryptoTransactionID, IssuingAuthorizationID and
// IssuingTransactionID come from the spec schema. The other ids appear in the
// spec's examples only (CD-60).
type PaymentRoute struct {
	// Type is the kind of route.
	Type PaymentRouteType `json:"type"`
	// CustomerID is the id of the customer the route belongs to.
	CustomerID string `json:"customer_id"`
	// TransferID is the id of the transfer.
	TransferID string `json:"transfer_id"`
	// CardCryptoTransactionID is the id of the card crypto transaction.
	CardCryptoTransactionID string `json:"card_crypto_transaction_id"`
	// IssuingAuthorizationID is the id of the card issuing authorization.
	IssuingAuthorizationID string `json:"issuing_authorization_id"`
	// IssuingTransactionID is the id of the card issuing transaction.
	IssuingTransactionID string `json:"issuing_transaction_id"`
	// DrainID is the id of the liquidation address drain.
	DrainID string `json:"drain_id"`
	// LiquidationAddressID is the id of the liquidation address.
	LiquidationAddressID string `json:"liquidation_address_id"`
	// DepositID is the id of the deposit.
	DepositID string `json:"deposit_id"`
	// StaticMemoEventID is the id of the static memo event.
	StaticMemoEventID string `json:"static_memo_event_id"`
	// StaticMemoID is the id of the static memo.
	StaticMemoID string `json:"static_memo_id"`
	// VirtualAccountEventID is the id of the virtual account event.
	VirtualAccountEventID string `json:"virtual_account_event_id"`
	// VirtualAccountID is the id of the virtual account.
	VirtualAccountID string `json:"virtual_account_id"`
}
