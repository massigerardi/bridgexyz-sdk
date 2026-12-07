package prefundedaccounts

import (
	"fmt"
	"io"
	"log/slog"
)

// String returns prefundedaccounts.PrefundedAccount{ID: ..., Currency: ...}.
// It never shows the name, balance, timestamps or raw bytes.
func (a PrefundedAccount) String() string {
	return "prefundedaccounts.PrefundedAccount{ID: " + a.ID +
		", Currency: " + string(a.Currency) + "}"
}

// GoString returns String, so %#v never shows the name, balance, timestamps
// or raw bytes.
func (a PrefundedAccount) GoString() string {
	return a.String()
}

// Format writes GoString for %#v and String for every other verb and flag, so
// no verb can show the name, balance, timestamps or raw bytes.
func (a PrefundedAccount) Format(state fmt.State, verb rune) {
	text := a.String()
	if verb == 'v' && state.Flag('#') {
		text = a.GoString()
	}
	// fmt.State offers no way to report a write error from Format.
	_, _ = io.WriteString(state, text)
}

// LogValue returns a slog group of id and currency. It never shows the name,
// balance, timestamps or raw bytes.
func (a PrefundedAccount) LogValue() slog.Value {
	return slog.GroupValue(
		slog.String("id", a.ID),
		slog.String("currency", string(a.Currency)),
	)
}
