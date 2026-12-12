package wallets_test

import (
	"io"
	"net/http"
	"slices"
	"strings"
	"testing"

	"github.com/massigerardi/bridgexyz-sdk/internal/fakeserver"
	"github.com/massigerardi/bridgexyz-sdk/internal/transport"
	"github.com/massigerardi/bridgexyz-sdk/shared"
	"github.com/massigerardi/bridgexyz-sdk/wallets"
)

// onePagePerCursor maps each starting_after value to the page that answers
// it: three one-wallet pages, then an empty page after the third wallet.
var onePagePerCursor = map[string]string{
	"":      `{"count":1,"data":[{"id":"wal_1","chain":"base"}]}`,
	"wal_1": `{"count":1,"data":[{"id":"wal_2","chain":"solana"}]}`,
	"wal_2": `{"count":1,"data":[{"id":"wal_3","chain":"base"}]}`,
	"wal_3": `{"count":0,"data":[]}`,
}

// pagedRequest is what pagingService records of one request.
type pagedRequest struct {
	path           string
	rawQuery       string
	idempotencyKey bool
}

// pagingService returns a Service whose HTTP client answers each request
// with the onePagePerCursor page of its starting_after, without touching the
// network, and records each request in recorded.
func pagingService(t *testing.T, recorded *[]pagedRequest) *wallets.Service {
	t.Helper()
	httpClient := &http.Client{Transport: roundTripFunc(func(request *http.Request) (*http.Response, error) {
		*recorded = append(*recorded, pagedRequest{
			path:           request.URL.Path,
			rawQuery:       request.URL.RawQuery,
			idempotencyKey: request.Header.Get("Idempotency-Key") != "",
		})
		body, ok := onePagePerCursor[request.URL.Query().Get("starting_after")]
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

func TestAllAdjacentPages(t *testing.T) {
	for _, iterator := range iterators(t) {
		t.Run(iterator.name, func(t *testing.T) {
			var recorded []pagedRequest
			service := pagingService(t, &recorded)

			var ids []string
			for wallet, err := range iterator.all(service, wallets.ListParams{CursorParams: shared.CursorParams{Limit: 1}}) {
				if err != nil {
					t.Fatalf("iteration error: %v", err)
				}
				ids = append(ids, wallet.ID)
			}
			if want := []string{"wal_1", "wal_2", "wal_3"}; !slices.Equal(ids, want) {
				t.Errorf("ids = %v, want %v", ids, want)
			}
			wantQueries := []string{"limit=1", "limit=1&starting_after=wal_1", "limit=1&starting_after=wal_2", "limit=1&starting_after=wal_3"}
			if len(recorded) != len(wantQueries) {
				t.Fatalf("sent %d requests, want %d", len(recorded), len(wantQueries))
			}
			for index, request := range recorded {
				if request.path != "/v0"+iterator.path || request.rawQuery != wantQueries[index] {
					t.Errorf("request %d = %s?%s, want /v0%s?%s", index, request.path, request.rawQuery, iterator.path, wantQueries[index])
				}
				if request.idempotencyKey {
					t.Errorf("request %d carries an Idempotency-Key, want none", index)
				}
			}
		})
	}
}
