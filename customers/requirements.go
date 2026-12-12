package customers

import "encoding/json"

// EndorsementRequirements lists what an endorsement still needs and what it
// already has. Every leaf stays raw JSON, because objects arrived where the
// spec says strings, observed in sandbox on 2026-10-30, so shape drift never
// fails a decode (CD-36).
type EndorsementRequirements struct {
	// Complete lists the requirements already met. Leaves are usually
	// strings, but objects such as {"associated_person": ..., "items": [...]}
	// arrived too, observed in sandbox on 2026-10-30 (CD-36).
	Complete []json.RawMessage `json:"complete"`
	// Pending lists the requirements Bridge is still checking.
	Pending []json.RawMessage `json:"pending"`
	// Missing is the tree of requirements still to meet, such as
	// {"all_of": [...]} with nested {"any_of": [...]} objects. When Bridge
	// sends null, Missing holds the bytes null, never nil; test it with
	// string(Missing) == "null".
	Missing json.RawMessage `json:"missing"`
	// Issues lists the problems Bridge found, as strings or objects.
	Issues []json.RawMessage `json:"issues"`
}
