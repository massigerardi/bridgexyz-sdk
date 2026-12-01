package transport

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/massigerardi/bridge-sdk/shared"
)

// maxResponseBytes caps every response body at 10 MiB (CD-16).
const maxResponseBytes = 10 << 20

// Request describes one API call. Path is already escaped, starts with "/"
// and carries neither the /v0 prefix nor a query.
type Request struct {
	Method string
	Path   string
	Query  url.Values
}

// Send executes request once and decodes a non-empty 2xx JSON body into out
// when out is non-nil. A status of 300 or more returns *shared.APIError
// (CD-15). A 2xx or 5xx body that cannot be read, or a 2xx body that cannot be
// decoded, returns *shared.UnreadableResponseError.
//
// Response bodies are capped at 10 MiB: a longer body is never decoded and
// returns an error wrapping shared.ErrResponseTooLarge. A transport failure
// returns an error whose URL carries no query.
func (c *Client) Send(ctx context.Context, request Request, out any) error {
	target := c.baseURL() + request.Path
	if len(request.Query) > 0 {
		target += "?" + request.Query.Encode()
	}
	httpRequest, err := http.NewRequestWithContext(ctx, request.Method, target, nil)
	if err != nil {
		return fmt.Errorf("bridge: build %s %s request: %w", request.Method, request.Path, err)
	}
	httpRequest.Header.Set("Api-Key", c.credentials.apiKey)
	httpRequest.Header.Set("Accept", "application/json")
	httpRequest.Header.Set("Content-Type", "application/json")
	httpRequest.Header.Set("User-Agent", userAgent)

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
	}
	return nil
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
// parameters. The wrapped error chain is kept. Other errors are returned as
// is.
func withoutQuery(err error) error {
	urlErr, ok := errors.AsType[*url.Error](err)
	if !ok {
		return err
	}
	stripped := *urlErr
	stripped.URL, _, _ = strings.Cut(urlErr.URL, "?")
	return &stripped
}

// statusMayBeProcessed reports whether a response with status may come from a
// request Bridge processed: a 2xx or a 5xx.
func statusMayBeProcessed(status int) bool {
	return (status >= 200 && status < 300) || (status >= 500 && status < 600)
}

// Get sends a GET request with query and decodes the response into out.
func (c *Client) Get(ctx context.Context, path string, query url.Values, out any) error {
	return c.Send(ctx, Request{Method: http.MethodGet, Path: path, Query: query}, out)
}
