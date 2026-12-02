// Package kyclinks covers the KYC Links group of the Bridge API. Integrators
// reach it through bridge.Client.KYCLinks.
package kyclinks

import "github.com/massigerardi/bridge-sdk/internal/transport"

// Service covers the KYC Links group of the Bridge API.
type Service struct{ client *transport.Client }

// NewService returns the KYC Links service that sends every request through
// client. It is called by bridge.New; integrators use Client.KYCLinks instead.
func NewService(client *transport.Client) *Service {
	return &Service{client: client}
}
