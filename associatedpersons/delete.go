package associatedpersons

import (
	"context"

	"github.com/massigerardi/bridgexyz-sdk/internal/request"
)

// Delete deletes the associated person associatedPersonID of the business
// customer customerID through DELETE
// /customers/{customerID}/associated_persons/{associatedPersonID} and returns
// the person Bridge sends back. It sends one DELETE with no Idempotency-Key and
// no body, and never retries. Deleting a person that is already gone returns
// Bridge's error as *shared.APIError; for a 404, shared.IsNotFound is true.
//
// The returned person's RawJSON() holds the unredacted response, including
// names and email; do not log it.
//
// A blank id, ".", ".." or an id containing "/" returns
// *shared.ValidationError before any request: for customer_id first, then for
// associated_person_id.
//
// Behaviour observed in sandbox on 2026-12-05: the route answered 204 with an
// empty body, so the returned person has zero fields and an empty RawJSON()
// (CD-45), and a repeated delete answered 404.
func (s *Service) Delete(ctx context.Context, customerID, associatedPersonID string) (*AssociatedPerson, error) {
	customerSegment, err := request.PathSegment("customer_id", customerID)
	if err != nil {
		return nil, err
	}
	personSegment, err := request.PathSegment("associated_person_id", associatedPersonID)
	if err != nil {
		return nil, err
	}
	var person AssociatedPerson
	if err := s.client.Delete(ctx, request.Path(pathCustomers, customerSegment, pathAssociatedPersons, personSegment), &person); err != nil {
		return nil, err
	}
	return &person, nil
}

// DeleteByID deletes the associated person associatedPersonID through the
// top-level route DELETE /associated_persons/{associatedPersonID}, without its
// customer's id, and returns the person Bridge sends back. It sends one DELETE
// with no Idempotency-Key and no body, and never retries. Deleting a person
// that is already gone returns Bridge's error as *shared.APIError; for a 404,
// shared.IsNotFound is true.
//
// The returned person's RawJSON() holds the unredacted response, including
// names and email; do not log it.
//
// A blank associatedPersonID, ".", ".." or an id containing "/" returns
// *shared.ValidationError for associated_person_id before any request.
//
// Behaviour observed in sandbox on 2026-12-05: the route answered 204 with an
// empty body, so the returned person has zero fields and an empty RawJSON()
// (CD-45), and a repeated delete answered 404.
func (s *Service) DeleteByID(ctx context.Context, associatedPersonID string) (*AssociatedPerson, error) {
	segment, err := request.PathSegment("associated_person_id", associatedPersonID)
	if err != nil {
		return nil, err
	}
	var person AssociatedPerson
	if err := s.client.Delete(ctx, request.Path(pathAssociatedPersonsRoot, segment), &person); err != nil {
		return nil, err
	}
	return &person, nil
}
