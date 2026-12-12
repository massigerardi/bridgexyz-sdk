// Package virtualaccounts covers the Virtual Accounts group of the Bridge API.
// Integrators reach it through bridge.Client.VirtualAccounts.
package virtualaccounts

import "github.com/massigerardi/bridgexyz-sdk/internal/transport"

const (
	// pathCustomers is the base path of every customer-scoped virtual
	// account route.
	pathCustomers = "/customers"
	// segmentVirtualAccounts is the path segment after a customer id.
	segmentVirtualAccounts = "virtual_accounts"
)

// Service covers the Virtual Accounts group of the Bridge API.
type Service struct{ client *transport.Client }

// NewService returns the Virtual Accounts service that sends every request
// through client. It is called by bridge.New; integrators use
// Client.VirtualAccounts instead.
func NewService(client *transport.Client) *Service {
	return &Service{client: client}
}
