package bridge

import (
	"net/http"

	"github.com/massigerardi/bridgexyz-sdk/associatedpersons"
	"github.com/massigerardi/bridgexyz-sdk/customers"
	"github.com/massigerardi/bridgexyz-sdk/exchangerates"
	"github.com/massigerardi/bridgexyz-sdk/externalaccounts"
	"github.com/massigerardi/bridgexyz-sdk/internal/transport"
	"github.com/massigerardi/bridgexyz-sdk/kyclinks"
	"github.com/massigerardi/bridgexyz-sdk/liquidationaddresses"
	"github.com/massigerardi/bridgexyz-sdk/prefundedaccounts"
	"github.com/massigerardi/bridgexyz-sdk/staticmemos"
	"github.com/massigerardi/bridgexyz-sdk/transfers"
	"github.com/massigerardi/bridgexyz-sdk/virtualaccounts"
	"github.com/massigerardi/bridgexyz-sdk/wallets"
	"github.com/massigerardi/bridgexyz-sdk/webhooks"
)

// Version is the SDK version sent in the User-Agent header as
// bridge-sdk-go/<Version>. It is defined in internal/transport (CD-30).
const Version = transport.Version

// Client is the entry point for all Bridge API operations. It is safe for
// concurrent use.
type Client struct {
	http *transport.Client

	// Customers covers the Customers group of the Bridge API.
	Customers *customers.Service
	// AssociatedPersons covers the Associated Persons group of the Bridge API.
	AssociatedPersons *associatedpersons.Service
	// KYCLinks covers the KYC Links group of the Bridge API.
	KYCLinks *kyclinks.Service
	// ExternalAccounts covers the External Accounts group of the Bridge API.
	ExternalAccounts *externalaccounts.Service
	// Wallets covers the Wallets group of the Bridge API.
	Wallets *wallets.Service
	// VirtualAccounts covers the Virtual Accounts group of the Bridge API.
	VirtualAccounts *virtualaccounts.Service
	// Transfers covers the Transfers group of the Bridge API.
	Transfers *transfers.Service
	// LiquidationAddresses covers the Liquidation Addresses group of the
	// Bridge API.
	LiquidationAddresses *liquidationaddresses.Service
	// StaticMemos covers the Static Memos group of the Bridge API.
	StaticMemos *staticmemos.Service
	// PrefundedAccounts covers the Prefunded Accounts group of the Bridge API.
	PrefundedAccounts *prefundedaccounts.Service
	// ExchangeRates covers the Exchange Rates group of the Bridge API.
	ExchangeRates *exchangerates.Service
	// Webhooks covers the Webhooks group of the Bridge API: webhook endpoint
	// management.
	Webhooks *webhooks.Service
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
		http:                 httpTransport,
		Customers:            customers.NewService(httpTransport),
		AssociatedPersons:    associatedpersons.NewService(httpTransport),
		KYCLinks:             kyclinks.NewService(httpTransport),
		ExternalAccounts:     externalaccounts.NewService(httpTransport),
		Wallets:              wallets.NewService(httpTransport),
		VirtualAccounts:      virtualaccounts.NewService(httpTransport),
		Transfers:            transfers.NewService(httpTransport),
		LiquidationAddresses: liquidationaddresses.NewService(httpTransport),
		StaticMemos:          staticmemos.NewService(httpTransport),
		PrefundedAccounts:    prefundedaccounts.NewService(httpTransport),
		ExchangeRates:        exchangerates.NewService(httpTransport),
		Webhooks:             webhooks.NewService(httpTransport),
	}, nil
}
