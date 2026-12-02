package shared

import "encoding/json"

// nullableState records whether a Nullable is unset, null or set.
type nullableState uint8

const (
	nullableUnset nullableState = iota
	nullableNull
	nullableSet
)

// Nullable is a field that can be left out, sent as an explicit null to clear
// it, or sent with a value.
//
// Use it only on fields Bridge documents as clearable, such as a liquidation
// address's destination_ach_reference or a customer's middle_name, and tag
// them omitzero so an unset field is left out. Build values with Null or
// Some. An absent field decodes as unset, null decodes as null.
type Nullable[T any] struct {
	value T
	state nullableState
}

// Null returns a Nullable that encodes as an explicit JSON null.
func Null[T any]() Nullable[T] {
	return Nullable[T]{state: nullableNull}
}

// Some returns a Nullable that holds value.
func Some[T any](value T) Nullable[T] {
	return Nullable[T]{value: value, state: nullableSet}
}

// IsZero reports whether the field is unset, so omitzero leaves it out.
func (n Nullable[T]) IsZero() bool {
	return n.state == nullableUnset
}

// IsNull reports whether the field is an explicit null.
func (n Nullable[T]) IsNull() bool {
	return n.state == nullableNull
}

// Get returns the value, and true only when the field is set.
func (n Nullable[T]) Get() (T, bool) {
	return n.value, n.state == nullableSet
}

// MarshalJSON encodes a set field as its value and a null field as null. An
// unset field also encodes as null, as a fallback: omitzero leaves it out.
func (n Nullable[T]) MarshalJSON() ([]byte, error) {
	if n.state != nullableSet {
		return []byte("null"), nil
	}
	return json.Marshal(n.value)
}

// UnmarshalJSON decodes null as an explicit null, and anything else into the
// value, marking the field set.
func (n *Nullable[T]) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		*n = Null[T]()
		return nil
	}
	var value T
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	*n = Some(value)
	return nil
}
