package externalaccounts_test

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"sync"
	"testing"
	"time"

	"github.com/massigerardi/bridgexyz-sdk/externalaccounts"
	"github.com/massigerardi/bridgexyz-sdk/internal/sandboxtest"
	"github.com/massigerardi/bridgexyz-sdk/internal/transport"
	"github.com/massigerardi/bridgexyz-sdk/shared"
)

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

// sandboxService skips the test unless sandbox writes are enabled, and
// returns a Service on the sandbox client.
func sandboxService(t *testing.T) *externalaccounts.Service {
	t.Helper()
	sandboxtest.RequireWrite(t)
	return externalaccounts.NewService(sandboxtest.Client(t))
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
