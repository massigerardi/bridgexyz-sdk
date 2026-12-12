package request

import (
	"net/url"
	"strconv"
	"time"

	"github.com/massigerardi/bridgexyz-sdk/shared"
)

// SetString sets key to value in query. An empty value adds nothing.
func SetString(query url.Values, key, value string) {
	if value == "" {
		return
	}
	query.Set(key, value)
}

// SetInt sets key to value in decimal in query. Zero adds nothing.
func SetInt(query url.Values, key string, value int) {
	if value == 0 {
		return
	}
	query.Set(key, strconv.Itoa(value))
}

// SetBool sets key to "true" or "false" in query. A nil value adds nothing,
// so an explicit false is still sent.
func SetBool(query url.Values, key string, value *bool) {
	if value == nil {
		return
	}
	query.Set(key, strconv.FormatBool(*value))
}

// SetMillis sets key to value as Unix milliseconds in query. The zero time
// adds nothing.
func SetMillis(query url.Values, key string, value time.Time) {
	if value.IsZero() {
		return
	}
	query.Set(key, strconv.FormatInt(value.UnixMilli(), 10))
}

// SetCursorParams sets limit, starting_after and ending_before from cursor in
// query. Unset values add nothing.
func SetCursorParams(query url.Values, cursor shared.CursorParams) {
	SetInt(query, "limit", cursor.Limit)
	SetString(query, "starting_after", cursor.StartingAfter)
	SetString(query, "ending_before", cursor.EndingBefore)
}

// AddStrings adds the literal key (brackets included, such as
// "deposit_ids[]") once per value in caller order. An empty slice adds
// nothing. url.Values.Encode percent-encodes the brackets
// ("deposit_ids%5B%5D="); Bridge's acceptance of that form is unverified
// until VAC-06 (CD-28).
func AddStrings(query url.Values, key string, values []string) {
	for _, value := range values {
		query.Add(key, value)
	}
}
