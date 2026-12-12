package prefundedaccounts_test

import (
	"errors"
	"io"
	"net/http"
	"slices"
	"strings"
	"testing"

	"github.com/massigerardi/bridgexyz-sdk/internal/fakeserver"
	"github.com/massigerardi/bridgexyz-sdk/internal/transport"
	"github.com/massigerardi/bridgexyz-sdk/prefundedaccounts"
	"github.com/massigerardi/bridgexyz-sdk/shared"
)

// historyPagePerCursor maps each starting_after value to the page that
// answers it: three one-event pages, newest first, then an empty page after
// the third event.
var historyPagePerCursor = map[string]string{
	"":           `{"count":1,"data":[{"id":"pa_event_3","type":"funding","currency":"usd"}]}`,
	"pa_event_3": `{"count":1,"data":[{"id":"pa_event_2","type":"refunded transfer","currency":"usd"}]}`,
	"pa_event_2": `{"count":1,"data":[{"id":"pa_event_1","type":"funding","currency":"usd"}]}`,
	"pa_event_1": `{"count":0,"data":[]}`,
}

// historyIgnoredCursor maps each starting_after value to the same one-event
// page, as a history that ignores the cursor would answer.
var historyIgnoredCursor = map[string]string{
	"":           `{"count":1,"data":[{"id":"pa_event_3","type":"funding"}]}`,
	"pa_event_3": `{"count":1,"data":[{"id":"pa_event_3","type":"funding"}]}`,
}

// roundTripFunc adapts a function to http.RoundTripper.
type roundTripFunc func(*http.Request) (*http.Response, error)

// RoundTrip calls f with request.
func (f roundTripFunc) RoundTrip(request *http.Request) (*http.Response, error) {
	return f(request)
}

// pagedRequest is what pagingService records of one request.
type pagedRequest struct {
	path           string
	rawQuery       string
	idempotencyKey bool
}

// pagingService returns a Service whose HTTP client answers each request
// with the page of pages for its starting_after, without touching the
// network, and records each request in recorded.
func pagingService(t *testing.T, pages map[string]string, recorded *[]pagedRequest) *prefundedaccounts.Service {
	t.Helper()
	httpClient := &http.Client{Transport: roundTripFunc(func(request *http.Request) (*http.Response, error) {
		*recorded = append(*recorded, pagedRequest{
			path:           request.URL.Path,
			rawQuery:       request.URL.RawQuery,
			idempotencyKey: request.Header.Get("Idempotency-Key") != "",
		})
		body, ok := pages[request.URL.Query().Get("starting_after")]
		if !ok {
			t.Errorf("unexpected request %s?%s", request.URL.Path, request.URL.RawQuery)
			body = `{"count":0,"data":[]}`
		}
		return &http.Response{
			StatusCode: http.StatusOK,
			Header:     http.Header{"Content-Type": {"application/json"}},
			Body:       io.NopCloser(strings.NewReader(body)),
			Request:    request,
		}, nil
	})}
	client, err := transport.New(fakeserver.APIKey, true, httpClient)
	if err != nil {
		t.Fatalf("transport.New: %v", err)
	}
	return prefundedaccounts.NewService(client)
}

// assertPagedRequests fails unless recorded holds one request to path per
// query in wantQueries, in order, none with an Idempotency-Key.
func assertPagedRequests(t *testing.T, recorded []pagedRequest, path string, wantQueries []string) {
	t.Helper()
	if len(recorded) != len(wantQueries) {
		t.Fatalf("sent %d requests, want %d", len(recorded), len(wantQueries))
	}
	for index, request := range recorded {
		if request.path != "/v0"+path || request.rawQuery != wantQueries[index] {
			t.Errorf("request %d = %s?%s, want /v0%s?%s", index, request.path, request.rawQuery, path, wantQueries[index])
		}
		if request.idempotencyKey {
			t.Errorf("request %d carries an Idempotency-Key, want none", index)
		}
	}
}

// limitOne is history params with a page size of 1.
var limitOne = prefundedaccounts.HistoryListParams{CursorParams: shared.CursorParams{Limit: 1}}

func TestAllHistoryPages(t *testing.T) {
	var recorded []pagedRequest
	service := pagingService(t, historyPagePerCursor, &recorded)

	var ids []string
	for event, err := range service.AllHistory(t.Context(), historyAccountID, limitOne) {
		if err != nil {
			t.Fatalf("iteration error: %v", err)
		}
		ids = append(ids, event.ID)
	}
	if want := []string{"pa_event_3", "pa_event_2", "pa_event_1"}; !slices.Equal(ids, want) {
		t.Errorf("ids = %v, want %v", ids, want)
	}
	assertPagedRequests(t, recorded, historyPath, []string{
		"limit=1", "limit=1&starting_after=pa_event_3", "limit=1&starting_after=pa_event_2", "limit=1&starting_after=pa_event_1",
	})
}

func TestAllHistoryDefaultLimit(t *testing.T) {
	var recorded []pagedRequest
	service := pagingService(t, historyPagePerCursor, &recorded)

	var ids []string
	for event, err := range service.AllHistory(t.Context(), historyAccountID, prefundedaccounts.HistoryListParams{}) {
		if err != nil {
			t.Fatalf("iteration error: %v", err)
		}
		ids = append(ids, event.ID)
	}
	// The first page holds 1 event, fewer than the limit of 100, so it is
	// the last page.
	if want := []string{"pa_event_3"}; !slices.Equal(ids, want) {
		t.Errorf("ids = %v, want %v", ids, want)
	}
	assertPagedRequests(t, recorded, historyPath, []string{"limit=100"})
}

func TestAllHistoryStalledCursor(t *testing.T) {
	var recorded []pagedRequest
	service := pagingService(t, historyIgnoredCursor, &recorded)

	var ids []string
	var errs []error
	for event, err := range service.AllHistory(t.Context(), historyAccountID, limitOne) {
		if err != nil {
			errs = append(errs, err)
			continue
		}
		ids = append(ids, event.ID)
	}
	// The repeated page is yielded before the iterator sees the repeated
	// cursor.
	if want := []string{"pa_event_3", "pa_event_3"}; !slices.Equal(ids, want) {
		t.Errorf("ids = %v, want %v", ids, want)
	}
	if len(errs) != 1 || !errors.Is(errs[0], shared.ErrCursorStalled) {
		t.Errorf("errors = %v, want exactly [shared.ErrCursorStalled]", errs)
	}
	assertPagedRequests(t, recorded, historyPath, []string{"limit=1", "limit=1&starting_after=pa_event_3"})
}

func TestAllHistoryBreakStopsFetching(t *testing.T) {
	var recorded []pagedRequest
	service := pagingService(t, historyPagePerCursor, &recorded)

	for event, err := range service.AllHistory(t.Context(), historyAccountID, limitOne) {
		if err != nil {
			t.Fatalf("iteration error: %v", err)
		}
		if event.ID != "pa_event_3" {
			t.Errorf("first event = %s, want pa_event_3", event.ID)
		}
		break
	}
	assertPagedRequests(t, recorded, historyPath, []string{"limit=1"})
}
