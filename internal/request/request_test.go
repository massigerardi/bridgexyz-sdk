package request

import (
	"errors"
	"testing"

	"github.com/massigerardi/bridgexyz-sdk/shared"
)

func TestPathSegment(t *testing.T) {
	// The refusal texts are fixed, so they never echo the input.
	const (
		blankOrDots = "bridge: invalid customerID: must be a non-empty ID other than . or .."
		slash       = "bridge: invalid customerID: must not contain /"
	)
	tests := []struct {
		name    string
		value   string
		want    string
		message string
	}{
		{name: "empty", value: "", message: blankOrDots},
		{name: "whitespace", value: " ", message: blankOrDots},
		{name: "dot", value: ".", message: blankOrDots},
		{name: "dot dot", value: "..", message: blankOrDots},
		{name: "slash", value: "a/b", message: slash},
		{name: "only slash", value: "/", message: slash},
		{name: "dot dot slash", value: "../x", message: slash},
		{name: "encoded slash", value: "a%2Fb", message: slash},
		{name: "encoded slash lowercase", value: "a%2fb", message: slash},
		{name: "dot dot encoded slash", value: "..%2F..", message: slash},
		{name: "only encoded slash", value: "%2F", message: slash},
		{name: "encoded slash with invalid escape", value: "a%2F%zz", message: slash},
		{name: "plain id", value: "cus_123", want: "cus_123"},
		{name: "question mark", value: "a?b", want: "a%3Fb"},
		{name: "hash", value: "a#b", want: "a%23b"},
		{name: "encoded dot dot", value: "%2e%2e", want: "%252e%252e"},
		{name: "three dots", value: "...", want: "..."},
		{name: "leading dot", value: ".a", want: ".a"},
		{name: "trailing dot", value: "a.", want: "a."},
		{name: "invalid escape", value: "a%zzb", want: "a%25zzb"},
		{name: "double encoded slash", value: "%252F", want: "%25252F"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, err := PathSegment("customerID", test.value)
			if got != test.want {
				t.Errorf("PathSegment(%q) = %q, want %q", test.value, got, test.want)
			}
			if test.message == "" {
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
			if validation.Error() != test.message {
				t.Errorf("Error() = %q, want %q", validation.Error(), test.message)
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
