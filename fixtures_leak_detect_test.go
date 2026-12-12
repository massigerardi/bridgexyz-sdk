package bridge

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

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
	plantedKeys := map[string]string{
		"private key/pkcs8": "-----BEGIN PRIVATE KEY-----\nMIIB\n-----END PRIVATE KEY-----\n",
		"private key/rsa":   "-----BEGIN RSA PRIVATE KEY-----\nMIIB\n-----END RSA PRIVATE KEY-----\n",
	}
	for name, content := range plantedKeys {
		for _, file := range []string{"webhook/planted.pem", "spec/planted.json"} {
			t.Run(name+"/"+file, func(t *testing.T) {
				root := leakTree(t, map[string]string{file: content})
				findings, err := scanLeaks(root, nil)
				if err != nil {
					t.Fatal(err)
				}
				if !slices.Contains(findings, leakFinding{file: file, line: 1, pattern: "private key"}) {
					t.Errorf("findings = %v, want a private key finding at %s:1", findings, file)
				}
			})
		}
	}
	keyFiles := map[string]map[string]string{
		"public key":           {"webhook/planted.pub.pem": "-----BEGIN PUBLIC KEY-----\nMIIB\n-----END PUBLIC KEY-----\n"},
		"skipped test_key.pem": {"webhook/test_key.pem": "-----BEGIN PRIVATE KEY-----\nMIIB\n-----END PRIVATE KEY-----\n"},
	}
	for name, files := range keyFiles {
		t.Run(name, func(t *testing.T) {
			findings, err := scanLeaks(leakTree(t, files), nil)
			if err != nil {
				t.Fatal(err)
			}
			if len(findings) != 0 {
				t.Errorf("findings = %v, want none", findings)
			}
		})
	}
	staleCases := map[string]struct {
		allowance leakAllowance
		wantStale bool
	}{
		"stale allowance/matches nothing": {allowance: leakAllowance{file: "spec/planted.json", pattern: "email", reason: "test"}, wantStale: true},
		"stale allowance/matches finding": {allowance: leakAllowance{file: "spec/planted.json", pattern: "uuid", reason: "test"}, wantStale: false},
	}
	for name, testCase := range staleCases {
		t.Run(name, func(t *testing.T) {
			root := leakTree(t, map[string]string{"spec/planted.json": `{"id":"123e4567-e89b-12d3-a456-426614174000"}`})
			findings, err := scanLeaks(root, nil)
			if err != nil {
				t.Fatal(err)
			}
			stale := staleAllowances(findings, []leakAllowance{testCase.allowance})
			if reported := slices.Contains(stale, testCase.allowance); reported != testCase.wantStale {
				t.Errorf("stale reported = %t, want %t (findings %v)", reported, testCase.wantStale, findings)
			}
		})
	}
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
