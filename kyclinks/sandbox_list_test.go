package kyclinks_test

import (
	"net/http"
	"net/url"
	"slices"
	"sync"
	"testing"
	"time"

	"github.com/massigerardi/bridgexyz-sdk/internal/sandboxtest"
	"github.com/massigerardi/bridgexyz-sdk/internal/transport"
	"github.com/massigerardi/bridgexyz-sdk/kyclinks"
	"github.com/massigerardi/bridgexyz-sdk/shared"
)

const (
	// listAttempts and listDelay bound the re-reads of a list that may lag a
	// just-created KYC link. The SDK itself never retries.
	listAttempts = 5
	listDelay    = 500 * time.Millisecond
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

func TestSandboxList(t *testing.T) {
	client := sandboxtest.Client(t)
	sandboxtest.RequireWrite(t)
	service := kyclinks.NewService(client)

	first, firstEmail := createSandboxLink(t, service)
	createSandboxLink(t, service)

	if ids := listUntilFound(t, service, kyclinks.ListParams{Email: firstEmail}, first.ID); !slices.Contains(ids, first.ID) {
		t.Errorf("List by email ids = %v, want them to contain %s", ids, first.ID)
	}
	if ids := listUntilFound(t, service, kyclinks.ListParams{CustomerID: first.CustomerID}, first.ID); !slices.Contains(ids, first.ID) {
		t.Errorf("List by customer_id ids = %v, want them to contain %s", ids, first.ID)
	}

	probeCursor(t, service)

	recorder := &queryRecorder{}
	recordingClient, err := transport.New(sandboxtest.APIKey(t), true, &http.Client{Timeout: 30 * time.Second, Transport: recorder})
	if err != nil {
		t.Fatalf("transport.New: %v", err)
	}
	var iterated []string
	for link, err := range kyclinks.NewService(recordingClient).All(t.Context(), kyclinks.ListParams{Email: firstEmail, CursorParams: shared.CursorParams{Limit: 1}}) {
		if err != nil {
			t.Fatalf("All: %v", err)
		}
		iterated = append(iterated, link.ID)
	}
	t.Logf("All by email with limit 1: ids %v", iterated)
	if !slices.Equal(iterated, []string{first.ID}) {
		t.Errorf("All ids = %v, want [%s]", iterated, first.ID)
	}
	queries := recorder.recorded()
	if len(queries) != 2 {
		t.Fatalf("All sent %d requests, want 2", len(queries))
	}
	if queries[1].Get("email") != firstEmail || queries[1].Get("starting_after") != first.CustomerID {
		t.Error("All's second fetch did not send email together with starting_after set to the customer id")
	}
}

// createSandboxLink creates a KYC link for a fresh email and returns it and
// the email.
func createSandboxLink(t *testing.T, service *kyclinks.Service) (*kyclinks.KYCLink, string) {
	t.Helper()
	email := sandboxtest.UniqueEmail(t)
	params := &kyclinks.CreateParams{
		Email:        email,
		Type:         kyclinks.TypeIndividual,
		FullName:     "Sandbox Tester",
		Endorsements: []shared.Endorsement{shared.EndorsementBase},
	}
	link, err := service.Create(t.Context(), params, sandboxtest.IdempotencyKey(t))
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	t.Logf("created KYC link %s for customer %s", link.ID, link.CustomerID)
	return link, email
}

// listUntilFound lists the KYC links matching params and returns their ids.
// It re-reads up to listAttempts times, listDelay apart, while wantID is
// missing, since the list may lag a just-created link.
func listUntilFound(t *testing.T, service *kyclinks.Service, params kyclinks.ListParams, wantID string) []string {
	t.Helper()
	var ids []string
	for attempt := range listAttempts {
		if attempt > 0 {
			time.Sleep(listDelay)
		}
		page, err := service.List(t.Context(), params)
		if err != nil {
			t.Fatalf("List: %v", err)
		}
		ids = linkIDs(page.Data)
		if slices.Contains(ids, wantID) {
			t.Logf("List found %s: count %d after %d reads", wantID, page.Count, attempt+1)
			return ids
		}
	}
	t.Logf("List: %s still missing after %d reads", wantID, listAttempts)
	return ids
}

// probeCursor takes the first two links A and B of the unfiltered list and
// fails unless starting_after set to A's link id or, failing that, to A's
// customer id returns B. It logs which value advanced the page.
func probeCursor(t *testing.T, service *kyclinks.Service) {
	t.Helper()
	page, err := service.List(t.Context(), kyclinks.ListParams{CursorParams: shared.CursorParams{Limit: 2}})
	if err != nil {
		t.Fatalf("List with limit 2: %v", err)
	}
	if len(page.Data) != 2 {
		t.Fatalf("List with limit 2 returned %d items, want 2", len(page.Data))
	}
	linkA, linkB := page.Data[0], page.Data[1]
	t.Logf("cursor probe: A = %s (customer %s), B = %s (customer %s)", linkA.ID, linkA.CustomerID, linkB.ID, linkB.CustomerID)

	candidates := []struct{ name, value string }{
		{name: "link id", value: linkA.ID},
		{name: "customer id", value: linkA.CustomerID},
	}
	for _, candidate := range candidates {
		next, err := service.List(t.Context(), kyclinks.ListParams{CursorParams: shared.CursorParams{Limit: 1, StartingAfter: candidate.value}})
		if err != nil {
			t.Logf("cursor probe: starting_after = %s (%s) failed: %v", candidate.value, candidate.name, err)
			continue
		}
		got := linkIDs(next.Data)
		if slices.Equal(got, []string{linkB.ID}) {
			t.Logf("cursor probe: starting_after = %s (the %s) advanced the page to %s", candidate.value, candidate.name, linkB.ID)
			return
		}
		t.Logf("cursor probe: starting_after = %s (%s) returned %v, want [%s]", candidate.value, candidate.name, got, linkB.ID)
	}
	t.Fatal("cursor probe: neither the link id nor the customer id advanced the page")
}
