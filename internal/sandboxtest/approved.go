package sandboxtest

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"sync"
	"testing"
	"time"

	"github.com/massigerardi/bridgexyz-sdk/internal/transport"
	"github.com/massigerardi/bridgexyz-sdk/shared"
)

const (
	// approvalAttempts bounds the customer reads after the simulated
	// approval. Blinx observed active about 0.4 s after simulate.
	approvalAttempts = 5
	// approvalDelay is the wait between two customer reads.
	approvalDelay = 500 * time.Millisecond
	// statusActive is the customer status of an approved customer.
	statusActive = "active"
)

var (
	// approvedOnce creates the approved customer once per test binary.
	approvedOnce sync.Once
	// approvedID is the cached approved customer's id.
	approvedID string
	// approvedErr is the cached failure of the first attempt.
	approvedErr error //nolint:errname // the cached first-attempt result, not a sentinel
	// approvedCustomerAddress is the US address shape the Phase 3 sandbox
	// customer create accepted. External account create refuses a customer
	// without an address with missing_address_data (CD-46).
	approvedCustomerAddress = shared.Address{StreetLine1: "1 Test Street", City: "San Francisco", Subdivision: "CA", PostalCode: "94105", Country: "USA"}
)

// approvedCustomerBody is the individual the helper creates: the minimal D-13
// individual plus a residential address (FND-21, CD-46).
type approvedCustomerBody struct {
	Type               string         `json:"type"`
	FirstName          string         `json:"first_name"`
	LastName           string         `json:"last_name"`
	Email              string         `json:"email"`
	ResidentialAddress shared.Address `json:"residential_address"`
	Endorsements       []string       `json:"endorsements"`
}

// customerStatus holds the only customer fields the helper reads.
type customerStatus struct {
	ID     string `json:"id"`
	Status string `json:"status"`
}

// ApprovedCustomer returns the id of a KYC-approved sandbox customer (status
// active) with a US residential address and only the base endorsement. There
// is one per test binary: it is created on first use and left in the sandbox,
// identifiable by its sdk-test- email.
//
// The helper skips the test without BRIDGE_SANDBOX=1 or
// BRIDGE_SANDBOX_WRITE=1. A failed first attempt is cached and fails every
// caller. Tests that change customer state must create their own customer.
func ApprovedCustomer(t *testing.T) string {
	t.Helper()
	client := Client(t)
	RequireWrite(t)
	approvedOnce.Do(func() {
		ctx, cancel := context.WithTimeout(context.Background(), timeout)
		defer cancel()
		approvedID, approvedErr = approve(ctx, client, UniqueEmail(t), IdempotencyKey(t), IdempotencyKey(t), approvalAttempts, approvalDelay)
	})
	if approvedErr != nil {
		t.Fatalf("sandbox test: approved customer: %v", approvedErr)
	}
	t.Logf("sandbox test: approved customer %s", approvedID)
	return approvedID
}

// approve creates the D-13 individual plus a residential address with
// createKey, simulates its KYC approval with simulateKey and reads it back up
// to attempts times, delay apart, until its status is exactly active. It
// returns the customer id. Errors never contain email or the keys.
func approve(ctx context.Context, client *transport.Client, email string, createKey, simulateKey shared.IdempotencyKey, attempts int, delay time.Duration) (string, error) {
	body := approvedCustomerBody{Type: "individual", FirstName: "Sandbox", LastName: "Tester", Email: email, ResidentialAddress: approvedCustomerAddress, Endorsements: []string{"base"}}
	var created customerStatus
	if err := client.Post(ctx, "/customers", createKey, body, &created); err != nil {
		return "", fmt.Errorf("bridge: sandbox approved customer: create: %w", err)
	}
	if created.ID == "" {
		return "", errors.New("bridge: sandbox approved customer: create returned no id")
	}
	customerPath := "/customers/" + url.PathEscape(created.ID)
	if err := client.PostBodiless(ctx, customerPath+"/simulate_kyc_approval", simulateKey, nil); err != nil {
		return "", fmt.Errorf("bridge: sandbox approved customer: simulate approval of %s: %w", created.ID, err)
	}
	if err := awaitActive(ctx, client, customerPath, attempts, delay); err != nil {
		return "", err
	}
	return created.ID, nil
}

// awaitActive reads the customer at customerPath up to attempts times, delay
// apart, and returns nil as soon as its status is exactly active.
func awaitActive(ctx context.Context, client *transport.Client, customerPath string, attempts int, delay time.Duration) error {
	var customer customerStatus
	for attempt := range attempts {
		if attempt > 0 {
			if err := wait(ctx, delay); err != nil {
				return fmt.Errorf("bridge: sandbox approved customer: wait for approval: %w", err)
			}
		}
		if err := client.Get(ctx, customerPath, nil, &customer); err != nil {
			return fmt.Errorf("bridge: sandbox approved customer: read: %w", err)
		}
		if customer.Status == statusActive {
			return nil
		}
	}
	return fmt.Errorf("bridge: sandbox approved customer: status %q after %d reads, want active", customer.Status, attempts)
}

// wait blocks for delay or until ctx is done, and returns ctx's error in the
// second case.
func wait(ctx context.Context, delay time.Duration) error {
	timer := time.NewTimer(delay)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}
