package staticmemos_test

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"sync"
	"testing"

	"github.com/massigerardi/bridgexyz-sdk/internal/sandboxtest"
	"github.com/massigerardi/bridgexyz-sdk/internal/transport"
	"github.com/massigerardi/bridgexyz-sdk/shared"
	"github.com/massigerardi/bridgexyz-sdk/staticmemos"
)

// destinationChain is the chain of every sandbox destination wallet.
const destinationChain = "base"

var (
	// destinationMutex guards destinationWallets.
	destinationMutex sync.Mutex
	// destinationWallets caches, per customer id, the first attempt's
	// wallet or failure.
	destinationWallets = map[string]destinationResult{}
)

// destinationResult is the cached outcome of one destination wallet lookup.
type destinationResult struct {
	wallet sandboxWallet
	err    error
}

// sandboxWallet holds the only wallet fields the helpers read.
type sandboxWallet struct {
	ID      string `json:"id"`
	Chain   string `json:"chain"`
	Address string `json:"address"`
}

// sandboxWalletList holds the only wallet list field the helpers read.
type sandboxWalletList struct {
	Data []sandboxWallet `json:"data"`
}

// sandboxService skips the test unless sandbox reads and writes are enabled,
// and returns a Service backed by the sandbox client. The read gate runs
// first, so without any flag the skip message names BRIDGE_SANDBOX=1.
func sandboxService(t *testing.T) *staticmemos.Service {
	t.Helper()
	client := sandboxtest.Client(t)
	sandboxtest.RequireWrite(t)
	return staticmemos.NewService(client)
}

// sandboxDestinationWallet returns the id and address of a base wallet of
// customerID, created on first use or, when Bridge refuses the create with a
// 4xx, the customer's first listed base wallet. There is one per customer per
// test binary; a failed first attempt is cached and fails every caller.
func sandboxDestinationWallet(t *testing.T, customerID string) (id, address string) {
	t.Helper()
	client := sandboxtest.Client(t)
	sandboxtest.RequireWrite(t)
	destinationMutex.Lock()
	defer destinationMutex.Unlock()
	result, cached := destinationWallets[customerID]
	if !cached {
		result.wallet, result.err = baseWallet(t.Context(), client, customerID, sandboxtest.IdempotencyKey(t))
		destinationWallets[customerID] = result
	}
	if result.err != nil {
		t.Fatalf("sandbox test: destination wallet of %s: %v", customerID, result.err)
	}
	t.Logf("sandbox test: destination wallet %s of customer %s", result.wallet.ID, customerID)
	return result.wallet.ID, result.wallet.Address
}

// baseWallet creates a base wallet for customerID with createKey, or returns
// the customer's first listed base wallet when Bridge refuses the create with
// a 4xx. Errors never contain the key.
func baseWallet(ctx context.Context, client *transport.Client, customerID string, createKey shared.IdempotencyKey) (sandboxWallet, error) {
	walletsPath := "/customers/" + url.PathEscape(customerID) + "/wallets"
	var created sandboxWallet
	err := client.Post(ctx, walletsPath, createKey, map[string]string{"chain": destinationChain}, &created)
	if apiErr, ok := errors.AsType[*shared.APIError](err); ok && apiErr.StatusCode >= 400 && apiErr.StatusCode < 500 {
		return listedBaseWallet(ctx, client, walletsPath)
	}
	if err != nil {
		return sandboxWallet{}, fmt.Errorf("create: %w", err)
	}
	if created.ID == "" {
		return sandboxWallet{}, errors.New("create returned no id")
	}
	return created, nil
}

// listedBaseWallet returns the first base wallet of the list at walletsPath.
func listedBaseWallet(ctx context.Context, client *transport.Client, walletsPath string) (sandboxWallet, error) {
	var list sandboxWalletList
	if err := client.Get(ctx, walletsPath, url.Values{"limit": {"100"}}, &list); err != nil {
		return sandboxWallet{}, fmt.Errorf("list after refused create: %w", err)
	}
	for _, wallet := range list.Data {
		if wallet.Chain == destinationChain && wallet.ID != "" {
			return wallet, nil
		}
	}
	return sandboxWallet{}, errors.New("create refused and no base wallet listed")
}

// sandboxParams returns usd to usdc on base into the address address.
func sandboxParams(address string) staticmemos.CreateParams {
	return staticmemos.CreateParams{
		Source:      staticmemos.Source{Currency: shared.CurrencyUSD},
		Destination: staticmemos.Destination{Currency: shared.CurrencyUSDC, PaymentRail: shared.PaymentRailBase, Address: address},
	}
}
