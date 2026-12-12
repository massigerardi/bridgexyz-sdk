// Package transport is the single choke point every request goes through.
// Only bridge.New builds one.
package transport

import (
	"errors"
	"net/http"
	"strings"

	"github.com/massigerardi/bridgexyz-sdk/shared"
)

const (
	// liveBaseURL is the production API origin and version prefix.
	liveBaseURL = "https://api.bridge.xyz/v0"
	// sandboxBaseURL is the sandbox API origin and version prefix.
	sandboxBaseURL = "https://api.sandbox.bridge.xyz/v0"
	// userAgent identifies the SDK on every request.
	userAgent = "bridge-sdk-go/" + Version
	// sandboxKeyPrefix starts every sandbox API key. The live prefix is
	// unverified, so the guard recognises only this one.
	sandboxKeyPrefix = "sk-test"
)

// Client is the HTTP client shared by all services. It is safe for
// concurrent use.
type Client struct {
	credentials *credentials
	sandbox     bool
	http        *http.Client
}

// credentials holds the API key behind its own pointer, so printing a struct
// that reaches the Client shows an address instead of the key.
type credentials struct {
	apiKey string
}

// New returns a Client that sends every request to the sandbox or live host,
// chosen by sandbox alone. No URL or host parameter exists, by design.
//
// Before any I/O, New refuses a blank apiKey (shared.ErrAPIKeyRequired), an
// sk-test key on the live host or any other key on the sandbox host
// (shared.ErrKeyHostMismatch), and a nil httpClient. It copies httpClient so
// the caller's client is never mutated, and the copy never follows redirects.
func New(apiKey string, sandbox bool, httpClient *http.Client) (*Client, error) {
	if strings.TrimSpace(apiKey) == "" {
		return nil, shared.ErrAPIKeyRequired
	}
	if sandbox != strings.HasPrefix(apiKey, sandboxKeyPrefix) {
		return nil, shared.ErrKeyHostMismatch
	}
	if httpClient == nil {
		return nil, errors.New("bridge: HTTP client must not be nil")
	}
	httpCopy := *httpClient
	httpCopy.CheckRedirect = refuseRedirect
	return &Client{
		credentials: &credentials{apiKey: apiKey},
		sandbox:     sandbox,
		http:        &httpCopy,
	}, nil
}

// refuseRedirect stops the HTTP client at the first redirect, so the Api-Key
// header never reaches another host. The 3xx response is returned as is
// (CD-15).
func refuseRedirect(*http.Request, []*http.Request) error {
	return http.ErrUseLastResponse
}

// baseURL returns the origin and version prefix for the client's environment.
func (c *Client) baseURL() string {
	if c.sandbox {
		return sandboxBaseURL
	}
	return liveBaseURL
}
