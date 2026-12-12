package transport

import (
	"context"
	"net/http"
	"net/url"
	"reflect"

	"github.com/massigerardi/bridgexyz-sdk/shared"
)

// Get sends a GET request with query and decodes the response into out. It
// carries no idempotency key and no body.
func (c *Client) Get(ctx context.Context, path string, query url.Values, out any) error {
	return c.Send(ctx, Request{Method: http.MethodGet, Path: path, Query: query}, out)
}

// Post sends a POST request with key as its Idempotency-Key header and body
// encoded as JSON, and decodes the response into out. The caller owns key and
// the SDK never generates one. A nil body, or a nil pointer, map or slice,
// returns a *shared.ValidationError for field body before any HTTP call; use
// PostBodiless for routes that take no body.
func (c *Client) Post(ctx context.Context, path string, key shared.IdempotencyKey, body, out any) error {
	if isNilBody(body) {
		return &shared.ValidationError{Field: "body", Message: "is required; use PostBodiless for bodiless routes"}
	}
	return c.Send(ctx, Request{Method: http.MethodPost, Path: path, Body: body, IdempotencyKey: key}, out)
}

// PostBodiless sends a POST request with key as its Idempotency-Key header and
// no body, and decodes the response into out. Bridge's action routes such as
// deactivate, reactivate and execute take no body but still need a key.
func (c *Client) PostBodiless(ctx context.Context, path string, key shared.IdempotencyKey, out any) error {
	return c.Send(ctx, Request{Method: http.MethodPost, Path: path, IdempotencyKey: key}, out)
}

// PostKeyless sends a POST request with no idempotency key and no body, and
// decodes the response into out. Only paths on the keyless allowlist pass the
// policy: today that is the external account verify route (CD-1).
func (c *Client) PostKeyless(ctx context.Context, path string, out any) error {
	return c.Send(ctx, Request{Method: http.MethodPost, Path: path}, out)
}

// Put sends a PUT request with body encoded as JSON and decodes the response
// into out. It carries no idempotency key.
func (c *Client) Put(ctx context.Context, path string, body, out any) error {
	return c.Send(ctx, Request{Method: http.MethodPut, Path: path, Body: body}, out)
}

// Delete sends a DELETE request and decodes the response into out. It carries
// no idempotency key and no body.
func (c *Client) Delete(ctx context.Context, path string, out any) error {
	return c.Send(ctx, Request{Method: http.MethodDelete, Path: path}, out)
}

// isNilBody reports whether body is a nil interface or a nil pointer, map or
// slice.
func isNilBody(body any) bool {
	if body == nil {
		return true
	}
	value := reflect.ValueOf(body)
	switch value.Kind() {
	case reflect.Pointer, reflect.Map, reflect.Slice:
		return value.IsNil()
	default:
		return false
	}
}
