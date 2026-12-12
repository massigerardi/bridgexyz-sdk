package externalaccounts_test

import (
	"testing"

	"github.com/massigerardi/bridgexyz-sdk/externalaccounts"
)

// assertIsKnown fails unless isKnown is true for every known value and false
// for "", a wrong-case value and "zzz".
func assertIsKnown[T ~string](t *testing.T, known []T, wrongCase T, isKnown func(T) bool) {
	t.Helper()
	for _, value := range known {
		if !isKnown(value) {
			t.Errorf("%T(%q).IsKnown() = false, want true", value, value)
		}
	}
	for _, value := range []T{"", wrongCase, "zzz"} {
		if isKnown(value) {
			t.Errorf("%T(%q).IsKnown() = true, want false", value, value)
		}
	}
}

func TestAccountTypeIsKnown(t *testing.T) {
	assertIsKnown(t, []externalaccounts.AccountType{
		externalaccounts.AccountTypeUS, externalaccounts.AccountTypeIBAN, externalaccounts.AccountTypeSWIFT,
		externalaccounts.AccountTypeCLABE, externalaccounts.AccountTypePix, externalaccounts.AccountTypeGB,
		externalaccounts.AccountTypeBreB, externalaccounts.AccountTypeCOBankTransfer,
	}, "IBAN", externalaccounts.AccountType.IsKnown)
}

func TestOwnerTypeIsKnown(t *testing.T) {
	assertIsKnown(t, []externalaccounts.OwnerType{
		externalaccounts.OwnerTypeIndividual, externalaccounts.OwnerTypeBusiness,
	}, "Business", externalaccounts.OwnerType.IsKnown)
}

func TestDeactivationReasonIsKnown(t *testing.T) {
	assertIsKnown(t, []externalaccounts.DeactivationReason{
		"plaid_item_error", "deactivated_due_to_bounceback", "deleted_by_developer", "requested_by_developer",
		"invalid_account_number", "invalid_bank_validation", "rejected_by_bank_provider",
	}, "DELETED_BY_DEVELOPER", externalaccounts.DeactivationReason.IsKnown)
}

func TestCheckingOrSavingsIsKnown(t *testing.T) {
	assertIsKnown(t, []externalaccounts.CheckingOrSavings{
		externalaccounts.CheckingOrSavingsChecking, externalaccounts.CheckingOrSavingsSavings,
	}, "Savings", externalaccounts.CheckingOrSavings.IsKnown)
}

func TestCOAccountTypeIsKnown(t *testing.T) {
	assertIsKnown(t, []externalaccounts.COAccountType{
		externalaccounts.COAccountTypeChecking, externalaccounts.COAccountTypeSavings, externalaccounts.COAccountTypeElectronicDeposit,
	}, "Electronic_Deposit", externalaccounts.COAccountType.IsKnown)
}

func TestColombianBankCodeIsKnown(t *testing.T) {
	codes := []externalaccounts.ColombianBankCode{
		"1001", "1002", "1006", "1007", "1009", "1012", "1013", "1019", "1023", "1032",
		"1040", "1047", "1051", "1052", "1053", "1059", "1060", "1061", "1062", "1063",
		"1065", "1066", "1067", "1069", "1070", "1071", "1097", "1121", "1283", "1286",
		"1289", "1292", "1303", "1370", "1507", "1551", "1558", "1637", "1801", "1802",
		"1803", "1804", "1805", "1808", "1809", "1811", "1812", "1814", "1815", "1816",
	}
	assertIsKnown(t, codes, " 1007", externalaccounts.ColombianBankCode.IsKnown)
	if externalaccounts.ColombianBankCode("9999").IsKnown() {
		t.Error(`ColombianBankCode("9999").IsKnown() = true, want false`)
	}
}
