package webhooks

import (
	"context"
	"iter"
	"net/url"

	"github.com/massigerardi/bridgexyz-sdk/internal/pagination"
	"github.com/massigerardi/bridgexyz-sdk/internal/request"
	"github.com/massigerardi/bridgexyz-sdk/shared"
)

// EventListParams are the query parameters of the account-wide webhook
// events list. Unset fields are not sent. StartingAfter and EndingBefore take
// an event's ID. Limit is capped at 100 by CursorParams.Validate, although
// the spec allows up to 500 on this route (CD-105).
type EventListParams struct {
	shared.CursorParams
	// Category keeps only the events of this category. Empty sends nothing;
	// any other value, known or not, is sent unchanged, since the spec's
	// category list is wider than the EventCategory constants.
	Category EventCategory
}

// ListEvents returns one page of the webhook events of the account across
// every endpoint, through GET /webhook_events, filtered by params. Items keep
// Bridge's order, ascending event_sequence per the spec, and Count is the
// page size, not a total. The spec limits results to the events created in
// the last 90 days. It sends one GET with no body and no Idempotency-Key.
//
// Params that fail Validate return *shared.ValidationError before any
// request. A status of 300 or above returns *shared.APIError. Use AllEvents
// to iterate every page.
//
// Observed in sandbox on 2026-12-12 (CD-105): the envelope was {count, data}
// with count equal to the page size, items came in ascending event_sequence
// order, category combined with starting_after, ending_before returned the
// events just before the cursor still in ascending order, and an unknown
// category with no events answered 200 with count 0.
func (s *Service) ListEvents(ctx context.Context, params EventListParams) (*shared.Page[Event], error) {
	if err := params.Validate(); err != nil {
		return nil, err
	}
	query := url.Values{}
	request.SetCursorParams(query, params.CursorParams)
	request.SetString(query, "category", string(params.Category))
	var page shared.Page[Event]
	if err := s.client.Get(ctx, pathWebhookEvents, query, &page); err != nil {
		return nil, err
	}
	return &page, nil
}

// AllEvents returns an iterator over every webhook event of the account that
// matches params, fetched one page at a time with ListEvents: one GET per
// page, with no Idempotency-Key. Items keep Bridge's order, and each range
// starts again from the first page. The spec limits results to the last 90
// days.
//
// AllEvents sends params.Limit on every page, or limit 100 when Limit is 0,
// and the same Category on every page. From the second page on it sets
// starting_after itself, to the id of the last event, so the iteration pages
// forward and stays in ascending event_sequence order (CD-105). It stops
// after a page shorter than the limit, and yields shared.ErrCursorStalled
// once when the next cursor is empty or was already used.
//
// Params that fail Validate, or that set StartingAfter or EndingBefore,
// yield one *shared.ValidationError before any request. Use ListEvents to
// page manually.
func (s *Service) AllEvents(ctx context.Context, params EventListParams) iter.Seq2[Event, error] {
	if err := params.Validate(); err != nil {
		return pagination.Fail[Event](err)
	}
	const cursorRefusal = "is set by AllEvents; use ListEvents to page manually"
	if params.StartingAfter != "" {
		return pagination.Fail[Event](&shared.ValidationError{Field: "starting_after", Message: cursorRefusal})
	}
	if params.EndingBefore != "" {
		return pagination.Fail[Event](&shared.ValidationError{Field: "ending_before", Message: cursorRefusal})
	}
	fetch := func(ctx context.Context, cursor shared.CursorParams) (*shared.Page[Event], error) {
		pageParams := params
		pageParams.CursorParams = cursor
		return s.ListEvents(ctx, pageParams)
	}
	return pagination.All(ctx, params.Limit, fetch, func(event Event) string { return event.ID })
}
