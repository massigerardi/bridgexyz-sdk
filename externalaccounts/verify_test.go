package externalaccounts_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"testing"

	"github.com/massigerardi/bridgexyz-sdk/externalaccounts"
	"github.com/massigerardi/bridgexyz-sdk/internal/fakeserver"
	"github.com/massigerardi/bridgexyz-sdk/shared"
)

const (
	verifyIBANFixture = "spec/externalaccounts/verify_iban_pending.json"
	verifyGBFixture   = "spec/externalaccounts/verify_gb_pending.json"
	pathVerify        = "/customers/cus_1/external_accounts/ea_1/verify"
)

// verifyWith calls Verify on cus_1 and ea_1 against a fake server answering
// the verify route with route, and returns the server, the result and the
// error.
func verifyWith(t *testing.T, route fakeserver.Route) (*fakeserver.Server, *externalaccounts.ExternalAccount, error) {
	t.Helper()
	service, server := newService(t, map[string]fakeserver.Route{"POST " + pathVerify: route})
	account, err := service.Verify(t.Context(), "cus_1", "ea_1")
	return server, account, err
}

func TestVerify(t *testing.T) {
	server, account, err := verifyWith(t, fakeserver.Route{Status: 200, Fixture: verifyIBANFixture, ExpectEmptyBody: true})
	if err != nil {
		t.Fatalf("Verify: %v", err)
	}
	got := onlyRequest(t, server)
	assertRoute(t, got, http.MethodPost, pathVerify, "")
	assertIdempotencyKey(t, got, "")
	assertJSONBody(t, got.Body, "")
	if account.AccountType != externalaccounts.AccountTypeIBAN {
		t.Errorf("AccountType = %q, want %q", account.AccountType, externalaccounts.AccountTypeIBAN)
	}
	verification := account.AccountVerification
	if verification == nil || verification.IBAN == nil {
		t.Fatalf("AccountVerification.IBAN is nil, want set")
	}
	if level := verification.IBAN.MatchLevel; level != externalaccounts.MatchLevelPending || !level.IsKnown() {
		t.Errorf("IBAN.MatchLevel = %q (known %v), want %q (known true)", level, level.IsKnown(), externalaccounts.MatchLevelPending)
	}
	if verification.RequestedAt.IsZero() {
		t.Error("RequestedAt is zero, want set")
	}
	if !verification.CompletedAt.IsZero() {
		t.Errorf("CompletedAt = %v, want zero", verification.CompletedAt)
	}
	if want := fixtureBytes(t, verifyIBANFixture); !bytes.Equal(account.RawJSON(), want) {
		t.Errorf("RawJSON() = %s, want the fixture bytes %s", account.RawJSON(), want)
	}
}

func TestVerifyGB(t *testing.T) {
	_, account, err := verifyWith(t, fakeserver.Route{Status: 200, Fixture: verifyGBFixture, ExpectEmptyBody: true})
	if err != nil {
		t.Fatalf("Verify: %v", err)
	}
	verification := account.AccountVerification
	if verification == nil || verification.GB == nil {
		t.Fatalf("AccountVerification.GB is nil, want set")
	}
	if verification.GB.MatchLevel != externalaccounts.MatchLevelPending {
		t.Errorf("GB.MatchLevel = %q, want %q", verification.GB.MatchLevel, externalaccounts.MatchLevelPending)
	}
	if verification.IBAN != nil {
		t.Errorf("IBAN = %v, want nil", verification.IBAN)
	}
}

func TestVerifyConflict(t *testing.T) {
	server, account, err := verifyWith(t, fakeserver.Route{Status: 409, Fixture: "errors/409_resource_state_conflict.json", ExpectEmptyBody: true})
	if account != nil {
		t.Errorf("account = %v, want nil", account)
	}
	if !shared.IsConflict(err) {
		t.Errorf("IsConflict(%v) = false, want true", err)
	}
	onlyRequest(t, server)
}

func TestVerifyRefusesBeforeIO(t *testing.T) {
	cases := []struct {
		name, customerID, externalAccountID, field string
	}{
		{"blank customer", "", "ea_1", "customer_id"},
		{"slash customer", "a/b", "ea_1", "customer_id"},
		{"blank account", "cus_1", "", "external_account_id"},
		{"slash account", "cus_1", "a/b", "external_account_id"},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			service, server := newService(t, map[string]fakeserver.Route{})

			account, err := service.Verify(t.Context(), testCase.customerID, testCase.externalAccountID)
			if account != nil {
				t.Errorf("account = %v, want nil", account)
			}
			assertValidation(t, err, testCase.field)
			assertNoRequests(t, server)
		})
	}

	// "ea 1" escapes to ea%201, which the transport's keyless allowlist
	// refuses before any request.
	t.Run("id needing escaping", func(t *testing.T) {
		service, server := newService(t, map[string]fakeserver.Route{})

		account, err := service.Verify(t.Context(), "cus_1", "ea 1")
		if err == nil || account != nil {
			t.Errorf("Verify = %v, %v, want nil and an error", account, err)
		}
		assertNoRequests(t, server)
	})
}

func TestDecodeProviderMatch(t *testing.T) {
	cases := []struct {
		name, body string
		want       *bool
	}{
		{
			"matched true",
			`{"account_type":"pix","account_verification":{"pix":{"matched":true,"reason_code":null,"validated_account_owner_name":"Jane Doe"}}}`,
			new(true),
		},
		{
			"matched null",
			`{"account_type":"pix","account_verification":{"pix":{"matched":null,"reason_code":null,"validated_account_owner_name":null}}}`,
			nil,
		},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			var account externalaccounts.ExternalAccount
			if err := json.Unmarshal([]byte(testCase.body), &account); err != nil {
				t.Fatalf("decode: %v", err)
			}
			if account.AccountVerification == nil || account.AccountVerification.Pix == nil {
				t.Fatal("AccountVerification.Pix is nil, want set")
			}
			got := account.AccountVerification.Pix.Matched
			if (got == nil) != (testCase.want == nil) || (got != nil && *got != *testCase.want) {
				t.Errorf("Pix.Matched = %v, want %v", got, testCase.want)
			}
		})
	}
}

// providerMatches picks, per account type with a provider check in the list
// fixture, that type's result from an AccountVerification.
var providerMatches = map[externalaccounts.AccountType]func(*externalaccounts.AccountVerification) *externalaccounts.ProviderMatch{
	externalaccounts.AccountTypePix: func(verification *externalaccounts.AccountVerification) *externalaccounts.ProviderMatch {
		return verification.Pix
	},
	externalaccounts.AccountTypeCLABE: func(verification *externalaccounts.AccountVerification) *externalaccounts.ProviderMatch {
		return verification.CLABE
	},
	externalaccounts.AccountTypeBreB: func(verification *externalaccounts.AccountVerification) *externalaccounts.ProviderMatch {
		return verification.BreB
	},
}

func TestDecodeListVerification(t *testing.T) {
	var page shared.Page[externalaccounts.ExternalAccount]
	if err := json.Unmarshal(fixtureBytes(t, listFixture), &page); err != nil {
		t.Fatalf("decode %s: %v", listFixture, err)
	}
	checked := 0
	for _, account := range page.Data {
		pick, ok := providerMatches[account.AccountType]
		if !ok {
			continue
		}
		checked++
		if account.AccountVerification == nil {
			t.Errorf("%s %s: AccountVerification is nil, want set", account.AccountType, account.ID)
			continue
		}
		if pick(account.AccountVerification) == nil {
			t.Errorf("%s %s: %s verification is nil, want set", account.AccountType, account.ID, account.AccountType)
		}
	}
	if checked != len(providerMatches) {
		t.Errorf("checked %d accounts, want one each of pix, clabe and bre_b", checked)
	}
}

func TestRedactVerification(t *testing.T) {
	sentinels := []string{"OWNER-NAME-SENTINEL", "REASON-SENTINEL"}
	nameMatch := externalaccounts.NameMatch{
		MatchLevel: externalaccounts.MatchLevelCloseMatch, ReasonCode: "REASON-SENTINEL", ValidatedAccountOwnerName: "OWNER-NAME-SENTINEL",
	}
	providerMatch := externalaccounts.ProviderMatch{Matched: new(true), ReasonCode: "REASON-SENTINEL", ValidatedAccountOwnerName: "OWNER-NAME-SENTINEL"}
	verification := externalaccounts.AccountVerification{IBAN: &nameMatch, Pix: &providerMatch}

	t.Run("NameMatch", func(t *testing.T) {
		assertRedacted(t, nameMatch, &nameMatch, externalaccounts.NameMatch{}, struct{ V externalaccounts.NameMatch }{V: nameMatch}, sentinels...)
		assertText(t, nameMatch.String(), nameMatch.GoString(), "externalaccounts.NameMatch{MatchLevel: close_match}")
		assertLogKeys(t, nameMatch.LogValue(), "match_level")
	})
	t.Run("ProviderMatch", func(t *testing.T) {
		nested := struct {
			V externalaccounts.ProviderMatch
		}{V: providerMatch}
		assertRedacted(t, providerMatch, &providerMatch, externalaccounts.ProviderMatch{}, nested, sentinels...)
		for _, testCase := range []struct {
			matched *bool
			want    string
		}{
			{new(true), "externalaccounts.ProviderMatch{Matched: true}"},
			{new(false), "externalaccounts.ProviderMatch{Matched: false}"},
			{nil, "externalaccounts.ProviderMatch{Matched: <nil>}"},
		} {
			match := externalaccounts.ProviderMatch{Matched: testCase.matched, ReasonCode: "REASON-SENTINEL"}
			assertText(t, match.String(), match.GoString(), testCase.want)
			assertLogKeys(t, match.LogValue(), "matched")
		}
	})
	assertConstantRedaction(t, "AccountVerification", verification, sentinels...)

	t.Run("ExternalAccount", func(t *testing.T) {
		account := externalaccounts.ExternalAccount{ID: "ea_redact", AccountType: externalaccounts.AccountTypeIBAN, AccountVerification: &verification}
		assertRedacted(t, account, &account, externalaccounts.ExternalAccount{}, struct {
			A externalaccounts.ExternalAccount
		}{A: account}, sentinels...)
	})
}
