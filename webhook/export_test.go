package webhook

import "time"

// SetClock replaces the clock Verify reads. It exists only for the external
// webhook_test package: the clock stays unexported in the public API (D-07).
func SetClock(v *Verifier, now func() time.Time) {
	v.now = now
}
