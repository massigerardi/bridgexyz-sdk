package request

import (
	"errors"
	"testing"

	"github.com/massigerardi/bridge-sdk/shared"
)

func TestPathSegment(t *testing.T) {
	// The refusal text is fixed, so it never echoes the input.
	refusal := "bridge: invalid customerID: must be a non-empty ID other than . or .."
	tests := []struct {
		name    string
		value   string
		want    string
		refused bool
	}{
		{name: "empty", value: "", refused: true},
		{name: "whitespace", value: " ", refused: true},
		{name: "dot", value: ".", refused: true},
		{name: "dot dot", value: "..", refused: true},
		{name: "plain id", value: "cus_123", want: "cus_123"},
		{name: "slash", value: "a/b", want: "a%2Fb"},
		{name: "question mark", value: "a?b", want: "a%3Fb"},
		{name: "hash", value: "a#b", want: "a%23b"},
		{name: "encoded dot dot", value: "%2e%2e", want: "%252e%252e"},
		{name: "three dots", value: "...", want: "..."},
		{name: "leading dot", value: ".a", want: ".a"},
		{name: "trailing dot", value: "a.", want: "a."},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, err := PathSegment("customerID", test.value)
			if got != test.want {
				t.Errorf("PathSegment(%q) = %q, want %q", test.value, got, test.want)
			}
			if !test.refused {
				if err != nil {
					t.Errorf("PathSegment(%q) error = %v, want nil", test.value, err)
				}
				return
			}
			validation, ok := errors.AsType[*shared.ValidationError](err)
			if !ok {
				t.Fatalf("PathSegment(%q) error = %v, want *shared.ValidationError", test.value, err)
			}
			if validation.Field != "customerID" {
				t.Errorf("Field = %q, want %q", validation.Field, "customerID")
			}
			if validation.Error() != refusal {
				t.Errorf("Error() = %q, want %q", validation.Error(), refusal)
			}
		})
	}
}

func TestPath(t *testing.T) {
	tests := []struct {
		name     string
		base     string
		segments []string
		want     string
	}{
		{name: "segments", base: "/customers", segments: []string{"cus_1", "wallets"}, want: "/customers/cus_1/wallets"},
		{name: "no segments", base: "/exchange_rates", want: "/exchange_rates"},
		{name: "escaped segment kept", base: "/customers", segments: []string{"a%2Fb"}, want: "/customers/a%2Fb"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := Path(test.base, test.segments...); got != test.want {
				t.Errorf("Path(%q, %q) = %q, want %q", test.base, test.segments, got, test.want)
			}
		})
	}
}
