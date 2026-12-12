package customers

import (
	"strconv"
	"strings"

	"github.com/massigerardi/bridgexyz-sdk/shared"
)

// Validation messages of the business KYB fields only. None echoes the value.
const (
	messageOwnershipThreshold = "must be 5 to 25"
	messageNegative           = "must not be negative"
)

// validateKYB checks the fields CUS-12 added: set strings and enums, the
// transliterated addresses, list items, listings, the regulated activity and
// the numbers.
func (p *CreateBusinessParams) validateKYB() error {
	if err := p.validateKYBStrings(); err != nil {
		return err
	}
	if err := validateAddress("transliterated_registered_address", p.TransliteratedRegisteredAddress); err != nil {
		return err
	}
	if err := validateAddress("transliterated_physical_address", p.TransliteratedPhysicalAddress); err != nil {
		return err
	}
	if err := p.validateKYBLists(); err != nil {
		return err
	}
	if p.RegulatedActivity != nil {
		if err := p.RegulatedActivity.validate("regulated_activity"); err != nil {
			return err
		}
	}
	return p.validateKYBNumbers()
}

// validateKYBStrings refuses a KYB string or questionnaire answer set to a
// blank value. Unknown non-blank enum values pass: the enums are open.
func (p *CreateBusinessParams) validateKYBStrings() error {
	setStrings := []struct {
		field string
		value *string
	}{
		{"transliterated_business_legal_name", p.TransliteratedBusinessLegalName},
		{"transliterated_business_trade_name", p.TransliteratedBusinessTradeName},
		{"compliance_screening_explanation", p.ComplianceScreeningExplanation},
		{"estimated_annual_revenue_usd", (*string)(p.EstimatedAnnualRevenueUSD)},
		{"account_purpose", (*string)(p.AccountPurpose)},
		{"account_purpose_other", p.AccountPurposeOther},
		{"high_risk_activities_explanation", p.HighRiskActivitiesExplanation},
		{"source_of_funds", (*string)(p.SourceOfFunds)},
		{"source_of_funds_description", p.SourceOfFundsDescription},
		{"conducts_money_services_description", p.ConductsMoneyServicesDescription},
	}
	for _, setString := range setStrings {
		if err := validateSetString(setString.field, setString.value); err != nil {
			return err
		}
	}
	return nil
}

// validateKYBLists refuses a blank business industry or high-risk activity
// item and a listing with a blank part, reporting Field as
// business_industry[i], high_risk_activities[i] or
// publicly_traded_listings[i].<part>.
func (p *CreateBusinessParams) validateKYBLists() error {
	for index, industry := range p.BusinessIndustry {
		if strings.TrimSpace(industry) == "" {
			return &shared.ValidationError{Field: "business_industry[" + strconv.Itoa(index) + "]", Message: messageRequired}
		}
	}
	for index, activity := range p.HighRiskActivities {
		if strings.TrimSpace(string(activity)) == "" {
			return &shared.ValidationError{Field: "high_risk_activities[" + strconv.Itoa(index) + "]", Message: messageRequired}
		}
	}
	for index, listing := range p.PubliclyTradedListings {
		parts := []struct{ name, value string }{
			{"market_identifier_code", listing.MarketIdentifierCode},
			{"stock_number", listing.StockNumber},
			{"ticker", listing.Ticker},
		}
		for _, part := range parts {
			if strings.TrimSpace(part.value) == "" {
				return &shared.ValidationError{Field: "publicly_traded_listings[" + strconv.Itoa(index) + "]." + part.name, Message: messageRequired}
			}
		}
	}
	return nil
}

// validateKYBNumbers refuses an ownership threshold outside 5 to 25 and a
// negative expected monthly payment or SWIFT volume.
func (p *CreateBusinessParams) validateKYBNumbers() error {
	if p.OwnershipThreshold != nil && (*p.OwnershipThreshold < 5 || *p.OwnershipThreshold > 25) {
		return &shared.ValidationError{Field: "ownership_threshold", Message: messageOwnershipThreshold}
	}
	if p.ExpectedMonthlyPaymentsUSD != nil && *p.ExpectedMonthlyPaymentsUSD < 0 {
		return &shared.ValidationError{Field: "expected_monthly_payments_usd", Message: messageNegative}
	}
	if p.ExpectedMonthlySwiftTransactionVolume != nil && *p.ExpectedMonthlySwiftTransactionVolume < 0 {
		return &shared.ValidationError{Field: "expected_monthly_swift_transaction_volume", Message: messageNegative}
	}
	return nil
}

// validate refuses a blank description, authority name or license number and
// a country that is not an ISO 3166-1 alpha-3 code, reporting Field as field
// followed by the part's JSON name.
func (a RegulatedActivity) validate(field string) error {
	required := []struct{ name, value string }{
		{"regulated_activities_description", a.RegulatedActivitiesDescription},
		{"primary_regulatory_authority_name", a.PrimaryRegulatoryAuthorityName},
		{"license_number", a.LicenseNumber},
	}
	for _, item := range required {
		if strings.TrimSpace(item.value) == "" {
			return &shared.ValidationError{Field: field + "." + item.name, Message: messageRequired}
		}
	}
	if !shared.IsCountryCode(a.PrimaryRegulatoryAuthorityCountry) {
		return &shared.ValidationError{Field: field + ".primary_regulatory_authority_country", Message: messageCountryCode}
	}
	return nil
}
