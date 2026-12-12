package associatedpersons

import "github.com/massigerardi/bridgexyz-sdk/shared"

// AssociatedPerson is an owner, controller or signer of a business customer,
// as Bridge returns it. It covers the spec schema AssociatedPersonResponse.
//
// String, GoString, Format and LogValue show only ID and the three flags
// (D-07). RawJSON returns the unredacted response, which holds the person's
// name and email; do not log it.
type AssociatedPerson struct {
	shared.Raw
	// ID is the associated person's id.
	ID string `json:"id"`
	// Email is the person's email address. It is never printed.
	Email string `json:"email"`
	// FirstName is the person's first name. It is never printed.
	FirstName string `json:"first_name"`
	// LastName is the person's last name. It is never printed.
	LastName string `json:"last_name"`
	// Title is the person's job title, empty when Bridge sends null. It is
	// never printed.
	Title string `json:"title"`
	// HasOwnership reports whether the person owns at least 25% of the
	// business. It is nil when Bridge stored no answer, which is distinct
	// from false (CD-40).
	HasOwnership *bool `json:"has_ownership"`
	// HasControl reports whether the person has significant control over the
	// business. It is nil when Bridge stored no answer, which is distinct
	// from false (CD-40).
	HasControl *bool `json:"has_control"`
	// IsSigner reports whether the person can authorize transactions for the
	// business. It is nil when Bridge stored no answer, which is distinct
	// from false (CD-40).
	IsSigner *bool `json:"is_signer"`
	// AttestedOwnershipStructureAt is when the ownership structure was
	// attested, zero when Bridge sends null. RFC 3339 strings were observed
	// in sandbox on 2026-12-05, and the spec says integer milliseconds; both
	// decode (CD-39).
	AttestedOwnershipStructureAt shared.Timestamp `json:"attested_ownership_structure_at"`
	// RelationshipEstablishedAt is when the relationship with the person was
	// established, zero when Bridge sends null. RFC 3339 strings were
	// observed in sandbox on 2026-12-05, and the spec says integer
	// milliseconds; both decode (CD-39).
	RelationshipEstablishedAt shared.Timestamp `json:"relationship_established_at"`
	// CreatedAt is when the person was created. RFC 3339 strings were
	// observed in sandbox on 2026-12-05, and the spec says integer
	// milliseconds; both decode (CD-39).
	CreatedAt shared.Timestamp `json:"created_at"`
	// UpdatedAt is when the person was last updated. RFC 3339 strings were
	// observed in sandbox on 2026-12-05, and the spec says integer
	// milliseconds; both decode (CD-39).
	UpdatedAt shared.Timestamp `json:"updated_at"`
}
