package customers

// AccountPurpose is the primary purpose of an individual customer's account.
// It is an open enum: values the SDK does not name are sent as given and
// report IsKnown false. Values come from the spec schema
// UpdateIndividualCustomerPayload.
type AccountPurpose string

// Account purposes the SDK names.
const (
	// AccountPurposeCharitableDonations is for charitable donations.
	AccountPurposeCharitableDonations AccountPurpose = "charitable_donations"
	// AccountPurposeEcommerceRetailPayments is for e-commerce retail
	// payments.
	AccountPurposeEcommerceRetailPayments AccountPurpose = "ecommerce_retail_payments"
	// AccountPurposeInvestmentPurposes is for investments.
	AccountPurposeInvestmentPurposes AccountPurpose = "investment_purposes"
	// AccountPurposeOperatingACompany is for operating a company.
	AccountPurposeOperatingACompany AccountPurpose = "operating_a_company"
	// AccountPurposeOther is another purpose, described in
	// CreateIndividualParams.AccountPurposeOther.
	AccountPurposeOther AccountPurpose = "other"
	// AccountPurposePaymentsToFriendsOrFamilyAbroad is for payments to
	// friends or family abroad.
	AccountPurposePaymentsToFriendsOrFamilyAbroad AccountPurpose = "payments_to_friends_or_family_abroad"
	// AccountPurposePersonalOrLivingExpenses is for personal or living
	// expenses.
	AccountPurposePersonalOrLivingExpenses AccountPurpose = "personal_or_living_expenses"
	// AccountPurposeProtectWealth is for protecting wealth.
	AccountPurposeProtectWealth AccountPurpose = "protect_wealth"
	// AccountPurposePurchaseGoodsAndServices is for purchasing goods and
	// services.
	AccountPurposePurchaseGoodsAndServices AccountPurpose = "purchase_goods_and_services"
	// AccountPurposeReceivePaymentForFreelancing is for receiving payment
	// for freelance work.
	AccountPurposeReceivePaymentForFreelancing AccountPurpose = "receive_payment_for_freelancing"
	// AccountPurposeReceiveSalary is for receiving a salary.
	AccountPurposeReceiveSalary AccountPurpose = "receive_salary"
)

// IsKnown reports whether a is one of the AccountPurpose constants, matched
// exactly.
func (a AccountPurpose) IsKnown() bool {
	switch a {
	case AccountPurposeCharitableDonations, AccountPurposeEcommerceRetailPayments,
		AccountPurposeInvestmentPurposes, AccountPurposeOperatingACompany, AccountPurposeOther,
		AccountPurposePaymentsToFriendsOrFamilyAbroad, AccountPurposePersonalOrLivingExpenses,
		AccountPurposeProtectWealth, AccountPurposePurchaseGoodsAndServices,
		AccountPurposeReceivePaymentForFreelancing, AccountPurposeReceiveSalary:
		return true
	}
	return false
}

// EmploymentStatus is an individual customer's current employment status. It
// is an open enum: values the SDK does not name are sent as given and report
// IsKnown false. Values come from the spec schema
// UpdateIndividualCustomerPayload.
type EmploymentStatus string

// Employment statuses the SDK names.
const (
	// EmploymentStatusEmployed means the customer is employed.
	EmploymentStatusEmployed EmploymentStatus = "employed"
	// EmploymentStatusHomemaker means the customer is a homemaker.
	EmploymentStatusHomemaker EmploymentStatus = "homemaker"
	// EmploymentStatusRetired means the customer is retired.
	EmploymentStatusRetired EmploymentStatus = "retired"
	// EmploymentStatusSelfEmployed means the customer is self-employed.
	EmploymentStatusSelfEmployed EmploymentStatus = "self_employed"
	// EmploymentStatusStudent means the customer is a student.
	EmploymentStatusStudent EmploymentStatus = "student"
	// EmploymentStatusUnemployed means the customer is unemployed.
	EmploymentStatusUnemployed EmploymentStatus = "unemployed"
)

// IsKnown reports whether s is one of the EmploymentStatus constants, matched
// exactly.
func (s EmploymentStatus) IsKnown() bool {
	switch s {
	case EmploymentStatusEmployed, EmploymentStatusHomemaker, EmploymentStatusRetired,
		EmploymentStatusSelfEmployed, EmploymentStatusStudent, EmploymentStatusUnemployed:
		return true
	}
	return false
}

// ExpectedMonthlyPayments is the range of an individual customer's expected
// monthly payments in USD. It is sent as a JSON string. It is an open enum:
// values the SDK does not name are sent as given and report IsKnown false.
// Values come from the spec schema UpdateIndividualCustomerPayload.
type ExpectedMonthlyPayments string

// Expected monthly payment ranges the SDK names.
const (
	// ExpectedMonthlyPayments0To4999 is 0 to 4,999 USD a month.
	ExpectedMonthlyPayments0To4999 ExpectedMonthlyPayments = "0_4999"
	// ExpectedMonthlyPayments5000To9999 is 5,000 to 9,999 USD a month.
	ExpectedMonthlyPayments5000To9999 ExpectedMonthlyPayments = "5000_9999"
	// ExpectedMonthlyPayments10000To49999 is 10,000 to 49,999 USD a month.
	ExpectedMonthlyPayments10000To49999 ExpectedMonthlyPayments = "10000_49999"
	// ExpectedMonthlyPayments50000Plus is 50,000 USD a month or more.
	ExpectedMonthlyPayments50000Plus ExpectedMonthlyPayments = "50000_plus"
)

// IsKnown reports whether p is one of the ExpectedMonthlyPayments constants,
// matched exactly.
func (p ExpectedMonthlyPayments) IsKnown() bool {
	switch p {
	case ExpectedMonthlyPayments0To4999, ExpectedMonthlyPayments5000To9999,
		ExpectedMonthlyPayments10000To49999, ExpectedMonthlyPayments50000Plus:
		return true
	}
	return false
}

// SourceOfFunds is an individual customer's source of funds. It is an open
// enum: values the SDK does not name are sent as given and report IsKnown
// false. Values come from the spec schema UpdateIndividualCustomerPayload.
type SourceOfFunds string

// Sources of funds the SDK names.
const (
	// SourceOfFundsCompanyFunds is company funds.
	SourceOfFundsCompanyFunds SourceOfFunds = "company_funds"
	// SourceOfFundsEcommerceReseller is e-commerce reselling.
	SourceOfFundsEcommerceReseller SourceOfFunds = "ecommerce_reseller"
	// SourceOfFundsGamblingProceeds is gambling proceeds.
	SourceOfFundsGamblingProceeds SourceOfFunds = "gambling_proceeds"
	// SourceOfFundsGifts is gifts.
	SourceOfFundsGifts SourceOfFunds = "gifts"
	// SourceOfFundsGovernmentBenefits is government benefits.
	SourceOfFundsGovernmentBenefits SourceOfFunds = "government_benefits"
	// SourceOfFundsInheritance is an inheritance.
	SourceOfFundsInheritance SourceOfFunds = "inheritance"
	// SourceOfFundsInvestmentsLoans is investments or loans.
	SourceOfFundsInvestmentsLoans SourceOfFunds = "investments_loans"
	// SourceOfFundsPensionRetirement is a pension or retirement funds.
	SourceOfFundsPensionRetirement SourceOfFunds = "pension_retirement"
	// SourceOfFundsSalary is a salary.
	SourceOfFundsSalary SourceOfFunds = "salary"
	// SourceOfFundsSaleOfAssetsRealEstate is the sale of assets or real
	// estate.
	SourceOfFundsSaleOfAssetsRealEstate SourceOfFunds = "sale_of_assets_real_estate"
	// SourceOfFundsSavings is savings.
	SourceOfFundsSavings SourceOfFunds = "savings"
	// SourceOfFundsSomeoneElsesFunds is someone else's funds.
	SourceOfFundsSomeoneElsesFunds SourceOfFunds = "someone_elses_funds"
)

// IsKnown reports whether s is one of the SourceOfFunds constants, matched
// exactly.
func (s SourceOfFunds) IsKnown() bool {
	switch s {
	case SourceOfFundsCompanyFunds, SourceOfFundsEcommerceReseller, SourceOfFundsGamblingProceeds,
		SourceOfFundsGifts, SourceOfFundsGovernmentBenefits, SourceOfFundsInheritance,
		SourceOfFundsInvestmentsLoans, SourceOfFundsPensionRetirement, SourceOfFundsSalary,
		SourceOfFundsSaleOfAssetsRealEstate, SourceOfFundsSavings, SourceOfFundsSomeoneElsesFunds:
		return true
	}
	return false
}
