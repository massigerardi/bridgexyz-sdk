package bridge

import (
	"net/http"
	"time"

	"github.com/massigerardi/bridge-sdk/exchangerates"
	"github.com/massigerardi/bridge-sdk/internal/transport"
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
// default client with a 30 second timeout. A nil httpClient makes New fail.
func WithHTTPClient(httpClient *http.Client) Option {
	return func(cfg *config) { cfg.httpClient = httpClient }
}

// Client is the entry point for all Bridge API operations.
type Client struct {
	http          *transport.Client
	ExchangeRates *exchangerates.Service
}

// New returns a Client that authenticates with apiKey. It fails when
// WithHTTPClient was given a nil client.
func New(apiKey string, opts ...Option) (*Client, error) {
	cfg := &config{httpClient: &http.Client{Timeout: defaultTimeout}}
	for _, opt := range opts {
		opt(cfg)
	}
	httpTransport, err := transport.New(apiKey, cfg.sandbox, cfg.httpClient)
	if err != nil {
		return nil, err
	}
	return &Client{
		http:          httpTransport,
		ExchangeRates: exchangerates.NewService(httpTransport),
	}, nil
}
