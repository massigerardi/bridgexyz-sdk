package staticmemos

import (
	"fmt"
	"io"
	"log/slog"
)

// What fmt and slog print for the types that never show their contents.
const (
	redactedDepositInstructions = "staticmemos.DepositInstructions{[REDACTED]}"
	redactedDestination         = "staticmemos.Destination{[REDACTED]}"
	redactedCreateParams        = "staticmemos.CreateParams{[REDACTED]}"
)

// String returns staticmemos.StaticMemo{ID: ..., CustomerID: ...,
// Status: ..., SourceCurrency: ..., DestinationCurrency: ...,
// SourcePaymentRails: [...], DestinationPaymentRail: ...}. It never shows the
// deposit message, the bank details, the destination address or memo, the
// bridge wallet id, the fee or the raw bytes.
func (m StaticMemo) String() string {
	return "staticmemos.StaticMemo{ID: " + m.ID +
		", CustomerID: " + m.CustomerID +
		", Status: " + string(m.Status) +
		", SourceCurrency: " + string(m.SourceDepositInstructions.Currency) +
		", DestinationCurrency: " + string(m.Destination.Currency) +
		", SourcePaymentRails: " + fmt.Sprint(m.SourceDepositInstructions.PaymentRails) +
		", DestinationPaymentRail: " + string(m.Destination.PaymentRail) + "}"
}

// GoString returns String, so %#v never shows the deposit message, the bank
// details, the destination address or memo, the bridge wallet id, the fee or
// the raw bytes.
func (m StaticMemo) GoString() string {
	return m.String()
}

// Format writes GoString for %#v and String for every other verb and flag, so
// no verb can show the deposit message, the bank details, the destination
// address or memo, the bridge wallet id, the fee or the raw bytes.
func (m StaticMemo) Format(state fmt.State, verb rune) {
	text := m.String()
	if verb == 'v' && state.Flag('#') {
		text = m.GoString()
	}
	// fmt.State offers no way to report a write error from Format.
	_, _ = io.WriteString(state, text)
}

// LogValue returns a slog group of id, customer_id, status, source_currency,
// destination_currency, source_payment_rails and destination_payment_rail. It
// never shows the deposit message, the bank details, the destination address
// or memo, the bridge wallet id, the fee or the raw bytes.
func (m StaticMemo) LogValue() slog.Value {
	return slog.GroupValue(
		slog.String("id", m.ID),
		slog.String("customer_id", m.CustomerID),
		slog.String("status", string(m.Status)),
		slog.String("source_currency", string(m.SourceDepositInstructions.Currency)),
		slog.String("destination_currency", string(m.Destination.Currency)),
		slog.Any("source_payment_rails", m.SourceDepositInstructions.PaymentRails),
		slog.String("destination_payment_rail", string(m.Destination.PaymentRail)),
	)
}

// String returns staticmemos.DepositInstructions{[REDACTED]}.
func (i DepositInstructions) String() string {
	return redactedDepositInstructions
}

// GoString returns staticmemos.DepositInstructions{[REDACTED]}.
func (i DepositInstructions) GoString() string {
	return redactedDepositInstructions
}

// Format writes staticmemos.DepositInstructions{[REDACTED]} for every verb
// and flag.
func (i DepositInstructions) Format(state fmt.State, _ rune) {
	// fmt.State offers no way to report a write error from Format.
	_, _ = io.WriteString(state, redactedDepositInstructions)
}

// LogValue returns staticmemos.DepositInstructions{[REDACTED]} so slog
// never prints the instructions.
func (i DepositInstructions) LogValue() slog.Value {
	return slog.StringValue(redactedDepositInstructions)
}

// String returns staticmemos.Destination{[REDACTED]}.
func (d Destination) String() string {
	return redactedDestination
}

// GoString returns staticmemos.Destination{[REDACTED]}.
func (d Destination) GoString() string {
	return redactedDestination
}

// Format writes staticmemos.Destination{[REDACTED]} for every verb and
// flag.
func (d Destination) Format(state fmt.State, _ rune) {
	// fmt.State offers no way to report a write error from Format.
	_, _ = io.WriteString(state, redactedDestination)
}

// LogValue returns staticmemos.Destination{[REDACTED]} so slog never prints
// the address, memo or bridge wallet id.
func (d Destination) LogValue() slog.Value {
	return slog.StringValue(redactedDestination)
}

// String returns staticmemos.CreateParams{[REDACTED]}.
func (p CreateParams) String() string {
	return redactedCreateParams
}

// GoString returns staticmemos.CreateParams{[REDACTED]}.
func (p CreateParams) GoString() string {
	return redactedCreateParams
}

// Format writes staticmemos.CreateParams{[REDACTED]} for every verb and
// flag.
func (p CreateParams) Format(state fmt.State, _ rune) {
	// fmt.State offers no way to report a write error from Format.
	_, _ = io.WriteString(state, redactedCreateParams)
}

// LogValue returns staticmemos.CreateParams{[REDACTED]} so slog never
// prints the params.
func (p CreateParams) LogValue() slog.Value {
	return slog.StringValue(redactedCreateParams)
}
