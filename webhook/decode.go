package webhook

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/massigerardi/bridge-sdk/shared"
)

// errNoObject is returned by DecodeObject when an event carries no object.
var errNoObject = errors.New("bridge: webhook event has no object")

// DecodeObject decodes the Object of e into a value of type T. When T embeds
// shared.Raw, RawJSON on the result returns a copy of e.Object byte for byte.
// e.Object itself is never modified or re-encoded.
//
// Decode only verified events, as returned by Verifier.ConstructEvent. The
// object is a hint: re-read the resource through the API before acting on it.
// RawJSON bytes are the unredacted object and may hold PII, so never log them.
//
// A nil e, an empty Object or an Object of null returns T's zero value and an
// error. So do bytes that don't decode into T; the error names only the Go
// type, never the object's content. An Object of {} decodes to T's zero value
// without error.
//
// Pick T from e.Category. Each category maps to a package, the spec component
// of its object and the SDK type to decode into:
//
//	category                         package               spec component             SDK type
//	customer                         customers             Customer                   customers.Customer
//	kyc_link                         kyclinks              IndividualKycLinkResponse  kyclinks.KYCLink
//	external_account                 externalaccounts      ExternalAccountResponse    externalaccounts.ExternalAccount
//	bridge_wallet.activity           wallets               BridgeWalletEventResponse  wallets.HistoryEvent
//	virtual_account.activity         virtualaccounts       VirtualAccountEvent        virtualaccounts.HistoryEvent
//	transfer                         transfers             TransferResponse           transfers.Transfer
//	liquidation_address.drain        liquidationaddresses  Drain                      liquidationaddresses.Drain
//	static_memo.activity             staticmemos           StaticMemoEvent            staticmemos.HistoryEvent
//	card_account                     no SDK type in this release
//	card_transaction                 no SDK type in this release
//	card_withdrawal                  no SDK type in this release
//	posted_card_account_transaction  no SDK type in this release
//	rfi                              no SDK type in this release
//
// For a category with no SDK type, decode into your own struct or
// map[string]any. A transfer event decodes with:
//
//	transfer, err := webhook.DecodeObject[transfers.Transfer](event)
func DecodeObject[T any](e *Event) (T, error) {
	var value T
	if e == nil {
		return value, errNoObject
	}
	trimmed := bytes.TrimSpace(e.Object)
	if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")) {
		return value, errNoObject
	}
	// The decoder's error is dropped because its text can quote the object.
	if err := json.Unmarshal(e.Object, &value); err != nil {
		var zero T
		return zero, fmt.Errorf("bridge: webhook event object does not decode into %T", zero)
	}
	shared.AttachRawJSON(&value, e.Object)
	return value, nil
}
