package bridge

import (
	"net/http"
	"time"
)

// defaultTimeout bounds every request when the caller supplies no HTTP client.
const defaultTimeout = 30 * time.Second

// config collects the settings the options apply.
type config struct {
	sandbox    bool
	httpClient *http.Client
}

// Option configures a Client built by New.
type Option func(*config)

// WithSandbox sends every request to the Bridge sandbox instead of the live API.
func WithSandbox() Option {
	return func(cfg *config) { cfg.sandbox = true }
}

// WithHTTPClient sends requests through a copy of httpClient instead of a
// default client with a 30 second timeout. httpClient itself is never
// modified. The copy always refuses redirects, whatever CheckRedirect
// httpClient sets, so the API key never reaches another host. No option
// changes the host: only WithSandbox selects it. A nil httpClient makes New
// fail.
//
// httpClient and its Transport see every request, including the Api-Key
// header, so pass only a transport you trust and never log request headers.
// Errors that transport returns are passed through; only the query of a
// *url.Error is stripped.
func WithHTTPClient(httpClient *http.Client) Option {
	return func(cfg *config) { cfg.httpClient = httpClient }
}
