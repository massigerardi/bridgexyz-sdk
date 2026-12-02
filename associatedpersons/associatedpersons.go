// Package associatedpersons covers the Associated Persons group of the Bridge
// API. Integrators reach it through bridge.Client.AssociatedPersons.
package associatedpersons

import "github.com/massigerardi/bridge-sdk/internal/transport"

// Service covers the Associated Persons group of the Bridge API.
type Service struct{ client *transport.Client }

// NewService returns the Associated Persons service that sends every request
// through client. It is called by bridge.New; integrators use
// Client.AssociatedPersons instead.
func NewService(client *transport.Client) *Service {
	return &Service{client: client}
}
