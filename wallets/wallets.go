// Package wallets covers the Wallets group of the Bridge API. Integrators
// reach it through bridge.Client.Wallets.
package wallets

import "github.com/massigerardi/bridgexyz-sdk/internal/transport"

const (
	// pathCustomers is the base path of every customer-scoped wallet route.
	pathCustomers = "/customers"
	// segmentWallets is the path segment after a customer id.
	segmentWallets = "wallets"
)

// Service covers the Wallets group of the Bridge API.
type Service struct{ client *transport.Client }

// NewService returns the Wallets service that sends every request through
// client. It is called by bridge.New; integrators use Client.Wallets instead.
func NewService(client *transport.Client) *Service {
	return &Service{client: client}
}
