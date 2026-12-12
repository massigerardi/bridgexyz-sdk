package transfers

import (
	"context"
	"iter"
	"net/url"
	"time"

	"github.com/massigerardi/bridgexyz-sdk/internal/pagination"
	"github.com/massigerardi/bridgexyz-sdk/internal/request"
	"github.com/massigerardi/bridgexyz-sdk/shared"
)

// ListParams are the query parameters of the transfer list. Unset fields are
// not sent. StartingAfter and EndingBefore take a transfer's ID; Bridge
// orders transfers newest first.
//
// UpdatedAfter and UpdatedBefore are sent as Unix milliseconds
// (updated_after_ms, updated_before_ms), and only when non-zero. Bridge
// accepts at most one of starting_after, ending_before, updated_after_ms and
// updated_before_ms (CD-25, CD-77). Bridge's undocumented created_after_ms
// and created_before_ms are not modelled.
type ListParams struct {
	shared.CursorParams
	// TxHash keeps only the transfers with this transaction hash.
	TxHash string
	// State keeps only the transfers in this state. It is sent as is, so a
	// state the SDK does not name can be used.
	State TransferState
	// TemplateID keeps only the transfers made from this static template.
	TemplateID string
	// UpdatedAfter keeps only the transfers updated after this time.
	UpdatedAfter time.Time
	// UpdatedBefore keeps only the transfers updated before this time.
	UpdatedBefore time.Time
}

// Validate returns a *shared.ValidationError when the cursor params are
// invalid, or when more than one of StartingAfter, EndingBefore,
// UpdatedAfter and UpdatedBefore is set (field updated_after_ms, CD-77),
// checked in that order. State is not checked. It runs before any I/O.
func (p ListParams) Validate() error {
	if err := p.CursorParams.Validate(); err != nil {
		return err
	}
	set := 0
	for _, isSet := range []bool{p.StartingAfter != "", p.EndingBefore != "", !p.UpdatedAfter.IsZero(), !p.UpdatedBefore.IsZero()} {
		if isSet {
			set++
		}
	}
	if set > 1 {
		return &shared.ValidationError{
			Field:   "updated_after_ms",
			Message: "Bridge accepts at most one of starting_after, ending_before, updated_after_ms and updated_before_ms",
		}
	}
	return nil
}

// List returns one page of transfers. Items keep Bridge's order, newest
// first, and Count is the page size, not a total (CD-25). It sends one GET
// to /transfers with no body and no Idempotency-Key. Items log only their
// safe fields through Transfer.LogValue and shared.Page.LogValue.
//
// Params that fail Validate return *shared.ValidationError before any
// request. Use All to iterate every page.
func (s *Service) List(ctx context.Context, params ListParams) (*shared.Page[Transfer], error) {
	return s.list(ctx, pathTransfers, params)
}

// All returns an iterator over every transfer, fetched one page at a time
// with List: one GET per page, with no Idempotency-Key. Items keep Bridge's
// order, newest first, and each range starts again from the first page.
// Items log only their safe fields.
//
// All sends params.Limit on every page, or limit 100 when Limit is 0, and
// the same TxHash, State and TemplateID on every page. From the second page
// on it sets starting_after itself, to the id of the last transfer. It stops
// after a page shorter than the limit, and yields shared.ErrCursorStalled
// once when the next cursor is empty or was already used.
//
// Params that fail Validate, set StartingAfter or EndingBefore, or set
// UpdatedAfter or UpdatedBefore yield one *shared.ValidationError before any
// request: Bridge answers 400 to a time filter alongside the cursor this
// iterator sets from the second page on (CD-25, CD-77). Use List to page
// manually or to filter by update time.
func (s *Service) All(ctx context.Context, params ListParams) iter.Seq2[Transfer, error] {
	return s.all(ctx, pathTransfers, params)
}

// list sends one GET to the escaped list path with the query of params.
func (s *Service) list(ctx context.Context, path string, params ListParams) (*shared.Page[Transfer], error) {
	if err := params.Validate(); err != nil {
		return nil, err
	}
	query := url.Values{}
	request.SetCursorParams(query, params.CursorParams)
	request.SetString(query, "tx_hash", params.TxHash)
	request.SetString(query, "state", string(params.State))
	request.SetString(query, "template_id", params.TemplateID)
	request.SetMillis(query, "updated_after_ms", params.UpdatedAfter)
	request.SetMillis(query, "updated_before_ms", params.UpdatedBefore)
	var page shared.Page[Transfer]
	if err := s.client.Get(ctx, path, query, &page); err != nil {
		return nil, err
	}
	return &page, nil
}

// all iterates the escaped list path with list, refusing invalid params,
// caller-set cursors and time filters.
func (s *Service) all(ctx context.Context, path string, params ListParams) iter.Seq2[Transfer, error] {
	if err := params.Validate(); err != nil {
		return pagination.Fail[Transfer](err)
	}
	const cursorRefusal = "is set by All; use List to page manually"
	if params.StartingAfter != "" {
		return pagination.Fail[Transfer](&shared.ValidationError{Field: "starting_after", Message: cursorRefusal})
	}
	if params.EndingBefore != "" {
		return pagination.Fail[Transfer](&shared.ValidationError{Field: "ending_before", Message: cursorRefusal})
	}
	const timeRefusal = "Bridge refuses time filters alongside the cursor All sets; use List"
	if !params.UpdatedAfter.IsZero() {
		return pagination.Fail[Transfer](&shared.ValidationError{Field: "updated_after_ms", Message: timeRefusal})
	}
	if !params.UpdatedBefore.IsZero() {
		return pagination.Fail[Transfer](&shared.ValidationError{Field: "updated_before_ms", Message: timeRefusal})
	}
	fetch := func(ctx context.Context, cursor shared.CursorParams) (*shared.Page[Transfer], error) {
		pageParams := params
		pageParams.CursorParams = cursor
		return s.list(ctx, path, pageParams)
	}
	return pagination.All(ctx, params.Limit, fetch, func(transfer Transfer) string { return transfer.ID })
}
