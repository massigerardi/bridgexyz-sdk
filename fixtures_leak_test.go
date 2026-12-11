package bridge

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/massigerardi/bridge-sdk/internal/testkit"
)

// leakAllowance exempts one pattern in one file, given as a slash path
// relative to testdata/. Every entry needs a reason (D-11).
type leakAllowance struct {
	file    string
	pattern string
	reason  string
}

// leakAllowances lists the accepted findings of TestFixtureLeakScan. They
// cover the verbatim spec examples that the Phase 3 onboarding and Phase 4
// account service jobs add. No entry covers a file under sandbox/ or errors/.
var leakAllowances = []leakAllowance{
	{file: "spec/customers/create_individual.json", pattern: "uuid", reason: "verbatim spec example SuccessfulCustomerResponse; its all-zero id is Bridge's documentation placeholder, not a real customer"},
	{file: "spec/customers/get_rejected.json", pattern: "uuid", reason: "verbatim spec example RejectedCustomerResponse; its all-zero id is Bridge's documentation placeholder, not a real customer"},
	{file: "spec/customers/delete.json", pattern: "uuid", reason: "verbatim spec example SuccessfulCustomerResponse; its all-zero id is Bridge's documentation placeholder, not a real customer"},
	{file: "spec/customers/get_kyc_link.json", pattern: "uuid", reason: "verbatim spec example KycLink of GET /customers/{customerID}/kyc_link; the reference id in its URL is Bridge's documentation example, not a real inquiry"},
	{file: "spec/associatedpersons/get.json", pattern: "email", reason: "verbatim spec example SuccessfulAssociatedPersonResponse; its email is a documentation address, not a real person"},
	{file: "spec/associatedpersons/update.json", pattern: "email", reason: "verbatim spec example SuccessfulAssociatedPersonResponse; its email is a documentation address, not a real person"},
	{file: "spec/associatedpersons/delete.json", pattern: "email", reason: "verbatim spec example SuccessfulAssociatedPersonResponse; its email is a documentation address, not a real person"},
	{file: "spec/kyclinks/list.json", pattern: "email", reason: "verbatim spec example KycLinksGetResponse; its emails are documentation addresses, not real people"},
	{file: "spec/externalaccounts/create_us.json", pattern: "digit string", reason: "verbatim spec example SuccessfulExternalAccountResponse; its routing number is Bridge's documentation value, not a real bank account"},
	{file: "spec/virtualaccounts/create_gb.json", pattern: "digit string", reason: "verbatim spec example gb of POST /customers/{customerID}/virtual_accounts; its account number and sort code are Bridge's documentation values, not a real bank account"},
	{file: "spec/virtualaccounts/create_gb.json", pattern: "uuid", reason: "verbatim spec example gb of POST /customers/{customerID}/virtual_accounts; its id is Bridge's documentation placeholder, not a real virtual account"},
	{file: "spec/liquidationaddresses/create.json", pattern: "wallet address", reason: "verbatim spec example SuccessfulLiquidationAddressCreateResponse; its address is Bridge's documentation value, not a real wallet"},
	{file: "spec/liquidationaddresses/create_sepa.json", pattern: "wallet address", reason: "verbatim spec example SuccessfulSepaLiquidationAddressCreateResponse; its address is Bridge's documentation value, not a real wallet"},
	{file: "spec/liquidationaddresses/create_multichain.json", pattern: "wallet address", reason: "verbatim spec example SuccessfulMultiChainLiquidationAddressCreateResponse; its address is Bridge's documentation value, not a real wallet"},
	{file: "spec/liquidationaddresses/get.json", pattern: "wallet address", reason: "verbatim spec example SuccessfulLiquidationAddressGetResponse; its address is Bridge's documentation value, not a real wallet"},
	{file: "spec/liquidationaddresses/list_drains_crypto.json", pattern: "wallet address", reason: "verbatim spec example SuccessfulLiquidationAddressDrainsToCryptoResponse; its deposit tx hash and destination address are Bridge's documentation values, not a real transaction or wallet"},
	{file: "spec/liquidationaddresses/list_drains_crypto.json", pattern: "uuid", reason: "verbatim spec example SuccessfulLiquidationAddressDrainsToCryptoResponse; the all-zero ids in its receipt URL are Bridge's documentation placeholders, not a real transaction"},
	{file: "spec/liquidationaddresses/list_drains_fiat.json", pattern: "wallet address", reason: "verbatim spec example SuccessfulLiquidationAddressDrainsToFiatResponse; its deposit tx hash is Bridge's documentation value, not a real transaction"},
	{file: "spec/liquidationaddresses/list_drains_fiat.json", pattern: "digit string", reason: "verbatim spec example SuccessfulLiquidationAddressDrainsToFiatResponse; its imad 123456 is Bridge's documentation value, not a real wire"},
	{file: "spec/liquidationaddresses/list_drains_fiat.json", pattern: "uuid", reason: "verbatim spec example SuccessfulLiquidationAddressDrainsToFiatResponse; the all-zero ids in its receipt URL are Bridge's documentation placeholders, not a real transaction"},
	{file: "spec/liquidationaddresses/list_drains_returned.json", pattern: "wallet address", reason: "verbatim spec example ReturnedLiquidationAddressDrainsResponse; its deposit tx hash is Bridge's documentation value, not a real transaction"},
	{file: "spec/staticmemos/history.json", pattern: "digit string", reason: "verbatim spec example StaticMemoHistoryExample; its wire source bank routing number is Bridge's documentation value, not a real bank account"},
	{file: "spec/prefundedaccounts/list.json", pattern: "uuid", reason: "verbatim spec example PrefundedAccountsFound of GET /prefunded_accounts; its id is Bridge's documentation example, not a real account"},
	{file: "spec/prefundedaccounts/history.json", pattern: "uuid", reason: "verbatim spec example SuccessfulPrefundedAccountHistoryResponse of GET /prefunded_accounts/{prefundedAccountID}/history; its event id is Bridge's documentation example, not a real event"},
	{file: "spec/prefundedaccounts/get.json", pattern: "uuid", reason: "verbatim spec example SuccessfulPrefundedAccountResponse of GET /prefunded_accounts/{prefundedAccountID}; its id is Bridge's documentation example, not a real account"},
	{file: "spec/webhooks/upcoming_events.json", pattern: "uuid", reason: "verbatim spec example WebhookEventsFound of GET /webhooks/{webhookID}/events; its developer, transfer, external account and on_behalf_of ids and the all-zero ids in its receipt URL are Bridge's documentation examples, not real objects"},
	{file: "spec/webhooks/upcoming_events.json", pattern: "wallet address", reason: "verbatim spec example WebhookEventsFound of GET /webhooks/{webhookID}/events; its from_address is Bridge's documentation value, not a real wallet"},
}

// leakPattern is one kind of leak, by name, and the testdata/ folders it
// applies to (nil means every folder).
type leakPattern struct {
	name    string
	pattern *regexp.Regexp
	folders []string
}

// leakSafeEmailDomains are the email domains a fixture may hold.
var leakSafeEmailDomains = []string{"example.invalid", "example.com"}

var leakPatterns = []leakPattern{
	{name: "email", pattern: regexp.MustCompile(`[A-Za-z0-9._%+-]+@([A-Za-z0-9-]+\.)+[A-Za-z]{2,}`)},
	{name: "api key", pattern: regexp.MustCompile(`\bsk[-_]`)},
	{name: "uuid", pattern: regexp.MustCompile(`[0-9A-Fa-f]{8}-[0-9A-Fa-f]{4}-[0-9A-Fa-f]{4}-[0-9A-Fa-f]{4}-[0-9A-Fa-f]{12}`)},
	{name: "wallet address", pattern: regexp.MustCompile(`0x[0-9A-Fa-f]{40}`)},
	{name: "digit string", pattern: regexp.MustCompile(`"[0-9]{6,17}"`)},
	{name: "bridge id", pattern: regexp.MustCompile(`\b[a-z]{2,10}_[0-9a-f]{8,}\b`), folders: []string{"sandbox", "errors"}},
	{name: "personal name", pattern: regexp.MustCompile(`"(transliterated_)?(first_name|middle_name|last_name|full_name|business_legal_name|business_trade_name|account_owner_name|validated_account_owner_name|bank_beneficiary_name|account_holder_name|sender_name|originator_name|business_name|recipient_name|account_name)":\s*"[^"]*\p{Ll}`), folders: []string{"sandbox", "errors"}},
	{name: "name in message", pattern: regexp.MustCompile(`"message":\s*"[^"]*[\p{Ll},;:] \p{Lu}\p{Ll}+`), folders: []string{"sandbox", "errors"}},
}

// leakFinding is one pattern match in one file. It never holds the matched
// text, so test output does not repeat a leaked value.
type leakFinding struct {
	file    string
	line    int
	pattern string
}

func (f leakFinding) String() string {
	return fmt.Sprintf("%s:%d: %s", f.file, f.line, f.pattern)
}

func TestFixtureLeakScan(t *testing.T) {
	for _, allowance := range leakAllowances {
		if strings.TrimSpace(allowance.reason) == "" {
			t.Errorf("leak allowance for %s (%s) has no reason", allowance.file, allowance.pattern)
		}
	}
	findings, err := scanLeaks(testkit.Path(t, "testdata"), leakAllowances)
	if err != nil {
		t.Fatalf("scan testdata: %v", err)
	}
	for _, finding := range findings {
		t.Errorf("possible leak at testdata/%s; scrub the fixture or add a leakAllowance with a reason", finding)
	}
}

func TestLeakScanDetects(t *testing.T) {
	planted := map[string]string{
		"email":          `{"email":"jane.doe@real.com"}`,
		"api key":        `{"note":"sk-test-planted"}`,
		"uuid":           `{"request_id":"123e4567-e89b-12d3-a456-426614174000"}`,
		"wallet address": `{"to_address":"0x1111111111111111111111111111111111111111"}`,
		"digit string":   `{"account_number":"123456789"}`,
		"bridge id":      `{"id":"cus_0123456789abcdef"}`,
	}
	for name, content := range planted {
		t.Run(name, func(t *testing.T) {
			root := leakTree(t, map[string]string{"sandbox/planted.json": content})
			findings, err := scanLeaks(root, nil)
			if err != nil {
				t.Fatal(err)
			}
			if !slices.ContainsFunc(findings, func(f leakFinding) bool { return f.pattern == name }) {
				t.Errorf("findings = %v, want a %s finding", findings, name)
			}
		})
	}
	t.Run("clean values", func(t *testing.T) {
		root := leakTree(t, map[string]string{
			"sandbox/clean.json": `{"created_at":1761543714805,"email":"user@example.invalid","contact":"ops@example.com","id":"bridge_id_X1","risk_level":"low","account_owner_name": "X1"}`,
			"spec/example.json":  `{"id":"cus_0123456789abcdef"}`,
			"sandbox/names.json": `{"first_name": "X1", "last_name": null, "message": "Simulated KYC approval processed. Customer endorsements will be evaluated."}`,
		})
		findings, err := scanLeaks(root, nil)
		if err != nil {
			t.Fatal(err)
		}
		if len(findings) != 0 {
			t.Errorf("findings = %v, want none", findings)
		}
	})
	plantedNames := map[string][]string{
		"personal name":   {`{"first_name":"Jane"}`, `{"transliterated_last_name": "Doe"}`, `{"business_legal_name": "ACME holdings"}`, `{"account_owner_name":"Jane Doe"}`, `{"bank_beneficiary_name": "Acme inc"}`, `{"validated_account_owner_name":"Jane"}`},
		"name in message": {`{"message":"Customer with name Jane not found"}`, `{"message": "Mismatch: Jane Doe"}`},
	}
	for name, contents := range plantedNames {
		for index, content := range contents {
			for _, folder := range []string{"sandbox", "errors", "spec"} {
				t.Run(fmt.Sprintf("%s/%s/%d", name, folder, index), func(t *testing.T) {
					root := leakTree(t, map[string]string{folder + "/planted.json": content})
					findings, err := scanLeaks(root, nil)
					if err != nil {
						t.Fatal(err)
					}
					reported := slices.ContainsFunc(findings, func(f leakFinding) bool { return f.pattern == name })
					if want := folder != "spec"; reported != want {
						t.Errorf("%s reported = %t, want %t (findings %v)", name, reported, want, findings)
					}
				})
			}
		}
	}
	t.Run("allowance", func(t *testing.T) {
		root := leakTree(t, map[string]string{"errors/planted.json": `{"account_number":"123456789"}`})
		allowances := []leakAllowance{{file: "errors/planted.json", pattern: "digit string", reason: "test"}}
		findings, err := scanLeaks(root, allowances)
		if err != nil {
			t.Fatal(err)
		}
		if len(findings) != 0 {
			t.Errorf("findings = %v, want none", findings)
		}
	})
	t.Run("missing directory", func(t *testing.T) {
		if _, err := scanLeaks(filepath.Join(t.TempDir(), "absent"), nil); err == nil {
			t.Error("scanLeaks on a missing directory returned no error")
		}
	})
	t.Run("README only", func(t *testing.T) {
		root := leakTree(t, map[string]string{"README.md": "Contact jane.doe@real.com.\n"})
		findings, err := scanLeaks(root, nil)
		if err != nil {
			t.Fatal(err)
		}
		if len(findings) != 0 {
			t.Errorf("findings = %v, want none", findings)
		}
	})
}

// leakTree writes files, keyed by slash paths, under a new temporary
// directory and returns the directory.
func leakTree(t *testing.T, files map[string]string) string {
	t.Helper()
	root := t.TempDir()
	for name, content := range files {
		path := filepath.Join(root, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	return root
}

// scanLeaks walks root, skipping only the top-level README.md, and returns
// every leak pattern match not covered by allowances. A missing root is an
// error, so the scan never passes vacuously.
func scanLeaks(root string, allowances []leakAllowance) ([]leakFinding, error) {
	var findings []leakFinding
	err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}
		relative, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		relative = filepath.ToSlash(relative)
		if relative == "README.md" {
			return nil
		}
		content, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		for _, finding := range scanFile(relative, string(content)) {
			if !scanAllowed(finding, allowances) {
				findings = append(findings, finding)
			}
		}
		return nil
	})
	return findings, err
}

// scanFile returns the leak pattern matches in content, the file at the
// slash path relative.
func scanFile(relative, content string) []leakFinding {
	folder, _, _ := strings.Cut(relative, "/")
	var findings []leakFinding
	for index, line := range strings.Split(content, "\n") {
		for _, leak := range leakPatterns {
			if leak.folders != nil && !slices.Contains(leak.folders, folder) {
				continue
			}
			for _, match := range leak.pattern.FindAllString(line, -1) {
				if leak.name == "email" && scanSafeEmail(match) {
					continue
				}
				findings = append(findings, leakFinding{file: relative, line: index + 1, pattern: leak.name})
			}
		}
	}
	return findings
}

// scanSafeEmail reports whether email is at one of leakSafeEmailDomains.
func scanSafeEmail(email string) bool {
	_, domain, _ := strings.Cut(email, "@")
	return slices.Contains(leakSafeEmailDomains, strings.ToLower(domain))
}

// scanAllowed reports whether an allowance covers finding.
func scanAllowed(finding leakFinding, allowances []leakAllowance) bool {
	return slices.ContainsFunc(allowances, func(allowance leakAllowance) bool {
		return allowance.file == finding.file && allowance.pattern == finding.pattern
	})
}
