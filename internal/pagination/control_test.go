package pagination_test

import (
	"context"
	"errors"
	"iter"
	"reflect"
	"sync"
	"testing"

	"github.com/massigerardi/bridgexyz-sdk/internal/pagination"
	"github.com/massigerardi/bridgexyz-sdk/shared"
)

// twoPages is a list of a full page of 2 and a last page of 1.
func twoPages() *fakeList {
	return &fakeList{pages: map[string][]testItem{"": items("id1", "id2"), "id2": items("id3")}}
}

func TestAllContextCancelledBeforeRange(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	list := twoPages()
	assertItemsThenError(t, collect(pagination.All(ctx, 2, list.fetch, idOf)), context.Canceled)
	assertFetches(t, list, 0)
}

func TestAllContextCancelledMidPage(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	list := twoPages()
	var events []event
	for item, err := range pagination.All(ctx, 2, list.fetch, idOf) {
		events = append(events, event{item: item, err: err})
		cancel()
	}
	assertItemsThenError(t, events, context.Canceled, "id1", "id2")
	assertFetches(t, list, 1)
}

func TestAllBreakStopsFetching(t *testing.T) {
	list := twoPages()
	var events []event
	for item, err := range pagination.All(t.Context(), 2, list.fetch, idOf) {
		events = append(events, event{item: item, err: err})
		break
	}
	assertItems(t, events, "id1")
	assertFetches(t, list, 1)
}

func TestAllRangedTwiceRestarts(t *testing.T) {
	list := twoPages()
	sequence := pagination.All(t.Context(), 2, list.fetch, idOf)
	assertItems(t, collect(sequence), "id1", "id2", "id3")
	assertItems(t, collect(sequence), "id1", "id2", "id3")
	assertFetches(t, list, 4)
}

func TestAllConcurrentIterators(t *testing.T) {
	list := twoPages()
	results := make([][]event, 2)
	var group sync.WaitGroup
	for index := range results {
		group.Go(func() {
			results[index] = collect(pagination.All(t.Context(), 2, list.fetch, idOf))
		})
	}
	group.Wait()
	for _, events := range results {
		assertItems(t, events, "id1", "id2", "id3")
	}
	assertFetches(t, list, 4)
}

// listParams is a service list params type with a filter Bridge forbids
// alongside a cursor.
type listParams struct {
	shared.CursorParams
	UpdatedAfterMs int64
}

// all wires listParams to pagination as a service's All method does.
func (p listParams) all(ctx context.Context, fetch func(context.Context, listParams) (*shared.Page[testItem], error)) iter.Seq2[testItem, error] {
	if p.UpdatedAfterMs != 0 {
		return pagination.Fail[testItem](&shared.ValidationError{Field: "updated_after_ms", Message: "cannot be combined with a cursor"})
	}
	return pagination.All(ctx, p.Limit, func(ctx context.Context, cursor shared.CursorParams) (*shared.Page[testItem], error) {
		pageParams := p
		pageParams.CursorParams = cursor
		return fetch(ctx, pageParams)
	}, idOf)
}

func TestAllForbiddenFilterFails(t *testing.T) {
	list := twoPages()
	fetch := func(ctx context.Context, params listParams) (*shared.Page[testItem], error) {
		return list.fetch(ctx, params.CursorParams)
	}
	events := collect(listParams{UpdatedAfterMs: 1700000000000}.all(t.Context(), fetch))
	if len(events) != 1 {
		t.Fatalf("got %d events, want 1", len(events))
	}
	if _, ok := errors.AsType[*shared.ValidationError](events[0].err); !ok || events[0].item != (testItem{}) {
		t.Errorf("event = %+v, want zero item and *shared.ValidationError", events[0])
	}
	assertFetches(t, list, 0)

	assertItems(t, collect(listParams{CursorParams: shared.CursorParams{Limit: 2}}.all(t.Context(), fetch)), "id1", "id2", "id3")
	want := []shared.CursorParams{{Limit: 2}, {Limit: 2, StartingAfter: "id2"}}
	if !reflect.DeepEqual(list.calls, want) {
		t.Errorf("calls = %+v, want %+v", list.calls, want)
	}
}

func TestFailYieldsOnce(t *testing.T) {
	errRefused := errors.New("refused")
	events := collect(pagination.Fail[testItem](errRefused))
	if len(events) != 1 || events[0].item != (testItem{}) || !errors.Is(events[0].err, errRefused) {
		t.Errorf("events = %+v, want one zero item with the refusal", events)
	}
}
