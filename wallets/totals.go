package wallets

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"

	"github.com/massigerardi/bridgexyz-sdk/shared"
)

// pathTotalBalances is the developer-wide total balances route.
const pathTotalBalances = "/wallets/total_balances"

// TotalBalance is the total balance of one currency on one chain across all
// of the developer's wallets. It covers the spec schema
// BridgeWalletTotalBalance.
//
// String, GoString, Format and LogValue show only Currency and Chain, never
// the balance, contract address or raw bytes. RawJSON returns the unredacted
// element; do not log it.
type TotalBalance struct {
	shared.Raw
	// Balance is the total amount held, such as "10.95". It is never printed.
	Balance shared.Amount `json:"balance"`
	// Currency is the currency of the total.
	Currency shared.Currency `json:"currency"`
	// Chain is the chain of the total.
	Chain shared.Chain `json:"chain"`
	// ContractAddress is the token contract of the currency. Bridge sends
	// null for a native currency, which decodes to "". It is never printed.
	ContractAddress string `json:"contract_address"`
}

// totalBalances is the bare JSON array GetTotalBalances decodes, with each
// element's own raw bytes attached.
type totalBalances []TotalBalance

// UnmarshalJSON decodes the array and attaches to each element the exact
// bytes of its own JSON. On any error the slice is left unchanged.
func (t *totalBalances) UnmarshalJSON(data []byte) error {
	var elements []json.RawMessage
	if err := json.Unmarshal(data, &elements); err != nil {
		return err
	}
	balances := make(totalBalances, 0, len(elements))
	for _, element := range elements {
		var balance TotalBalance
		if err := json.Unmarshal(element, &balance); err != nil {
			return err
		}
		shared.AttachRawJSON(&balance, element)
		balances = append(balances, balance)
	}
	*t = balances
	return nil
}

// GetTotalBalances returns the total balance per currency and chain across
// all of the developer's wallets, one entry per currency and chain, in
// Bridge's order. Entries are never sorted, merged or de-duplicated, so the
// same currency on two chains stays two entries.
//
// The route answers a bare JSON array, not a list envelope (CD-59), so there
// is no Page and no All. An empty array returns an empty, non-nil slice. Each
// entry carries its own RawJSON. Balances are lossless shared.Amount values
// and never print, but logging the returned slice through slog's JSON handler
// encodes it with json.Marshal and shows them: log each entry instead.
//
// An undecodable response returns *shared.UnreadableResponseError. The
// method sends one GET with no query, body or key, and never retries.
func (s *Service) GetTotalBalances(ctx context.Context) ([]TotalBalance, error) {
	var balances totalBalances
	if err := s.client.Get(ctx, pathTotalBalances, nil, &balances); err != nil {
		return nil, err
	}
	return balances, nil
}

// String returns wallets.TotalBalance{Currency: ..., Chain: ...}. It never
// shows the balance, contract address or raw bytes.
func (t TotalBalance) String() string {
	return "wallets.TotalBalance{Currency: " + string(t.Currency) +
		", Chain: " + string(t.Chain) + "}"
}

// GoString returns String, so %#v never shows the balance, contract address
// or raw bytes.
func (t TotalBalance) GoString() string {
	return t.String()
}

// Format writes String for every verb and flag, so no verb can show the
// balance, contract address or raw bytes.
func (t TotalBalance) Format(state fmt.State, _ rune) {
	// fmt.State offers no way to report a write error from Format.
	_, _ = io.WriteString(state, t.String())
}

// LogValue returns a slog group of currency and chain. It never shows the
// balance, contract address or raw bytes.
func (t TotalBalance) LogValue() slog.Value {
	return slog.GroupValue(
		slog.String("currency", string(t.Currency)),
		slog.String("chain", string(t.Chain)),
	)
}
