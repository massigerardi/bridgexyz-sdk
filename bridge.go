package bridge

import (
	"net/http"

	"github.com/massigerardi/bridge-sdk/exchangerates"
	"github.com/massigerardi/bridge-sdk/internal/transport"
)

// Version is the SDK version sent in the User-Agent header as
// bridge-sdk-go/<Version>. It is defined in internal/transport (CD-30).
const Version = transport.Version

// Client is the entry point for all Bridge API operations. It is safe for
// concurrent use.
type Client struct {
	http          *transport.Client
	ExchangeRates *exchangerates.Service
}

// New returns a Client that authenticates with apiKey. Requests go to the
// live API unless WithSandbox is given. No URL or host option exists, by
// design.
//
// Before any network call, New refuses a blank apiKey
// (shared.ErrAPIKeyRequired), an sk-test key without WithSandbox or any other
// key with it (shared.ErrKeyHostMismatch), and a nil client given to
// WithHTTPClient. It returns a nil Client on every error.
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
