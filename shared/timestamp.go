package shared

import (
	"bytes"
	"encoding/json"
	"errors"
	"strconv"
	"time"
)

// Timestamp is a point in time in a Bridge response or request (CD-19).
//
// It decodes an RFC 3339 string with or without fractional seconds, Unix
// milliseconds as a JSON integer or numeric string (in UTC), or null (zero).
// It encodes as an RFC 3339 string with nanoseconds in UTC, and the zero value
// encodes as null. Query parameters that take milliseconds are formatted by
// the request helpers, not by Timestamp.
type Timestamp struct{ time.Time }

// MarshalJSON encodes the zero value as null and any other value as an
// RFC 3339 string in UTC.
func (t Timestamp) MarshalJSON() ([]byte, error) {
	if t.IsZero() {
		return []byte("null"), nil
	}
	return json.Marshal(t.UTC().Format(time.RFC3339Nano))
}

// UnmarshalJSON decodes an RFC 3339 string, Unix milliseconds (number or
// numeric string) or null (zero). Errors never echo the input.
func (t *Timestamp) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		*t = Timestamp{}
		return nil
	}
	text := string(data)
	quoted := bytes.HasPrefix(data, []byte(`"`))
	if quoted {
		// The decoder's error is dropped because its text can quote the input.
		if err := json.Unmarshal(data, &text); err != nil {
			return errors.New("bridge: invalid timestamp: malformed JSON string")
		}
	}
	switch {
	case isUnixMillis(text):
		milliseconds, err := strconv.ParseInt(text, 10, 64)
		if err != nil {
			// strconv's error text quotes the input, so it is not wrapped.
			return errors.New("bridge: invalid timestamp: milliseconds out of range")
		}
		t.Time = time.UnixMilli(milliseconds).UTC()
	case quoted:
		parsed, err := time.Parse(time.RFC3339Nano, text)
		if err != nil {
			// time's error text quotes the input, so it is not wrapped.
			return errors.New("bridge: invalid timestamp: not RFC 3339 or Unix milliseconds")
		}
		t.Time = parsed
	default:
		return errors.New("bridge: invalid timestamp: not a string, integer or null")
	}
	return nil
}

// isUnixMillis reports whether text is ASCII digits, optionally led by '-'.
func isUnixMillis(text string) bool {
	if len(text) > 0 && text[0] == '-' {
		text = text[1:]
	}
	if text == "" {
		return false
	}
	for _, character := range []byte(text) {
		if character < '0' || character > '9' {
			return false
		}
	}
	return true
}
