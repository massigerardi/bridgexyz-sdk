// Package pagination iterates Bridge's cursor lists.
package pagination

import (
	"context"
	"iter"

	"github.com/massigerardi/bridgexyz-sdk/shared"
)

// All returns an iterator over every item of a cursor list, fetched one page
// at a time with fetch. Each range starts again from the first page.
//
// All owns starting_after: every fetch receives limit, or shared.MaxPageLimit
// when limit is 0, and the id of the previous page's last item (idOf) as
// StartingAfter, empty on the first fetch. It stops after a page shorter than
// the limit, since Bridge sends no "more pages" flag and Count is only the
// page size (CD-25). An invalid limit, a done context or a fetch error is
// yielded once and ends the iteration. A next cursor that is empty or was
// already used yields shared.ErrCursorStalled once, so the iteration always
// ends. Iteration may be stopped with break, and no page is prefetched.
//
// Services validate their params before calling All, and refuse with Fail any
// filter Bridge forbids alongside a cursor, because All sets starting_after
// from the second page on.
func All[T any](
	ctx context.Context,
	limit int,
	fetch func(ctx context.Context, cursor shared.CursorParams) (*shared.Page[T], error),
	idOf func(T) string,
) iter.Seq2[T, error] {
	return func(yield func(T, error) bool) {
		var zero T
		if err := (shared.CursorParams{Limit: limit}).Validate(); err != nil {
			yield(zero, err)
			return
		}
		pageLimit := effectiveLimit(limit)
		usedCursors := map[string]bool{}
		cursor := ""
		for {
			if err := ctx.Err(); err != nil {
				yield(zero, err)
				return
			}
			page, err := fetch(ctx, shared.CursorParams{Limit: pageLimit, StartingAfter: cursor})
			if err != nil {
				yield(zero, err)
				return
			}
			if page == nil || !yieldItems(page.Data, yield) || len(page.Data) < pageLimit {
				return
			}
			usedCursors[cursor] = true
			cursor = idOf(page.Data[len(page.Data)-1])
			if cursor == "" || usedCursors[cursor] {
				yield(zero, shared.ErrCursorStalled)
				return
			}
		}
	}
}

// Fail returns an iterator that yields err once with the zero item. A
// service's All returns it to refuse invalid params, or a filter Bridge
// forbids alongside a cursor, before any I/O.
func Fail[T any](err error) iter.Seq2[T, error] {
	return func(yield func(T, error) bool) {
		var zero T
		yield(zero, err)
	}
}

// effectiveLimit returns the page size All sends: limit, or
// shared.MaxPageLimit when limit is 0.
func effectiveLimit(limit int) int {
	if limit == 0 {
		return shared.MaxPageLimit
	}
	return limit
}

// yieldItems yields items in order and reports whether the caller wants more.
func yieldItems[T any](items []T, yield func(T, error) bool) bool {
	for _, item := range items {
		if !yield(item, nil) {
			return false
		}
	}
	return true
}
