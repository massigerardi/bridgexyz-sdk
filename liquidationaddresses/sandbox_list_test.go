package liquidationaddresses_test

import (
	"encoding/json"
	"errors"
	"maps"
	"net/http"
	"net/url"
	"slices"
	"sync"
	"testing"
	"time"

	"github.com/massigerardi/bridgexyz-sdk/internal/sandboxtest"
	"github.com/massigerardi/bridgexyz-sdk/internal/transport"
	"github.com/massigerardi/bridgexyz-sdk/liquidationaddresses"
	"github.com/massigerardi/bridgexyz-sdk/shared"
)

const (
	// acrossItems is how many items TestSandboxListAcrossCustomers reads.
	acrossItems = 3
	// listAccountNumber is the US account number of the account
	// TestSandboxList creates. It differs from sharedAccountNumber so a
	// duplicate_external_account refusal cannot hit it.
	listAccountNumber = "1234567891"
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
func recordingService(t *testing.T, recorder *queryRecorder) *liquidationaddresses.Service {
	t.Helper()
	client, err := transport.New(sandboxtest.APIKey(t), true, &http.Client{Timeout: 30 * time.Second, Transport: recorder})
	if err != nil {
		t.Fatalf("transport.New: %v", err)
	}
	return liquidationaddresses.NewService(client)
}

// logItemKeys logs the sorted top-level keys of address's response bytes,
// never their values.
func logItemKeys(t *testing.T, name string, address liquidationaddresses.LiquidationAddress) {
	t.Helper()
	var item map[string]json.RawMessage
	if err := json.Unmarshal(address.RawJSON(), &item); err != nil {
		t.Fatalf("decode %s item: %v", name, err)
	}
	t.Logf("%s item keys: %v", name, slices.Sorted(maps.Keys(item)))
}

// assertDistinct fails if ids holds an id twice.
func assertDistinct(t *testing.T, name string, ids []string) {
	t.Helper()
	if compacted := slices.Compact(slices.Sorted(slices.Values(ids))); len(compacted) != len(ids) {
		t.Errorf("%s yielded an id twice: %v", name, ids)
	}
}

// createListAddresses creates a fresh usd US external account for
// customerID and one liquidation address to it on each of base and
// ethereum, and returns the address ids. The fresh account keeps the
// addresses clear of CD-80's duplicate address refusal, and its own account
// number keeps it clear of the duplicate_external_account refusal.
func createListAddresses(t *testing.T, service *liquidationaddresses.Service, customerID string) []string {
	t.Helper()
	externalAccountID, err := createUSExternalAccount(t.Context(), sandboxtest.Client(t), customerID, listAccountNumber, sandboxtest.IdempotencyKey(t))
	if err != nil {
		t.Fatalf("external account: %v", err)
	}
	t.Logf("created external account %s", externalAccountID)
	var ids []string
	for _, chain := range []shared.Chain{shared.ChainBase, shared.ChainEthereum} {
		address, err := service.Create(t.Context(), customerID, externalAccountSandboxParams(externalAccountID, chain), sandboxtest.IdempotencyKey(t))
		if err != nil {
			t.Fatalf("Create on %s: %v", chain, err)
		}
		t.Logf("created liquidation address %s on %s", address.ID, address.Chain)
		ids = append(ids, address.ID)
	}
	return ids
}

func TestSandboxList(t *testing.T) {
	service := sandboxService(t)
	customerID := sandboxtest.ApprovedCustomer(t)
	created := createListAddresses(t, service, customerID)

	page, err := service.List(t.Context(), customerID, liquidationaddresses.ListParams{CursorParams: shared.CursorParams{Limit: 1}})
	if err != nil {
		t.Fatalf("List with limit 1: %v", err)
	}
	t.Logf("List with limit 1: count %d, %d items", page.Count, len(page.Data))
	if len(page.Data) != 1 {
		t.Fatalf("List with limit 1 returned %d items, want 1", len(page.Data))
	}
	logItemKeys(t, "List", page.Data[0])

	recorder := &queryRecorder{}
	var iterated []string
	for address, err := range recordingService(t, recorder).All(t.Context(), customerID, liquidationaddresses.ListParams{CursorParams: shared.CursorParams{Limit: 1}}) {
		if err != nil {
			t.Fatalf("All: %v", err)
		}
		iterated = append(iterated, address.ID)
	}
	t.Logf("All with limit 1: %d requests, %d ids, first ids %v", len(recorder.recorded()), len(iterated), iterated[:min(len(iterated), 3)])
	for _, id := range created {
		if !slices.Contains(iterated, id) {
			t.Errorf("All ids = %v, want them to contain %s", iterated, id)
		}
	}
	assertDistinct(t, "All", iterated)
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
	for address, err := range recordingService(t, recorder).AllAcrossCustomers(t.Context(), liquidationaddresses.ListParams{CursorParams: shared.CursorParams{Limit: 1}}) {
		if err != nil {
			iterationErr = err
			break
		}
		if len(ids) == 0 {
			logItemKeys(t, "AllAcrossCustomers", address)
		}
		ids = append(ids, address.ID)
		if len(ids) == acrossItems {
			break
		}
	}
	t.Logf("AllAcrossCustomers with limit 1: %d requests, ids %v, error %v", len(recorder.recorded()), ids, iterationErr)
	if iterationErr != nil {
		// A cursor Bridge ignores repeats the first page, which the
		// iterator reports as a stalled cursor (CD-86).
		if !errors.Is(iterationErr, shared.ErrCursorStalled) {
			t.Fatalf("AllAcrossCustomers: %v, want nil or shared.ErrCursorStalled", iterationErr)
		}
		return
	}
	if len(ids) != acrossItems {
		t.Fatalf("AllAcrossCustomers yielded %d ids, want %d", len(ids), acrossItems)
	}
	assertDistinct(t, "AllAcrossCustomers", ids)
	queries := recorder.recorded()
	if got := queries[1].Get("starting_after"); got != ids[0] {
		t.Errorf("second request starting_after = %q, want the first item's id %s", got, ids[0])
	}
}
