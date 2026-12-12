package externalaccounts_test

import (
	"github.com/massigerardi/bridgexyz-sdk/externalaccounts"
	"github.com/massigerardi/bridgexyz-sdk/shared"
)

// createCase is one params type's offline create: valid params, the fixture
// the fake server answers with, the exact body and the fixture's values.
type createCase struct {
	newParams   func() externalaccounts.CreateParams
	fixture     string
	body        string
	id          string
	accountType externalaccounts.AccountType
	currency    shared.Currency
}

// usParams returns valid US params with documentation-style values.
func usParams() *externalaccounts.USParams {
	return &externalaccounts.USParams{
		AccountOwnerName: "John Doe",
		BankName:         "Wells Fargo",
		Address:          &shared.Address{StreetLine1: "1 Test Street", City: "San Francisco", State: "CA", PostalCode: "94105", Country: "USA"},
		Account:          externalaccounts.USAccountInput{AccountNumber: "1234567890", RoutingNumber: "121000248", CheckingOrSavings: externalaccounts.CheckingOrSavingsChecking},
	}
}

// ibanParams returns valid IBAN params owned by an individual.
func ibanParams() *externalaccounts.IBANParams {
	return &externalaccounts.IBANParams{
		AccountOwnerName: "Ada Lovelace",
		OwnerDetails:     externalaccounts.OwnerDetails{AccountOwnerType: externalaccounts.OwnerTypeIndividual, FirstName: "Ada", LastName: "Lovelace"},
		IBAN:             externalaccounts.IBANInput{AccountNumber: "DE89370400440532013000", BIC: "DEUTDEFF", Country: "DEU"},
	}
}

// swiftParams returns valid SWIFT params owned by a business, with
// beneficiary details.
func swiftParams() *externalaccounts.SWIFTParams {
	return &externalaccounts.SWIFTParams{
		AccountOwnerName:   "Example Business",
		OwnerDetails:       externalaccounts.OwnerDetails{AccountOwnerType: externalaccounts.OwnerTypeBusiness, BusinessName: "Example Business"},
		Account:            externalaccounts.SWIFTAccountInput{AccountNumber: "12345678", BIC: "DEUTDEFF", Country: "DEU"},
		BeneficiaryDetails: &externalaccounts.SWIFTBeneficiaryInput{LegalIdentifier: "DE123456789"},
	}
}

// clabeParams returns valid CLABE params.
func clabeParams() *externalaccounts.CLABEParams {
	return &externalaccounts.CLABEParams{
		AccountOwnerName: "Juan Perez",
		CLABE:            externalaccounts.CLABEInput{AccountNumber: "032180000118359719"},
	}
}

// pixKeyParams returns valid Pix key params with a document number.
func pixKeyParams() *externalaccounts.PixKeyParams {
	return &externalaccounts.PixKeyParams{
		AccountOwnerName: "Maria Santos",
		PixKey:           externalaccounts.PixKeyInput{PixKey: "maria@example.com", DocumentNumber: "12345678900"},
	}
}

// pixBRCodeParams returns valid Pix BR code params with the spec example's
// BR code.
func pixBRCodeParams() *externalaccounts.PixBRCodeParams {
	return &externalaccounts.PixBRCodeParams{
		AccountOwnerName: "Maria Santos",
		BankName:         "Banco do Brasil",
		BRCode:           externalaccounts.BRCodeInput{BRCode: brCode},
	}
}

// gbParams returns valid GB params.
func gbParams() *externalaccounts.GBParams {
	return &externalaccounts.GBParams{
		AccountOwnerName: "Jane Smith",
		Account:          externalaccounts.GBAccountInput{AccountNumber: "12345678", SortCode: "040004"},
	}
}

// breBParams returns valid Bre-B params.
func breBParams() *externalaccounts.BreBParams {
	return &externalaccounts.BreBParams{
		AccountOwnerName: "Juan Garcia",
		Account:          externalaccounts.BreBAccountInput{BreBKey: "@sdktest"},
	}
}

// coBankTransferParams returns valid CO bank transfer params owned by an
// individual.
func coBankTransferParams() *externalaccounts.COBankTransferParams {
	return &externalaccounts.COBankTransferParams{
		AccountOwnerName: "Maria Lopez",
		OwnerDetails:     externalaccounts.OwnerDetails{AccountOwnerType: externalaccounts.OwnerTypeIndividual, FirstName: "Maria", LastName: "Lopez"},
		Account: externalaccounts.COBankTransferAccountInput{
			AccountNumber:  "12345678901234",
			BankCode:       "1007",
			AccountType:    externalaccounts.COAccountTypeSavings,
			DocumentType:   shared.CoBankTransferDocumentTypeCC,
			DocumentNumber: "1234567890",
			PhoneNumber:    "+573001234567",
		},
	}
}

// brCode is the BR code of the spec example CreateBrCodeExternalAccountRequest.
const brCode = "00020126580014br.gov.bcb.pix0136a629532e-7693-4846-852d-1bbff6b2f8cd520400005303986540510.005802BR5913Fulano de Tal6008BRASILIA62070503***63041D3D"

// createCases holds the offline create of each params type, by name.
var createCases = map[string]createCase{
	"us": {
		newParams: func() externalaccounts.CreateParams { return usParams() },
		fixture:   "spec/externalaccounts/create_us.json",
		body: `{"account_type":"us","currency":"usd","account_owner_name":"John Doe","bank_name":"Wells Fargo",` +
			`"address":{"street_line_1":"1 Test Street","city":"San Francisco","state":"CA","postal_code":"94105","country":"USA"},` +
			`"account":{"account_number":"1234567890","routing_number":"121000248","checking_or_savings":"checking"}}`,
		id: "ea_123", accountType: externalaccounts.AccountTypeUS, currency: shared.CurrencyUSD,
	},
	"iban": {
		newParams: func() externalaccounts.CreateParams { return ibanParams() },
		fixture:   "sandbox/externalaccounts/create_iban.json",
		body: `{"account_type":"iban","currency":"eur","account_owner_name":"Ada Lovelace","account_owner_type":"individual",` +
			`"first_name":"Ada","last_name":"Lovelace","iban":{"account_number":"DE89370400440532013000","bic":"DEUTDEFF","country":"DEU"}}`,
		id: "bridge_id_X8", accountType: externalaccounts.AccountTypeIBAN, currency: shared.CurrencyEUR,
	},
	"swift": {
		newParams: func() externalaccounts.CreateParams { return swiftParams() },
		fixture:   "spec/externalaccounts/create_swift.json",
		body: `{"account_type":"swift","currency":"usd","account_owner_name":"Example Business","account_owner_type":"business",` +
			`"business_name":"Example Business","account":{"account_number":"12345678","bic":"DEUTDEFF","country":"DEU"},` +
			`"beneficiary_details":{"legal_identifier":"DE123456789"}}`,
		id: "ea_X1", accountType: externalaccounts.AccountTypeSWIFT, currency: shared.CurrencyUSD,
	},
	"clabe": {
		newParams: func() externalaccounts.CreateParams { return clabeParams() },
		fixture:   "sandbox/externalaccounts/create_clabe.json",
		body:      `{"account_type":"clabe","currency":"mxn","account_owner_name":"Juan Perez","clabe":{"account_number":"032180000118359719"}}`,
		id:        "bridge_id_X7", accountType: externalaccounts.AccountTypeCLABE, currency: shared.CurrencyMXN,
	},
	"pix key": {
		newParams: func() externalaccounts.CreateParams { return pixKeyParams() },
		fixture:   "sandbox/externalaccounts/create_pix_key.json",
		body:      `{"account_type":"pix","currency":"brl","account_owner_name":"Maria Santos","pix_key":{"pix_key":"maria@example.com","document_number":"12345678900"}}`,
		id:        "bridge_id_X7", accountType: externalaccounts.AccountTypePix, currency: shared.CurrencyBRL,
	},
	"pix br code": {
		newParams: func() externalaccounts.CreateParams { return pixBRCodeParams() },
		fixture:   "spec/externalaccounts/create_br_code.json",
		body:      `{"account_type":"pix","currency":"brl","account_owner_name":"Maria Santos","bank_name":"Banco do Brasil","br_code":{"br_code":"` + brCode + `"}}`,
		id:        "ea_456", accountType: externalaccounts.AccountTypePix, currency: shared.CurrencyBRL,
	},
	"gb": {
		newParams: func() externalaccounts.CreateParams { return gbParams() },
		fixture:   "sandbox/externalaccounts/create_gb.json",
		body:      `{"account_type":"gb","currency":"gbp","account_owner_name":"Jane Smith","account":{"account_number":"12345678","sort_code":"040004"}}`,
		id:        "bridge_id_X8", accountType: externalaccounts.AccountTypeGB, currency: shared.CurrencyGBP,
	},
	"bre b": {
		newParams: func() externalaccounts.CreateParams { return breBParams() },
		fixture:   "sandbox/externalaccounts/create_bre_b.json",
		body:      `{"account_type":"bre_b","currency":"cop","account_owner_name":"Juan Garcia","account":{"bre_b_key":"@sdktest"}}`,
		id:        "bridge_id_X3", accountType: externalaccounts.AccountTypeBreB, currency: shared.CurrencyCOP,
	},
	"co bank transfer": {
		newParams: func() externalaccounts.CreateParams { return coBankTransferParams() },
		fixture:   "spec/externalaccounts/create_co_bank_transfer.json",
		body: `{"account_type":"co_bank_transfer","currency":"cop","account_owner_name":"Maria Lopez","account_owner_type":"individual",` +
			`"first_name":"Maria","last_name":"Lopez","account":{"account_number":"12345678901234","bank_code":"1007",` +
			`"account_type":"savings","document_type":"cc","document_number":"1234567890","phone_number":"+573001234567"}}`,
		id: "ea_012", accountType: externalaccounts.AccountTypeCOBankTransfer, currency: shared.CurrencyCOP,
	},
}
