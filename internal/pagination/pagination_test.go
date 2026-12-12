package pagination_test

import (
	"context"
	"errors"
	"iter"
	"reflect"
	"slices"
	"strconv"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/massigerardi/bridgexyz-sdk/internal/pagination"
	"github.com/massigerardi/bridgexyz-sdk/shared"
)

// testItem is a list item identified by ID.
type testItem struct{ ID string }

// idOf returns the item's cursor id.
func idOf(item testItem) string { return item.ID }

// items returns one testItem per id.
func items(ids ...string) []testItem {
	result := make([]testItem, 0, len(ids))
	for _, id := range ids {
		result = append(result, testItem{ID: id})
	}
	return result
}

// fakeList serves pages keyed by the starting_after cursor and records every
// fetch. An unknown cursor gets an empty page. It is safe for concurrent use.
type fakeList struct {
	pages   map[string][]testItem
	fetches atomic.Int32
	mutex   sync.Mutex
	calls   []shared.CursorParams
}

// fetch serves the page for cursor.StartingAfter.
func (f *fakeList) fetch(_ context.Context, cursor shared.CursorParams) (*shared.Page[testItem], error) {
	f.fetches.Add(1)
	f.mutex.Lock()
	f.calls = append(f.calls, cursor)
	f.mutex.Unlock()
	data := f.pages[cursor.StartingAfter]
	return &shared.Page[testItem]{Count: len(data), Data: data}, nil
}

// event is one pair yielded by an iterator.
type event struct {
	item testItem
	err  error
}

// collect ranges sequence to the end and returns every yielded pair.
func collect(sequence iter.Seq2[testItem, error]) []event {
	var events []event
	for item, err := range sequence {
		events = append(events, event{item: item, err: err})
	}
	return events
}

// assertItems fails unless events holds exactly the items with ids and no
// error.
func assertItems(t *testing.T, events []event, ids ...string) {
	t.Helper()
	want := make([]event, 0, len(ids))
	for _, item := range items(ids...) {
		want = append(want, event{item: item})
	}
	if !slices.Equal(events, want) {
		t.Errorf("events = %+v, want %+v", events, want)
	}
}

// assertItemsThenError fails unless events holds the items with ids, then
// one zero item with an error matching target, and nothing more.
func assertItemsThenError(t *testing.T, events []event, target error, ids ...string) {
	t.Helper()
	if len(events) != len(ids)+1 {
		t.Fatalf("got %d events %+v, want %d items and one error", len(events), events, len(ids))
	}
	assertItems(t, events[:len(ids)], ids...)
	last := events[len(ids)]
	if last.item != (testItem{}) || !errors.Is(last.err, target) {
		t.Errorf("last event = %+v, want zero item and an error matching %v", last, target)
	}
}

// assertFetches fails unless list was fetched exactly want times.
func assertFetches(t *testing.T, list *fakeList, want int32) {
	t.Helper()
	if got := list.fetches.Load(); got != want {
		t.Errorf("fetches = %d, want %d", got, want)
	}
}

func TestAllPagesInOrderWithExplicitLimit(t *testing.T) {
	list := &fakeList{pages: map[string][]testItem{
		"":    items("id1", "id2"),
		"id2": items("id3", "id4"),
		"id4": items("id5"),
	}}
	assertItems(t, collect(pagination.All(t.Context(), 2, list.fetch, idOf)), "id1", "id2", "id3", "id4", "id5")
	assertFetches(t, list, 3)
	want := []shared.CursorParams{{Limit: 2}, {Limit: 2, StartingAfter: "id2"}, {Limit: 2, StartingAfter: "id4"}}
	if !reflect.DeepEqual(list.calls, want) {
		t.Errorf("calls = %+v, want %+v", list.calls, want)
	}
}

func TestAllUnsetLimitSendsMax(t *testing.T) {
	full := make([]string, shared.MaxPageLimit)
	for index := range full {
		full[index] = "id" + strconv.Itoa(index)
	}
	list := &fakeList{pages: map[string][]testItem{"": items(full...), full[len(full)-1]: items("last")}}
	events := collect(pagination.All(t.Context(), 0, list.fetch, idOf))
	if len(events) != shared.MaxPageLimit+1 {
		t.Errorf("got %d events, want %d", len(events), shared.MaxPageLimit+1)
	}
	assertFetches(t, list, 2)
	for _, call := range list.calls {
		if call.Limit != shared.MaxPageLimit {
			t.Errorf("Limit = %d, want %d", call.Limit, shared.MaxPageLimit)
		}
	}
}

func TestAllStopRules(t *testing.T) {
	tests := []struct {
		name        string
		pages       map[string][]testItem
		wantIDs     []string
		wantFetches int32
	}{
		{name: "empty first page", pages: map[string][]testItem{}, wantFetches: 1},
		{name: "short page stops", pages: map[string][]testItem{"": items("id1", "id2")}, wantIDs: []string{"id1", "id2"}, wantFetches: 1},
		{name: "full page fetches again", pages: map[string][]testItem{"": items("id1", "id2", "id3")}, wantIDs: []string{"id1", "id2", "id3"}, wantFetches: 2},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			list := &fakeList{pages: test.pages}
			assertItems(t, collect(pagination.All(t.Context(), 3, list.fetch, idOf)), test.wantIDs...)
			assertFetches(t, list, test.wantFetches)
		})
	}
}

func TestAllIgnoresCount(t *testing.T) {
	var fetches atomic.Int32
	fetch := func(_ context.Context, cursor shared.CursorParams) (*shared.Page[testItem], error) {
		fetches.Add(1)
		if cursor.StartingAfter != "" {
			return &shared.Page[testItem]{Count: 50}, nil
		}
		return &shared.Page[testItem]{Count: 1, Data: items("id1", "id2")}, nil
	}
	assertItems(t, collect(pagination.All(t.Context(), 2, fetch, idOf)), "id1", "id2")
	if got := fetches.Load(); got != 2 {
		t.Errorf("fetches = %d, want 2", got)
	}
}

func TestAllNilPageStops(t *testing.T) {
	var fetches atomic.Int32
	fetch := func(context.Context, shared.CursorParams) (*shared.Page[testItem], error) {
		fetches.Add(1)
		return nil, nil
	}
	assertItems(t, collect(pagination.All(t.Context(), 2, fetch, idOf)))
	if got := fetches.Load(); got != 1 {
		t.Errorf("fetches = %d, want 1", got)
	}
}

func TestAllStalledCursor(t *testing.T) {
	tests := []struct {
		name        string
		pages       map[string][]testItem
		wantIDs     []string
		wantFetches int32
	}{
		{name: "repeats the cursor just used", pages: map[string][]testItem{"": items("id1", "id2"), "id2": items("id3", "id2")}, wantIDs: []string{"id1", "id2", "id3", "id2"}, wantFetches: 2},
		{name: "empty last id", pages: map[string][]testItem{"": items("id1", "")}, wantIDs: []string{"id1", ""}, wantFetches: 1},
		{name: "cycle", pages: map[string][]testItem{"": items("id1", "id2"), "id2": items("id3", "id4"), "id4": items("id5", "id2")}, wantIDs: []string{"id1", "id2", "id3", "id4", "id5", "id2"}, wantFetches: 3},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			list := &fakeList{pages: test.pages}
			assertItemsThenError(t, collect(pagination.All(t.Context(), 2, list.fetch, idOf)), shared.ErrCursorStalled, test.wantIDs...)
			assertFetches(t, list, test.wantFetches)
		})
	}
}

func TestAllFetchErrorYieldedOnce(t *testing.T) {
	errFetch := errors.New("fetch failed")
	var fetches atomic.Int32
	fetch := func(_ context.Context, cursor shared.CursorParams) (*shared.Page[testItem], error) {
		fetches.Add(1)
		if cursor.StartingAfter == "" {
			return &shared.Page[testItem]{Count: 2, Data: items("id1", "id2")}, nil
		}
		return &shared.Page[testItem]{Count: 2, Data: items("bad1", "bad2")}, errFetch
	}
	assertItemsThenError(t, collect(pagination.All(t.Context(), 2, fetch, idOf)), errFetch, "id1", "id2")
	if got := fetches.Load(); got != 2 {
		t.Errorf("fetches = %d, want 2", got)
	}
}

func TestAllInvalidLimit(t *testing.T) {
	for _, limit := range []int{-1, shared.MaxPageLimit + 1} {
		list := &fakeList{}
		events := collect(pagination.All(t.Context(), limit, list.fetch, idOf))
		if len(events) != 1 {
			t.Fatalf("limit %d: got %d events, want 1", limit, len(events))
		}
		if _, ok := errors.AsType[*shared.ValidationError](events[0].err); !ok || events[0].item != (testItem{}) {
			t.Errorf("limit %d: event = %+v, want zero item and *shared.ValidationError", limit, events[0])
		}
		assertFetches(t, list, 0)
	}
}
