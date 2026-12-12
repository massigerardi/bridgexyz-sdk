// Package associatedpersons covers the Associated Persons group of the Bridge
// API. Integrators reach it through bridge.Client.AssociatedPersons.
package associatedpersons

import (
	"context"

	"github.com/massigerardi/bridgexyz-sdk/internal/request"
	"github.com/massigerardi/bridgexyz-sdk/internal/transport"
	"github.com/massigerardi/bridgexyz-sdk/shared"
)

// Service covers the Associated Persons group of the Bridge API.
type Service struct{ client *transport.Client }

// NewService returns the Associated Persons service that sends every request
// through client. It is called by bridge.New; integrators use
// Client.AssociatedPersons instead.
func NewService(client *transport.Client) *Service {
	return &Service{client: client}
}

// Create adds an associated person to the business customer customerID. It
// sends params as the body of a POST with key as its Idempotency-Key and
// returns the created person. Bridge answers 201; any 2xx is success (CD-9).
// A retry must reuse the same key and the same params. Create never modifies
// *params.
//
// The ownership, control and signer flags are always sent, false included.
// Bridge refuses a person whose three flags are all false with a 400
// invalid_parameters; Create does not check this itself (CD-40).
//
// Before any request, a blank customerID, ".", ".." or an id containing "/"
// returns *shared.ValidationError for customer_id, and nil params or params
// that fail CreateParams.Validate return its *shared.ValidationError.
func (s *Service) Create(ctx context.Context, customerID string, params *CreateParams, key shared.IdempotencyKey) (*AssociatedPerson, error) {
	segment, err := request.PathSegment("customer_id", customerID)
	if err != nil {
		return nil, err
	}
	if err := params.Validate(); err != nil {
		return nil, err
	}
	var person AssociatedPerson
	if err := s.client.Post(ctx, request.Path(pathCustomers, segment, pathAssociatedPersons), key, params, &person); err != nil {
		return nil, err
	}
	return &person, nil
}
