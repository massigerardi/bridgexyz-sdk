// Package kyclinks covers the KYC Links group of the Bridge API. Integrators
// reach it through bridge.Client.KYCLinks.
package kyclinks

import (
	"context"

	"github.com/massigerardi/bridgexyz-sdk/internal/transport"
	"github.com/massigerardi/bridgexyz-sdk/shared"
)

// pathKYCLinks is the base path of every KYC link route.
const pathKYCLinks = "/kyc_links"

// Service covers the KYC Links group of the Bridge API.
type Service struct{ client *transport.Client }

// NewService returns the KYC Links service that sends every request through
// client. It is called by bridge.New; integrators use Client.KYCLinks instead.
func NewService(client *transport.Client) *Service {
	return &Service{client: client}
}

// Create creates a hosted KYC link for a new customer and returns it, with
// the KYC and ToS URLs and statuses. It sends params as the body of a POST
// with key as its Idempotency-Key, and never modifies *params.
//
// A nil params, or params that fail Validate, return *shared.ValidationError
// before any request. The spec documents a 200 answer, while a 201 answer
// was observed in sandbox on 2026-10-27; any 2xx is success (CD-9, CD-43).
func (s *Service) Create(ctx context.Context, params *CreateParams, key shared.IdempotencyKey) (*KYCLink, error) {
	if err := params.Validate(); err != nil {
		return nil, err
	}
	var link KYCLink
	if err := s.client.Post(ctx, pathKYCLinks, key, params, &link); err != nil {
		return nil, err
	}
	return &link, nil
}
