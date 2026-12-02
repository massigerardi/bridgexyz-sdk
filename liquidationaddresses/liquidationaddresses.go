// Package liquidationaddresses covers the Liquidation Addresses group of the
// Bridge API. Integrators reach it through bridge.Client.LiquidationAddresses.
package liquidationaddresses

import "github.com/massigerardi/bridge-sdk/internal/transport"

// Service covers the Liquidation Addresses group of the Bridge API.
type Service struct{ client *transport.Client }

// NewService returns the Liquidation Addresses service that sends every
// request through client. It is called by bridge.New; integrators use
// Client.LiquidationAddresses instead.
func NewService(client *transport.Client) *Service {
	return &Service{client: client}
}
