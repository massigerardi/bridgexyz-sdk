package associatedpersons

import (
	"context"

	"github.com/massigerardi/bridgexyz-sdk/internal/request"
)

// Get reads the associated person associatedPersonID of the business customer
// customerID through GET /customers/{customerID}/associated_persons/{associatedPersonID}.
// It sends a GET with no query, no body and no Idempotency-Key.
//
// The returned person's RawJSON() holds the unredacted response, including
// names and email; do not log it.
//
// A blank id, ".", ".." or an id containing "/" returns
// *shared.ValidationError before any request: for customer_id first, then for
// associated_person_id.
func (s *Service) Get(ctx context.Context, customerID, associatedPersonID string) (*AssociatedPerson, error) {
	customerSegment, err := request.PathSegment("customer_id", customerID)
	if err != nil {
		return nil, err
	}
	personSegment, err := request.PathSegment("associated_person_id", associatedPersonID)
	if err != nil {
		return nil, err
	}
	var person AssociatedPerson
	if err := s.client.Get(ctx, request.Path(pathCustomers, customerSegment, pathAssociatedPersons, personSegment), nil, &person); err != nil {
		return nil, err
	}
	return &person, nil
}

// GetByID reads the associated person associatedPersonID through the
// top-level route GET /associated_persons/{associatedPersonID}, without its
// customer's id. It sends a GET with no query, no body and no
// Idempotency-Key, and returns the same AssociatedPerson as Get.
//
// The returned person's RawJSON() holds the unredacted response, including
// names and email; do not log it.
//
// A blank associatedPersonID, ".", ".." or an id containing "/" returns
// *shared.ValidationError for associated_person_id before any request.
func (s *Service) GetByID(ctx context.Context, associatedPersonID string) (*AssociatedPerson, error) {
	segment, err := request.PathSegment("associated_person_id", associatedPersonID)
	if err != nil {
		return nil, err
	}
	var person AssociatedPerson
	if err := s.client.Get(ctx, request.Path(pathAssociatedPersonsRoot, segment), nil, &person); err != nil {
		return nil, err
	}
	return &person, nil
}
