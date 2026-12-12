package staticmemos_test

import (
	"net/http"
	"net/url"
	"slices"
	"sync"
	"testing"
	"time"

	"github.com/massigerardi/bridgexyz-sdk/internal/sandboxtest"
	"github.com/massigerardi/bridgexyz-sdk/internal/transport"
	"github.com/massigerardi/bridgexyz-sdk/shared"
	"github.com/massigerardi/bridgexyz-sdk/staticmemos"
)

// acrossItems is how many items TestSandboxListAcrossCustomers reads.
const acrossItems = 3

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
func recordingService(t *testing.T, recorder *queryRecorder) *staticmemos.Service {
	t.Helper()
	client, err := transport.New(sandboxtest.APIKey(t), true, &http.Client{Timeout: 30 * time.Second, Transport: recorder})
	if err != nil {
		t.Fatalf("transport.New: %v", err)
	}
	return staticmemos.NewService(client)
}

// newSandboxMemo creates a static memo for customerID into its sandbox
// destination wallet and returns its id.
func newSandboxMemo(t *testing.T, service *staticmemos.Service, customerID string) string {
	t.Helper()
	_, address := sandboxDestinationWallet(t, customerID)
	memo, err := service.Create(t.Context(), customerID, sandboxParams(address), sandboxtest.IdempotencyKey(t))
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	t.Logf("sandbox test: created static memo %s", memo.ID)
	return memo.ID
}

// iterateAll ranges over All for customerID with params and returns the ids
// and statuses it yields, failing the test on any error.
func iterateAll(t *testing.T, service *staticmemos.Service, customerID string, params staticmemos.ListParams) (ids []string, statuses []shared.VirtualAccountActivationStatus) {
	t.Helper()
	for memo, err := range service.All(t.Context(), customerID, params) {
		if err != nil {
			t.Fatalf("All: %v", err)
		}
		ids = append(ids, memo.ID)
		statuses = append(statuses, memo.Status)
	}
	t.Logf("All with status %q, limit %d: ids %v, statuses %v", params.Status, params.Limit, ids, statuses)
	return ids, statuses
}

// assertDistinct fails if ids holds an id twice.
func assertDistinct(t *testing.T, ids []string) {
	t.Helper()
	if compacted := slices.Compact(slices.Sorted(slices.Values(ids))); len(compacted) != len(ids) {
		t.Errorf("an id was yielded twice: %v", ids)
	}
}

// assertOnlyStatus fails unless every status in statuses is want.
func assertOnlyStatus(t *testing.T, statuses []shared.VirtualAccountActivationStatus, want shared.VirtualAccountActivationStatus) {
	t.Helper()
	for _, status := range statuses {
		if status != want {
			t.Errorf("statuses = %v, want only %s", statuses, want)
			return
		}
	}
}

func TestSandboxList(t *testing.T) {
	service := sandboxService(t)
	customerID := sandboxtest.ApprovedCustomer(t)
	created := []string{newSandboxMemo(t, service, customerID), newSandboxMemo(t, service, customerID)}

	page, err := service.List(t.Context(), customerID, staticmemos.ListParams{CursorParams: shared.CursorParams{Limit: 1}})
	if err != nil {
		t.Fatalf("List with limit 1: %v", err)
	}
	t.Logf("List with limit 1: count %d, %d items", page.Count, len(page.Data))
	if len(page.Data) != 1 {
		t.Errorf("List with limit 1 returned %d items, want 1", len(page.Data))
	}

	ids, _ := iterateAll(t, service, customerID, staticmemos.ListParams{CursorParams: shared.CursorParams{Limit: 1}})
	for _, id := range created {
		if !slices.Contains(ids, id) {
			t.Errorf("All ids = %v, want them to contain %s", ids, id)
		}
	}
	assertDistinct(t, ids)
}

func TestSandboxListStatus(t *testing.T) {
	service := sandboxService(t)
	customerID := sandboxtest.ApprovedCustomer(t)
	created := newSandboxMemo(t, service, customerID)

	ids, statuses := iterateAll(t, service, customerID, staticmemos.ListParams{
		Status: shared.VirtualAccountActivationStatusActivated, CursorParams: shared.CursorParams{Limit: 100},
	})
	if !slices.Contains(ids, created) {
		t.Errorf("activated ids = %v, want them to contain %s", ids, created)
	}
	assertOnlyStatus(t, statuses, shared.VirtualAccountActivationStatusActivated)

	// No endpoint deactivates a static memo, so the page may be empty.
	page, err := service.List(t.Context(), customerID, staticmemos.ListParams{Status: shared.VirtualAccountActivationStatusDeactivated})
	if err != nil {
		t.Fatalf("List with status deactivated: %v", err)
	}
	statuses = nil
	for _, memo := range page.Data {
		statuses = append(statuses, memo.Status)
	}
	t.Logf("List with status deactivated: count %d, statuses %v", page.Count, statuses)
	assertOnlyStatus(t, statuses, shared.VirtualAccountActivationStatusDeactivated)
}

func TestSandboxListAcrossCustomers(t *testing.T) {
	sandboxService(t)
	recorder := &queryRecorder{}
	params := staticmemos.ListParams{Status: shared.VirtualAccountActivationStatusActivated, CursorParams: shared.CursorParams{Limit: 1}}

	var ids, customerIDs []string
	var statuses []shared.VirtualAccountActivationStatus
	var iterationErr error
	for memo, err := range recordingService(t, recorder).AllAcrossCustomers(t.Context(), params) {
		if err != nil {
			iterationErr = err
			break
		}
		ids = append(ids, memo.ID)
		customerIDs = append(customerIDs, memo.CustomerID)
		statuses = append(statuses, memo.Status)
		if len(ids) == acrossItems {
			break
		}
	}
	t.Logf("AllAcrossCustomers with status activated, limit 1: %d requests, ids %v, customer ids %v, statuses %v, error %v",
		len(recorder.recorded()), ids, customerIDs, statuses, iterationErr)
	assertOnlyStatus(t, statuses, shared.VirtualAccountActivationStatusActivated)
	if iterationErr != nil {
		t.Fatalf("AllAcrossCustomers: %v", iterationErr)
	}
	if len(ids) != acrossItems {
		t.Fatalf("AllAcrossCustomers yielded %d ids, want %d", len(ids), acrossItems)
	}
	assertDistinct(t, ids)
	queries := recorder.recorded()
	if got := queries[1].Get("starting_after"); got != ids[0] {
		t.Errorf("second request starting_after = %q, want the first item's id %s", got, ids[0])
	}
	for index, query := range queries {
		if got := query.Get("status"); got != string(shared.VirtualAccountActivationStatusActivated) {
			t.Errorf("request %d status = %q, want activated", index, got)
		}
	}
}
