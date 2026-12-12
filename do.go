package bridge

import (
	"context"
	"net/url"
	"strings"

	"github.com/massigerardi/bridgexyz-sdk/internal/transport"
	"github.com/massigerardi/bridgexyz-sdk/shared"
)

// Do calls any Bridge endpoint, including one the SDK does not wrap yet,
// through the same guarded transport as every service method (CD-24).
//
// The path is escaped, relative to /v0 (without the /v0 prefix) and starts
// with "/", for example /customers/cus_123/wallets?limit=10. Anything after
// the first "?" is the query. It is parsed and re-encoded with url.Values, so
// key order and escaping can differ from the input. A path that holds "#", or
// a malformed query, is refused with a *shared.ValidationError for "path".
//
// The method is GET, POST, PUT or DELETE in upper case. Every POST needs a
// caller-owned idempotencyKey, except the external account verify POST, which
// takes neither a key nor a body. GET, PUT and DELETE take no key. A POST with
// a nil body is sent keyed and bodiless. A path to a sandbox-only simulate
// endpoint is refused on a live client with shared.ErrSandboxOnly (CD-26).
// Every refusal happens before any network call.
//
// A status of 300 or more returns *shared.APIError. A non-empty 2xx body is
// decoded into out; a nil out discards the body, and out may be a
// *json.RawMessage to keep the raw bytes. Do never retries.
func (c *Client) Do(ctx context.Context, method, path string, body any, idempotencyKey shared.IdempotencyKey, out any) error {
	if strings.Contains(path, "#") {
		return &shared.ValidationError{Field: "path", Message: "must not contain a fragment"}
	}
	pathPart, rawQuery, _ := strings.Cut(path, "?")
	query, err := url.ParseQuery(rawQuery)
	if err != nil {
		return &shared.ValidationError{Field: "path", Message: "query must be a valid URL query"}
	}
	return c.http.Send(ctx, transport.Request{
		Method:         method,
		Path:           pathPart,
		Query:          query,
		Body:           body,
		IdempotencyKey: idempotencyKey,
	}, out)
}
