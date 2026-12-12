// Package exchangerates covers the Exchange Rates group of the Bridge API.
// Integrators reach it through bridge.Client.ExchangeRates.
package exchangerates

import (
	"context"
	"net/url"
	"strings"

	"github.com/massigerardi/bridgexyz-sdk/internal/request"
	"github.com/massigerardi/bridgexyz-sdk/internal/transport"
	"github.com/massigerardi/bridgexyz-sdk/shared"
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

// Rate is an indicative exchange rate between two currencies. RawJSON returns
// the exact response bytes, for fields the SDK does not model yet.
type Rate struct {
	shared.Raw
	// MidmarketRate is the market rate, without Bridge's fee.
	MidmarketRate shared.Amount `json:"midmarket_rate"`
	// BuyRate is the rate for buying the target currency, including Bridge's
	// fee.
	BuyRate shared.Amount `json:"buy_rate"`
	// SellRate is the rate for selling the target currency, including
	// Bridge's fee.
	SellRate shared.Amount `json:"sell_rate"`
	// UpdatedAt is when Bridge last collected the rate from its market data
	// provider.
	UpdatedAt shared.Timestamp `json:"updated_at"`
}

// Get returns Bridge's indicative rate for converting from into to. The rate
// is indicative: it refreshes about every 30 seconds and is not a quote or a
// locked rate.
//
// Bridge documents USD pairs only, but the SDK checks no pair and no
// currency code locally and sends any non-blank value unchanged (CD-20). A
// blank from or to returns *shared.ValidationError before any request.
func (s *Service) Get(ctx context.Context, from, to shared.Currency) (*Rate, error) {
	if strings.TrimSpace(string(from)) == "" {
		return nil, &shared.ValidationError{Field: "from", Message: "is required"}
	}
	if strings.TrimSpace(string(to)) == "" {
		return nil, &shared.ValidationError{Field: "to", Message: "is required"}
	}
	query := url.Values{}
	request.SetString(query, "from", string(from))
	request.SetString(query, "to", string(to))
	var rate Rate
	if err := s.client.Get(ctx, pathExchangeRates, query, &rate); err != nil {
		return nil, err
	}
	return &rate, nil
}
