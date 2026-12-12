package kyclinks

import (
	"context"

	"github.com/massigerardi/bridgexyz-sdk/internal/request"
)

// Get reads the KYC link kycLinkID with its KYC and ToS statuses. It sends a
// GET with no query, no body and no Idempotency-Key.
//
// A blank kycLinkID, ".", ".." or an id containing "/" returns
// *shared.ValidationError before any request. Callers follow the statuses by
// polling Get or, better, by listening for kyc_link webhook events. The
// returned link never prints its URLs or personal data (see KYCLink).
func (s *Service) Get(ctx context.Context, kycLinkID string) (*KYCLink, error) {
	segment, err := request.PathSegment("kyc_link_id", kycLinkID)
	if err != nil {
		return nil, err
	}
	var link KYCLink
	if err := s.client.Get(ctx, request.Path(pathKYCLinks, segment), nil, &link); err != nil {
		return nil, err
	}
	return &link, nil
}
