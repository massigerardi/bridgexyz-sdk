package wallets

import (
	"fmt"
	"io"
	"log/slog"
)

// What fmt and slog print for the nested parts of an Event.
const (
	redactedEventSource      = "wallets.EventSource{[REDACTED]}"
	redactedEventDestination = "wallets.EventDestination{[REDACTED]}"
	redactedPaymentRoute     = "wallets.PaymentRoute{[REDACTED]}"
)

// String returns wallets.Event{ID: ..., Type: ..., Currency: ...,
// CreatedAt: ...}, with CreatedAt in UTC with milliseconds. It never shows
// the amounts, source, destination, payment route or raw bytes.
func (e Event) String() string {
	return "wallets.Event{ID: " + e.ID +
		", Type: " + string(e.Type) +
		", Currency: " + string(e.Currency) +
		", CreatedAt: " + e.createdAt() + "}"
}

// GoString returns String, so %#v never shows the amounts, source,
// destination, payment route or raw bytes.
func (e Event) GoString() string {
	return e.String()
}

// Format writes String for every verb and flag, so no verb can show the
// amounts, source, destination, payment route or raw bytes.
func (e Event) Format(state fmt.State, _ rune) {
	// fmt.State offers no way to report a write error from Format.
	_, _ = io.WriteString(state, e.String())
}

// LogValue returns a slog group of id, type, currency and created_at. It
// never shows the amounts, source, destination, payment route or raw bytes.
func (e Event) LogValue() slog.Value {
	return slog.GroupValue(
		slog.String("id", e.ID),
		slog.String("type", string(e.Type)),
		slog.String("currency", string(e.Currency)),
		slog.String("created_at", e.createdAt()),
	)
}

// createdAt returns CreatedAt in UTC with milliseconds.
func (e Event) createdAt() string {
	return e.CreatedAt.UTC().Format(historyTimeLayout)
}

// String returns wallets.EventSource{[REDACTED]}.
func (s EventSource) String() string {
	return redactedEventSource
}

// GoString returns wallets.EventSource{[REDACTED]}.
func (s EventSource) GoString() string {
	return redactedEventSource
}

// Format writes wallets.EventSource{[REDACTED]} for every verb and flag.
func (s EventSource) Format(state fmt.State, _ rune) {
	// fmt.State offers no way to report a write error from Format.
	_, _ = io.WriteString(state, redactedEventSource)
}

// LogValue returns wallets.EventSource{[REDACTED]} so slog never prints the
// source.
func (s EventSource) LogValue() slog.Value {
	return slog.StringValue(redactedEventSource)
}

// String returns wallets.EventDestination{[REDACTED]}.
func (d EventDestination) String() string {
	return redactedEventDestination
}

// GoString returns wallets.EventDestination{[REDACTED]}.
func (d EventDestination) GoString() string {
	return redactedEventDestination
}

// Format writes wallets.EventDestination{[REDACTED]} for every verb and flag.
func (d EventDestination) Format(state fmt.State, _ rune) {
	// fmt.State offers no way to report a write error from Format.
	_, _ = io.WriteString(state, redactedEventDestination)
}

// LogValue returns wallets.EventDestination{[REDACTED]} so slog never prints
// the destination.
func (d EventDestination) LogValue() slog.Value {
	return slog.StringValue(redactedEventDestination)
}

// String returns wallets.PaymentRoute{[REDACTED]}.
func (r PaymentRoute) String() string {
	return redactedPaymentRoute
}

// GoString returns wallets.PaymentRoute{[REDACTED]}.
func (r PaymentRoute) GoString() string {
	return redactedPaymentRoute
}

// Format writes wallets.PaymentRoute{[REDACTED]} for every verb and flag.
func (r PaymentRoute) Format(state fmt.State, _ rune) {
	// fmt.State offers no way to report a write error from Format.
	_, _ = io.WriteString(state, redactedPaymentRoute)
}

// LogValue returns wallets.PaymentRoute{[REDACTED]} so slog never prints the
// payment route.
func (r PaymentRoute) LogValue() slog.Value {
	return slog.StringValue(redactedPaymentRoute)
}
