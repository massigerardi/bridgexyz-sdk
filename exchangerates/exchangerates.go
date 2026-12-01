// Package exchangerates covers the Exchange Rates group of the Bridge API.
// Integrators reach it through bridge.Client.ExchangeRates.
package exchangerates

import (
	"context"
	"net/url"

	"github.com/massigerardi/bridge-sdk/internal/transport"
	"github.com/massigerardi/bridge-sdk/shared"
)

const pathExchangeRates = "/exchange_rates"

// Service covers the Exchange Rates group of the Bridge API.
type Service struct{ client *transport.Client }

// NewService returns the Exchange Rates service that sends every request
// through client. It is called by bridge.New; integrators use
// Client.ExchangeRates instead.
func NewService(client *transport.Client) *Service {
	return &Service{client: client}
}

// Rate is an indicative exchange rate between two currencies.
type Rate struct {
	MidmarketRate shared.Amount `json:"midmarket_rate"`
	BuyRate       shared.Amount `json:"buy_rate"`
	SellRate      shared.Amount `json:"sell_rate"`
}

// Get returns Bridge's indicative rate for a USD pair. The rate refreshes
// about every 30 seconds and is not a quote and not a locked rate.
func (s *Service) Get(ctx context.Context, from, to shared.Currency) (*Rate, error) {
	query := url.Values{"from": {string(from)}, "to": {string(to)}}
	var rate Rate
	if err := s.client.Get(ctx, pathExchangeRates, query, &rate); err != nil {
		return nil, err
	}
	return &rate, nil
}
