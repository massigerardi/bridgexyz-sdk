package associatedpersons

const (
	// pathCustomers is the base path of every customer-scoped associated
	// person route.
	pathCustomers = "/customers"
	// pathAssociatedPersons is the associated persons segment after a
	// customer id.
	pathAssociatedPersons = "associated_persons"
	// pathAssociatedPersonsRoot is the base path of the top-level associated
	// person routes, addressed by the person's id alone.
	pathAssociatedPersonsRoot = "/associated_persons"
)
