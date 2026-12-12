package externalaccounts_test

import (
	"testing"

	"github.com/massigerardi/bridgexyz-sdk/externalaccounts"
)

// Nested inputs filled with sentinels, shared by TestRedactParams and
// TestRedactInputs.
var (
	sentinelUSAccount = externalaccounts.USAccountInput{
		AccountNumber: "ACCOUNT-SENTINEL", RoutingNumber: "ROUTING-SENTINEL", CheckingOrSavings: "KIND-SENTINEL",
	}
	sentinelIBAN  = externalaccounts.IBANInput{AccountNumber: "IBAN-SENTINEL", BIC: "BIC-SENTINEL", Country: "IBAN-COUNTRY-SENTINEL"}
	sentinelSWIFT = externalaccounts.SWIFTAccountInput{
		AccountNumber: "ACCOUNT-SENTINEL", BIC: "BIC-SENTINEL", Country: "SWIFT-COUNTRY-SENTINEL",
		LocalBankCorrespondentAccountNumber: "CORRESPONDENT-SENTINEL", LocalBankCode: "BANK-CODE-SENTINEL", CheckingOrSavings: "KIND-SENTINEL",
	}
	sentinelBeneficiary = externalaccounts.SWIFTBeneficiaryInput{LegalIdentifier: "LEGAL-ID-SENTINEL", LegalEntityIdentifier: "LEI-SENTINEL"}
	sentinelCLABE       = externalaccounts.CLABEInput{AccountNumber: "CLABE-SENTINEL"}
	sentinelPixKey      = externalaccounts.PixKeyInput{PixKey: "PIX-KEY-SENTINEL", DocumentNumber: "DOCUMENT-SENTINEL"}
	sentinelBRCode      = externalaccounts.BRCodeInput{BRCode: "BR-CODE-SENTINEL", DocumentNumber: "DOCUMENT-SENTINEL"}
	sentinelGB          = externalaccounts.GBAccountInput{AccountNumber: "ACCOUNT-SENTINEL", SortCode: "SORT-CODE-SENTINEL"}
	sentinelBreB        = externalaccounts.BreBAccountInput{BreBKey: "BRE-B-KEY-SENTINEL"}
	sentinelCOAccount   = externalaccounts.COBankTransferAccountInput{
		AccountNumber: "ACCOUNT-SENTINEL", BankCode: "BANK-CODE-SENTINEL", AccountType: "KIND-SENTINEL",
		DocumentType: "DOCUMENT-TYPE-SENTINEL", DocumentNumber: "DOCUMENT-SENTINEL", PhoneNumber: "PHONE-SENTINEL",
	}
)

func TestRedactParams(t *testing.T) {
	assertConstantRedaction(t, "USParams", externalaccounts.USParams{
		AccountOwnerName: "OWNER-NAME-SENTINEL", BankName: "BANK-SENTINEL", Address: sentinelAddress, OwnerDetails: sentinelOwner,
		Account: sentinelUSAccount,
	}, withOwner("ACCOUNT-SENTINEL", "ROUTING-SENTINEL", "KIND-SENTINEL")...)
	assertConstantRedaction(t, "IBANParams", externalaccounts.IBANParams{
		AccountOwnerName: "OWNER-NAME-SENTINEL", BankName: "BANK-SENTINEL", Address: sentinelAddress, OwnerDetails: sentinelOwner,
		IBAN: sentinelIBAN,
	}, withOwner("IBAN-SENTINEL", "BIC-SENTINEL", "IBAN-COUNTRY-SENTINEL")...)
	assertConstantRedaction(t, "SWIFTParams", externalaccounts.SWIFTParams{
		AccountOwnerName: "OWNER-NAME-SENTINEL", BankName: "BANK-SENTINEL", Address: sentinelAddress, OwnerDetails: sentinelOwner,
		Account: sentinelSWIFT, BeneficiaryDetails: &sentinelBeneficiary,
	}, withOwner("ACCOUNT-SENTINEL", "BIC-SENTINEL", "SWIFT-COUNTRY-SENTINEL", "CORRESPONDENT-SENTINEL",
		"BANK-CODE-SENTINEL", "KIND-SENTINEL", "LEGAL-ID-SENTINEL", "LEI-SENTINEL")...)
	assertConstantRedaction(t, "CLABEParams", externalaccounts.CLABEParams{
		AccountOwnerName: "OWNER-NAME-SENTINEL", BankName: "BANK-SENTINEL", Address: sentinelAddress, OwnerDetails: sentinelOwner,
		CLABE: sentinelCLABE,
	}, withOwner("CLABE-SENTINEL")...)
	assertConstantRedaction(t, "PixKeyParams", externalaccounts.PixKeyParams{
		AccountOwnerName: "OWNER-NAME-SENTINEL", BankName: "BANK-SENTINEL", Address: sentinelAddress, OwnerDetails: sentinelOwner,
		PixKey: sentinelPixKey,
	}, withOwner("PIX-KEY-SENTINEL", "DOCUMENT-SENTINEL")...)
	assertConstantRedaction(t, "PixBRCodeParams", externalaccounts.PixBRCodeParams{
		AccountOwnerName: "OWNER-NAME-SENTINEL", BankName: "BANK-SENTINEL", Address: sentinelAddress, OwnerDetails: sentinelOwner,
		BRCode: sentinelBRCode,
	}, withOwner("BR-CODE-SENTINEL", "DOCUMENT-SENTINEL")...)
	assertConstantRedaction(t, "GBParams", externalaccounts.GBParams{
		AccountOwnerName: "OWNER-NAME-SENTINEL", BankName: "BANK-SENTINEL", Address: sentinelAddress, OwnerDetails: sentinelOwner,
		Account: sentinelGB,
	}, withOwner("ACCOUNT-SENTINEL", "SORT-CODE-SENTINEL")...)
	assertConstantRedaction(t, "BreBParams", externalaccounts.BreBParams{
		AccountOwnerName: "OWNER-NAME-SENTINEL", BankName: "BANK-SENTINEL", Address: sentinelAddress, OwnerDetails: sentinelOwner,
		Account: sentinelBreB,
	}, withOwner("BRE-B-KEY-SENTINEL")...)
	assertConstantRedaction(t, "COBankTransferParams", externalaccounts.COBankTransferParams{
		AccountOwnerName: "OWNER-NAME-SENTINEL", BankName: "BANK-SENTINEL", Address: sentinelAddress, OwnerDetails: sentinelOwner,
		Account: sentinelCOAccount,
	}, withOwner("ACCOUNT-SENTINEL", "BANK-CODE-SENTINEL", "KIND-SENTINEL", "DOCUMENT-TYPE-SENTINEL", "DOCUMENT-SENTINEL", "PHONE-SENTINEL")...)
}

func TestRedactInputs(t *testing.T) {
	assertConstantRedaction(t, "USAccountInput", sentinelUSAccount, "ACCOUNT-SENTINEL", "ROUTING-SENTINEL", "KIND-SENTINEL")
	assertConstantRedaction(t, "IBANInput", sentinelIBAN, "IBAN-SENTINEL", "BIC-SENTINEL", "IBAN-COUNTRY-SENTINEL")
	assertConstantRedaction(t, "SWIFTAccountInput", sentinelSWIFT,
		"ACCOUNT-SENTINEL", "BIC-SENTINEL", "SWIFT-COUNTRY-SENTINEL", "CORRESPONDENT-SENTINEL", "BANK-CODE-SENTINEL", "KIND-SENTINEL")
	assertConstantRedaction(t, "SWIFTBeneficiaryInput", sentinelBeneficiary, "LEGAL-ID-SENTINEL", "LEI-SENTINEL")
	assertConstantRedaction(t, "CLABEInput", sentinelCLABE, "CLABE-SENTINEL")
	assertConstantRedaction(t, "PixKeyInput", sentinelPixKey, "PIX-KEY-SENTINEL", "DOCUMENT-SENTINEL")
	assertConstantRedaction(t, "BRCodeInput", sentinelBRCode, "BR-CODE-SENTINEL", "DOCUMENT-SENTINEL")
	assertConstantRedaction(t, "GBAccountInput", sentinelGB, "ACCOUNT-SENTINEL", "SORT-CODE-SENTINEL")
	assertConstantRedaction(t, "BreBAccountInput", sentinelBreB, "BRE-B-KEY-SENTINEL")
	assertConstantRedaction(t, "COBankTransferAccountInput", sentinelCOAccount,
		"ACCOUNT-SENTINEL", "BANK-CODE-SENTINEL", "KIND-SENTINEL", "DOCUMENT-TYPE-SENTINEL", "DOCUMENT-SENTINEL", "PHONE-SENTINEL")
}

func TestRedactOwnerDetails(t *testing.T) {
	assertConstantRedaction(t, "OwnerDetails", sentinelOwner, "OWNER-TYPE-SENTINEL", "FIRST-SENTINEL", "LAST-SENTINEL", "BUSINESS-SENTINEL")
}
