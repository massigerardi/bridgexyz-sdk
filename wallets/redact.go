package wallets

import (
	"fmt"
	"io"
	"log/slog"
)

// redactedBalance is what fmt and slog print for a Balance.
const redactedBalance = "wallets.Balance{[REDACTED]}"

// String returns wallets.Wallet{ID: ..., CustomerID: ..., Chain: ...,
// Address: ...}. It never shows the name, tags, balances, timestamps or raw
// bytes.
func (w Wallet) String() string {
	return "wallets.Wallet{ID: " + w.ID +
		", CustomerID: " + w.CustomerID +
		", Chain: " + string(w.Chain) +
		", Address: " + w.Address + "}"
}

// GoString returns String, so %#v never shows the name, tags, balances,
// timestamps or raw bytes.
func (w Wallet) GoString() string {
	return w.String()
}

// Format writes GoString for %#v and String for every other verb and flag, so
// no verb can show the name, tags, balances, timestamps or raw bytes.
func (w Wallet) Format(state fmt.State, verb rune) {
	text := w.String()
	if verb == 'v' && state.Flag('#') {
		text = w.GoString()
	}
	// fmt.State offers no way to report a write error from Format.
	_, _ = io.WriteString(state, text)
}

// LogValue returns a slog group of id, customer_id, chain and address. It
// never shows the name, tags, balances, timestamps or raw bytes.
func (w Wallet) LogValue() slog.Value {
	return slog.GroupValue(
		slog.String("id", w.ID),
		slog.String("customer_id", w.CustomerID),
		slog.String("chain", string(w.Chain)),
		slog.String("address", w.Address),
	)
}

// String returns wallets.Balance{[REDACTED]}.
func (b Balance) String() string {
	return redactedBalance
}

// GoString returns wallets.Balance{[REDACTED]}.
func (b Balance) GoString() string {
	return redactedBalance
}

// Format writes wallets.Balance{[REDACTED]} for every verb and flag.
func (b Balance) Format(state fmt.State, _ rune) {
	// fmt.State offers no way to report a write error from Format.
	_, _ = io.WriteString(state, redactedBalance)
}

// LogValue returns wallets.Balance{[REDACTED]} so slog never prints the
// balance.
func (b Balance) LogValue() slog.Value {
	return slog.StringValue(redactedBalance)
}
