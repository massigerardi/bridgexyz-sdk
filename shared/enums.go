package shared

// Currency is a lowercase currency code such as "usd". It is an open set:
// unknown values decode unchanged and are never normalized.
type Currency string

// Currency codes the SDK names.
const (
	// CurrencyMXN is the Mexican peso.
	CurrencyMXN Currency = "mxn"
	// CurrencyUSD is the US dollar.
	CurrencyUSD Currency = "usd"
)
