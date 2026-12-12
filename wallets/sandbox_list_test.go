package wallets_test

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
	"github.com/massigerardi/bridgexyz-sdk/shared"
	"github.com/massigerardi/bridgexyz-sdk/wallets"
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
func recordingService(t *testing.T, recorder *queryRecorder) *wallets.Service {
	t.Helper()
	client, err := transport.New(sandboxtest.APIKey(t), true, &http.Client{Timeout: 30 * time.Second, Transport: recorder})
	if err != nil {
		t.Fatalf("transport.New: %v", err)
	}
	return wallets.NewService(client)
}

// logItemKeys logs the sorted top-level keys of wallet's response bytes,
// never their values.
func logItemKeys(t *testing.T, name string, wallet wallets.Wallet) {
	t.Helper()
	var item map[string]json.RawMessage
	if err := json.Unmarshal(wallet.RawJSON(), &item); err != nil {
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

func TestSandboxList(t *testing.T) {
	service := sandboxService(t)
	funded := sandboxtest.FundedWallet(t)
	solana, err := service.Create(t.Context(), funded.CustomerID, wallets.CreateParams{Chain: shared.ChainSolana}, sandboxtest.IdempotencyKey(t))
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	t.Logf("created wallet %s on %s", solana.ID, solana.Chain)

	page, err := service.List(t.Context(), funded.CustomerID, wallets.ListParams{CursorParams: shared.CursorParams{Limit: 1}})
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
	for wallet, err := range recordingService(t, recorder).All(t.Context(), funded.CustomerID, wallets.ListParams{CursorParams: shared.CursorParams{Limit: 1}}) {
		if err != nil {
			t.Fatalf("All: %v", err)
		}
		t.Logf("All yielded wallet %s on %s", wallet.ID, wallet.Chain)
		iterated = append(iterated, wallet.ID)
	}
	t.Logf("All with limit 1: %d requests, ids %v", len(recorder.recorded()), iterated)
	for _, id := range []string{funded.ID, solana.ID} {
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
	for wallet, err := range recordingService(t, recorder).AllAcrossCustomers(t.Context(), wallets.ListParams{CursorParams: shared.CursorParams{Limit: 1}}) {
		if err != nil {
			iterationErr = err
			break
		}
		if len(ids) == 0 {
			logItemKeys(t, "AllAcrossCustomers", wallet)
		}
		ids = append(ids, wallet.ID)
		if len(ids) == acrossItems {
			break
		}
	}
	t.Logf("AllAcrossCustomers with limit 1: %d requests, ids %v, error %v", len(recorder.recorded()), ids, iterationErr)
	if iterationErr != nil {
		// A cursor Bridge ignores repeats the first page, which the
		// iterator reports as a stalled cursor (CD-58).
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
