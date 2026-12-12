package associatedpersons

import (
	"context"

	"github.com/massigerardi/bridgexyz-sdk/internal/request"
)

// Update changes the associated person associatedPersonID of the business
// customer customerID through PUT
// /customers/{customerID}/associated_persons/{associatedPersonID} and returns
// the updated person. The request is a PUT with no Idempotency-Key whose body
// holds only the fields set in params; fields left unset keep their stored
// values. The spec reuses the full AssociatedPerson schema for this route,
// but partial bodies were accepted, observed in sandbox on 2026-12-05
// (CD-42). Update never modifies *params.
//
// Before any request, a blank customerID or associatedPersonID, ".", ".." or
// an id containing "/" returns *shared.ValidationError for customer_id or
// associated_person_id, and nil params or params that fail
// UpdateParams.Validate return its *shared.ValidationError.
func (s *Service) Update(ctx context.Context, customerID, associatedPersonID string, params *UpdateParams) (*AssociatedPerson, error) {
	customerSegment, err := request.PathSegment("customer_id", customerID)
	if err != nil {
		return nil, err
	}
	personSegment, err := request.PathSegment("associated_person_id", associatedPersonID)
	if err != nil {
		return nil, err
	}
	return s.put(ctx, request.Path(pathCustomers, customerSegment, pathAssociatedPersons, personSegment), params)
}

// UpdateByID changes the associated person associatedPersonID through the
// top-level route PUT /associated_persons/{associatedPersonID} and returns the
// updated person. The request is a PUT with no Idempotency-Key whose body
// holds only the fields set in params; fields left unset keep their stored
// values. The spec reuses the full AssociatedPerson schema for this route,
// but partial bodies were accepted, observed in sandbox on 2026-12-05
// (CD-42). UpdateByID never modifies *params.
//
// Before any request, a blank associatedPersonID, ".", ".." or an id
// containing "/" returns *shared.ValidationError for associated_person_id,
// and nil params or params that fail UpdateParams.Validate return its
// *shared.ValidationError.
func (s *Service) UpdateByID(ctx context.Context, associatedPersonID string, params *UpdateParams) (*AssociatedPerson, error) {
	personSegment, err := request.PathSegment("associated_person_id", associatedPersonID)
	if err != nil {
		return nil, err
	}
	return s.put(ctx, request.Path(pathAssociatedPersonsRoot, personSegment), params)
}

// put validates params and sends them as the body of a keyless PUT to path,
// returning the decoded person.
func (s *Service) put(ctx context.Context, path string, params *UpdateParams) (*AssociatedPerson, error) {
	if err := params.Validate(); err != nil {
		return nil, err
	}
	var person AssociatedPerson
	if err := s.client.Put(ctx, path, params, &person); err != nil {
		return nil, err
	}
	return &person, nil
}
