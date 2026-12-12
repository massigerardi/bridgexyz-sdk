package sandboxtest

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"sync"
	"testing"
	"time"

	"github.com/shopspring/decimal"

	"github.com/massigerardi/bridgexyz-sdk/internal/transport"
	"github.com/massigerardi/bridgexyz-sdk/shared"
)

const (
	// fundedAmount is the usdc amount the helper deposits.
	fundedAmount = "100.00"
	// fundedCurrency is the token the helper deposits.
	fundedCurrency = "usdc"
	// fundedChain is the chain of the funded wallet.
	fundedChain = "base"
	// fundAttempts bounds the wallet reads after the simulated deposit.
	fundAttempts = 30
	// fundDelay is the wait between two wallet reads.
	fundDelay = 2 * time.Second
	// fundTimeout bounds the whole helper: D-14's ~60 s poll (fundAttempts
	// reads fundDelay apart) plus request time.
	fundTimeout = 90 * time.Second
)

var (
	// fundedOnce funds the wallet once per test binary.
	fundedOnce sync.Once
	// fundedWallet is the cached funded wallet.
	fundedWallet Wallet
	// fundedErr is the cached failure of the first attempt.
	fundedErr error //nolint:errname // the cached first-attempt result, not a sentinel
)

// Wallet identifies a funded sandbox wallet.
type Wallet struct {
	// CustomerID is the id of the customer that owns the wallet.
	CustomerID string
	// ID is the id of the wallet.
	ID string
}

// walletCreateBody is the wallet create body, exactly {"chain":"base"}.
type walletCreateBody struct {
	Chain string `json:"chain"`
}

// depositBody is the simulate deposit body, exactly
// {"amount":"<amount>","currency":"usdc"}.
type depositBody struct {
	Amount   shared.Amount `json:"amount"`
	Currency string        `json:"currency"`
}

// walletBalances holds the only wallet fields the helper reads.
type walletBalances struct {
	ID       string `json:"id"`
	Chain    string `json:"chain"`
	Balances []struct {
		Balance  shared.Amount `json:"balance"`
		Currency string        `json:"currency"`
	} `json:"balances"`
}

// walletList holds the only wallet list field the helper reads.
type walletList struct {
	Data []walletBalances `json:"data"`
}

// usdc returns the wallet's usdc balance, or zero when it has none.
func (w walletBalances) usdc() decimal.Decimal {
	for _, balance := range w.Balances {
		if balance.Currency == fundedCurrency {
			return balance.Balance.Decimal
		}
	}
	return decimal.Zero
}

// FundedWallet returns a base wallet on ApprovedCustomer's customer, credited
// with a simulated 100.00 usdc deposit. There is one per test binary: it is
// created and funded on first use and left in the sandbox.
//
// The helper skips the test without BRIDGE_SANDBOX=1 or
// BRIDGE_SANDBOX_WRITE=1. A failed first attempt is cached and fails every
// caller. Its balance is shared, so a test that needs a controlled balance
// must create its own wallet.
func FundedWallet(t *testing.T) Wallet {
	t.Helper()
	client := Client(t)
	RequireWrite(t)
	customerID := ApprovedCustomer(t)
	fundedOnce.Do(func() {
		ctx, cancel := context.WithTimeout(context.Background(), fundTimeout)
		defer cancel()
		amount := shared.Amount{Decimal: decimal.RequireFromString(fundedAmount)}
		fundedWallet, fundedErr = fund(ctx, client, customerID, amount, IdempotencyKey(t), IdempotencyKey(t), fundAttempts, fundDelay)
	})
	if fundedErr != nil {
		t.Fatalf("sandbox test: funded wallet: %v", fundedErr)
	}
	t.Logf("sandbox test: funded wallet %s of customer %s", fundedWallet.ID, fundedWallet.CustomerID)
	return fundedWallet
}

// fund creates a base wallet for customerID with createKey, or reuses the
// customer's first base wallet when Bridge refuses the create with a 4xx. It
// deposits amount usdc with simulateKey and reads the wallet up to attempts
// times, delay apart, until its usdc balance has grown by amount. Errors never
// contain the keys.
func fund(ctx context.Context, client *transport.Client, customerID string, amount shared.Amount, createKey, simulateKey shared.IdempotencyKey, attempts int, delay time.Duration) (Wallet, error) {
	walletsPath := "/customers/" + url.PathEscape(customerID) + "/wallets"
	wallet, err := baseWallet(ctx, client, walletsPath, createKey)
	if err != nil {
		return Wallet{}, err
	}
	want := wallet.usdc().Add(amount.Decimal)
	walletPath := walletsPath + "/" + url.PathEscape(wallet.ID)
	body := depositBody{Amount: amount, Currency: fundedCurrency}
	if err := client.Post(ctx, walletPath+"/simulate_deposit", simulateKey, body, nil); err != nil {
		return Wallet{}, fmt.Errorf("bridge: sandbox funded wallet: simulate deposit into %s: %w", wallet.ID, err)
	}
	if err := awaitCredit(ctx, client, walletPath, want, attempts, delay); err != nil {
		return Wallet{}, err
	}
	return Wallet{CustomerID: customerID, ID: wallet.ID}, nil
}

// baseWallet creates a base wallet at walletsPath with createKey. When Bridge
// refuses the create with a 4xx, it returns the first base wallet of the
// customer's list instead.
func baseWallet(ctx context.Context, client *transport.Client, walletsPath string, createKey shared.IdempotencyKey) (walletBalances, error) {
	var created walletBalances
	err := client.Post(ctx, walletsPath, createKey, walletCreateBody{Chain: fundedChain}, &created)
	if apiErr, ok := errors.AsType[*shared.APIError](err); ok && apiErr.StatusCode >= 400 && apiErr.StatusCode < 500 {
		return listedBaseWallet(ctx, client, walletsPath)
	}
	if err != nil {
		return walletBalances{}, fmt.Errorf("bridge: sandbox funded wallet: create: %w", err)
	}
	if created.ID == "" {
		return walletBalances{}, errors.New("bridge: sandbox funded wallet: create returned no id")
	}
	return created, nil
}

// listedBaseWallet returns the first base wallet of the list at walletsPath.
func listedBaseWallet(ctx context.Context, client *transport.Client, walletsPath string) (walletBalances, error) {
	var list walletList
	if err := client.Get(ctx, walletsPath, url.Values{"limit": {"100"}}, &list); err != nil {
		return walletBalances{}, fmt.Errorf("bridge: sandbox funded wallet: list after refused create: %w", err)
	}
	for _, wallet := range list.Data {
		if wallet.Chain == fundedChain && wallet.ID != "" {
			return wallet, nil
		}
	}
	return walletBalances{}, errors.New("bridge: sandbox funded wallet: create refused and no base wallet listed")
}

// awaitCredit reads the wallet at walletPath up to attempts times, delay
// apart, and returns nil as soon as its usdc balance is at least want.
func awaitCredit(ctx context.Context, client *transport.Client, walletPath string, want decimal.Decimal, attempts int, delay time.Duration) error {
	for attempt := range attempts {
		if attempt > 0 {
			if err := wait(ctx, delay); err != nil {
				return fmt.Errorf("bridge: sandbox funded wallet: wait for credit: %w", err)
			}
		}
		var wallet walletBalances
		if err := client.Get(ctx, walletPath, nil, &wallet); err != nil {
			return fmt.Errorf("bridge: sandbox funded wallet: read: %w", err)
		}
		if wallet.usdc().GreaterThanOrEqual(want) {
			return nil
		}
	}
	return fmt.Errorf("bridge: sandbox funded wallet: usdc balance not credited after %d reads", attempts)
}
