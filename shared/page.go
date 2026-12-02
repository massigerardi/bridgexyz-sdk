package shared

import (
	"encoding/json"
	"errors"
)

// ErrCursorStalled is returned by a service's All iterator when the next
// cursor would be empty or was already used in the same iteration, so the
// iteration stops instead of looping. It is only returned after a fetch.
var ErrCursorStalled = errors.New("bridge: list cursor did not advance")

// Page is one page of a Bridge list response. Bridge sends no "more pages"
// flag, so Page has none: iterate every page with the service's All method
// (CD-25).
//
// Each item in Data carries its own raw JSON when T embeds Raw (D-02). Page
// keeps no envelope bytes (D-03).
type Page[T any] struct {
	// Count is the number of items on this page, the page size, not a total
	// (CD-25).
	Count int `json:"count"`
	// Data holds the page's items in server order.
	Data []T `json:"data"`
}

// pageEnvelope is the wire shape of a list response with its items undecoded.
type pageEnvelope struct {
	Count int               `json:"count"`
	Data  []json.RawMessage `json:"data"`
}

// UnmarshalJSON decodes the page and attaches to each item the exact bytes of
// its own element when T embeds Raw. On any error the page is left unchanged.
func (p *Page[T]) UnmarshalJSON(data []byte) error {
	var envelope pageEnvelope
	if err := json.Unmarshal(data, &envelope); err != nil {
		return err
	}
	items := make([]T, 0, len(envelope.Data))
	for _, element := range envelope.Data {
		var item T
		if err := json.Unmarshal(element, &item); err != nil {
			return err
		}
		AttachRawJSON(&item, element)
		items = append(items, item)
	}
	p.Count = envelope.Count
	p.Data = items
	return nil
}
