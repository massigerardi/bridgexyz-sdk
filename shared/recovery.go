package shared

import "fmt"

// UnreadableResponseError is returned when a response whose status means the
// request may have been processed (2xx or 5xx) has a body that could not be
// read or decoded. The write may have landed, so read the resource back
// before you resubmit with a new idempotency key.
type UnreadableResponseError struct {
	// StatusCode is the HTTP status that was received.
	StatusCode int
	// Err is the read or decode error.
	Err error
}

// Error returns the status and the wrapped error, and says the request may
// have been processed.
func (e *UnreadableResponseError) Error() string {
	return fmt.Sprintf("bridge: HTTP %d: response body could not be read or decoded; the request may have been processed: %v", e.StatusCode, e.Err)
}

// Unwrap returns the wrapped read or decode error.
func (e *UnreadableResponseError) Unwrap() error {
	return e.Err
}
