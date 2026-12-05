package externalaccounts

// OwnerDetails says who owns an external account. Every params struct embeds
// it; each field is optional and omitted when empty, except that IBANParams
// and SWIFTParams require AccountOwnerType. When AccountOwnerType is
// individual, FirstName and LastName are required; when it is business,
// BusinessName is required. Any other type adds no rule and is sent
// unchanged. The owner's country is set by Bridge and cannot be sent.
//
// OwnerDetails carries PII. Every fmt verb prints
// externalaccounts.OwnerDetails{[REDACTED]} and slog prints the same.
type OwnerDetails struct {
	// AccountOwnerType is whether an individual or a business owns the
	// account.
	AccountOwnerType OwnerType `json:"account_owner_type,omitempty"`
	// FirstName is the first name of an individual owner.
	FirstName string `json:"first_name,omitempty"`
	// LastName is the last name of an individual owner.
	LastName string `json:"last_name,omitempty"`
	// BusinessName is the name of a business owner.
	BusinessName string `json:"business_name,omitempty"`
}

// validate refuses a missing AccountOwnerType when typeRequired, then the
// names the owner type requires, in the order first_name, last_name,
// business_name.
func (o OwnerDetails) validate(typeRequired bool) error {
	if typeRequired {
		if err := requireString("account_owner_type", string(o.AccountOwnerType)); err != nil {
			return err
		}
	}
	switch o.AccountOwnerType {
	case OwnerTypeIndividual:
		return firstError(requireString("first_name", o.FirstName), requireString("last_name", o.LastName))
	case OwnerTypeBusiness:
		return requireString("business_name", o.BusinessName)
	default:
		return nil
	}
}
