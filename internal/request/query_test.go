package request

import (
	"net/url"
	"testing"
	"time"

	"github.com/massigerardi/bridgexyz-sdk/shared"
)

func TestSetString(t *testing.T) {
	tests := []struct {
		name  string
		value string
		want  string
	}{
		{name: "empty omitted", value: "", want: ""},
		{name: "escaped", value: "a@b", want: "email=a%40b"},
		{name: "no injection", value: "x&limit=1#y", want: "email=x%26limit%3D1%23y"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			query := url.Values{}
			SetString(query, "email", test.value)
			if got := query.Encode(); got != test.want {
				t.Errorf("Encode() = %q, want %q", got, test.want)
			}
		})
	}
}

func TestSetInt(t *testing.T) {
	tests := []struct {
		name  string
		value int
		want  string
	}{
		{name: "zero omitted", value: 0, want: ""},
		{name: "set", value: 100, want: "limit=100"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			query := url.Values{}
			SetInt(query, "limit", test.value)
			if got := query.Encode(); got != test.want {
				t.Errorf("Encode() = %q, want %q", got, test.want)
			}
		})
	}
}

func TestSetBool(t *testing.T) {
	tests := []struct {
		name  string
		value *bool
		want  string
	}{
		{name: "nil omitted", value: nil, want: ""},
		{name: "false sent", value: new(false), want: "dedicated=false"},
		{name: "true sent", value: new(true), want: "dedicated=true"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			query := url.Values{}
			SetBool(query, "dedicated", test.value)
			if got := query.Encode(); got != test.want {
				t.Errorf("Encode() = %q, want %q", got, test.want)
			}
		})
	}
}

func TestSetMillis(t *testing.T) {
	tests := []struct {
		name  string
		value time.Time
		want  string
	}{
		{name: "zero omitted", value: time.Time{}, want: ""},
		{name: "milliseconds", value: time.UnixMilli(1700000000123), want: "updated_after_ms=1700000000123"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			query := url.Values{}
			SetMillis(query, "updated_after_ms", test.value)
			if got := query.Encode(); got != test.want {
				t.Errorf("Encode() = %q, want %q", got, test.want)
			}
		})
	}
}

func TestSetCursorParams(t *testing.T) {
	tests := []struct {
		name   string
		cursor shared.CursorParams
		want   string
	}{
		{name: "limit and starting_after", cursor: shared.CursorParams{Limit: 25, StartingAfter: "a"}, want: "limit=25&starting_after=a"},
		{name: "ending_before", cursor: shared.CursorParams{EndingBefore: "b"}, want: "ending_before=b"},
		{name: "zero value omitted", cursor: shared.CursorParams{}, want: ""},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			query := url.Values{}
			SetCursorParams(query, test.cursor)
			if got := query.Encode(); got != test.want {
				t.Errorf("Encode() = %q, want %q", got, test.want)
			}
		})
	}
}

func TestAddStrings(t *testing.T) {
	tests := []struct {
		name   string
		values []string
		want   string
	}{
		{name: "caller order", values: []string{"b", "a"}, want: "deposit_ids%5B%5D=b&deposit_ids%5B%5D=a"},
		{name: "empty omitted", values: []string{}, want: ""},
		{name: "nil omitted", values: nil, want: ""},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			query := url.Values{}
			AddStrings(query, "deposit_ids[]", test.values)
			if got := query.Encode(); got != test.want {
				t.Errorf("Encode() = %q, want %q", got, test.want)
			}
		})
	}
}

func TestQueryEncodeSortsKeys(t *testing.T) {
	query := url.Values{"to": {"mxn"}, "from": {"usd"}}
	if got, want := query.Encode(), "from=usd&to=mxn"; got != want {
		t.Errorf("Encode() = %q, want %q", got, want)
	}
}
