package shared

import "strconv"

// MaxPageLimit is the largest page size Bridge accepts (CD-25).
const MaxPageLimit = 100

// CursorParams are the paging parameters of a Bridge cursor list. Services
// embed CursorParams in their own list params.
//
// On some endpoints Bridge also forbids combining a cursor with time filters
// such as updated_after_ms, and answers 400 (CD-25).
type CursorParams struct {
	// Limit is the page size, 1 to MaxPageLimit. 0 means unset, and Bridge's
	// default applies.
	Limit int
	// StartingAfter is an item id: the page starts after that item. It is
	// mutually exclusive with EndingBefore.
	StartingAfter string
	// EndingBefore is an item id: the page ends before that item. It is
	// mutually exclusive with StartingAfter.
	EndingBefore string
}

// Validate returns a *ValidationError when Limit is outside 0 to MaxPageLimit
// or when both cursors are set, and nil otherwise. It runs before any I/O.
func (p CursorParams) Validate() error {
	if p.Limit < 0 || p.Limit > MaxPageLimit {
		return &ValidationError{Field: "limit", Message: "must be between 1 and " + strconv.Itoa(MaxPageLimit) + ", or 0 for Bridge's default"}
	}
	if p.StartingAfter != "" && p.EndingBefore != "" {
		return &ValidationError{Field: "starting_after", Message: "cannot be combined with ending_before"}
	}
	return nil
}
