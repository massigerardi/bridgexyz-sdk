package wallets_test

import (
	"io"
	"iter"
	"net/http"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/massigerardi/bridgexyz-sdk/internal/fakeserver"
	"github.com/massigerardi/bridgexyz-sdk/internal/transport"
	"github.com/massigerardi/bridgexyz-sdk/shared"
	"github.com/massigerardi/bridgexyz-sdk/wallets"
)

// oneEventPerCursor maps each starting_after value to the history page that
// answers it: two one-event pages, then an empty page after the second event.
var oneEventPerCursor = map[string]string{
	"":     `{"count":1,"data":[{"id":"ev_1","type":"deposit","amount":"1.00","available_balance":"1.00"}]}`,
	"ev_1": `{"count":1,"data":[{"id":"ev_2","type":"withdrawal","amount":"0.50","available_balance":"0.50"}]}`,
	"ev_2": `{"count":0,"data":[]}`,
}

// historyPagingService returns a Service whose HTTP client answers each
// request with the oneEventPerCursor page of its starting_after, without
// touching the network, and records each request in recorded.
func historyPagingService(t *testing.T, recorded *[]pagedRequest) *wallets.Service {
	t.Helper()
	httpClient := &http.Client{Transport: roundTripFunc(func(request *http.Request) (*http.Response, error) {
		*recorded = append(*recorded, pagedRequest{
			path:           request.URL.Path,
			rawQuery:       request.URL.RawQuery,
			idempotencyKey: request.Header.Get("Idempotency-Key") != "",
		})
		body, ok := oneEventPerCursor[request.URL.Query().Get("starting_after")]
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
	return wallets.NewService(client)
}

// assertOneHistoryRefusal fails unless events yields exactly one
// *shared.ValidationError for field and nothing else.
func assertOneHistoryRefusal(t *testing.T, events iter.Seq2[wallets.Event, error], field string) {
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

func TestAllHistoryKeepsWindow(t *testing.T) {
	var recorded []pagedRequest
	service := historyPagingService(t, &recorded)
	start := time.Date(2026, 11, 9, 10, 0, 0, 0, time.UTC)
	end := time.Date(2026, 11, 9, 12, 0, 0, 0, time.UTC)

	var ids []string
	for event, err := range service.AllHistory(t.Context(), "wal_1", wallets.HistoryListParams{
		CursorParams: shared.CursorParams{Limit: 1},
		StartingTime: start,
		EndingTime:   end,
	}) {
		if err != nil {
			t.Fatalf("iteration error: %v", err)
		}
		ids = append(ids, event.ID)
	}
	if want := []string{"ev_1", "ev_2"}; !slices.Equal(ids, want) {
		t.Errorf("ids = %v, want %v", ids, want)
	}

	window := "ending_time=2026-11-09T12%3A00%3A00.000Z&limit=1"
	startingTime := "starting_time=2026-11-09T10%3A00%3A00.000Z"
	wantQueries := []string{
		window + "&" + startingTime,
		window + "&starting_after=ev_1&" + startingTime,
		window + "&starting_after=ev_2&" + startingTime,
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

func TestAllHistoryRefusesCursors(t *testing.T) {
	for field, cursor := range map[string]shared.CursorParams{
		"starting_after": {StartingAfter: "ev_1"},
		"ending_before":  {EndingBefore: "ev_1"},
	} {
		t.Run(field, func(t *testing.T) {
			var recorded []pagedRequest
			service := historyPagingService(t, &recorded)
			assertOneHistoryRefusal(t, service.AllHistory(t.Context(), "wal_1", wallets.HistoryListParams{CursorParams: cursor}), field)
			if len(recorded) != 0 {
				t.Errorf("sent %d requests, want 0", len(recorded))
			}
		})
	}
}
