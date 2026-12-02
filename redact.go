package bridge

import (
	"log/slog"
	"strconv"
)

// redacted replaces the API key in every formatted or logged output.
const redacted = "[REDACTED]"

// String returns bridge.Client{sandbox: <bool>, apiKey: [REDACTED]}. It never
// prints the API key and is safe on a zero Client.
func (c Client) String() string {
	return "bridge.Client{sandbox: " + strconv.FormatBool(c.http.Sandbox()) + ", apiKey: " + redacted + "}"
}

// GoString returns the same text as String, so %#v never prints the API key.
func (c Client) GoString() string {
	return c.String()
}

// LogValue returns a slog group with the sandbox flag and a redacted API key.
func (c Client) LogValue() slog.Value {
	return slog.GroupValue(
		slog.Bool("sandbox", c.http.Sandbox()),
		slog.String("api_key", redacted),
	)
}
