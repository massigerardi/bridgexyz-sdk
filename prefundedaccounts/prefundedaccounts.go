// Package prefundedaccounts covers the Prefunded Accounts group of the Bridge
// API. Integrators reach it through bridge.Client.PrefundedAccounts.
package prefundedaccounts

import "github.com/massigerardi/bridgexyz-sdk/internal/transport"

// Service covers the Prefunded Accounts group of the Bridge API.
type Service struct{ client *transport.Client }

// NewService returns the Prefunded Accounts service that sends every request
// through client. It is called by bridge.New; integrators use
// Client.PrefundedAccounts instead.
func NewService(client *transport.Client) *Service {
	return &Service{client: client}
}
