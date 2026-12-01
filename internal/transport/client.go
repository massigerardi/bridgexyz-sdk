// Package transport is the single choke point every request goes through.
// Only bridge.New builds one.
package transport

import (
	"errors"
	"net/http"
)

const (
	// liveBaseURL is the production API origin and version prefix.
	liveBaseURL = "https://api.bridge.xyz/v0"
	// sandboxBaseURL is the sandbox API origin and version prefix.
	sandboxBaseURL = "https://api.sandbox.bridge.xyz/v0"
	// userAgent identifies the SDK on every request.
	userAgent = "bridge-sdk-go/0.1.0-dev"
)

// Client is the HTTP client shared by all services.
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
// chosen by sandbox alone. It copies httpClient so the caller's client is
// never mutated, and rejects a nil httpClient.
func New(apiKey string, sandbox bool, httpClient *http.Client) (*Client, error) {
	if httpClient == nil {
		return nil, errors.New("bridge: HTTP client must not be nil")
	}
	httpCopy := *httpClient
	return &Client{
		credentials: &credentials{apiKey: apiKey},
		sandbox:     sandbox,
		http:        &httpCopy,
	}, nil
}

// baseURL returns the origin and version prefix for the client's environment.
func (c *Client) baseURL() string {
	if c.sandbox {
		return sandboxBaseURL
	}
	return liveBaseURL
}
