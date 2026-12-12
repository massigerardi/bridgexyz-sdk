// Package staticmemos covers the Static Memos group of the Bridge API.
// Integrators reach it through bridge.Client.StaticMemos.
package staticmemos

import "github.com/massigerardi/bridgexyz-sdk/internal/transport"

const (
	// pathCustomers is the base path of every customer-scoped static memo
	// route.
	pathCustomers = "/customers"
	// segmentStaticMemos is the path segment after a customer id.
	segmentStaticMemos = "static_memos"
)

// Service covers the Static Memos group of the Bridge API.
type Service struct{ client *transport.Client }

// NewService returns the Static Memos service that sends every request through
// client. It is called by bridge.New; integrators use Client.StaticMemos
// instead.
func NewService(client *transport.Client) *Service {
	return &Service{client: client}
}
