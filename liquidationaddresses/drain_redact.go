package liquidationaddresses

import (
	"fmt"
	"io"
	"log/slog"
)

// What fmt and slog print for the drain parts that never show their
// contents.
const (
	redactedDrainDestination = "liquidationaddresses.DrainDestination{[REDACTED]}"
	redactedDrainReceipt     = "liquidationaddresses.DrainReceipt{[REDACTED]}"
)

// String returns liquidationaddresses.Drain{ID: ..., CustomerID: ...,
// LiquidationAddressID: ..., State: ..., Currency: ...,
// DestinationPaymentRail: ..., DestinationCurrency: ...}. It never shows the
// amount, addresses, memos, tx hashes, external account id, references,
// IMAD, trace or tracking numbers, receipt, return details or raw bytes.
func (d Drain) String() string {
	return "liquidationaddresses.Drain{ID: " + d.ID +
		", CustomerID: " + d.CustomerID +
		", LiquidationAddressID: " + d.LiquidationAddressID +
		", State: " + string(d.State) +
		", Currency: " + string(d.Currency) +
		", DestinationPaymentRail: " + string(d.Destination.PaymentRail) +
		", DestinationCurrency: " + string(d.Destination.Currency) + "}"
}

// GoString returns String, so %#v never shows the amount, addresses, memos,
// tx hashes, external account id, references, receipt or raw bytes.
func (d Drain) GoString() string {
	return d.String()
}

// Format writes GoString for %#v and String for every other verb and flag, so
// no verb can show the amount, addresses, memos, tx hashes, external account
// id, references, receipt or raw bytes.
func (d Drain) Format(state fmt.State, verb rune) {
	text := d.String()
	if verb == 'v' && state.Flag('#') {
		text = d.GoString()
	}
	// fmt.State offers no way to report a write error from Format.
	_, _ = io.WriteString(state, text)
}

// LogValue returns a slog group of id, customer_id, liquidation_address_id,
// state, currency, destination_payment_rail and destination_currency. It
// never shows the amount, addresses, memos, tx hashes, external account id,
// references, receipt or raw bytes.
func (d Drain) LogValue() slog.Value {
	return slog.GroupValue(
		slog.String("id", d.ID),
		slog.String("customer_id", d.CustomerID),
		slog.String("liquidation_address_id", d.LiquidationAddressID),
		slog.String("state", string(d.State)),
		slog.String("currency", string(d.Currency)),
		slog.String("destination_payment_rail", string(d.Destination.PaymentRail)),
		slog.String("destination_currency", string(d.Destination.Currency)),
	)
}

// String returns liquidationaddresses.DrainDestination{[REDACTED]}.
func (d DrainDestination) String() string {
	return redactedDrainDestination
}

// GoString returns liquidationaddresses.DrainDestination{[REDACTED]}.
func (d DrainDestination) GoString() string {
	return redactedDrainDestination
}

// Format writes liquidationaddresses.DrainDestination{[REDACTED]} for every
// verb and flag.
func (d DrainDestination) Format(state fmt.State, _ rune) {
	// fmt.State offers no way to report a write error from Format.
	_, _ = io.WriteString(state, redactedDrainDestination)
}

// LogValue returns liquidationaddresses.DrainDestination{[REDACTED]} so slog
// never prints the address, references or tracking numbers.
func (d DrainDestination) LogValue() slog.Value {
	return slog.StringValue(redactedDrainDestination)
}

// String returns liquidationaddresses.DrainReceipt{[REDACTED]}.
func (r DrainReceipt) String() string {
	return redactedDrainReceipt
}

// GoString returns liquidationaddresses.DrainReceipt{[REDACTED]}.
func (r DrainReceipt) GoString() string {
	return redactedDrainReceipt
}

// Format writes liquidationaddresses.DrainReceipt{[REDACTED]} for every verb
// and flag.
func (r DrainReceipt) Format(state fmt.State, _ rune) {
	// fmt.State offers no way to report a write error from Format.
	_, _ = io.WriteString(state, redactedDrainReceipt)
}

// LogValue returns liquidationaddresses.DrainReceipt{[REDACTED]} so slog
// never prints the amounts or the URL.
func (r DrainReceipt) LogValue() slog.Value {
	return slog.StringValue(redactedDrainReceipt)
}
