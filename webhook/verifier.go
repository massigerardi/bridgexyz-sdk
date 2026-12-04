package webhook

import (
	"crypto/rsa"
	"errors"
	"net/http"
	"slices"
	"time"
)

// SignatureHeader is the request header that carries Bridge's webhook
// signature.
const SignatureHeader = "X-Webhook-Signature"

// DefaultTolerance is how far the signature timestamp t may lie from the
// current time, in the past or in the future, before Verify rejects the
// delivery as stale.
const DefaultTolerance = 10 * time.Minute

// Sentinel errors returned by Verify. Match them with errors.Is. No message
// contains the header, the body or a key.
var (
	// ErrMalformedHeader is returned when the signature header is missing a
	// t, has a t that is not all digits or appears twice, or carries no v0
	// (or too many).
	ErrMalformedHeader = errors.New("bridge: webhook signature header is malformed")
	// ErrStaleTimestamp is returned when the signature timestamp lies outside
	// the tolerance window around the current time.
	ErrStaleTimestamp = errors.New("bridge: webhook timestamp is outside the tolerance window")
	// ErrBadSignature is returned when no v0 signature verifies under any of
	// the Verifier's keys.
	ErrBadSignature = errors.New("bridge: webhook signature does not verify")
	// ErrNoKeys is returned by NewVerifier when keys is empty, and by Verify
	// for a Verifier without keys, such as the zero Verifier. Handler answers
	// it with 401.
	ErrNoKeys = errors.New("bridge: webhook verifier needs at least one public key")
)

// Construction errors. A Verifier without a key would reject everything, so
// NewVerifier fails closed instead.
var (
	errNilKey = errors.New("bridge: webhook public key must not be nil")
	// errBadTolerance is returned when WithTolerance sets a zero or negative
	// window: the freshness check cannot be disabled.
	errBadTolerance = errors.New("bridge: webhook tolerance must be positive")
)

// Verifier checks the signature of inbound webhook deliveries against one or
// more endpoint public keys. Several keys let an endpoint rotate its key: a
// delivery verifies when any key accepts any of its signatures.
//
// Build a Verifier only with NewVerifier. It is immutable after construction
// and safe for concurrent use. A zero Verifier has no keys and rejects every
// delivery.
type Verifier struct {
	keys         []*rsa.PublicKey
	tolerance    time.Duration
	now          func() time.Time
	errorHandler func(*http.Request, error)
}

// Option configures a Verifier built by NewVerifier.
type Option func(*Verifier)

// WithTolerance sets how far the signature timestamp t may lie from the
// current time before Verify rejects the delivery with ErrStaleTimestamp. The
// window applies to t both in the past and in the future. The default is
// DefaultTolerance. A zero or negative d makes NewVerifier return an error,
// because the check cannot be disabled. When several WithTolerance options
// are passed, the last one wins.
func WithTolerance(d time.Duration) Option {
	return func(v *Verifier) {
		v.tolerance = d
	}
}

// WithErrorHandler sets fn to observe the deliveries Handler rejects. Handler
// calls fn once for every non-200 outcome, before writing the response, and
// never on 200. fn receives the request and the error:
//
//   - 405: an error whose message starts with "bridge: webhook" (wrong method)
//   - 413: the *http.MaxBytesError from reading the body
//   - 400: the body read error, ErrStaleTimestamp or ErrInvalidEvent
//   - 401: ErrMalformedHeader or ErrBadSignature
//   - 500: the callback's own error, or a "bridge: webhook" error for a
//     Verifier without keys
//
// The SDK's errors never carry body bytes, event_object or the signature. fn
// cannot change the response, and it must be safe for concurrent use. A nil
// fn keeps the default, which reports nothing. When several WithErrorHandler
// options are passed, the last one wins.
func WithErrorHandler(fn func(r *http.Request, err error)) Option {
	return func(v *Verifier) {
		v.errorHandler = fn
	}
}

// NewVerifier returns a Verifier that accepts deliveries signed by any of
// keys, which usually come from ParsePublicKey. It keeps its own copy of the
// slice, so later changes to keys do not affect it. It returns an error when
// keys is empty or holds a nil key, or when the options leave a tolerance
// that is not positive.
func NewVerifier(keys []*rsa.PublicKey, opts ...Option) (*Verifier, error) {
	if len(keys) == 0 {
		return nil, ErrNoKeys
	}
	if slices.Contains(keys, nil) {
		return nil, errNilKey
	}
	verifier := &Verifier{
		keys:      slices.Clone(keys),
		tolerance: DefaultTolerance,
		now:       time.Now,
	}
	for _, opt := range opts {
		opt(verifier)
	}
	if verifier.tolerance <= 0 {
		return nil, errBadTolerance
	}
	return verifier, nil
}
