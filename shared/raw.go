package shared

import "bytes"

// rawHolder keeps the bytes behind a second pointer, so fmt's bad-verb path
// prints only an address and never the bytes.
type rawHolder struct{ data *[]byte }

// Raw carries the exact JSON bytes a response was decoded from, for fields
// the SDK does not model yet. Read them with RawJSON.
//
// Embed Raw by value, never as *shared.Raw, and only in top-level response
// types: the resource a method returns and each Page[T].Data item. Nested
// structs do not embed it (D-02).
//
// Raw defines no formatting or JSON methods, because embedding would promote
// them onto the parent type and take over its printing and decoding (CD-23).
// The bytes are never printed by any fmt verb or slog handler, and
// json.Marshal of the parent encodes only its modelled fields: re-encoding a
// response never re-emits the raw bytes.
type Raw struct{ raw *rawHolder }

// RawJSON returns a copy of the exact JSON bytes this value was decoded from,
// or nil when none are attached. It is the way to read fields the SDK does not
// model yet.
//
// The returned bytes are the unredacted response and may contain customer
// PII. Do not log or print them.
func (r Raw) RawJSON() []byte {
	if r.raw == nil || r.raw.data == nil {
		return nil
	}
	return bytes.Clone(*r.raw.data)
}

// setRawJSON stores a copy of data in a new holder.
func (r *Raw) setRawJSON(data []byte) {
	cloned := bytes.Clone(data)
	r.raw = &rawHolder{data: &cloned}
}

// rawSetter is implemented by a pointer to any type that embeds Raw.
type rawSetter interface{ setRawJSON([]byte) }

// AttachRawJSON stores a copy of data on target when target is a pointer to a
// type that embeds Raw, and reports whether it did. It reports false for any
// other target. The transport and the page decoder call it after a successful
// decode.
func AttachRawJSON(target any, data []byte) bool {
	setter, ok := target.(rawSetter)
	if ok {
		setter.setRawJSON(data)
	}
	return ok
}
