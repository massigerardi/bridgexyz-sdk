// Package webhooks covers the Webhooks group of the Bridge API: webhook
// endpoint management. Inbound webhook verification lives in package webhook.
// Integrators reach it through bridge.Client.Webhooks.
package webhooks

import "github.com/massigerardi/bridgexyz-sdk/internal/transport"

// Service covers the Webhooks group of the Bridge API.
type Service struct{ client *transport.Client }

// NewService returns the Webhooks service that sends every request through
// client. It is called by bridge.New; integrators use Client.Webhooks instead.
func NewService(client *transport.Client) *Service {
	return &Service{client: client}
}
