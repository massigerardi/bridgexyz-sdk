package shared

import "testing"

func TestIdempotencyKeyValid(t *testing.T) {
	tests := []struct {
		key  IdempotencyKey
		want bool
	}{
		{key: "", want: false},
		{key: "   ", want: false},
		{key: "a\r\nb", want: false},
		{key: "a\x00b", want: false},
		{key: "a\tb", want: false},
		{key: "abc", want: true},
		{key: "sdk-test-ABC234", want: true},
	}
	for _, test := range tests {
		if got := test.key.Valid(); got != test.want {
			t.Errorf("IdempotencyKey(%q).Valid() = %t, want %t", string(test.key), got, test.want)
		}
	}
	if got := string(IdempotencyKey("sdk-test-ABC234")); got != "sdk-test-ABC234" {
		t.Errorf("string(key) = %q, want %q", got, "sdk-test-ABC234")
	}
}
