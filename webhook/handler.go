package webhook

import (
	"context"
	"errors"
	"io"
	"net/http"
)

// MaxBodyBytes is the largest request body Handler reads, 1 MiB. A larger
// body is rejected with 413 before any verification. Integrators on other
// routers should apply the same cap before calling ConstructEvent, which reads
// no size limit of its own.
const MaxBodyBytes = 1 << 20

// errMethodNotAllowed is reported to the error handler for a non-POST request.
var errMethodNotAllowed = errors.New("bridge: webhook handler accepts only POST")

// Handler returns an http.Handler that verifies each delivery, decodes it and
// passes the Event to fn. It answers:
//
//   - 405 with Allow: POST for any method other than POST
//   - 413 for a body over MaxBodyBytes
//   - 400 for a body that cannot be read
//   - 401 for a missing, malformed or bad signature
//   - 400 for a stale timestamp or a verified body that is not a valid event
//   - 500 for a Verifier without keys or when fn returns an error
//   - 200 with an empty body otherwise
//
// The handler verifies the raw body before decoding it, and calls fn only for
// verified, fresh, decodable events. fn gets the request's context. Response
// bodies are the generic status text, never an error message. Every non-200
// answer is reported to the WithErrorHandler function, if one is set.
//
// The handler never deduplicates or retries. Bridge redelivers on any non-2xx
// answer and may deliver the same event twice, so fn should be idempotent on
// Event.ID. Returning an error from fn makes Bridge retry. The handler is safe
// for concurrent use. Handler panics when fn is nil.
func (v *Verifier) Handler(fn func(context.Context, *Event) error) http.Handler {
	if fn == nil {
		panic("bridge: webhook handler callback must not be nil")
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			w.Header().Set("Allow", http.MethodPost)
			v.reject(w, r, http.StatusMethodNotAllowed, errMethodNotAllowed)
			return
		}
		body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, MaxBodyBytes))
		if err != nil {
			v.reject(w, r, readStatus(err), err)
			return
		}
		event, err := v.ConstructEvent(r.Header.Get(SignatureHeader), body)
		if err != nil {
			v.reject(w, r, eventStatus(err), err)
			return
		}
		if err := fn(r.Context(), event); err != nil {
			v.reject(w, r, http.StatusInternalServerError, err)
			return
		}
		w.WriteHeader(http.StatusOK)
	})
}

// reject reports err to the error handler, if any, then answers code with the
// generic status text. The body is never built from err.
func (v *Verifier) reject(w http.ResponseWriter, r *http.Request, code int, err error) {
	if v.errorHandler != nil {
		v.errorHandler(r, err)
	}
	http.Error(w, http.StatusText(code), code)
}

// readStatus maps a body read error to 413 for an oversize body and 400 for
// any other failure.
func readStatus(err error) int {
	if _, tooLarge := errors.AsType[*http.MaxBytesError](err); tooLarge {
		return http.StatusRequestEntityTooLarge
	}
	return http.StatusBadRequest
}

// eventStatus maps a ConstructEvent error to its status: 401 for a malformed
// header, a bad signature or a Verifier without keys (ErrNoKeys), 400 for a
// stale timestamp or invalid envelope and 500 for any other error.
func eventStatus(err error) int {
	switch {
	case errors.Is(err, ErrMalformedHeader), errors.Is(err, ErrBadSignature), errors.Is(err, ErrNoKeys):
		return http.StatusUnauthorized
	case errors.Is(err, ErrStaleTimestamp), errors.Is(err, ErrInvalidEvent):
		return http.StatusBadRequest
	default:
		return http.StatusInternalServerError
	}
}
