package customers

import (
	"context"
	"net/url"

	"github.com/massigerardi/bridgexyz-sdk/internal/request"
	"github.com/massigerardi/bridgexyz-sdk/shared"
)

// pathKYCLink is the hosted KYC link segment after a customer id.
const pathKYCLink = "kyc_link"

// KYCLinkGetParams are the query parameters of GetKYCLink. Unset fields are
// not sent.
type KYCLinkGetParams struct {
	// Endorsement asks for a link that collects what this endorsement needs,
	// for example proof of address for sepa. The spec lists sepa, spei and
	// cards. The SDK sends the value unchecked; Bridge decides which values
	// it accepts.
	Endorsement shared.Endorsement
	// RedirectURI is where the hosted page sends the customer when the flow
	// ends. Pass a plain URL such as "https://example.com/done": the SDK
	// percent-encodes it exactly once. Do not pre-encode it, although the
	// spec's example is already encoded.
	RedirectURI string
	// Dedicated, when true, asks for the dedicated hosted flow, which
	// collects only what is still outstanding for the customer, optionally
	// scoped by Endorsement. A nil value is not sent, and new(false) sends
	// dedicated=false. With Dedicated true and nothing left to collect,
	// Bridge answers an empty URL.
	Dedicated *bool
}

// GetKYCLink returns the hosted KYC link of the existing customer
// customerID, for example to collect the extra information an endorsement
// needs. It sends a GET with no Idempotency-Key and only the params that are
// set as its query.
//
// A blank customerID, ".", ".." or an id containing "/" returns
// *shared.ValidationError before any request.
//
// With params.Dedicated true and nothing left to collect, Bridge answers an
// empty URL, which GetKYCLink returns as a Link with an empty URL and no
// error.
func (s *Service) GetKYCLink(ctx context.Context, customerID string, params KYCLinkGetParams) (*Link, error) {
	segment, err := request.PathSegment("customer_id", customerID)
	if err != nil {
		return nil, err
	}
	query := url.Values{}
	request.SetString(query, "endorsement", string(params.Endorsement))
	request.SetString(query, "redirect_uri", params.RedirectURI)
	request.SetBool(query, "dedicated", params.Dedicated)
	var link Link
	if err := s.client.Get(ctx, request.Path(pathCustomers, segment, pathKYCLink), query, &link); err != nil {
		return nil, err
	}
	return &link, nil
}
