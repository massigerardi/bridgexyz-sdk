package staticmemos_test

import (
	"errors"
	"io"
	"net/http"
	"slices"
	"strings"
	"testing"

	"github.com/massigerardi/bridgexyz-sdk/internal/fakeserver"
	"github.com/massigerardi/bridgexyz-sdk/internal/transport"
	"github.com/massigerardi/bridgexyz-sdk/shared"
	"github.com/massigerardi/bridgexyz-sdk/staticmemos"
)

// onePagePerCursor maps each starting_after value to the page that answers
// it: three one-memo pages, then an empty page after the third memo.
var onePagePerCursor = map[string]string{
	"":     `{"count":1,"data":[{"id":"sm_1","status":"activated"}]}`,
	"sm_1": `{"count":1,"data":[{"id":"sm_2","status":"activated"}]}`,
	"sm_2": `{"count":1,"data":[{"id":"sm_3","status":"activated"}]}`,
	"sm_3": `{"count":0,"data":[]}`,
}

// ignoredCursor maps each starting_after value to the same one-memo page, as
// a list that ignores the cursor would answer.
var ignoredCursor = map[string]string{
	"":     `{"count":1,"data":[{"id":"sm_1","status":"activated"}]}`,
	"sm_1": `{"count":1,"data":[{"id":"sm_1","status":"activated"}]}`,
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
func pagingService(t *testing.T, pages map[string]string, recorded *[]pagedRequest) *staticmemos.Service {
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
	return staticmemos.NewService(client)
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

func TestAllAdjacentPages(t *testing.T) {
	for _, iterator := range listIterators(t) {
		t.Run(iterator.name, func(t *testing.T) {
			var recorded []pagedRequest
			service := pagingService(t, onePagePerCursor, &recorded)
			params := staticmemos.ListParams{Status: shared.VirtualAccountActivationStatusActivated, CursorParams: shared.CursorParams{Limit: 1}}

			var ids []string
			for memo, err := range iterator.all(service, params) {
				if err != nil {
					t.Fatalf("iteration error: %v", err)
				}
				ids = append(ids, memo.ID)
			}
			if want := []string{"sm_1", "sm_2", "sm_3"}; !slices.Equal(ids, want) {
				t.Errorf("ids = %v, want %v", ids, want)
			}
			assertPagedRequests(t, recorded, iterator.path, []string{
				"limit=1&status=activated",
				"limit=1&starting_after=sm_1&status=activated",
				"limit=1&starting_after=sm_2&status=activated",
				"limit=1&starting_after=sm_3&status=activated",
			})
		})
	}
}

func TestAllDefaultLimit(t *testing.T) {
	for _, iterator := range listIterators(t) {
		t.Run(iterator.name, func(t *testing.T) {
			var recorded []pagedRequest
			service := pagingService(t, onePagePerCursor, &recorded)

			var ids []string
			for memo, err := range iterator.all(service, staticmemos.ListParams{}) {
				if err != nil {
					t.Fatalf("iteration error: %v", err)
				}
				ids = append(ids, memo.ID)
			}
			// The first page holds 1 item, fewer than the limit of 100, so
			// it is the last page.
			if want := []string{"sm_1"}; !slices.Equal(ids, want) {
				t.Errorf("ids = %v, want %v", ids, want)
			}
			assertPagedRequests(t, recorded, iterator.path, []string{"limit=100"})
		})
	}
}

func TestAllStalledCursor(t *testing.T) {
	for _, iterator := range listIterators(t) {
		t.Run(iterator.name, func(t *testing.T) {
			var recorded []pagedRequest
			service := pagingService(t, ignoredCursor, &recorded)

			var ids []string
			var errs []error
			for memo, err := range iterator.all(service, staticmemos.ListParams{CursorParams: shared.CursorParams{Limit: 1}}) {
				if err != nil {
					errs = append(errs, err)
					continue
				}
				ids = append(ids, memo.ID)
			}
			// The repeated page is yielded before the iterator sees the
			// repeated cursor.
			if want := []string{"sm_1", "sm_1"}; !slices.Equal(ids, want) {
				t.Errorf("ids = %v, want %v", ids, want)
			}
			if len(errs) != 1 || !errors.Is(errs[0], shared.ErrCursorStalled) {
				t.Errorf("errors = %v, want exactly [shared.ErrCursorStalled]", errs)
			}
			assertPagedRequests(t, recorded, iterator.path, []string{"limit=1", "limit=1&starting_after=sm_1"})
		})
	}
}
