package prefundedaccounts

import "github.com/massigerardi/bridgexyz-sdk/shared"

// PrefundedAccount is a developer's prefunded account at Bridge. It covers the
// spec schema PrefundedAccount.
//
// String, GoString, Format and LogValue show only ID and Currency, never the
// name, balance, timestamps or raw bytes. RawJSON returns the unredacted
// response; do not log it.
type PrefundedAccount struct {
	shared.Raw
	// ID is the id of the prefunded account.
	ID string `json:"id"`
	// AvailableBalance is the amount available for spending, such as
	// "134.12". It is never printed.
	AvailableBalance shared.Amount `json:"available_balance"`
	// Currency is the fiat currency of the account. The spec allows only usd.
	Currency shared.Currency `json:"currency"`
	// Name is the serialized name of the account, which identifies the
	// counterparty. It is never printed.
	Name string `json:"name"`
	// CreatedAt is when the account was created. It appears in the spec
	// example but not in the schema. The list was empty, observed in
	// sandbox on 2026-12-07, so the field was not seen (CD-96); it is the
	// zero Timestamp when Bridge omits it.
	CreatedAt shared.Timestamp `json:"created_at"`
	// UpdatedAt is when the account was last updated. It appears in the spec
	// example but not in the schema. The list was empty, observed in
	// sandbox on 2026-12-07, so the field was not seen (CD-96); it is the
	// zero Timestamp when Bridge omits it.
	UpdatedAt shared.Timestamp `json:"updated_at"`
}
