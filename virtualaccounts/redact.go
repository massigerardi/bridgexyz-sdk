package virtualaccounts

import (
	"fmt"
	"io"
	"log/slog"
)

// What fmt and slog print for the types that never show their contents.
const (
	redactedDepositInstructions = "virtualaccounts.DepositInstructions{[REDACTED]}"
	redactedDestination         = "virtualaccounts.Destination{[REDACTED]}"
	redactedCreateParams        = "virtualaccounts.CreateParams{[REDACTED]}"
	redactedFeeConfig           = "virtualaccounts.FeeConfig{[REDACTED]}"
	redactedFeeParams           = "virtualaccounts.FeeParams{[REDACTED]}"
)

// String returns virtualaccounts.VirtualAccount{ID: ..., CustomerID: ...,
// Status: ..., SourceCurrency: ..., DestinationCurrency: ...,
// SourcePaymentRails: [...], DestinationPaymentRail: ...}. It never shows the
// deposit instructions, the destination address or memo, the fees or the raw
// bytes.
func (a VirtualAccount) String() string {
	return "virtualaccounts.VirtualAccount{ID: " + a.ID +
		", CustomerID: " + a.CustomerID +
		", Status: " + string(a.Status) +
		", SourceCurrency: " + string(a.SourceDepositInstructions.Currency) +
		", DestinationCurrency: " + string(a.Destination.Currency) +
		", SourcePaymentRails: " + fmt.Sprint(a.SourceDepositInstructions.PaymentRails) +
		", DestinationPaymentRail: " + string(a.Destination.PaymentRail) + "}"
}

// GoString returns String, so %#v never shows the deposit instructions, the
// destination address or memo, the fees or the raw bytes.
func (a VirtualAccount) GoString() string {
	return a.String()
}

// Format writes GoString for %#v and String for every other verb and flag, so
// no verb can show the deposit instructions, the destination address or memo,
// the fees or the raw bytes.
func (a VirtualAccount) Format(state fmt.State, verb rune) {
	text := a.String()
	if verb == 'v' && state.Flag('#') {
		text = a.GoString()
	}
	// fmt.State offers no way to report a write error from Format.
	_, _ = io.WriteString(state, text)
}

// LogValue returns a slog group of id, customer_id, status, source_currency,
// destination_currency, source_payment_rails and destination_payment_rail. It
// never shows the deposit instructions, the destination address or memo, the
// fees or the raw bytes.
func (a VirtualAccount) LogValue() slog.Value {
	return slog.GroupValue(
		slog.String("id", a.ID),
		slog.String("customer_id", a.CustomerID),
		slog.String("status", string(a.Status)),
		slog.String("source_currency", string(a.SourceDepositInstructions.Currency)),
		slog.String("destination_currency", string(a.Destination.Currency)),
		slog.Any("source_payment_rails", a.SourceDepositInstructions.PaymentRails),
		slog.String("destination_payment_rail", string(a.Destination.PaymentRail)),
	)
}

// String returns virtualaccounts.DepositInstructions{[REDACTED]}.
func (i DepositInstructions) String() string {
	return redactedDepositInstructions
}

// GoString returns virtualaccounts.DepositInstructions{[REDACTED]}.
func (i DepositInstructions) GoString() string {
	return redactedDepositInstructions
}

// Format writes virtualaccounts.DepositInstructions{[REDACTED]} for every verb
// and flag.
func (i DepositInstructions) Format(state fmt.State, _ rune) {
	// fmt.State offers no way to report a write error from Format.
	_, _ = io.WriteString(state, redactedDepositInstructions)
}

// LogValue returns virtualaccounts.DepositInstructions{[REDACTED]} so slog
// never prints the instructions.
func (i DepositInstructions) LogValue() slog.Value {
	return slog.StringValue(redactedDepositInstructions)
}

// String returns virtualaccounts.Destination{[REDACTED]}.
func (d Destination) String() string {
	return redactedDestination
}

// GoString returns virtualaccounts.Destination{[REDACTED]}.
func (d Destination) GoString() string {
	return redactedDestination
}

// Format writes virtualaccounts.Destination{[REDACTED]} for every verb and
// flag.
func (d Destination) Format(state fmt.State, _ rune) {
	// fmt.State offers no way to report a write error from Format.
	_, _ = io.WriteString(state, redactedDestination)
}

// LogValue returns virtualaccounts.Destination{[REDACTED]} so slog never
// prints the address or memo.
func (d Destination) LogValue() slog.Value {
	return slog.StringValue(redactedDestination)
}

// String returns virtualaccounts.CreateParams{[REDACTED]}.
func (p CreateParams) String() string {
	return redactedCreateParams
}

// GoString returns virtualaccounts.CreateParams{[REDACTED]}.
func (p CreateParams) GoString() string {
	return redactedCreateParams
}

// Format writes virtualaccounts.CreateParams{[REDACTED]} for every verb and
// flag.
func (p CreateParams) Format(state fmt.State, _ rune) {
	// fmt.State offers no way to report a write error from Format.
	_, _ = io.WriteString(state, redactedCreateParams)
}

// LogValue returns virtualaccounts.CreateParams{[REDACTED]} so slog never
// prints the params.
func (p CreateParams) LogValue() slog.Value {
	return slog.StringValue(redactedCreateParams)
}

// String returns virtualaccounts.FeeConfig{[REDACTED]}.
func (c FeeConfig) String() string {
	return redactedFeeConfig
}

// GoString returns virtualaccounts.FeeConfig{[REDACTED]}.
func (c FeeConfig) GoString() string {
	return redactedFeeConfig
}

// Format writes virtualaccounts.FeeConfig{[REDACTED]} for every verb and flag.
func (c FeeConfig) Format(state fmt.State, _ rune) {
	// fmt.State offers no way to report a write error from Format.
	_, _ = io.WriteString(state, redactedFeeConfig)
}

// LogValue returns virtualaccounts.FeeConfig{[REDACTED]} so slog never prints
// the fees.
func (c FeeConfig) LogValue() slog.Value {
	return slog.StringValue(redactedFeeConfig)
}

// String returns virtualaccounts.FeeParams{[REDACTED]}.
func (p FeeParams) String() string {
	return redactedFeeParams
}

// GoString returns virtualaccounts.FeeParams{[REDACTED]}.
func (p FeeParams) GoString() string {
	return redactedFeeParams
}

// Format writes virtualaccounts.FeeParams{[REDACTED]} for every verb and flag.
func (p FeeParams) Format(state fmt.State, _ rune) {
	// fmt.State offers no way to report a write error from Format.
	_, _ = io.WriteString(state, redactedFeeParams)
}

// LogValue returns virtualaccounts.FeeParams{[REDACTED]} so slog never prints
// the fee.
func (p FeeParams) LogValue() slog.Value {
	return slog.StringValue(redactedFeeParams)
}
