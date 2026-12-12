package customers_test

import (
	"net/http"
	"net/url"
	"slices"
	"sync"
	"testing"
	"time"

	"github.com/massigerardi/bridgexyz-sdk/customers"
	"github.com/massigerardi/bridgexyz-sdk/internal/sandboxtest"
	"github.com/massigerardi/bridgexyz-sdk/internal/transport"
	"github.com/massigerardi/bridgexyz-sdk/shared"
)

const (
	// listAttempts and listDelay bound the re-reads of a list that may lag a
	// just-created customer. The SDK itself never retries.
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
	service := customers.NewService(client)

	email := sandboxtest.UniqueEmail(t)
	params := &customers.CreateIndividualParams{
		FirstName:    new("Sandbox"),
		LastName:     new("Tester"),
		Email:        new(email),
		Endorsements: []shared.Endorsement{shared.EndorsementBase},
	}
	created, err := service.Create(t.Context(), params, sandboxtest.IdempotencyKey(t))
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	t.Logf("created customer %s", created.ID)

	ids := listIDsByEmail(t, service, email)
	if !slices.Equal(ids, []string{created.ID}) {
		t.Fatalf("List by email ids = %v, want [%s]", ids, created.ID)
	}

	recorder := &queryRecorder{}
	recordingClient, err := transport.New(sandboxtest.APIKey(t), true, &http.Client{Timeout: 30 * time.Second, Transport: recorder})
	if err != nil {
		t.Fatalf("transport.New: %v", err)
	}
	var iterated []string
	for customer, err := range customers.NewService(recordingClient).All(t.Context(), customers.ListParams{Email: email, CursorParams: shared.CursorParams{Limit: 1}}) {
		if err != nil {
			t.Fatalf("All: %v", err)
		}
		iterated = append(iterated, customer.ID)
	}
	t.Logf("All by email with limit 1: ids %v", iterated)
	if !slices.Equal(iterated, []string{created.ID}) {
		t.Errorf("All ids = %v, want [%s]", iterated, created.ID)
	}
	queries := recorder.recorded()
	if len(queries) != 2 {
		t.Fatalf("All sent %d requests, want 2", len(queries))
	}
	if queries[1].Get("email") != email || queries[1].Get("starting_after") != created.ID {
		t.Error("All's second fetch did not send email together with starting_after")
	}

	page, err := service.List(t.Context(), customers.ListParams{Email: email, CursorParams: shared.CursorParams{Limit: 1, StartingAfter: created.ID}})
	if err != nil {
		t.Fatalf("List by email with starting_after: %v", err)
	}
	t.Logf("email with a cursor accepted: 2xx, count %d, %d items", page.Count, len(page.Data))
	if len(page.Data) != 0 {
		t.Errorf("page after the only match has %d items, want 0", len(page.Data))
	}
}

// listIDsByEmail lists the customers with email and returns their ids. It
// re-reads up to listAttempts times, listDelay apart, while the list is
// empty, since it may lag a just-created customer.
func listIDsByEmail(t *testing.T, service *customers.Service, email string) []string {
	t.Helper()
	for attempt := range listAttempts {
		if attempt > 0 {
			time.Sleep(listDelay)
		}
		page, err := service.List(t.Context(), customers.ListParams{Email: email})
		if err != nil {
			t.Fatalf("List by email: %v", err)
		}
		if len(page.Data) > 0 {
			t.Logf("List by email: count %d after %d reads", page.Count, attempt+1)
			return customerIDs(page.Data)
		}
	}
	t.Logf("List by email: still empty after %d reads", listAttempts)
	return nil
}
