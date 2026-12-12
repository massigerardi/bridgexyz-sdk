// Package transfers covers the Transfers group of the Bridge API. Integrators
// reach it through bridge.Client.Transfers.
package transfers

import "github.com/massigerardi/bridgexyz-sdk/internal/transport"

// pathTransfers is the collection path of transfers.
const pathTransfers = "/transfers"

// Service covers the Transfers group of the Bridge API.
type Service struct{ client *transport.Client }

// NewService returns the Transfers service that sends every request through
// client. It is called by bridge.New; integrators use Client.Transfers
// instead.
func NewService(client *transport.Client) *Service {
	return &Service{client: client}
}
