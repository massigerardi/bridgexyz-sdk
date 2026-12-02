// Package externalaccounts covers the External Accounts group of the Bridge
// API. Integrators reach it through bridge.Client.ExternalAccounts.
package externalaccounts

import "github.com/massigerardi/bridge-sdk/internal/transport"

// Service covers the External Accounts group of the Bridge API.
type Service struct{ client *transport.Client }

// NewService returns the External Accounts service that sends every request
// through client. It is called by bridge.New; integrators use
// Client.ExternalAccounts instead.
func NewService(client *transport.Client) *Service {
	return &Service{client: client}
}
