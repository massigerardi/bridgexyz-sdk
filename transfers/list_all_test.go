package transfers_test

import (
	"io"
	"net/http"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/massigerardi/bridgexyz-sdk/internal/fakeserver"
	"github.com/massigerardi/bridgexyz-sdk/internal/transport"
	"github.com/massigerardi/bridgexyz-sdk/shared"
	"github.com/massigerardi/bridgexyz-sdk/transfers"
)

// transferPagePerCursor maps each starting_after value to the page that
// answers it: a full two-transfer page, then a short one-transfer page.
var transferPagePerCursor = map[string]string{
	"":     `{"count":2,"data":[{"id":"tr_5","state":"awaiting_funds"},{"id":"tr_4","state":"awaiting_funds"}]}`,
	"tr_4": `{"count":1,"data":[{"id":"tr_3","state":"awaiting_funds"}]}`,
}

// pagedRequest is what pagingService records of one request.
type pagedRequest struct {
	path           string
	rawQuery       string
	idempotencyKey bool
}

// pagingTransport adapts a function to http.RoundTripper.
type pagingTransport func(*http.Request) (*http.Response, error)

// RoundTrip calls f.
func (f pagingTransport) RoundTrip(request *http.Request) (*http.Response, error) {
	return f(request)
}

// pagingService returns a Service whose HTTP client answers each request
// with the transferPagePerCursor page of its starting_after, without
// touching the network, and records each request in recorded.
func pagingService(t *testing.T, recorded *[]pagedRequest) *transfers.Service {
	t.Helper()
	httpClient := &http.Client{Transport: pagingTransport(func(request *http.Request) (*http.Response, error) {
		*recorded = append(*recorded, pagedRequest{
			path:           request.URL.Path,
			rawQuery:       request.URL.RawQuery,
			idempotencyKey: request.Header.Get("Idempotency-Key") != "",
		})
		body, ok := transferPagePerCursor[request.URL.Query().Get("starting_after")]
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
	return transfers.NewService(client)
}

func TestAll(t *testing.T) {
	var recorded []pagedRequest
	service := pagingService(t, &recorded)
	params := transfers.ListParams{
		CursorParams: shared.CursorParams{Limit: 2},
		TxHash:       "h",
		State:        transfers.TransferStateAwaitingFunds,
		TemplateID:   "t",
	}

	var ids []string
	for transfer, err := range service.All(t.Context(), params) {
		if err != nil {
			t.Fatalf("iteration error: %v", err)
		}
		ids = append(ids, transfer.ID)
	}
	if want := []string{"tr_5", "tr_4", "tr_3"}; !slices.Equal(ids, want) {
		t.Errorf("ids = %v, want %v", ids, want)
	}
	wantQueries := []string{
		"limit=2&state=awaiting_funds&template_id=t&tx_hash=h",
		"limit=2&starting_after=tr_4&state=awaiting_funds&template_id=t&tx_hash=h",
	}
	if len(recorded) != len(wantQueries) {
		t.Fatalf("sent %d requests, want %d", len(recorded), len(wantQueries))
	}
	for index, request := range recorded {
		if request.path != "/v0/transfers" || request.rawQuery != wantQueries[index] {
			t.Errorf("request %d = %s?%s, want /v0/transfers?%s", index, request.path, request.rawQuery, wantQueries[index])
		}
		if request.idempotencyKey {
			t.Errorf("request %d carries an Idempotency-Key, want none", index)
		}
	}
}

func TestAllRefusals(t *testing.T) {
	for field, params := range map[string]transfers.ListParams{
		"starting_after":    {CursorParams: shared.CursorParams{StartingAfter: "tr_1"}},
		"ending_before":     {CursorParams: shared.CursorParams{EndingBefore: "tr_1"}},
		"updated_after_ms":  {UpdatedAfter: time.UnixMilli(1794247890144)},
		"updated_before_ms": {UpdatedBefore: time.UnixMilli(1794247990144)},
		"limit":             {CursorParams: shared.CursorParams{Limit: 101}},
	} {
		t.Run(field, func(t *testing.T) {
			service, server := newService(t, listRoutes())

			yielded := 0
			for _, err := range service.All(t.Context(), params) {
				yielded++
				assertValidation(t, err, field)
			}
			if yielded != 1 {
				t.Errorf("yielded %d times, want 1", yielded)
			}
			assertNoRequests(t, server)
		})
	}
}
