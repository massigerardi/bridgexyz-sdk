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
// host, and a blank key, before any network call.
//
// Requires Go 1.26 or later.
package bridge
