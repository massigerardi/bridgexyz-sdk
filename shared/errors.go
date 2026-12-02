package shared

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"strconv"
	"strings"
	"time"
)

// Sentinel errors for local refusals. Each is returned before any I/O and can
// be matched with errors.Is. No message echoes an API key or its prefix.
var (
	// ErrSandboxOnly is returned when a sandbox-only (simulate) endpoint is
	// called on a live client.
	ErrSandboxOnly = errors.New("bridge: sandbox-only endpoint refused on a live client")
	// ErrIdempotencyKeyRequired is returned when a POST carries a missing,
	// blank or invalid idempotency key (see IdempotencyKey.Valid).
	ErrIdempotencyKeyRequired = errors.New("bridge: POST requires a non-blank idempotency key")
	// ErrIdempotencyKeyNotAllowed is returned when a request that must be
	// keyless carries an idempotency key.
	ErrIdempotencyKeyNotAllowed = errors.New("bridge: this request must not carry an idempotency key")
	// ErrKeyHostMismatch is returned when the API key's environment does not
	// match the selected host (sandbox or live).
	ErrKeyHostMismatch = errors.New("bridge: API key does not match the selected host")
	// ErrAPIKeyRequired is returned when the API key is blank.
	ErrAPIKeyRequired = errors.New("bridge: API key is required")
	// ErrResponseTooLarge is returned when a response body exceeds 10 MiB.
	ErrResponseTooLarge = errors.New("bridge: response body exceeds 10 MiB")
	// ErrBodyNotAllowed is returned when a request that must have no body
	// carries one.
	ErrBodyNotAllowed = errors.New("bridge: this request must not carry a body")
)

// APIError is returned for every response with status 300 or above (CD-15).
// Inspect it with the Is* predicates or errors.AsType.
//
// The fields are decoded from all of Bridge's error envelope shapes (CD-11).
// Location, Fields and FieldReasons replace a single Source field (CD-22).
// Error and every formatter show only the method, path, status, code, request
// id and field names: Message, FieldReasons and RawBody are never printed.
// MarshalJSON encodes the same fields as LogValue, so json.Marshal and slog's
// JSON handler never write Message, FieldReasons or RawBody either.
type APIError struct {
	// StatusCode is the HTTP status, always taken from the response and never
	// from the body (CD-12).
	StatusCode int
	// Code is Bridge's error code: the body's code, else its error, else the
	// first entry of its errors list.
	Code string
	// Message is Bridge's error message. It may echo submitted data, so it is
	// never printed by Error or any formatter.
	Message string
	// Location is where the offending input was found, such as "body" or
	// "header".
	Location string
	// Fields holds the sorted names of the offending parameters, or nil.
	Fields []string
	// FieldReasons maps each offending parameter to Bridge's reason, when
	// Bridge sends them. The reasons may echo submitted data, so they are never
	// printed by Error or any formatter.
	FieldReasons map[string]string
	// RequestID is the X-Request-Id response header.
	RequestID string
	// RetryAfter is the Retry-After response header, clamped to 0 to 24 hours.
	// The SDK never waits or retries on it.
	RetryAfter time.Duration
	// Method is the HTTP method of the request.
	Method string
	// Path is the escaped request path without the query.
	Path string
	// RawBody is the response body as received. It may echo submitted data, so
	// it is never printed by Error or any formatter.
	RawBody []byte
}

// Error returns the method, path, status, code, request id and field names,
// for example "bridge: POST /transfers: HTTP 400 invalid_parameters (request
// req_abc) fields=amount,currency". It never includes Message, FieldReasons
// or RawBody.
func (e APIError) Error() string {
	var text strings.Builder
	request := strings.TrimSpace(e.Method + " " + e.Path)
	text.WriteString("bridge: " + request + ": HTTP " + strconv.Itoa(e.StatusCode))
	if e.Code != "" {
		text.WriteString(" " + e.Code)
	}
	if e.RequestID != "" {
		text.WriteString(" (request " + e.RequestID + ")")
	}
	if len(e.Fields) > 0 {
		text.WriteString(" fields=" + strings.Join(e.Fields, ","))
	}
	return text.String()
}

// Format writes GoString for %#v and Error for every other verb and flag, so
// no verb can print Message, FieldReasons or RawBody.
func (e APIError) Format(state fmt.State, verb rune) {
	text := e.Error()
	if verb == 'v' && state.Flag('#') {
		text = e.GoString()
	}
	// fmt.State offers no way to report a write error from Format.
	_, _ = io.WriteString(state, text)
}

// GoString returns a Go-syntax-like value without Message, FieldReasons or
// RawBody.
func (e APIError) GoString() string {
	return fmt.Sprintf("&shared.APIError{StatusCode: %d, Code: %q, Method: %q, Path: %q, RequestID: %q, Fields: %#v, RetryAfter: %d}",
		e.StatusCode, e.Code, e.Method, e.Path, e.RequestID, e.Fields, e.RetryAfter)
}

// LogValue returns a slog group without Message, FieldReasons or RawBody.
func (e APIError) LogValue() slog.Value {
	return slog.GroupValue(
		slog.Int("status", e.StatusCode),
		slog.String("code", e.Code),
		slog.String("method", e.Method),
		slog.String("path", e.Path),
		slog.String("request_id", e.RequestID),
		slog.Any("fields", e.Fields),
		slog.Duration("retry_after", e.RetryAfter),
	)
}

// MarshalJSON encodes only the fields LogValue exposes: status, code, method,
// path, request_id, fields and retry_after (in nanoseconds). It never encodes
// Message, FieldReasons or RawBody.
func (e APIError) MarshalJSON() ([]byte, error) {
	return json.Marshal(struct {
		Status     int           `json:"status"`
		Code       string        `json:"code"`
		Method     string        `json:"method"`
		Path       string        `json:"path"`
		RequestID  string        `json:"request_id"`
		Fields     []string      `json:"fields"`
		RetryAfter time.Duration `json:"retry_after"`
	}{e.StatusCode, e.Code, e.Method, e.Path, e.RequestID, e.Fields, e.RetryAfter})
}

// ValidationError is returned for a local validation failure, before any I/O.
// Field names the offending parameter. Message is written by the SDK and
// never echoes the input value. Match it with errors.AsType or IsValidation.
type ValidationError struct {
	// Field is the name of the offending parameter.
	Field string
	// Message says what is wrong with the parameter.
	Message string
}

// Error returns "bridge: invalid <Field>: <Message>".
func (e *ValidationError) Error() string {
	return "bridge: invalid " + e.Field + ": " + e.Message
}
