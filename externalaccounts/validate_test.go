package externalaccounts_test

import (
	"maps"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/massigerardi/bridgexyz-sdk/externalaccounts"
	"github.com/massigerardi/bridgexyz-sdk/internal/fakeserver"
)

// validateCase changes valid params with mutate and expects Validate to
// refuse field, or to pass when field is empty.
type validateCase[P externalaccounts.CreateParams] struct {
	name   string
	mutate func(P)
	field  string
}

// runValidateCases runs each case on fresh params from newParams.
func runValidateCases[P externalaccounts.CreateParams](t *testing.T, newParams func() P, cases []validateCase[P]) {
	t.Helper()
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			params := newParams()
			testCase.mutate(params)
			assertValidateField(t, params.Validate(), testCase.field)
		})
	}
}

// assertValidateField fails unless err is nil for an empty field, or a
// *shared.ValidationError for field otherwise.
func assertValidateField(t *testing.T, err error, field string) {
	t.Helper()
	if field == "" {
		if err != nil {
			t.Errorf("Validate() = %v, want nil", err)
		}
		return
	}
	assertValidation(t, err, field)
}

// setField sets the exported field name of the struct params points to.
func setField(params externalaccounts.CreateParams, name string, value any) {
	reflect.ValueOf(params).Elem().FieldByName(name).Set(reflect.ValueOf(value))
}

func TestValidateOwnerRules(t *testing.T) {
	individual := externalaccounts.OwnerTypeIndividual
	business := externalaccounts.OwnerTypeBusiness
	for _, name := range slices.Sorted(maps.Keys(createCases)) {
		ownerTypeField := ""
		if name == "iban" || name == "swift" {
			ownerTypeField = "account_owner_type"
		}
		cases := []struct {
			name      string
			ownerName string
			owner     externalaccounts.OwnerDetails
			field     string
		}{
			{"blank owner name", " ", externalaccounts.OwnerDetails{AccountOwnerType: business, BusinessName: "B"}, "account_owner_name"},
			{"no owner type", "Owner", externalaccounts.OwnerDetails{}, ownerTypeField},
			{"individual without first name", "Owner", externalaccounts.OwnerDetails{AccountOwnerType: individual, LastName: "L"}, "first_name"},
			{"individual without last name", "Owner", externalaccounts.OwnerDetails{AccountOwnerType: individual, FirstName: "F"}, "last_name"},
			{"individual", "Owner", externalaccounts.OwnerDetails{AccountOwnerType: individual, FirstName: "F", LastName: "L"}, ""},
			{"business without name", "Owner", externalaccounts.OwnerDetails{AccountOwnerType: business, FirstName: "F"}, "business_name"},
			{"business", "Owner", externalaccounts.OwnerDetails{AccountOwnerType: business, BusinessName: "B"}, ""},
			{"unknown owner type", "Owner", externalaccounts.OwnerDetails{AccountOwnerType: "trust"}, ""},
		}
		for _, testCase := range cases {
			t.Run(name+"/"+testCase.name, func(t *testing.T) {
				params := createCases[name].newParams()
				setField(params, "AccountOwnerName", testCase.ownerName)
				setField(params, "OwnerDetails", testCase.owner)
				assertValidateField(t, params.Validate(), testCase.field)
			})
		}
	}
}

func TestValidateUS(t *testing.T) {
	runValidateCases(t, usParams, []validateCase[*externalaccounts.USParams]{
		{"valid", func(*externalaccounts.USParams) {}, ""},
		{"no address", func(p *externalaccounts.USParams) { p.Address = nil }, "address"},
		{"blank street", func(p *externalaccounts.USParams) { p.Address.StreetLine1 = " " }, "address.street_line_1"},
		{"blank city", func(p *externalaccounts.USParams) { p.Address.City = "" }, "address.city"},
		{"alpha-2 country", func(p *externalaccounts.USParams) { p.Address.Country = "US" }, "address.country"},
		{"blank account number", func(p *externalaccounts.USParams) { p.Account.AccountNumber = "" }, "account.account_number"},
		{"routing 8", func(p *externalaccounts.USParams) { p.Account.RoutingNumber = "12100024" }, "account.routing_number"},
		{"routing 10", func(p *externalaccounts.USParams) { p.Account.RoutingNumber = "1210002480" }, "account.routing_number"},
		{"address before account", func(p *externalaccounts.USParams) { p.Address = nil; p.Account = externalaccounts.USAccountInput{} }, "address"},
	})
}

func TestValidateIBAN(t *testing.T) {
	runValidateCases(t, ibanParams, []validateCase[*externalaccounts.IBANParams]{
		{"valid", func(*externalaccounts.IBANParams) {}, ""},
		{"no bic", func(p *externalaccounts.IBANParams) { p.IBAN.BIC = "" }, ""},
		{"11-character bic", func(p *externalaccounts.IBANParams) { p.IBAN.BIC = "DEUTDEFF500" }, ""},
		{"blank account number", func(p *externalaccounts.IBANParams) { p.IBAN.AccountNumber = "" }, "iban.account_number"},
		{"alpha-2 country", func(p *externalaccounts.IBANParams) { p.IBAN.Country = "DE" }, "iban.country"},
		{"malformed bic", func(p *externalaccounts.IBANParams) { p.IBAN.BIC = "DEUT-DEFF" }, "iban.bic"},
		{"9-character bic", func(p *externalaccounts.IBANParams) { p.IBAN.BIC = "DEUTDEFF5" }, "iban.bic"},
	})
}

func TestValidateSWIFT(t *testing.T) {
	runValidateCases(t, swiftParams, []validateCase[*externalaccounts.SWIFTParams]{
		{"valid", func(*externalaccounts.SWIFTParams) {}, ""},
		{"no beneficiary details", func(p *externalaccounts.SWIFTParams) { p.BeneficiaryDetails = nil }, ""},
		{"no legal identifier", func(p *externalaccounts.SWIFTParams) { p.BeneficiaryDetails.LegalIdentifier = "" }, ""},
		{"legal identifier 4", func(p *externalaccounts.SWIFTParams) { p.BeneficiaryDetails.LegalIdentifier = "ABCD" }, ""},
		{"legal identifier 35", func(p *externalaccounts.SWIFTParams) { p.BeneficiaryDetails.LegalIdentifier = strings.Repeat("A", 35) }, ""},
		{"blank account number", func(p *externalaccounts.SWIFTParams) { p.Account.AccountNumber = "" }, "account.account_number"},
		{"no bic", func(p *externalaccounts.SWIFTParams) { p.Account.BIC = "" }, "account.bic"},
		{"malformed bic", func(p *externalaccounts.SWIFTParams) { p.Account.BIC = "1EUTDEFF" }, "account.bic"},
		{"alpha-2 country", func(p *externalaccounts.SWIFTParams) { p.Account.Country = "DE" }, "account.country"},
		{"legal identifier 3", func(p *externalaccounts.SWIFTParams) { p.BeneficiaryDetails.LegalIdentifier = "ABC" }, "beneficiary_details.legal_identifier"},
		{"legal identifier 36", func(p *externalaccounts.SWIFTParams) { p.BeneficiaryDetails.LegalIdentifier = strings.Repeat("A", 36) }, "beneficiary_details.legal_identifier"},
	})
}

func TestValidateCLABE(t *testing.T) {
	runValidateCases(t, clabeParams, []validateCase[*externalaccounts.CLABEParams]{
		{"18 characters", func(*externalaccounts.CLABEParams) {}, ""},
		{"17 characters", func(p *externalaccounts.CLABEParams) { p.CLABE.AccountNumber = "03218000011835971" }, "clabe.account_number"},
		{"19 characters", func(p *externalaccounts.CLABEParams) { p.CLABE.AccountNumber = "0321800001183597190" }, "clabe.account_number"},
		{"blank", func(p *externalaccounts.CLABEParams) { p.CLABE.AccountNumber = "" }, "clabe.account_number"},
	})
}

func TestValidatePixKey(t *testing.T) {
	runValidateCases(t, pixKeyParams, []validateCase[*externalaccounts.PixKeyParams]{
		{"digit document number", func(*externalaccounts.PixKeyParams) {}, ""},
		{"no document number", func(p *externalaccounts.PixKeyParams) { p.PixKey.DocumentNumber = "" }, ""},
		{"blank pix key", func(p *externalaccounts.PixKeyParams) { p.PixKey.PixKey = " " }, "pix_key.pix_key"},
		{"punctuated document number", func(p *externalaccounts.PixKeyParams) { p.PixKey.DocumentNumber = "123.456" }, "pix_key.document_number"},
	})
}

func TestValidatePixBRCode(t *testing.T) {
	runValidateCases(t, pixBRCodeParams, []validateCase[*externalaccounts.PixBRCodeParams]{
		{"no document number", func(*externalaccounts.PixBRCodeParams) {}, ""},
		{"digit document number", func(p *externalaccounts.PixBRCodeParams) { p.BRCode.DocumentNumber = "12345678900" }, ""},
		{"blank br code", func(p *externalaccounts.PixBRCodeParams) { p.BRCode.BRCode = "" }, "br_code.br_code"},
		{"punctuated document number", func(p *externalaccounts.PixBRCodeParams) { p.BRCode.DocumentNumber = "123.456" }, "br_code.document_number"},
	})
}

func TestValidateGB(t *testing.T) {
	runValidateCases(t, gbParams, []validateCase[*externalaccounts.GBParams]{
		{"8 and 6 characters", func(*externalaccounts.GBParams) {}, ""},
		{"account number 7", func(p *externalaccounts.GBParams) { p.Account.AccountNumber = "1234567" }, "account.account_number"},
		{"account number 9", func(p *externalaccounts.GBParams) { p.Account.AccountNumber = "123456789" }, "account.account_number"},
		{"sort code 5", func(p *externalaccounts.GBParams) { p.Account.SortCode = "04000" }, "account.sort_code"},
		{"sort code 7", func(p *externalaccounts.GBParams) { p.Account.SortCode = "0400045" }, "account.sort_code"},
	})
}

func TestValidateBreB(t *testing.T) {
	runValidateCases(t, breBParams, []validateCase[*externalaccounts.BreBParams]{
		{"valid", func(*externalaccounts.BreBParams) {}, ""},
		{"blank key", func(p *externalaccounts.BreBParams) { p.Account.BreBKey = "" }, "account.bre_b_key"},
	})
}

func TestValidateCOBankTransfer(t *testing.T) {
	runValidateCases(t, coBankTransferParams, []validateCase[*externalaccounts.COBankTransferParams]{
		{"valid", func(*externalaccounts.COBankTransferParams) {}, ""},
		{"unknown bank code", func(p *externalaccounts.COBankTransferParams) { p.Account.BankCode = "9999" }, ""},
		{"no account number", func(p *externalaccounts.COBankTransferParams) { p.Account.AccountNumber = "" }, "account.account_number"},
		{"no bank code", func(p *externalaccounts.COBankTransferParams) { p.Account.BankCode = "" }, "account.bank_code"},
		{"no account type", func(p *externalaccounts.COBankTransferParams) { p.Account.AccountType = "" }, "account.account_type"},
		{"no document type", func(p *externalaccounts.COBankTransferParams) { p.Account.DocumentType = "" }, "account.document_type"},
		{"no document number", func(p *externalaccounts.COBankTransferParams) { p.Account.DocumentNumber = "" }, "account.document_number"},
		{"no phone number", func(p *externalaccounts.COBankTransferParams) { p.Account.PhoneNumber = "" }, "account.phone_number"},
		{"empty account", func(p *externalaccounts.COBankTransferParams) {
			p.Account = externalaccounts.COBankTransferAccountInput{}
		}, "account.account_number"},
	})
}

func TestValidateStableFirstField(t *testing.T) {
	params := ibanParams()
	params.AccountOwnerName = ""
	params.IBAN.Country = ""
	for range 3 {
		assertValidation(t, params.Validate(), "account_owner_name")
	}
}

func TestCreateRefusesBeforeIO(t *testing.T) {
	cases := []struct {
		name       string
		customerID string
		params     externalaccounts.CreateParams
		field      string
	}{
		{"untyped nil params", "cus_1", nil, "params"},
		{"typed nil us", "cus_1", (*externalaccounts.USParams)(nil), "params"},
		{"typed nil iban", "cus_1", (*externalaccounts.IBANParams)(nil), "params"},
		{"typed nil swift", "cus_1", (*externalaccounts.SWIFTParams)(nil), "params"},
		{"typed nil clabe", "cus_1", (*externalaccounts.CLABEParams)(nil), "params"},
		{"typed nil pix key", "cus_1", (*externalaccounts.PixKeyParams)(nil), "params"},
		{"typed nil pix br code", "cus_1", (*externalaccounts.PixBRCodeParams)(nil), "params"},
		{"typed nil gb", "cus_1", (*externalaccounts.GBParams)(nil), "params"},
		{"typed nil bre b", "cus_1", (*externalaccounts.BreBParams)(nil), "params"},
		{"typed nil co bank transfer", "cus_1", (*externalaccounts.COBankTransferParams)(nil), "params"},
		{"blank customer id", " ", ibanParams(), "customer_id"},
		{"customer id with slash", "a/b", ibanParams(), "customer_id"},
		{"customer id before params", "", nil, "customer_id"},
		{"invalid params", "cus_1", &externalaccounts.GBParams{}, "account_owner_name"},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			service, server := newService(t, map[string]fakeserver.Route{})

			account, err := service.Create(t.Context(), testCase.customerID, testCase.params, keyCreate)
			if account != nil {
				t.Errorf("account = %v, want nil", account)
			}
			assertValidation(t, err, testCase.field)
			assertNoRequests(t, server)
		})
	}
}
