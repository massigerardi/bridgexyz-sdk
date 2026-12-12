package transport

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/massigerardi/bridgexyz-sdk/shared"
)

// maxResponseBytes caps every response body at 10 MiB (CD-16).
const maxResponseBytes = 10 << 20

// Request describes one API call. Path is already escaped, starts with "/"
// and carries neither the /v0 prefix nor a query.
type Request struct {
	// Method is the HTTP method.
	Method string
	// Path is the escaped request path.
	Path string
	// Query holds the query parameters.
	Query url.Values
	// Body is encoded as the JSON request body. Nil means no body.
	Body any
	// IdempotencyKey is sent as the Idempotency-Key header. Only a POST
	// outside the keyless allowlist carries one.
	IdempotencyKey shared.IdempotencyKey
}

// Send checks request against the transport policy, executes it once and
// decodes a non-empty 2xx JSON body into out when out is non-nil. After a
// successful decode it attaches the response bytes to an out that embeds
// shared.Raw, and does nothing for other types.
//
// The policy runs before the body is encoded and before any network call, in
// this order: path check, method allowlist, body rules, simulate_ refusal on a
// live client, idempotency. A live client refuses any path with a simulate_
// segment with shared.ErrSandboxOnly. A refusal returns
// *shared.ValidationError or a shared sentinel and makes no HTTP call.
// A non-nil Body is encoded once, so every send of the request carries the
// same bytes.
//
// The SDK never retries. Go's net/http may itself re-send a POST that carries
// an Idempotency-Key, with or without a body, when a dead keep-alive
// connection fails it before any response; Bridge de-duplicates by key, so
// that is safe. The keyless external account verify POST is never re-sent that
// way.
//
// A status of 300 or more returns *shared.APIError (CD-15). A 2xx or 5xx body
// that cannot be read, or a 2xx body that cannot be decoded, returns
// *shared.UnreadableResponseError.
//
// Response bodies are capped at 10 MiB: a longer body is never decoded and
// returns an error wrapping shared.ErrResponseTooLarge. A transport failure
// returns an error whose URL carries no query.
func (c *Client) Send(ctx context.Context, request Request, out any) error {
	if err := c.checkPolicy(request); err != nil {
		return err
	}
	requestBody, err := encodeBody(request.Body)
	if err != nil {
		return err
	}
	target := c.baseURL() + request.Path
	if len(request.Query) > 0 {
		target += "?" + request.Query.Encode()
	}
	httpRequest, err := http.NewRequestWithContext(ctx, request.Method, target, requestBody)
	if err != nil {
		return fmt.Errorf("bridge: build %s %s request: %w", request.Method, request.Path, err)
	}
	httpRequest.Header.Set("Api-Key", c.credentials.apiKey)
	httpRequest.Header.Set("Accept", "application/json")
	httpRequest.Header.Set("Content-Type", "application/json")
	httpRequest.Header.Set("User-Agent", userAgent)
	// checkPolicy allows a key only on a POST outside the keyless allowlist.
	if request.IdempotencyKey != "" {
		httpRequest.Header.Set("Idempotency-Key", string(request.IdempotencyKey))
	}

	response, err := c.http.Do(httpRequest)
	if err != nil {
		return fmt.Errorf("bridge: %s %s: %w", request.Method, request.Path, withoutQuery(err))
	}
	defer response.Body.Close()

	body, err := readCapped(response.Body)
	if err != nil {
		readErr := fmt.Errorf("bridge: read %s %s response: %w", request.Method, request.Path, err)
		if statusMayBeProcessed(response.StatusCode) {
			return &shared.UnreadableResponseError{StatusCode: response.StatusCode, Err: readErr}
		}
		return readErr
	}
	if response.StatusCode >= 300 {
		return newAPIError(request.Method, request.Path, response.StatusCode, response.Header, body, time.Now())
	}
	if out != nil && len(body) > 0 {
		if err := json.Unmarshal(body, out); err != nil {
			decodeErr := fmt.Errorf("bridge: decode %s %s response: %w", request.Method, request.Path, err)
			return &shared.UnreadableResponseError{StatusCode: response.StatusCode, Err: decodeErr}
		}
		shared.AttachRawJSON(out, body)
	}
	return nil
}

// encodeBody marshals body once and returns a *bytes.Reader, so
// http.NewRequestWithContext sets GetBody. A nil body returns http.NoBody.
func encodeBody(body any) (io.Reader, error) {
	if body == nil {
		return http.NoBody, nil
	}
	encoded, err := json.Marshal(body)
	if err != nil {
		return nil, fmt.Errorf("bridge: encode request body: %w", err)
	}
	return bytes.NewReader(encoded), nil
}

// readCapped reads at most maxResponseBytes from body and returns
// shared.ErrResponseTooLarge when the body is longer.
func readCapped(body io.Reader) ([]byte, error) {
	content, err := io.ReadAll(io.LimitReader(body, maxResponseBytes+1))
	if err != nil {
		return nil, err
	}
	if len(content) > maxResponseBytes {
		return nil, shared.ErrResponseTooLarge
	}
	return content, nil
}

// withoutQuery returns a copy of the *url.Error that http.Client.Do returns,
// with the query removed from its URL so the error text never echoes query
// parameters. A *url.Error directly nested in its Err, as when the caller's
// RoundTripper returns one, is copied and stripped the same way, recursively.
// The caller's errors are never mutated and the wrapped error chain is kept.
// Other errors are returned as is.
func withoutQuery(err error) error {
	urlErr, ok := err.(*url.Error) //nolint:errorlint // only a *url.Error itself is stripped; other wrappers are left as is
	if !ok {
		return err
	}
	stripped := *urlErr
	stripped.URL, _, _ = strings.Cut(urlErr.URL, "?")
	stripped.Err = withoutQuery(urlErr.Err)
	return &stripped
}

// statusMayBeProcessed reports whether a response with status may come from a
// request Bridge processed: a 2xx or a 5xx.
func statusMayBeProcessed(status int) bool {
	return (status >= 200 && status < 300) || (status >= 500 && status < 600)
}
