package shared

import (
	"encoding/json"
	"testing"
)

// nullableString is a request body with one clearable string field.
type nullableString struct {
	N Nullable[string] `json:"n,omitzero"`
}

func TestNullableMarshal(t *testing.T) {
	tests := []struct {
		name  string
		value any
		want  string
	}{
		{name: "unset", value: nullableString{}, want: `{}`},
		{name: "null", value: nullableString{N: Null[string]()}, want: `{"n":null}`},
		{name: "empty string", value: nullableString{N: Some("")}, want: `{"n":""}`},
		{name: "value", value: nullableString{N: Some("abc")}, want: `{"n":"abc"}`},
		{name: "false", value: Some(false), want: `false`},
	}
	for _, test := range tests {
		got, err := json.Marshal(test.value)
		if err != nil {
			t.Fatalf("%s: Marshal: %v", test.name, err)
		}
		if string(got) != test.want {
			t.Errorf("%s: Marshal = %s, want %s", test.name, got, test.want)
		}
	}
}

func TestNullableUnmarshal(t *testing.T) {
	null := nullableDecode(t, `{"n":null}`)
	if !null.N.IsNull() {
		t.Errorf(`{"n":null}: IsNull() = false, want true`)
	}

	set := nullableDecode(t, `{"n":"x"}`)
	if value, ok := set.N.Get(); value != "x" || !ok {
		t.Errorf(`{"n":"x"}: Get() = (%q, %t), want ("x", true)`, value, ok)
	}

	absent := nullableDecode(t, `{}`)
	if !absent.N.IsZero() {
		t.Errorf(`{}: IsZero() = false, want true`)
	}

	var invalid nullableString
	if err := json.Unmarshal([]byte(`{"n":1}`), &invalid); err == nil {
		t.Errorf(`{"n":1}: Unmarshal succeeded, want an error`)
	}
}

// nullableDecode decodes body into a nullableString and fails the test on
// error.
func nullableDecode(t *testing.T, body string) nullableString {
	t.Helper()
	var decoded nullableString
	if err := json.Unmarshal([]byte(body), &decoded); err != nil {
		t.Fatalf("Unmarshal(%s): %v", body, err)
	}
	return decoded
}
