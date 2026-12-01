package transport

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
)

// Request describes one API call. Path is already escaped, starts with "/"
// and carries neither the /v0 prefix nor a query.
type Request struct {
	Method string
	Path   string
	Query  url.Values
}

// Send executes request once and decodes a non-empty 2xx JSON body into out
// when out is non-nil. A status of 300 or more is an error.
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
		return fmt.Errorf("bridge: %s %s: %w", request.Method, request.Path, err)
	}
	defer response.Body.Close()

	body, err := io.ReadAll(response.Body)
	if err != nil {
		return fmt.Errorf("bridge: read %s %s response: %w", request.Method, request.Path, err)
	}
	if response.StatusCode >= 300 {
		return fmt.Errorf("bridge: %s %s: HTTP %d", request.Method, request.Path, response.StatusCode)
	}
	if out != nil && len(body) > 0 {
		if err := json.Unmarshal(body, out); err != nil {
			return fmt.Errorf("bridge: decode %s %s response: %w", request.Method, request.Path, err)
		}
	}
	return nil
}

// Get sends a GET request with query and decodes the response into out.
func (c *Client) Get(ctx context.Context, path string, query url.Values, out any) error {
	return c.Send(ctx, Request{Method: http.MethodGet, Path: path, Query: query}, out)
}
