package customers

// EstimatedAnnualRevenue is the range of a business's estimated annual
// revenue in USD. It is an open enum: values the SDK does not name are sent
// as given and report IsKnown false. Values come from the spec schema
// UpdateBusinessCustomerPayload.
type EstimatedAnnualRevenue string

// Estimated annual revenue ranges the SDK names.
const (
	// EstimatedAnnualRevenue0To99999 is 0 to 99,999 USD a year.
	EstimatedAnnualRevenue0To99999 EstimatedAnnualRevenue = "0_99999"
	// EstimatedAnnualRevenue100000To999999 is 100,000 to 999,999 USD a year.
	EstimatedAnnualRevenue100000To999999 EstimatedAnnualRevenue = "100000_999999"
	// EstimatedAnnualRevenue1000000To9999999 is 1,000,000 to 9,999,999 USD a
	// year.
	EstimatedAnnualRevenue1000000To9999999 EstimatedAnnualRevenue = "1000000_9999999"
	// EstimatedAnnualRevenue10000000To49999999 is 10,000,000 to 49,999,999
	// USD a year.
	EstimatedAnnualRevenue10000000To49999999 EstimatedAnnualRevenue = "10000000_49999999"
	// EstimatedAnnualRevenue50000000To249999999 is 50,000,000 to
	// 249,999,999 USD a year.
	EstimatedAnnualRevenue50000000To249999999 EstimatedAnnualRevenue = "50000000_249999999"
	// EstimatedAnnualRevenue250000000Plus is 250,000,000 USD a year or more.
	EstimatedAnnualRevenue250000000Plus EstimatedAnnualRevenue = "250000000_plus"
)

// IsKnown reports whether r is one of the EstimatedAnnualRevenue constants,
// matched exactly.
func (r EstimatedAnnualRevenue) IsKnown() bool {
	switch r {
	case EstimatedAnnualRevenue0To99999, EstimatedAnnualRevenue100000To999999,
		EstimatedAnnualRevenue1000000To9999999, EstimatedAnnualRevenue10000000To49999999,
		EstimatedAnnualRevenue50000000To249999999, EstimatedAnnualRevenue250000000Plus:
		return true
	}
	return false
}

// BusinessAccountPurpose is the primary purpose of a business customer's
// account. It is an open enum: values the SDK does not name are sent as given
// and report IsKnown false. Values come from the spec schema
// UpdateBusinessCustomerPayload.
type BusinessAccountPurpose string

// Business account purposes the SDK names.
const (
	// BusinessAccountPurposeCharitableDonations is for charitable donations.
	BusinessAccountPurposeCharitableDonations BusinessAccountPurpose = "charitable_donations"
	// BusinessAccountPurposeEcommerceRetailPayments is for e-commerce retail
	// payments.
	BusinessAccountPurposeEcommerceRetailPayments BusinessAccountPurpose = "ecommerce_retail_payments"
	// BusinessAccountPurposeInvestmentPurposes is for investments.
	BusinessAccountPurposeInvestmentPurposes BusinessAccountPurpose = "investment_purposes"
	// BusinessAccountPurposeOther is another purpose, described in
	// CreateBusinessParams.AccountPurposeOther.
	BusinessAccountPurposeOther BusinessAccountPurpose = "other"
	// BusinessAccountPurposePaymentsToFriendsOrFamilyAbroad is for payments
	// to friends or family abroad.
	BusinessAccountPurposePaymentsToFriendsOrFamilyAbroad BusinessAccountPurpose = "payments_to_friends_or_family_abroad"
	// BusinessAccountPurposePayroll is for payroll.
	BusinessAccountPurposePayroll BusinessAccountPurpose = "payroll"
	// BusinessAccountPurposePersonalOrLivingExpenses is for personal or
	// living expenses.
	BusinessAccountPurposePersonalOrLivingExpenses BusinessAccountPurpose = "personal_or_living_expenses"
	// BusinessAccountPurposeProtectWealth is for protecting wealth.
	BusinessAccountPurposeProtectWealth BusinessAccountPurpose = "protect_wealth"
	// BusinessAccountPurposePurchaseGoodsAndServices is for purchasing goods
	// and services.
	BusinessAccountPurposePurchaseGoodsAndServices BusinessAccountPurpose = "purchase_goods_and_services"
	// BusinessAccountPurposeReceivePaymentsForGoodsAndServices is for
	// receiving payments for goods and services.
	BusinessAccountPurposeReceivePaymentsForGoodsAndServices BusinessAccountPurpose = "receive_payments_for_goods_and_services"
	// BusinessAccountPurposeTaxOptimization is for tax optimization.
	BusinessAccountPurposeTaxOptimization BusinessAccountPurpose = "tax_optimization"
	// BusinessAccountPurposeThirdPartyMoneyTransmission is for transmitting
	// money for third parties.
	BusinessAccountPurposeThirdPartyMoneyTransmission BusinessAccountPurpose = "third_party_money_transmission"
	// BusinessAccountPurposeTreasuryManagement is for treasury management.
	BusinessAccountPurposeTreasuryManagement BusinessAccountPurpose = "treasury_management"
)

// IsKnown reports whether a is one of the BusinessAccountPurpose constants,
// matched exactly.
func (a BusinessAccountPurpose) IsKnown() bool {
	switch a {
	case BusinessAccountPurposeCharitableDonations, BusinessAccountPurposeEcommerceRetailPayments,
		BusinessAccountPurposeInvestmentPurposes, BusinessAccountPurposeOther,
		BusinessAccountPurposePaymentsToFriendsOrFamilyAbroad, BusinessAccountPurposePayroll,
		BusinessAccountPurposePersonalOrLivingExpenses, BusinessAccountPurposeProtectWealth,
		BusinessAccountPurposePurchaseGoodsAndServices, BusinessAccountPurposeReceivePaymentsForGoodsAndServices,
		BusinessAccountPurposeTaxOptimization, BusinessAccountPurposeThirdPartyMoneyTransmission,
		BusinessAccountPurposeTreasuryManagement:
		return true
	}
	return false
}

// HighRiskActivity is a high-risk activity a business is involved in. It is
// an open enum: values the SDK does not name are sent as given and report
// IsKnown false. Values come from the high_risk_activities items of the spec
// schema UpdateBusinessCustomerPayload.
type HighRiskActivity string

// High-risk activities the SDK names.
const (
	// HighRiskActivityAdultEntertainment is adult entertainment.
	HighRiskActivityAdultEntertainment HighRiskActivity = "adult_entertainment"
	// HighRiskActivityGambling is gambling.
	HighRiskActivityGambling HighRiskActivity = "gambling"
	// HighRiskActivityHoldClientFunds is holding client funds.
	HighRiskActivityHoldClientFunds HighRiskActivity = "hold_client_funds"
	// HighRiskActivityInvestmentServices is investment services.
	HighRiskActivityInvestmentServices HighRiskActivity = "investment_services"
	// HighRiskActivityLendingBanking is lending or banking.
	HighRiskActivityLendingBanking HighRiskActivity = "lending_banking"
	// HighRiskActivityMarijuanaOrRelatedServices is marijuana or related
	// services.
	HighRiskActivityMarijuanaOrRelatedServices HighRiskActivity = "marijuana_or_related_services"
	// HighRiskActivityMoneyServices is money services.
	HighRiskActivityMoneyServices HighRiskActivity = "money_services"
	// HighRiskActivityNicotineTobaccoOrRelatedServices is nicotine, tobacco
	// or related services.
	HighRiskActivityNicotineTobaccoOrRelatedServices HighRiskActivity = "nicotine_tobacco_or_related_services"
	// HighRiskActivityOperateForeignExchangeVirtualCurrenciesBrokerageOTC is
	// operating a foreign exchange, virtual currency brokerage or OTC desk.
	HighRiskActivityOperateForeignExchangeVirtualCurrenciesBrokerageOTC HighRiskActivity = "operate_foreign_exchange_virtual_currencies_brokerage_otc"
	// HighRiskActivityPharmaceuticals is pharmaceuticals.
	HighRiskActivityPharmaceuticals HighRiskActivity = "pharmaceuticals"
	// HighRiskActivityPreciousMetalsPreciousStonesJewelry is precious
	// metals, precious stones or jewelry.
	HighRiskActivityPreciousMetalsPreciousStonesJewelry HighRiskActivity = "precious_metals_precious_stones_jewelry"
	// HighRiskActivitySafeDepositBoxRentals is safe deposit box rentals.
	HighRiskActivitySafeDepositBoxRentals HighRiskActivity = "safe_deposit_box_rentals"
	// HighRiskActivityThirdPartyPaymentProcessing is third-party payment
	// processing.
	HighRiskActivityThirdPartyPaymentProcessing HighRiskActivity = "third_party_payment_processing"
	// HighRiskActivityWeaponsFirearmsAndExplosives is weapons, firearms and
	// explosives.
	HighRiskActivityWeaponsFirearmsAndExplosives HighRiskActivity = "weapons_firearms_and_explosives"
	// HighRiskActivityNoneOfTheAbove means the business is involved in none
	// of the listed activities.
	HighRiskActivityNoneOfTheAbove HighRiskActivity = "none_of_the_above"
)

// IsKnown reports whether a is one of the HighRiskActivity constants, matched
// exactly.
func (a HighRiskActivity) IsKnown() bool {
	switch a {
	case HighRiskActivityAdultEntertainment, HighRiskActivityGambling, HighRiskActivityHoldClientFunds,
		HighRiskActivityInvestmentServices, HighRiskActivityLendingBanking,
		HighRiskActivityMarijuanaOrRelatedServices, HighRiskActivityMoneyServices,
		HighRiskActivityNicotineTobaccoOrRelatedServices,
		HighRiskActivityOperateForeignExchangeVirtualCurrenciesBrokerageOTC,
		HighRiskActivityPharmaceuticals, HighRiskActivityPreciousMetalsPreciousStonesJewelry,
		HighRiskActivitySafeDepositBoxRentals, HighRiskActivityThirdPartyPaymentProcessing,
		HighRiskActivityWeaponsFirearmsAndExplosives, HighRiskActivityNoneOfTheAbove:
		return true
	}
	return false
}

// BusinessSourceOfFunds is a business customer's source of funds. It is an
// open enum: values the SDK does not name are sent as given and report
// IsKnown false. Values come from the spec schema
// UpdateBusinessCustomerPayload.
type BusinessSourceOfFunds string

// Business sources of funds the SDK names.
const (
	// BusinessSourceOfFundsBusinessLoans is business loans.
	BusinessSourceOfFundsBusinessLoans BusinessSourceOfFunds = "business_loans"
	// BusinessSourceOfFundsGrants is grants.
	BusinessSourceOfFundsGrants BusinessSourceOfFunds = "grants"
	// BusinessSourceOfFundsInterCompanyFunds is funds from another company
	// of the same group.
	BusinessSourceOfFundsInterCompanyFunds BusinessSourceOfFunds = "inter_company_funds"
	// BusinessSourceOfFundsInvestmentProceeds is investment proceeds.
	BusinessSourceOfFundsInvestmentProceeds BusinessSourceOfFunds = "investment_proceeds"
	// BusinessSourceOfFundsLegalSettlement is a legal settlement.
	BusinessSourceOfFundsLegalSettlement BusinessSourceOfFunds = "legal_settlement"
	// BusinessSourceOfFundsOwnersCapital is the owners' capital.
	BusinessSourceOfFundsOwnersCapital BusinessSourceOfFunds = "owners_capital"
	// BusinessSourceOfFundsPensionRetirement is pension or retirement funds.
	BusinessSourceOfFundsPensionRetirement BusinessSourceOfFunds = "pension_retirement"
	// BusinessSourceOfFundsSaleOfAssets is the sale of assets.
	BusinessSourceOfFundsSaleOfAssets BusinessSourceOfFunds = "sale_of_assets"
	// BusinessSourceOfFundsSalesOfGoodsAndServices is sales of goods and
	// services.
	BusinessSourceOfFundsSalesOfGoodsAndServices BusinessSourceOfFunds = "sales_of_goods_and_services"
	// BusinessSourceOfFundsThirdPartyFunds is third-party funds.
	BusinessSourceOfFundsThirdPartyFunds BusinessSourceOfFunds = "third_party_funds"
	// BusinessSourceOfFundsTreasuryReserves is treasury reserves.
	BusinessSourceOfFundsTreasuryReserves BusinessSourceOfFunds = "treasury_reserves"
)

// IsKnown reports whether s is one of the BusinessSourceOfFunds constants,
// matched exactly.
func (s BusinessSourceOfFunds) IsKnown() bool {
	switch s {
	case BusinessSourceOfFundsBusinessLoans, BusinessSourceOfFundsGrants,
		BusinessSourceOfFundsInterCompanyFunds, BusinessSourceOfFundsInvestmentProceeds,
		BusinessSourceOfFundsLegalSettlement, BusinessSourceOfFundsOwnersCapital,
		BusinessSourceOfFundsPensionRetirement, BusinessSourceOfFundsSaleOfAssets,
		BusinessSourceOfFundsSalesOfGoodsAndServices, BusinessSourceOfFundsThirdPartyFunds,
		BusinessSourceOfFundsTreasuryReserves:
		return true
	}
	return false
}
