package virtualaccounts_test

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"sync"
	"testing"
	"time"

	"github.com/massigerardi/bridgexyz-sdk/internal/sandboxtest"
	"github.com/massigerardi/bridgexyz-sdk/internal/transport"
	"github.com/massigerardi/bridgexyz-sdk/shared"
	"github.com/massigerardi/bridgexyz-sdk/virtualaccounts"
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
func sandboxService(t *testing.T) *virtualaccounts.Service {
	t.Helper()
	client := sandboxtest.Client(t)
	sandboxtest.RequireWrite(t)
	return virtualaccounts.NewService(client)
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

// usdParams returns usd to usdc on base into the Bridge wallet walletID.
func usdParams(walletID string) virtualaccounts.CreateParams {
	return virtualaccounts.CreateParams{
		Source:      virtualaccounts.Source{Currency: shared.CurrencyUSD},
		Destination: virtualaccounts.Destination{Currency: shared.CurrencyUSDC, PaymentRail: shared.PaymentRailBase, BridgeWalletID: walletID},
	}
}

// newSandboxVirtualAccount creates a fresh usd to usdc on base virtual
// account on sandboxtest.ApprovedCustomer's customer, into that customer's
// destination wallet, with a fresh key. It fails the test on any error.
func newSandboxVirtualAccount(t *testing.T) *virtualaccounts.VirtualAccount {
	t.Helper()
	service := sandboxService(t)
	customerID := sandboxtest.ApprovedCustomer(t)
	walletID, _ := sandboxDestinationWallet(t, customerID)
	account, err := service.Create(t.Context(), customerID, usdParams(walletID), sandboxtest.IdempotencyKey(t))
	if err != nil {
		t.Fatalf("sandbox test: create virtual account: %v", err)
	}
	t.Logf("sandbox test: virtual account %s of customer %s, status %s", account.ID, account.CustomerID, account.Status)
	return account
}

const (
	// endorsedReads bounds the customer reads after the simulated approval.
	endorsedReads = 5
	// endorsedReadDelay is the wait between two customer reads.
	endorsedReadDelay = 500 * time.Millisecond
)

var (
	// endorsedMutex guards endorsedCustomers.
	endorsedMutex sync.Mutex
	// endorsedCustomers caches, per endorsement, the first attempt's
	// customer id or failure.
	endorsedCustomers = map[shared.Endorsement]endorsedResult{}
)

// endorsedResult is the cached outcome of one endorsed customer create.
type endorsedResult struct {
	id  string
	err error
}

// endorsedCustomerBody is the sandboxtest.ApprovedCustomer individual with an
// extra endorsement.
type endorsedCustomerBody struct {
	Type               string               `json:"type"`
	FirstName          string               `json:"first_name"`
	LastName           string               `json:"last_name"`
	Email              string               `json:"email"`
	ResidentialAddress shared.Address       `json:"residential_address"`
	Endorsements       []shared.Endorsement `json:"endorsements"`
}

// customerStatus holds the only customer fields the helper reads.
type customerStatus struct {
	ID     string `json:"id"`
	Status string `json:"status"`
}

// endorsedCustomer returns the id of an active sandbox customer created like
// sandboxtest.ApprovedCustomer but with endorsement requested alongside base.
// There is one per endorsement per test binary; a failed first attempt is
// cached and fails every caller.
func endorsedCustomer(t *testing.T, endorsement shared.Endorsement) string {
	t.Helper()
	client := sandboxtest.Client(t)
	sandboxtest.RequireWrite(t)
	endorsedMutex.Lock()
	defer endorsedMutex.Unlock()
	result, cached := endorsedCustomers[endorsement]
	if !cached {
		result.id, result.err = createEndorsedCustomer(t, client, endorsement)
		endorsedCustomers[endorsement] = result
	}
	if result.err != nil {
		t.Fatalf("sandbox test: %s customer: %v", endorsement, result.err)
	}
	t.Logf("sandbox test: %s customer %s", endorsement, result.id)
	return result.id
}

// createEndorsedCustomer creates the individual, simulates its KYC approval
// and reads it back until its status is active.
func createEndorsedCustomer(t *testing.T, client *transport.Client, endorsement shared.Endorsement) (string, error) {
	ctx := t.Context()
	body := endorsedCustomerBody{
		Type: "individual", FirstName: "Sandbox", LastName: "Tester", Email: sandboxtest.UniqueEmail(t),
		ResidentialAddress: shared.Address{StreetLine1: "1 Test Street", City: "San Francisco", Subdivision: "CA", PostalCode: "94105", Country: "USA"},
		Endorsements:       []shared.Endorsement{shared.EndorsementBase, endorsement},
	}
	var created customerStatus
	if err := client.Post(ctx, "/customers", sandboxtest.IdempotencyKey(t), body, &created); err != nil {
		return "", fmt.Errorf("create: %w", err)
	}
	if created.ID == "" {
		return "", errors.New("create returned no id")
	}
	customerPath := "/customers/" + url.PathEscape(created.ID)
	if err := client.PostBodiless(ctx, customerPath+"/simulate_kyc_approval", sandboxtest.IdempotencyKey(t), nil); err != nil {
		return "", fmt.Errorf("simulate approval of %s: %w", created.ID, err)
	}
	return created.ID, awaitActive(ctx, client, customerPath)
}

// awaitActive reads the customer at customerPath up to endorsedReads times,
// endorsedReadDelay apart, until its status is active.
func awaitActive(ctx context.Context, client *transport.Client, customerPath string) error {
	var customer customerStatus
	for attempt := range endorsedReads {
		if attempt > 0 {
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-time.After(endorsedReadDelay):
			}
		}
		if err := client.Get(ctx, customerPath, nil, &customer); err != nil {
			return fmt.Errorf("read: %w", err)
		}
		if customer.Status == "active" {
			return nil
		}
	}
	return fmt.Errorf("status %q after %d reads, want active", customer.Status, endorsedReads)
}
