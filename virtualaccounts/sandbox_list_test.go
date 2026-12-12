package virtualaccounts_test

import (
	"errors"
	"net/http"
	"net/url"
	"slices"
	"sync"
	"testing"
	"time"

	"github.com/massigerardi/bridgexyz-sdk/internal/sandboxtest"
	"github.com/massigerardi/bridgexyz-sdk/internal/transport"
	"github.com/massigerardi/bridgexyz-sdk/shared"
	"github.com/massigerardi/bridgexyz-sdk/virtualaccounts"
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
func recordingService(t *testing.T, recorder *queryRecorder) *virtualaccounts.Service {
	t.Helper()
	client, err := transport.New(sandboxtest.APIKey(t), true, &http.Client{Timeout: 30 * time.Second, Transport: recorder})
	if err != nil {
		t.Fatalf("transport.New: %v", err)
	}
	return virtualaccounts.NewService(client)
}

// iterateAll ranges over All for customerID with params and returns the ids
// and statuses it yields, failing the test on any error.
func iterateAll(t *testing.T, service *virtualaccounts.Service, customerID string, params virtualaccounts.ListParams) (ids []string, statuses []shared.VirtualAccountActivationStatus) {
	t.Helper()
	for account, err := range service.All(t.Context(), customerID, params) {
		if err != nil {
			t.Fatalf("All: %v", err)
		}
		ids = append(ids, account.ID)
		statuses = append(statuses, account.Status)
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
	created := []string{newSandboxVirtualAccount(t).ID, newSandboxVirtualAccount(t).ID}
	customerID := sandboxtest.ApprovedCustomer(t)

	page, err := service.List(t.Context(), customerID, virtualaccounts.ListParams{CursorParams: shared.CursorParams{Limit: 1}})
	if err != nil {
		t.Fatalf("List with limit 1: %v", err)
	}
	t.Logf("List with limit 1: count %d, %d items", page.Count, len(page.Data))
	if len(page.Data) != 1 {
		t.Errorf("List with limit 1 returned %d items, want 1", len(page.Data))
	}

	ids, _ := iterateAll(t, service, customerID, virtualaccounts.ListParams{CursorParams: shared.CursorParams{Limit: 1}})
	for _, id := range created {
		if !slices.Contains(ids, id) {
			t.Errorf("All ids = %v, want them to contain %s", ids, id)
		}
	}
	assertDistinct(t, ids)
}

func TestSandboxListStatus(t *testing.T) {
	service := sandboxService(t)
	deactivated := newSandboxVirtualAccount(t).ID
	customerID := sandboxtest.ApprovedCustomer(t)
	deactivatePath := "/customers/" + url.PathEscape(customerID) + "/virtual_accounts/" + url.PathEscape(deactivated) + "/deactivate"
	if err := sandboxtest.Client(t).PostBodiless(t.Context(), deactivatePath, sandboxtest.IdempotencyKey(t), nil); err != nil {
		t.Fatalf("deactivate %s: %v", deactivated, err)
	}
	t.Logf("sandbox test: deactivated virtual account %s", deactivated)

	ids, statuses := iterateAll(t, service, customerID, virtualaccounts.ListParams{
		Status: shared.VirtualAccountActivationStatusDeactivated, CursorParams: shared.CursorParams{Limit: 100},
	})
	if !slices.Contains(ids, deactivated) {
		t.Errorf("deactivated ids = %v, want them to contain %s", ids, deactivated)
	}
	assertOnlyStatus(t, statuses, shared.VirtualAccountActivationStatusDeactivated)

	ids, statuses = iterateAll(t, service, customerID, virtualaccounts.ListParams{
		Status: shared.VirtualAccountActivationStatusActivated, CursorParams: shared.CursorParams{Limit: 100},
	})
	if slices.Contains(ids, deactivated) {
		t.Errorf("activated ids = %v, want them not to contain %s", ids, deactivated)
	}
	assertOnlyStatus(t, statuses, shared.VirtualAccountActivationStatusActivated)
}

func TestSandboxListAcrossCustomers(t *testing.T) {
	sandboxService(t)
	recorder := &queryRecorder{}
	params := virtualaccounts.ListParams{Status: shared.VirtualAccountActivationStatusActivated, CursorParams: shared.CursorParams{Limit: 1}}

	var ids []string
	var statuses []shared.VirtualAccountActivationStatus
	var iterationErr error
	for account, err := range recordingService(t, recorder).AllAcrossCustomers(t.Context(), params) {
		if err != nil {
			iterationErr = err
			break
		}
		ids = append(ids, account.ID)
		statuses = append(statuses, account.Status)
		if len(ids) == acrossItems {
			break
		}
	}
	t.Logf("AllAcrossCustomers with status activated, limit 1: %d requests, ids %v, statuses %v, error %v",
		len(recorder.recorded()), ids, statuses, iterationErr)
	assertOnlyStatus(t, statuses, shared.VirtualAccountActivationStatusActivated)
	if iterationErr != nil {
		// A cursor Bridge ignores repeats the first page, which the
		// iterator reports as a stalled cursor (CD-64).
		if !errors.Is(iterationErr, shared.ErrCursorStalled) {
			t.Fatalf("AllAcrossCustomers: %v, want nil or shared.ErrCursorStalled", iterationErr)
		}
		return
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
