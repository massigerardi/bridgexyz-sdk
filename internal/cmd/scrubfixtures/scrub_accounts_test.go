package main

import (
	"encoding/json"
	"regexp"
	"strings"
	"testing"
)

// accountCapture is an inline capture with the account shapes Bridge returns
// for external and virtual accounts: account enums, a fee percentage and
// alpha-3 countries next to account numbers, names and an address.
const accountCapture = `{"response":{"body":{
  "account_type":"iban","account_owner_type":"individual","account_owner_name":"Jane Doe",
  "bank_name":"Big Bank","developer_fee_percent":"0.5","deactivation_reason":"deleted_by_developer",
  "account":{"checking_or_savings":"checking"},
  "iban":{"account_number":"DE89370400440532013000","country":"DEU"},
  "clabe":{"account_number":"032180000118359719"},
  "address":{"street_line_1":"1 Main St","country":"DEU"},
  "name_match":{"match_level":"close_match"},
  "document_type":"cc"}}}`

// accountCaptureFreeText is an inline capture whose country values are not
// alpha-3 codes and whose account enum keys hold free text.
const accountCaptureFreeText = `{"response":{"body":{
  "account_type":"Jane Doe","match_level":"Close Match",
  "addresses":[{"country":"Germany"},{"country":"de"},{"country":"DE1"}]}}}`

// scrubPlaceholder matches the X<n> placeholder of a replaced string.
var scrubPlaceholder = regexp.MustCompile(`^X[0-9]+$`)

func TestScrubAccountEnums(t *testing.T) {
	t.Run("enums kept and PII replaced", assertAccountEnumsKept)
	t.Run("free text replaced", assertAccountFreeTextReplaced)
}

// assertAccountEnumsKept scrubs accountCapture and checks that its enums, fee
// percentage and alpha-3 countries survive while its account numbers, names,
// bank name and address line do not.
func assertAccountEnumsKept(t *testing.T) {
	output, err := scrubCapture([]byte(accountCapture))
	if err != nil {
		t.Fatalf("scrubCapture: %v", err)
	}
	var body struct {
		AccountType         string `json:"account_type"`
		AccountOwnerType    string `json:"account_owner_type"`
		DeveloperFeePercent string `json:"developer_fee_percent"`
		DeactivationReason  string `json:"deactivation_reason"`
		DocumentType        string `json:"document_type"`
		Account             struct {
			CheckingOrSavings string `json:"checking_or_savings"`
		} `json:"account"`
		IBAN struct {
			Country string `json:"country"`
		} `json:"iban"`
		Address struct {
			Country string `json:"country"`
		} `json:"address"`
		NameMatch struct {
			MatchLevel string `json:"match_level"`
		} `json:"name_match"`
	}
	if err := json.Unmarshal(output, &body); err != nil {
		t.Fatalf("decode output: %v", err)
	}
	kept := map[string][2]string{
		"account_type":          {body.AccountType, "iban"},
		"account_owner_type":    {body.AccountOwnerType, "individual"},
		"checking_or_savings":   {body.Account.CheckingOrSavings, "checking"},
		"deactivation_reason":   {body.DeactivationReason, "deleted_by_developer"},
		"match_level":           {body.NameMatch.MatchLevel, "close_match"},
		"document_type":         {body.DocumentType, "cc"},
		"developer_fee_percent": {body.DeveloperFeePercent, "0.5"},
		"iban.country":          {body.IBAN.Country, "DEU"},
		"address.country":       {body.Address.Country, "DEU"},
	}
	for field, pair := range kept {
		if pair[0] != pair[1] {
			t.Errorf("%s = %q, want %q", field, pair[0], pair[1])
		}
	}
	for _, original := range []string{"Jane Doe", "DE89370400440532013000", "032180000118359719", "Big Bank", "1 Main St"} {
		if strings.Contains(string(output), original) {
			t.Errorf("output still holds %q:\n%s", original, output)
		}
	}
}

// assertAccountFreeTextReplaced scrubs accountCaptureFreeText and checks that
// every value in it became a placeholder.
func assertAccountFreeTextReplaced(t *testing.T) {
	output, err := scrubCapture([]byte(accountCaptureFreeText))
	if err != nil {
		t.Fatalf("scrubCapture: %v", err)
	}
	var body struct {
		AccountType string `json:"account_type"`
		MatchLevel  string `json:"match_level"`
		Addresses   []struct {
			Country string `json:"country"`
		} `json:"addresses"`
	}
	if err := json.Unmarshal(output, &body); err != nil {
		t.Fatalf("decode output: %v", err)
	}
	if len(body.Addresses) != 3 {
		t.Fatalf("output has %d addresses, want 3:\n%s", len(body.Addresses), output)
	}
	replaced := map[string]string{
		`account_type "Jane Doe"`:   body.AccountType,
		`match_level "Close Match"`: body.MatchLevel,
		`country "Germany"`:         body.Addresses[0].Country,
		`country "de"`:              body.Addresses[1].Country,
		`country "DE1"`:             body.Addresses[2].Country,
	}
	for field, value := range replaced {
		if !scrubPlaceholder.MatchString(value) {
			t.Errorf("%s became %q, want an X<n> placeholder", field, value)
		}
	}
}
