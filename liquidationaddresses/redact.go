package liquidationaddresses

import (
	"fmt"
	"io"
	"log/slog"
)

// What fmt and slog print for the types that never show their contents.
const (
	redactedCreateParams       = "liquidationaddresses.CreateParams{[REDACTED]}"
	redactedReturnInstructions = "liquidationaddresses.ReturnInstructions{[REDACTED]}"
	redactedBalance            = "liquidationaddresses.Balance{[REDACTED]}"
)

// String returns liquidationaddresses.LiquidationAddress{ID: ...,
// CustomerID: ..., State: ..., Chain: ..., Currency: ...,
// DestinationPaymentRail: ..., DestinationCurrency: ...}. It never shows the
// addresses, memos, references, SWIFT details, fees, return address, return
// memo or raw bytes.
func (a LiquidationAddress) String() string {
	return "liquidationaddresses.LiquidationAddress{ID: " + a.ID +
		", CustomerID: " + a.CustomerID +
		", State: " + string(a.State) +
		", Chain: " + string(a.Chain) +
		", Currency: " + string(a.Currency) +
		", DestinationPaymentRail: " + string(a.DestinationPaymentRail) +
		", DestinationCurrency: " + string(a.DestinationCurrency) + "}"
}

// GoString returns String, so %#v never shows the addresses, memos,
// references, SWIFT details, fees, return address, return memo or raw bytes.
func (a LiquidationAddress) GoString() string {
	return a.String()
}

// Format writes GoString for %#v and String for every other verb and flag, so
// no verb can show the addresses, memos, references, SWIFT details, fees,
// return address, return memo or raw bytes.
func (a LiquidationAddress) Format(state fmt.State, verb rune) {
	text := a.String()
	if verb == 'v' && state.Flag('#') {
		text = a.GoString()
	}
	// fmt.State offers no way to report a write error from Format.
	_, _ = io.WriteString(state, text)
}

// LogValue returns a slog group of id, customer_id, state, chain, currency,
// destination_payment_rail and destination_currency. It never shows the
// addresses, memos, references, SWIFT details, fees, return address, return
// memo or raw bytes.
func (a LiquidationAddress) LogValue() slog.Value {
	return slog.GroupValue(
		slog.String("id", a.ID),
		slog.String("customer_id", a.CustomerID),
		slog.String("state", string(a.State)),
		slog.String("chain", string(a.Chain)),
		slog.String("currency", string(a.Currency)),
		slog.String("destination_payment_rail", string(a.DestinationPaymentRail)),
		slog.String("destination_currency", string(a.DestinationCurrency)),
	)
}

// String returns liquidationaddresses.CreateParams{[REDACTED]}.
func (p CreateParams) String() string {
	return redactedCreateParams
}

// GoString returns liquidationaddresses.CreateParams{[REDACTED]}.
func (p CreateParams) GoString() string {
	return redactedCreateParams
}

// Format writes liquidationaddresses.CreateParams{[REDACTED]} for every verb
// and flag.
func (p CreateParams) Format(state fmt.State, _ rune) {
	// fmt.State offers no way to report a write error from Format.
	_, _ = io.WriteString(state, redactedCreateParams)
}

// LogValue returns liquidationaddresses.CreateParams{[REDACTED]} so slog
// never prints the params.
func (p CreateParams) LogValue() slog.Value {
	return slog.StringValue(redactedCreateParams)
}

// String returns liquidationaddresses.ReturnInstructions{[REDACTED]}.
func (i ReturnInstructions) String() string {
	return redactedReturnInstructions
}

// GoString returns liquidationaddresses.ReturnInstructions{[REDACTED]}.
func (i ReturnInstructions) GoString() string {
	return redactedReturnInstructions
}

// Format writes liquidationaddresses.ReturnInstructions{[REDACTED]} for every
// verb and flag.
func (i ReturnInstructions) Format(state fmt.State, _ rune) {
	// fmt.State offers no way to report a write error from Format.
	_, _ = io.WriteString(state, redactedReturnInstructions)
}

// LogValue returns liquidationaddresses.ReturnInstructions{[REDACTED]} so
// slog never prints the return address or memo.
func (i ReturnInstructions) LogValue() slog.Value {
	return slog.StringValue(redactedReturnInstructions)
}

// String returns liquidationaddresses.Balance{[REDACTED]}.
func (b Balance) String() string {
	return redactedBalance
}

// GoString returns liquidationaddresses.Balance{[REDACTED]}.
func (b Balance) GoString() string {
	return redactedBalance
}

// Format writes liquidationaddresses.Balance{[REDACTED]} for every verb and
// flag.
func (b Balance) Format(state fmt.State, _ rune) {
	// fmt.State offers no way to report a write error from Format.
	_, _ = io.WriteString(state, redactedBalance)
}

// LogValue returns liquidationaddresses.Balance{[REDACTED]} so slog never
// prints the balances.
func (b Balance) LogValue() slog.Value {
	return slog.StringValue(redactedBalance)
}
