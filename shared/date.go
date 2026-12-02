package shared

import (
	"bytes"
	"encoding/json"
	"errors"
	"time"
)

// Date is a calendar date for Bridge's yyyy-mm-dd fields, such as birth_date
// or incorporation_date.
//
// It decodes a "yyyy-mm-dd" string to midnight UTC, or null to zero. It
// encodes as a "yyyy-mm-dd" string in the value's own location, and the zero
// value encodes as null.
type Date struct{ time.Time }

// MarshalJSON encodes the zero value as null and any other value as a
// "yyyy-mm-dd" string.
func (d Date) MarshalJSON() ([]byte, error) {
	if d.IsZero() {
		return []byte("null"), nil
	}
	return json.Marshal(d.Format(time.DateOnly))
}

// UnmarshalJSON decodes a "yyyy-mm-dd" string or null (zero). Errors never
// echo the input.
func (d *Date) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		*d = Date{}
		return nil
	}
	if !bytes.HasPrefix(data, []byte(`"`)) {
		return errors.New("bridge: invalid date: not a string or null")
	}
	var text string
	// The decoder's error is dropped because its text can quote the input.
	if err := json.Unmarshal(data, &text); err != nil {
		return errors.New("bridge: invalid date: malformed JSON string")
	}
	parsed, err := time.Parse(time.DateOnly, text)
	if err != nil {
		// time's error text quotes the input, so it is not wrapped.
		return errors.New("bridge: invalid date: not yyyy-mm-dd")
	}
	d.Time = parsed
	return nil
}
