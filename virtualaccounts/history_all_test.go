package virtualaccounts_test

import (
	"io"
	"iter"
	"net/http"
	"slices"
	"strings"
	"testing"

	"github.com/massigerardi/bridgexyz-sdk/internal/fakeserver"
	"github.com/massigerardi/bridgexyz-sdk/internal/transport"
	"github.com/massigerardi/bridgexyz-sdk/shared"
	"github.com/massigerardi/bridgexyz-sdk/virtualaccounts"
)

// historyPagePerCursor maps each starting_after value to the page that
// answers it: three one-event pages, then an empty page after the third
// event.
var historyPagePerCursor = map[string]string{
	"":     `{"count":1,"data":[{"id":"ev_3","type":"funds_received","virtual_account_id":"va_1"}]}`,
	"ev_3": `{"count":1,"data":[{"id":"ev_2","type":"funds_received","virtual_account_id":"va_1"}]}`,
	"ev_2": `{"count":1,"data":[{"id":"ev_1","type":"funds_received","virtual_account_id":"va_1"}]}`,
	"ev_1": `{"count":0,"data":[]}`,
}

// historyPagingService returns a Service whose HTTP client answers each
// request with the historyPagePerCursor page of its starting_after, without
// touching the network, and records each request in recorded.
func historyPagingService(t *testing.T, recorded *[]pagedRequest) *virtualaccounts.Service {
	t.Helper()
	httpClient := &http.Client{Transport: pagingTransport(func(request *http.Request) (*http.Response, error) {
		*recorded = append(*recorded, pagedRequest{
			path:           request.URL.Path,
			rawQuery:       request.URL.RawQuery,
			idempotencyKey: request.Header.Get("Idempotency-Key") != "",
		})
		body, ok := historyPagePerCursor[request.URL.Query().Get("starting_after")]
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
	return virtualaccounts.NewService(client)
}

// assertOneHistoryRefusal fails unless events yields exactly one
// *shared.ValidationError for field and nothing else.
func assertOneHistoryRefusal(t *testing.T, events iter.Seq2[virtualaccounts.Event, error], field string) {
	t.Helper()
	yielded := 0
	for _, err := range events {
		yielded++
		assertValidation(t, err, field)
	}
	if yielded != 1 {
		t.Errorf("yielded %d times, want 1", yielded)
	}
}

func TestAllHistoryPages(t *testing.T) {
	var recorded []pagedRequest
	service := historyPagingService(t, &recorded)
	params := virtualaccounts.HistoryListParams{
		CursorParams:   shared.CursorParams{Limit: 1},
		HistoryFilters: virtualaccounts.HistoryFilters{EventType: virtualaccounts.EventTypeFundsReceived},
	}

	var ids []string
	for event, err := range service.AllHistory(t.Context(), "cus_1", "va_1", params) {
		if err != nil {
			t.Fatalf("iteration error: %v", err)
		}
		ids = append(ids, event.ID)
	}
	if want := []string{"ev_3", "ev_2", "ev_1"}; !slices.Equal(ids, want) {
		t.Errorf("ids = %v, want %v", ids, want)
	}
	wantQueries := []string{
		"event_type=funds_received&limit=1",
		"event_type=funds_received&limit=1&starting_after=ev_3",
		"event_type=funds_received&limit=1&starting_after=ev_2",
		"event_type=funds_received&limit=1&starting_after=ev_1",
	}
	if len(recorded) != len(wantQueries) {
		t.Fatalf("sent %d requests, want %d", len(recorded), len(wantQueries))
	}
	for index, request := range recorded {
		if request.path != "/v0"+historyPath || request.rawQuery != wantQueries[index] {
			t.Errorf("request %d = %s?%s, want /v0%s?%s", index, request.path, request.rawQuery, historyPath, wantQueries[index])
		}
		if request.idempotencyKey {
			t.Errorf("request %d carries an Idempotency-Key, want none", index)
		}
	}
}

func TestAllHistoryEmptyPage(t *testing.T) {
	service, server := newService(t, historyRoutes(listEmptyFixture))

	for event, err := range service.AllHistory(t.Context(), "cus_1", "va_1", virtualaccounts.HistoryListParams{}) {
		t.Errorf("yielded %v, %v, want nothing", event, err)
	}
	got := onlyRequest(t, server)
	assertRoute(t, got, http.MethodGet, historyPath, "limit=100")
	assertIdempotencyKey(t, got, "")
}

func TestAllHistoryRefusesCallerCursor(t *testing.T) {
	for field, cursor := range map[string]shared.CursorParams{
		"starting_after": {StartingAfter: "ev_1"},
		"ending_before":  {EndingBefore: "ev_1"},
	} {
		t.Run(field, func(t *testing.T) {
			service, server := newService(t, historyRoutes(historyFixture))

			assertOneHistoryRefusal(t, service.AllHistory(t.Context(), "cus_1", "va_1", virtualaccounts.HistoryListParams{CursorParams: cursor}), field)
			assertNoRequests(t, server)
		})
	}
}
