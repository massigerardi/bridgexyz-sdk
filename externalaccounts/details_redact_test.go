package externalaccounts_test

import (
	"testing"

	"github.com/massigerardi/bridgexyz-sdk/externalaccounts"
	"github.com/massigerardi/bridgexyz-sdk/shared"
)

func TestRedactAccountWithDetails(t *testing.T) {
	account := externalaccounts.ExternalAccount{
		ID:                 "ea_redact",
		CustomerID:         "cus_redact",
		AccountType:        externalaccounts.AccountTypeIBAN,
		Currency:           shared.CurrencyEUR,
		Active:             true,
		Last4:              "3391",
		IBAN:               &externalaccounts.IBANAccount{Last4: "3391", BIC: "BIC-SENTINEL", Country: "DEU"},
		US:                 &externalaccounts.USAccount{Last4: "1111", RoutingNumber: "ROUTING-SENTINEL"},
		GB:                 &externalaccounts.GBAccount{Last4: "6945", SortCode: "SORT-SENTINEL"},
		PixKey:             &externalaccounts.PixKeyAccount{AccountPreview: "PREVIEW-SENTINEL"},
		COBankTransfer:     &externalaccounts.COBankTransferAccount{Last4: "1234", RoutingNumber: "CO-ROUTING-SENTINEL"},
		BeneficiaryDetails: &externalaccounts.SWIFTBeneficiary{LegalEntityIdentifier: "LEI-SENTINEL"},
	}
	sentinels := []string{"BIC-SENTINEL", "ROUTING-SENTINEL", "SORT-SENTINEL", "PREVIEW-SENTINEL", "CO-ROUTING-SENTINEL", "LEI-SENTINEL"}
	nested := struct {
		A externalaccounts.ExternalAccount
	}{A: account}
	assertRedacted(t, account, &account, externalaccounts.ExternalAccount{}, nested, sentinels...)
	want := "externalaccounts.ExternalAccount{ID: ea_redact, CustomerID: cus_redact, AccountType: iban, Currency: eur, " +
		"Active: true, DeactivationReason: , Last4: 3391}"
	assertText(t, account.String(), account.GoString(), want)

	assertConstantRedaction(t, "USAccount", externalaccounts.USAccount{Last4: "1111", RoutingNumber: "ROUTING-SENTINEL"}, "ROUTING-SENTINEL")
	assertConstantRedaction(t, "IBANAccount", externalaccounts.IBANAccount{Last4: "3391", BIC: "BIC-SENTINEL"}, "BIC-SENTINEL")
	assertConstantRedaction(t, "SWIFTAccount",
		externalaccounts.SWIFTAccount{Last4: "5678", BIC: "BIC-SENTINEL", LocalBankCode: "LOCAL-SENTINEL"}, "BIC-SENTINEL", "LOCAL-SENTINEL")
	assertConstantRedaction(t, "SWIFTBeneficiary",
		externalaccounts.SWIFTBeneficiary{LegalIdentifierLast4: "ID4-SENTINEL", LegalEntityIdentifier: "LEI-SENTINEL"}, "ID4-SENTINEL", "LEI-SENTINEL")
	assertConstantRedaction(t, "CLABEAccount", externalaccounts.CLABEAccount{Last4: "L4-SENTINEL"}, "L4-SENTINEL")
	assertConstantRedaction(t, "PixKeyAccount",
		externalaccounts.PixKeyAccount{AccountPreview: "PREVIEW-SENTINEL", DocumentNumberLast4: "DOC4-SENTINEL"}, "PREVIEW-SENTINEL", "DOC4-SENTINEL")
	assertConstantRedaction(t, "BRCodeAccount",
		externalaccounts.BRCodeAccount{AccountPreview: "PREVIEW-SENTINEL", DocumentNumberLast4: "DOC4-SENTINEL"}, "PREVIEW-SENTINEL", "DOC4-SENTINEL")
	assertConstantRedaction(t, "GBAccount", externalaccounts.GBAccount{Last4: "6945", SortCode: "SORT-SENTINEL"}, "SORT-SENTINEL")
	assertConstantRedaction(t, "BreBAccount", externalaccounts.BreBAccount{Last4: "L4-SENTINEL"}, "L4-SENTINEL")
	assertConstantRedaction(t, "COBankTransferAccount",
		externalaccounts.COBankTransferAccount{Last4: "1234", RoutingNumber: "CO-ROUTING-SENTINEL"}, "CO-ROUTING-SENTINEL")
}
