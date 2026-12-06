package transfers

import (
	"fmt"
	"io"
	"log/slog"
)

// What fmt and slog print for the types that never show their contents.
const (
	redactedCreateParams        = "transfers.CreateParams{[REDACTED]}"
	redactedSource              = "transfers.Source{[REDACTED]}"
	redactedDestination         = "transfers.Destination{[REDACTED]}"
	redactedSWIFTDetails        = "transfers.SWIFTDetails{[REDACTED]}"
	redactedReturnInstructions  = "transfers.ReturnInstructions{[REDACTED]}"
	redactedDepositInstructions = "transfers.DepositInstructions{[REDACTED]}"
)

// String returns transfers.Transfer{ID: ..., OnBehalfOf: ..., State: ...,
// SourceCurrency: ..., SourcePaymentRail: ..., DestinationCurrency: ...,
// DestinationPaymentRail: ...}. It never shows amounts, addresses,
// references, the client reference id, the deposit instructions, the receipt
// or the raw bytes.
func (t Transfer) String() string {
	return "transfers.Transfer{ID: " + t.ID +
		", OnBehalfOf: " + t.OnBehalfOf +
		", State: " + string(t.State) +
		", SourceCurrency: " + string(t.Source.Currency) +
		", SourcePaymentRail: " + string(t.Source.PaymentRail) +
		", DestinationCurrency: " + string(t.Destination.Currency) +
		", DestinationPaymentRail: " + string(t.Destination.PaymentRail) + "}"
}

// GoString returns String, so %#v never shows amounts, addresses,
// references, the client reference id, the deposit instructions, the receipt
// or the raw bytes.
func (t Transfer) GoString() string {
	return t.String()
}

// Format writes GoString for %#v and String for every other verb and flag, so
// no verb can show amounts, addresses, references, the client reference id,
// the deposit instructions, the receipt or the raw bytes.
func (t Transfer) Format(state fmt.State, verb rune) {
	text := t.String()
	if verb == 'v' && state.Flag('#') {
		text = t.GoString()
	}
	// fmt.State offers no way to report a write error from Format.
	_, _ = io.WriteString(state, text)
}

// LogValue returns a slog group of id, on_behalf_of, state, source_currency,
// source_payment_rail, destination_currency and destination_payment_rail. It
// never shows amounts, addresses, references, the client reference id, the
// deposit instructions, the receipt or the raw bytes.
func (t Transfer) LogValue() slog.Value {
	return slog.GroupValue(
		slog.String("id", t.ID),
		slog.String("on_behalf_of", t.OnBehalfOf),
		slog.String("state", string(t.State)),
		slog.String("source_currency", string(t.Source.Currency)),
		slog.String("source_payment_rail", string(t.Source.PaymentRail)),
		slog.String("destination_currency", string(t.Destination.Currency)),
		slog.String("destination_payment_rail", string(t.Destination.PaymentRail)),
	)
}

// String returns transfers.CreateParams{[REDACTED]}.
func (p CreateParams) String() string {
	return redactedCreateParams
}

// GoString returns transfers.CreateParams{[REDACTED]}.
func (p CreateParams) GoString() string {
	return redactedCreateParams
}

// Format writes transfers.CreateParams{[REDACTED]} for every verb and
// flag.
func (p CreateParams) Format(state fmt.State, _ rune) {
	// fmt.State offers no way to report a write error from Format.
	_, _ = io.WriteString(state, redactedCreateParams)
}

// LogValue returns transfers.CreateParams{[REDACTED]} so slog never
// prints the params.
func (p CreateParams) LogValue() slog.Value {
	return slog.StringValue(redactedCreateParams)
}

// String returns transfers.Source{[REDACTED]}.
func (s Source) String() string {
	return redactedSource
}

// GoString returns transfers.Source{[REDACTED]}.
func (s Source) GoString() string {
	return redactedSource
}

// Format writes transfers.Source{[REDACTED]} for every verb and
// flag.
func (s Source) Format(state fmt.State, _ rune) {
	// fmt.State offers no way to report a write error from Format.
	_, _ = io.WriteString(state, redactedSource)
}

// LogValue returns transfers.Source{[REDACTED]} so slog never
// prints the source address.
func (s Source) LogValue() slog.Value {
	return slog.StringValue(redactedSource)
}

// String returns transfers.Destination{[REDACTED]}.
func (d Destination) String() string {
	return redactedDestination
}

// GoString returns transfers.Destination{[REDACTED]}.
func (d Destination) GoString() string {
	return redactedDestination
}

// Format writes transfers.Destination{[REDACTED]} for every verb and
// flag.
func (d Destination) Format(state fmt.State, _ rune) {
	// fmt.State offers no way to report a write error from Format.
	_, _ = io.WriteString(state, redactedDestination)
}

// LogValue returns transfers.Destination{[REDACTED]} so slog never
// prints the destination address or references.
func (d Destination) LogValue() slog.Value {
	return slog.StringValue(redactedDestination)
}

// String returns transfers.SWIFTDetails{[REDACTED]}.
func (d SWIFTDetails) String() string {
	return redactedSWIFTDetails
}

// GoString returns transfers.SWIFTDetails{[REDACTED]}.
func (d SWIFTDetails) GoString() string {
	return redactedSWIFTDetails
}

// Format writes transfers.SWIFTDetails{[REDACTED]} for every verb and
// flag.
func (d SWIFTDetails) Format(state fmt.State, _ rune) {
	// fmt.State offers no way to report a write error from Format.
	_, _ = io.WriteString(state, redactedSWIFTDetails)
}

// LogValue returns transfers.SWIFTDetails{[REDACTED]} so slog never
// prints the SWIFT instructions.
func (d SWIFTDetails) LogValue() slog.Value {
	return slog.StringValue(redactedSWIFTDetails)
}

// String returns transfers.ReturnInstructions{[REDACTED]}.
func (i ReturnInstructions) String() string {
	return redactedReturnInstructions
}

// GoString returns transfers.ReturnInstructions{[REDACTED]}.
func (i ReturnInstructions) GoString() string {
	return redactedReturnInstructions
}

// Format writes transfers.ReturnInstructions{[REDACTED]} for every verb and
// flag.
func (i ReturnInstructions) Format(state fmt.State, _ rune) {
	// fmt.State offers no way to report a write error from Format.
	_, _ = io.WriteString(state, redactedReturnInstructions)
}

// LogValue returns transfers.ReturnInstructions{[REDACTED]} so slog never
// prints the return address.
func (i ReturnInstructions) LogValue() slog.Value {
	return slog.StringValue(redactedReturnInstructions)
}

// String returns transfers.DepositInstructions{[REDACTED]}.
func (i DepositInstructions) String() string {
	return redactedDepositInstructions
}

// GoString returns transfers.DepositInstructions{[REDACTED]}.
func (i DepositInstructions) GoString() string {
	return redactedDepositInstructions
}

// Format writes transfers.DepositInstructions{[REDACTED]} for every verb and
// flag.
func (i DepositInstructions) Format(state fmt.State, _ rune) {
	// fmt.State offers no way to report a write error from Format.
	_, _ = io.WriteString(state, redactedDepositInstructions)
}

// LogValue returns transfers.DepositInstructions{[REDACTED]} so slog never
// prints the instructions.
func (i DepositInstructions) LogValue() slog.Value {
	return slog.StringValue(redactedDepositInstructions)
}
