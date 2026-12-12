package customers

import "github.com/massigerardi/bridgexyz-sdk/shared"

// CreateBusinessParams is the body of a business customer create.
//
// Every field is optional and unset fields are never sent. Set scalars with
// new(value), such as BusinessLegalName: new("Acme Inc."). Validate checks
// structure only; Bridge decides which fields each endorsement requires.
//
// The params carry PII: every fmt verb prints
// customers.CreateBusinessParams{[REDACTED]} and slog prints [REDACTED].
type CreateBusinessParams struct {
	// BusinessLegalName is the business's official registered name.
	BusinessLegalName *string `json:"business_legal_name,omitempty"`
	// BusinessTradeName is the name the business trades under (DBA).
	BusinessTradeName *string `json:"business_trade_name,omitempty"`
	// BusinessDescription is a brief summary of the business.
	BusinessDescription *string `json:"business_description,omitempty"`
	// Email is the business's primary email address.
	Email *string `json:"email,omitempty"`
	// Phone is the business's primary phone number, such as "+12223334444".
	Phone *string `json:"phone,omitempty"`
	// BusinessType is how the business is legally registered.
	BusinessType *BusinessType `json:"business_type,omitempty"`
	// PrimaryWebsite is the business's primary website or web presence.
	PrimaryWebsite *string `json:"primary_website,omitempty"`
	// OtherWebsites lists the business's other websites and social media
	// handles.
	OtherWebsites []string `json:"other_websites,omitempty"`
	// RegisteredAddress is the business's official registered address.
	// Bridge reads its Subdivision, not State.
	RegisteredAddress *shared.Address `json:"registered_address,omitempty"`
	// PhysicalAddress is the address of the business's primary place of
	// business. Bridge reads its Subdivision, not State.
	PhysicalAddress *shared.Address `json:"physical_address,omitempty"`
	// SignedAgreementID is the id of the terms of service agreement the
	// business signed.
	SignedAgreementID *string `json:"signed_agreement_id,omitempty"`
	// Endorsements lists the endorsements requested for the customer.
	Endorsements []shared.Endorsement `json:"endorsements,omitempty"`
	// HasAcceptedTermsOfService reports that the customer accepted Bridge's
	// terms of service. It is absent from the spec's request schemas. It was
	// accepted without a 4xx, observed in sandbox on 2026-12-05 (CD-35). The
	// SDK promises no effect of it on the customer's terms of service state.
	HasAcceptedTermsOfService *bool `json:"has_accepted_terms_of_service,omitempty"`
	// IdentifyingInformation lists the business's tax identification numbers
	// and registration documents.
	IdentifyingInformation []shared.IdentifyingInformation `json:"identifying_information,omitempty"`
	// Documents lists the business's uploaded documents, such as its
	// formation document or shareholder register.
	Documents []shared.Document `json:"documents,omitempty"`
	// IncorporationDate is the date the business was incorporated, sent as
	// yyyy-mm-dd. The zero value is not sent.
	IncorporationDate shared.Date `json:"incorporation_date,omitzero"`
	// AssociatedPersons lists the business's owners, controllers and
	// signers.
	AssociatedPersons []BusinessAssociatedPerson `json:"associated_persons,omitempty"`
	// ClientReferenceID is the caller's own reference for the customer, 1 to
	// 256 characters.
	ClientReferenceID *string `json:"client_reference_id,omitempty"`
	// TransliteratedBusinessLegalName is the legal name in Latin-1
	// characters, required by Bridge when BusinessLegalName has other
	// characters.
	TransliteratedBusinessLegalName *string `json:"transliterated_business_legal_name,omitempty"`
	// TransliteratedBusinessTradeName is the trade name in Latin-1
	// characters, required by Bridge when BusinessTradeName has other
	// characters.
	TransliteratedBusinessTradeName *string `json:"transliterated_business_trade_name,omitempty"`
	// TransliteratedRegisteredAddress is the registered address in Latin-1
	// characters, required by Bridge when RegisteredAddress has other
	// characters.
	TransliteratedRegisteredAddress *shared.Address `json:"transliterated_registered_address,omitempty"`
	// TransliteratedPhysicalAddress is the physical address in Latin-1
	// characters, required by Bridge when PhysicalAddress has other
	// characters.
	TransliteratedPhysicalAddress *shared.Address `json:"transliterated_physical_address,omitempty"`
	// HasForeignTaxRegistration reports whether the business is registered
	// for tax outside its country of incorporation. When true, Bridge
	// expects a tax identifier in IdentifyingInformation for each foreign
	// registration. new(false) sends false.
	HasForeignTaxRegistration *bool `json:"has_foreign_tax_registration,omitempty"`
	// IsDAO reports whether the business is a decentralized autonomous
	// organization. new(false) sends false.
	IsDAO *bool `json:"is_dao,omitempty"`
	// ComplianceScreeningExplanation describes the business's compliance
	// and anti-money laundering controls, required by Bridge when
	// ConductsMoneyServices is true.
	ComplianceScreeningExplanation *string `json:"compliance_screening_explanation,omitempty"`
	// BusinessIndustry lists the industries the business operates in, as
	// codes from Bridge's NAICS-based industry list. The SDK sends any
	// non-blank string and Bridge checks the codes.
	BusinessIndustry []string `json:"business_industry,omitempty"`
	// PubliclyTradedListings lists the public exchanges the business is
	// traded on, if any.
	PubliclyTradedListings []PubliclyTradedListing `json:"publicly_traded_listings,omitempty"`
	// OwnershipThreshold is the beneficial ownership threshold, in percent,
	// that AssociatedPersons was collected against: 5 to 25. Bridge
	// defaults it to 25.
	OwnershipThreshold *int `json:"ownership_threshold,omitempty"`
	// HasMaterialIntermediaryOwnership reports whether the business has at
	// least one intermediate legal entity owner holding 25% or more.
	// new(false) sends false.
	HasMaterialIntermediaryOwnership *bool `json:"has_material_intermediary_ownership,omitempty"`
	// EstimatedAnnualRevenueUSD is the business's estimated annual revenue
	// in USD, as a range.
	EstimatedAnnualRevenueUSD *EstimatedAnnualRevenue `json:"estimated_annual_revenue_usd,omitempty"`
	// ExpectedMonthlyPaymentsUSD is the expected monthly payment volume as
	// a whole number of USD, sent as a JSON number, unlike the individual's
	// ExpectedMonthlyPayments range. new(0) sends 0.
	ExpectedMonthlyPaymentsUSD *int `json:"expected_monthly_payments_usd,omitempty"`
	// ExpectedMonthlySwiftTransactionVolume is the expected monthly SWIFT
	// transaction volume as a whole number of USD.
	//
	// Deprecated: Bridge no longer requires it for the SWIFT endorsement.
	ExpectedMonthlySwiftTransactionVolume *int `json:"expected_monthly_swift_transaction_volume,omitempty"`
	// OperatesInProhibitedCountries reports whether the business operates
	// in any country Bridge prohibits. new(false) sends false.
	OperatesInProhibitedCountries *bool `json:"operates_in_prohibited_countries,omitempty"`
	// AccountPurpose is the primary purpose of the business's account.
	AccountPurpose *BusinessAccountPurpose `json:"account_purpose,omitempty"`
	// AccountPurposeOther describes the account purpose, required by Bridge
	// when AccountPurpose is BusinessAccountPurposeOther.
	AccountPurposeOther *string `json:"account_purpose_other,omitempty"`
	// HighRiskActivities lists the high-risk activities the business is
	// involved in, or HighRiskActivityNoneOfTheAbove.
	HighRiskActivities []HighRiskActivity `json:"high_risk_activities,omitempty"`
	// HighRiskActivitiesExplanation explains the business's high-risk
	// activities, required by Bridge when HighRiskActivities lists any
	// other than HighRiskActivityNoneOfTheAbove.
	HighRiskActivitiesExplanation *string `json:"high_risk_activities_explanation,omitempty"`
	// SourceOfFunds is the business's source of funds.
	SourceOfFunds *BusinessSourceOfFunds `json:"source_of_funds,omitempty"`
	// SourceOfFundsDescription describes the source of funds for the
	// business's account.
	SourceOfFundsDescription *string `json:"source_of_funds_description,omitempty"`
	// ConductsMoneyServices reports whether the business offers money
	// services, investment products or other financial services.
	// new(false) sends false.
	ConductsMoneyServices *bool `json:"conducts_money_services,omitempty"`
	// ConductsMoneyServicesUsingBridge reports whether the business plans
	// to offer those services through its Bridge account. When true,
	// Bridge requires a document with purpose flow_of_funds. new(false)
	// sends false.
	ConductsMoneyServicesUsingBridge *bool `json:"conducts_money_services_using_bridge,omitempty"`
	// ConductsMoneyServicesDescription describes the money services the
	// business offers, required by Bridge when ConductsMoneyServices is
	// true.
	ConductsMoneyServicesDescription *string `json:"conducts_money_services_description,omitempty"`
	// RegulatedActivity describes the business's licensed activities and
	// its primary regulator.
	RegulatedActivity *RegulatedActivity `json:"regulated_activity,omitempty"`
	// ActingAsIntermediary reports whether the business acts for a third
	// party. new(false) sends false.
	ActingAsIntermediary *bool `json:"acting_as_intermediary,omitempty"`
	// VerifiedBusinessFormationAt is the write-only time the business's
	// formation was verified, for EEA businesses on reliance. The zero
	// value is not sent.
	VerifiedBusinessFormationAt shared.Timestamp `json:"verified_business_formation_at,omitzero"`
	// VerifiedBusinessRegistryAt is the write-only time a business registry
	// check was done, for EEA businesses on reliance. The zero value is not
	// sent.
	VerifiedBusinessRegistryAt shared.Timestamp `json:"verified_business_registry_at,omitzero"`
	// VerifiedEvidenceOfGoodStandingAt is the write-only time evidence of
	// good standing was verified, for EEA businesses on reliance. The zero
	// value is not sent.
	VerifiedEvidenceOfGoodStandingAt shared.Timestamp `json:"verified_evidence_of_good_standing_at,omitzero"`
	// VerifiedOwnershipAt is the write-only time the business's ownership
	// was verified, for EEA businesses on reliance. The zero value is not
	// sent.
	VerifiedOwnershipAt shared.Timestamp `json:"verified_ownership_at,omitzero"`
}

// businessCreateBody is the wire body of a business create: "type" plus the
// fields of the embedded params.
type businessCreateBody struct {
	Type string `json:"type"`
	*CreateBusinessParams
}

// createBody returns the wire body with type "business", sharing p rather
// than copying or changing it.
func (p *CreateBusinessParams) createBody() any {
	return businessCreateBody{Type: string(TypeBusiness), CreateBusinessParams: p}
}
