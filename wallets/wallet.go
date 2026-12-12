package wallets

import "github.com/massigerardi/bridgexyz-sdk/shared"

// Wallet is a Bridge custodial wallet. It covers the spec schemas
// CreateBridgeWalletResponse, BridgeWalletWithBalances and BridgeWallet, the
// list item. On create, customer_id, name, tags and balances were observed in
// sandbox on 2026-10-30 although the spec's create response lacks them
// (CD-56). List items carried them too, observed in sandbox on 2026-12-05,
// although the spec's BridgeWallet lacks them (CD-58).
//
// String, GoString, Format and LogValue show only ID, CustomerID, Chain and
// Address, never the name, tags, balances, timestamps or raw bytes. RawJSON
// returns the unredacted response; do not log it.
type Wallet struct {
	shared.Raw
	// ID is the id of the wallet.
	ID string `json:"id"`
	// CustomerID is the id of the customer that owns the wallet.
	CustomerID string `json:"customer_id"`
	// Chain is the chain the wallet lives on.
	Chain shared.Chain `json:"chain"`
	// Address is the wallet's blockchain address.
	Address string `json:"address"`
	// Name is the wallet's name. Bridge sends null when none is set, which
	// decodes to "". It is never printed.
	Name string `json:"name"`
	// Tags lists the wallet's tags. It is never printed.
	Tags []string `json:"tags"`
	// InitiationRequired reports that transfers sourced from this wallet
	// must include an initiation object. Bridge omits it for wallets that do
	// not require one.
	InitiationRequired bool `json:"initiation_required"`
	// CreatedAt is when the wallet was created.
	CreatedAt shared.Timestamp `json:"created_at"`
	// UpdatedAt is when the wallet was last updated.
	UpdatedAt shared.Timestamp `json:"updated_at"`
	// Balances lists the wallet's balance per currency. It is never printed.
	Balances []Balance `json:"balances"`
}

// Balance is a wallet's balance in one currency. It covers the spec schema
// BridgeWalletBalance. Every fmt verb and slog print
// wallets.Balance{[REDACTED]}.
type Balance struct {
	// Balance is the amount held, such as "10.95".
	Balance shared.Amount `json:"balance"`
	// Currency is the currency of the balance.
	Currency shared.Currency `json:"currency"`
	// Chain is the chain of the balance.
	Chain shared.Chain `json:"chain"`
	// ContractAddress is the token contract of the currency. Bridge sends
	// null for a native currency, which decodes to "".
	ContractAddress string `json:"contract_address"`
}
