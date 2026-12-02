// Package customers covers the Customers group of the Bridge API. Integrators
// reach it through bridge.Client.Customers.
package customers

import "github.com/massigerardi/bridge-sdk/internal/transport"

// Service covers the Customers group of the Bridge API.
type Service struct{ client *transport.Client }

// NewService returns the Customers service that sends every request through
// client. It is called by bridge.New; integrators use Client.Customers
// instead.
func NewService(client *transport.Client) *Service {
	return &Service{client: client}
}
