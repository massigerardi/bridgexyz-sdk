// Package bridge is a Go client for the Bridge API (bridge.xyz), the
// stablecoin orchestration platform.
//
// The services live in their own packages, and value types such as Amount and
// Currency live in shared.
//
// Usage:
//
//	client, err := bridge.New(apiKey, bridge.WithSandbox())
//	if err != nil {
//		log.Fatal(err)
//	}
//	rate, err := client.ExchangeRates.Get(ctx, shared.CurrencyUSD, shared.CurrencyMXN)
//
// Sandbox API keys start with sk-test and are used with WithSandbox(). Without
// it, requests go to the live API. New refuses a key that does not match the
// host, and a blank key, before any network call. Requests to sandbox-only
// simulate_ endpoints are refused on a live client with shared.ErrSandboxOnly
// before any network call.
//
// Requires Go 1.26 or later.
//
// # Idempotency and retries
//
// Every POST takes a caller-owned shared.IdempotencyKey. Derive it from the
// business operation, such as your own transfer id, so the same operation
// always gets the same key. The SDK never generates a key.
//
// The SDK never retries. To retry a POST, send it again with the same key and
// a byte-identical body: Bridge de-duplicates by key. Go's net/http may itself
// re-send a POST that carries a key when a dead keep-alive connection fails it
// before any response, which is safe for the same reason.
//
// The external account verify POST takes no key. GET, PUT and DELETE requests
// take no key either.
package bridge
