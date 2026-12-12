package virtualaccounts_test

import (
	"io"
	"net/http"
	"slices"
	"strings"
	"testing"

	"github.com/massigerardi/bridgexyz-sdk/internal/fakeserver"
	"github.com/massigerardi/bridgexyz-sdk/internal/transport"
	"github.com/massigerardi/bridgexyz-sdk/shared"
	"github.com/massigerardi/bridgexyz-sdk/virtualaccounts"
)

// accountPagePerCursor maps each starting_after value to the page that
// answers it: three one-account pages, then an empty page after the third
// account.
var accountPagePerCursor = map[string]string{
	"":     `{"count":1,"data":[{"id":"va_1","status":"activated"}],"pagination_token":null}`,
	"va_1": `{"count":1,"data":[{"id":"va_2","status":"activated"}],"pagination_token":null}`,
	"va_2": `{"count":1,"data":[{"id":"va_3","status":"activated"}],"pagination_token":null}`,
	"va_3": `{"count":0,"data":[],"pagination_token":null}`,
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
// with the accountPagePerCursor page of its starting_after, without touching
// the network, and records each request in recorded.
func pagingService(t *testing.T, recorded *[]pagedRequest) *virtualaccounts.Service {
	t.Helper()
	httpClient := &http.Client{Transport: pagingTransport(func(request *http.Request) (*http.Response, error) {
		*recorded = append(*recorded, pagedRequest{
			path:           request.URL.Path,
			rawQuery:       request.URL.RawQuery,
			idempotencyKey: request.Header.Get("Idempotency-Key") != "",
		})
		body, ok := accountPagePerCursor[request.URL.Query().Get("starting_after")]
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

func TestAllAdjacentPages(t *testing.T) {
	for _, iterator := range listIterators(t) {
		t.Run(iterator.name, func(t *testing.T) {
			var recorded []pagedRequest
			service := pagingService(t, &recorded)
			params := virtualaccounts.ListParams{Status: shared.VirtualAccountActivationStatusActivated, CursorParams: shared.CursorParams{Limit: 1}}

			var ids []string
			for account, err := range iterator.all(service, params) {
				if err != nil {
					t.Fatalf("iteration error: %v", err)
				}
				ids = append(ids, account.ID)
			}
			if want := []string{"va_1", "va_2", "va_3"}; !slices.Equal(ids, want) {
				t.Errorf("ids = %v, want %v", ids, want)
			}
			wantQueries := []string{
				"limit=1&status=activated",
				"limit=1&starting_after=va_1&status=activated",
				"limit=1&starting_after=va_2&status=activated",
				"limit=1&starting_after=va_3&status=activated",
			}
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
