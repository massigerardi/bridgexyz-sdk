package transport

import (
	"log/slog"
	"strconv"
)

// redacted replaces the API key in every formatted or logged output.
const redacted = "[REDACTED]"

// Sandbox reports whether the client sends requests to the sandbox host. It
// returns false on a nil Client.
func (c *Client) Sandbox() bool {
	return c != nil && c.sandbox
}

// String returns transport.Client{sandbox: <bool>, apiKey: [REDACTED]}. It
// never prints the API key and is safe on a zero Client.
func (c Client) String() string {
	return "transport.Client{sandbox: " + strconv.FormatBool(c.sandbox) + ", apiKey: " + redacted + "}"
}

// GoString returns the same text as String, so %#v never prints the API key.
func (c Client) GoString() string {
	return c.String()
}

// LogValue returns a slog group with the sandbox flag and a redacted API key.
func (c Client) LogValue() slog.Value {
	return slog.GroupValue(
		slog.Bool("sandbox", c.sandbox),
		slog.String("api_key", redacted),
	)
}
