package externalaccounts

import (
	"fmt"
	"io"
	"log/slog"
	"strconv"
)

// writeRedacted writes text, the constant a redacted type prints, to state.
func writeRedacted(state fmt.State, text string) {
	// fmt.State offers no way to report a write error from Format.
	_, _ = io.WriteString(state, text)
}

// String returns externalaccounts.ExternalAccount{ID: ..., CustomerID: ...,
// AccountType: ..., Currency: ..., Active: ..., DeactivationReason: ...,
// Last4: ...}. It never shows the owner names, bank name, address,
// deactivation details, owner country or raw bytes.
func (a ExternalAccount) String() string {
	return "externalaccounts.ExternalAccount{ID: " + a.ID +
		", CustomerID: " + a.CustomerID +
		", AccountType: " + string(a.AccountType) +
		", Currency: " + string(a.Currency) +
		", Active: " + strconv.FormatBool(a.Active) +
		", DeactivationReason: " + string(a.DeactivationReason) +
		", Last4: " + a.Last4 + "}"
}

// GoString returns String, so %#v never shows the owner names, bank name,
// address, deactivation details, owner country or raw bytes.
func (a ExternalAccount) GoString() string {
	return a.String()
}

// Format writes GoString for %#v and String for every other verb and flag, so
// no verb can show the owner names, bank name, address, deactivation details,
// owner country or raw bytes.
func (a ExternalAccount) Format(state fmt.State, verb rune) {
	text := a.String()
	if verb == 'v' && state.Flag('#') {
		text = a.GoString()
	}
	writeRedacted(state, text)
}

// LogValue returns a slog group of id, customer_id, account_type, currency,
// active, deactivation_reason and last_4. It never shows the owner names,
// bank name, address, deactivation details, owner country or raw bytes.
func (a ExternalAccount) LogValue() slog.Value {
	return slog.GroupValue(
		slog.String("id", a.ID),
		slog.String("customer_id", a.CustomerID),
		slog.String("account_type", string(a.AccountType)),
		slog.String("currency", string(a.Currency)),
		slog.Bool("active", a.Active),
		slog.String("deactivation_reason", string(a.DeactivationReason)),
		slog.String("last_4", a.Last4),
	)
}
