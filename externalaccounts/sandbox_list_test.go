package externalaccounts_test

import (
	"errors"
	"net/http"
	"net/url"
	"slices"
	"sync"
	"testing"
	"time"

	"github.com/massigerardi/bridgexyz-sdk/externalaccounts"
	"github.com/massigerardi/bridgexyz-sdk/internal/sandboxtest"
	"github.com/massigerardi/bridgexyz-sdk/internal/transport"
	"github.com/massigerardi/bridgexyz-sdk/shared"
)

const (
	// listAttempts and listDelay bound the re-reads of a list that may lag a
	// just-created external account. The SDK itself never retries.
	listAttempts = 5
	listDelay    = 500 * time.Millisecond
	// acrossItems is how many items TestSandboxListAcrossCustomers reads.
	acrossItems = 3
)

// queryRecorder is an http.RoundTripper that records each request's query
// and sends it with http.DefaultTransport.
type queryRecorder struct {
	mu      sync.Mutex
	queries []url.Values
}

func (r *queryRecorder) RoundTrip(req *http.Request) (*http.Response, error) {
	r.mu.Lock()
	r.queries = append(r.queries, req.URL.Query())
	r.mu.Unlock()
	return http.DefaultTransport.RoundTrip(req)
}

// recorded returns the queries recorded so far, in order.
func (r *queryRecorder) recorded() []url.Values {
	r.mu.Lock()
	defer r.mu.Unlock()
	return slices.Clone(r.queries)
}

// recordingService returns a sandbox Service whose requests go through
// recorder.
func recordingService(t *testing.T, recorder *queryRecorder) *externalaccounts.Service {
	t.Helper()
	client, err := transport.New(sandboxtest.APIKey(t), true, &http.Client{Timeout: 30 * time.Second, Transport: recorder})
	if err != nil {
		t.Fatalf("transport.New: %v", err)
	}
	return externalaccounts.NewService(client)
}

func TestSandboxList(t *testing.T) {
	service := sandboxService(t)
	customerID := sandboxtest.ApprovedCustomer(t)
	created := []string{createSandboxIBAN(t, service, customerID, listIBANs[0]), createSandboxIBAN(t, service, customerID, listIBANs[1])}
	listUntilFound(t, service, customerID, created)

	page, err := service.List(t.Context(), customerID, externalaccounts.ListParams{CursorParams: shared.CursorParams{Limit: 1}})
	if err != nil {
		t.Fatalf("List with limit 1: %v", err)
	}
	t.Logf("List with limit 1: count %d, ids %v", page.Count, accountIDs(page.Data))
	if len(page.Data) != 1 {
		t.Errorf("List with limit 1 returned %d items, want 1", len(page.Data))
	}

	recorder := &queryRecorder{}
	var iterated []string
	for account, err := range recordingService(t, recorder).All(t.Context(), customerID, externalaccounts.ListParams{CursorParams: shared.CursorParams{Limit: 1}}) {
		if err != nil {
			t.Fatalf("All: %v", err)
		}
		iterated = append(iterated, account.ID)
	}
	t.Logf("All with limit 1: ids %v", iterated)
	for _, id := range created {
		if !slices.Contains(iterated, id) {
			t.Errorf("All ids = %v, want them to contain %s", iterated, id)
		}
	}
	if compacted := slices.Compact(slices.Sorted(slices.Values(iterated))); len(compacted) != len(iterated) {
		t.Errorf("All yielded an id twice: %v", iterated)
	}
	queries := recorder.recorded()
	if len(queries) < 2 {
		t.Fatalf("All sent %d requests, want at least 2", len(queries))
	}
	if got := queries[1].Get("starting_after"); got != iterated[0] {
		t.Errorf("second request starting_after = %q, want the first item's id %s", got, iterated[0])
	}
}

func TestSandboxListAcrossCustomers(t *testing.T) {
	sandboxService(t)
	recorder := &queryRecorder{}

	var ids []string
	var iterationErr error
	for account, err := range recordingService(t, recorder).AllAcrossCustomers(t.Context(), externalaccounts.ListParams{CursorParams: shared.CursorParams{Limit: 1}}) {
		if err != nil {
			iterationErr = err
			break
		}
		ids = append(ids, account.ID)
		if len(ids) == acrossItems {
			break
		}
	}
	t.Logf("AllAcrossCustomers with limit 1: %d requests, ids %v, error %v", len(recorder.recorded()), ids, iterationErr)
	if iterationErr != nil {
		// A cursor Bridge ignores repeats the first page, which the
		// iterator reports as a stalled cursor (CD-51).
		if !errors.Is(iterationErr, shared.ErrCursorStalled) {
			t.Fatalf("AllAcrossCustomers: %v, want nil or shared.ErrCursorStalled", iterationErr)
		}
		return
	}
	if len(ids) != acrossItems {
		t.Fatalf("AllAcrossCustomers yielded %d ids, want %d", len(ids), acrossItems)
	}
	if compacted := slices.Compact(slices.Sorted(slices.Values(ids))); len(compacted) != len(ids) {
		t.Errorf("AllAcrossCustomers yielded an id twice: %v", ids)
	}
	queries := recorder.recorded()
	if got := queries[1].Get("starting_after"); got != ids[0] {
		t.Errorf("second request starting_after = %q, want the first item's id %s", got, ids[0])
	}
}

// listIBANs are the account numbers of the two accounts TestSandboxList
// creates. Bridge refuses a second account with the same IBAN on one customer
// with 400 duplicate_external_account, so they differ from each other and
// from TestSandboxCreateIBAN's.
var listIBANs = [2]string{"DE62370400440532013001", "DE35370400440532013002"}

// createSandboxIBAN creates an account like TestSandboxCreateIBAN's, with
// accountNumber as its IBAN, on customerID and returns its id.
func createSandboxIBAN(t *testing.T, service *externalaccounts.Service, customerID, accountNumber string) string {
	t.Helper()
	account, err := service.Create(t.Context(), customerID, &externalaccounts.IBANParams{
		AccountOwnerName: sandboxOwner,
		OwnerDetails:     sandboxIndividual,
		IBAN:             externalaccounts.IBANInput{AccountNumber: accountNumber, BIC: "DEUTDEFF", Country: "DEU"},
	}, sandboxtest.IdempotencyKey(t))
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	t.Logf("created external account %s", account.ID)
	return account.ID
}

// listUntilFound lists the customer's accounts up to listAttempts times,
// listDelay apart, until every id in wantIDs is on the first page, since the
// list may lag a just-created account.
func listUntilFound(t *testing.T, service *externalaccounts.Service, customerID string, wantIDs []string) {
	t.Helper()
	for attempt := range listAttempts {
		if attempt > 0 {
			time.Sleep(listDelay)
		}
		page, err := service.List(t.Context(), customerID, externalaccounts.ListParams{})
		if err != nil {
			t.Fatalf("List: %v", err)
		}
		ids := accountIDs(page.Data)
		if !slices.ContainsFunc(wantIDs, func(id string) bool { return !slices.Contains(ids, id) }) {
			t.Logf("List found %v: count %d after %d reads", wantIDs, page.Count, attempt+1)
			return
		}
	}
	t.Fatalf("List: %v still missing after %d reads", wantIDs, listAttempts)
}
