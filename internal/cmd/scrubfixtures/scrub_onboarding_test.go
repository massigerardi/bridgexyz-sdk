package main

import (
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"slices"
	"strings"
	"testing"
)

// onboardingCapture is an inline capture with the onboarding shapes Bridge
// returns for customers and KYC links: endorsements with requirement lists
// that mix strings and objects, capability states and ToS status.
const onboardingCapture = `{"response":{"body":{
  "endorsements":[{"name":"sepa","status":"incomplete","requirements":{
    "complete":["first_name",{"associated_person":"ap_1","items":["has_control"]}],
    "pending":["sanctions_screen"],
    "missing":{"all_of":["proof_of_address",{"any_of":["selfie_verification"]}]},
    "issues":["Jane Doe mismatch","https://bridge.example/issue"]},
    "additional_requirements":["kyc_approval"]}],
  "capabilities":{"payin_crypto":"pending","payout_fiat":"active"},
  "requirements_due":["external_account"],"future_requirements_due":["proof_of_address"],
  "tos_status":"pending","persona_inquiry_type":"business","verification_stage":"in_review",
  "name":"Jane","first_name":"Jane","kyc_link":"https://bridge.example/verify?x=1"}}}`

func TestScrubOnboardingEnums(t *testing.T) {
	output, err := scrubCapture([]byte(onboardingCapture))
	if err != nil {
		t.Fatalf("scrubCapture: %v", err)
	}
	var body struct {
		Endorsements []struct {
			Name         string `json:"name"`
			Requirements struct {
				Complete []any `json:"complete"`
				Pending  []any `json:"pending"`
				Missing  struct {
					AllOf []any `json:"all_of"`
				} `json:"missing"`
				Issues []any `json:"issues"`
			} `json:"requirements"`
			AdditionalRequirements []any `json:"additional_requirements"`
		} `json:"endorsements"`
		Capabilities          map[string]any `json:"capabilities"`
		RequirementsDue       []any          `json:"requirements_due"`
		FutureRequirementsDue []any          `json:"future_requirements_due"`
		TOSStatus             string         `json:"tos_status"`
		PersonaInquiryType    string         `json:"persona_inquiry_type"`
		VerificationStage     string         `json:"verification_stage"`
		Name                  string         `json:"name"`
		FirstName             string         `json:"first_name"`
		KYCLink               string         `json:"kyc_link"`
	}
	if err := json.Unmarshal(output, &body); err != nil {
		t.Fatalf("decode output: %v", err)
	}
	if len(body.Endorsements) != 1 {
		t.Fatalf("output has %d endorsements, want 1:\n%s", len(body.Endorsements), output)
	}
	endorsement := body.Endorsements[0]
	requirements := endorsement.Requirements
	kept := map[string][2]any{
		"endorsement name":           {endorsement.Name, "sepa"},
		"complete string":            {requirements.Complete[0], "first_name"},
		"complete object items":      {requirements.Complete[1], map[string]any{"associated_person": "X1", "items": []any{"has_control"}}},
		"pending":                    {requirements.Pending, []any{"sanctions_screen"}},
		"missing all_of":             {requirements.Missing.AllOf, []any{"proof_of_address", map[string]any{"any_of": []any{"selfie_verification"}}}},
		"additional_requirements":    {endorsement.AdditionalRequirements, []any{"kyc_approval"}},
		"capabilities":               {body.Capabilities, map[string]any{"payin_crypto": "pending", "payout_fiat": "active"}},
		"requirements_due":           {body.RequirementsDue, []any{"external_account"}},
		"future_requirements_due":    {body.FutureRequirementsDue, []any{"proof_of_address"}},
		"tos_status":                 {body.TOSStatus, "pending"},
		"persona_inquiry_type":       {body.PersonaInquiryType, "business"},
		"verification_stage":         {body.VerificationStage, "in_review"},
		"issues (free text and URL)": {requirements.Issues, []any{"X2", "X3"}},
		"top-level name":             {body.Name, "X4"},
		"first_name":                 {body.FirstName, "X4"},
		"kyc_link":                   {body.KYCLink, "X5"},
	}
	for field, pair := range kept {
		if !reflect.DeepEqual(pair[0], pair[1]) {
			t.Errorf("%s = %v, want %v", field, pair[0], pair[1])
		}
	}
}

func TestScrubMessageNames(t *testing.T) {
	tests := []struct {
		message string
		want    string
	}{
		{"Customer Jane Doe not found", "Customer X1 X2 not found"},
		{"Simulated KYC approval processed. Customer endorsements will be evaluated.", "Simulated KYC approval processed. Customer endorsements will be evaluated."},
		{"Invalid credentials. Please double check your API key", "Invalid credentials. Please double check your API key"},
		{"Owner mismatch: Jane, Doe and Jane differ", "Owner mismatch: X1, X2 and X1 differ"},
		{"Is it valid? No. Contact José now!", "Is it valid? No. Contact X1 now!"},
		{"Account X7 for KYC review", "Account X7 for KYC review"},
	}
	for _, test := range tests {
		got := (&scrubber{numbers: map[string]int{}}).message(test.message)
		if got != test.want {
			t.Errorf("message(%q) = %q, want %q", test.message, got, test.want)
		}
	}
}

// blinxCaptureFields lists, per Blinx onboarding capture, the fields whose
// values must survive the scrub unchanged and the PII fields whose original
// values must not appear in the output.
var blinxCaptureFields = []struct {
	file string
	kept []string
	pii  []string
}{
	{"q13-customer-before.json", []string{"endorsements", "capabilities", "requirements_due", "future_requirements_due", "persona_inquiry_type"}, []string{"first_name", "last_name", "full_name", "email", "tos_link", "kyc_link"}},
	{"q13-kyc-link-create.json", []string{"tos_status", "persona_inquiry_type"}, []string{"first_name", "last_name", "full_name", "email", "tos_link", "kyc_link"}},
}

func TestScrubBlinxOnboardingCaptures(t *testing.T) {
	blinx := os.Getenv("BLINX")
	if blinx == "" {
		t.Skip("set BLINX to the root of a Blinx checkout to scrub its onboarding captures")
	}
	for _, capture := range blinxCaptureFields {
		t.Run(capture.file, func(t *testing.T) {
			scrubBlinxCapture(t, blinx, capture.file, capture.kept, capture.pii)
		})
	}
}

// blinxAccountCaptureFields lists, per Blinx account capture, the fields
// whose values must survive the scrub unchanged and the PII fields whose
// original values must not appear in the output.
var blinxAccountCaptureFields = []struct {
	file string
	kept []string
	pii  []string
}{
	{"s05-ea-iban.json", []string{"account_type", "account_owner_type", "currency", "active"}, []string{"account_owner_name", "first_name", "last_name"}},
	{"p60-va-create-usd.json", []string{"status", "developer_fee_percent"}, nil},
}

func TestScrubBlinxAccountCaptures(t *testing.T) {
	blinx := os.Getenv("BLINX")
	if blinx == "" {
		t.Skip("set BLINX to the root of a Blinx checkout to scrub its account captures")
	}
	for _, capture := range blinxAccountCaptureFields {
		t.Run(capture.file, func(t *testing.T) {
			scrubBlinxCapture(t, blinx, capture.file, capture.kept, capture.pii)
		})
	}
}

// scrubBlinxCapture scrubs the Blinx capture file under the checkout blinx
// and checks that the kept top-level fields are unchanged, that the original
// values of the pii fields are gone and that no email or UUID remains. It
// skips when the capture is absent and never prints a capture value.
func scrubBlinxCapture(t *testing.T, blinx, file string, kept, pii []string) {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join(blinx, "service", "test", "fixtures", "bridge", file))
	if errors.Is(err, fs.ErrNotExist) {
		t.Skip("capture absent from the Blinx checkout")
	}
	if err != nil {
		t.Fatalf("read capture: %v", err)
	}
	output, err := scrubCapture(raw)
	if err != nil {
		t.Fatalf("scrubCapture: %v", err)
	}
	original := decodeCaptureBody(t, raw)
	scrubbed := map[string]any{}
	if err := json.Unmarshal(output, &scrubbed); err != nil {
		t.Fatalf("decode output: %v", err)
	}
	for _, field := range kept {
		value, present := original[field]
		if !present {
			t.Errorf("capture has no %s", field)
			continue
		}
		if !reflect.DeepEqual(scrubbed[field], value) {
			t.Errorf("%s changed in the scrubbed output", field)
		}
	}
	for _, field := range pii {
		if value, isString := original[field].(string); isString && value != "" && strings.Contains(string(output), value) {
			t.Errorf("scrubbed output still holds the original %s", field)
		}
	}
	assertNoEmailOrUUID(t, string(output))
}

// decodeCaptureBody returns the response.body object of a Blinx capture.
func decodeCaptureBody(t *testing.T, raw []byte) map[string]any {
	t.Helper()
	var envelope struct {
		Response struct {
			Body map[string]any `json:"body"`
		} `json:"response"`
	}
	if err := json.Unmarshal(raw, &envelope); err != nil {
		t.Fatalf("decode capture: %v", err)
	}
	return envelope.Response.Body
}

var (
	// leakEmail and leakUUID repeat the root leak scan's email and uuid
	// patterns, which this package cannot import.
	leakEmail = regexp.MustCompile(`[A-Za-z0-9._%+-]+@([A-Za-z0-9-]+\.)+[A-Za-z]{2,}`)
	leakUUID  = regexp.MustCompile(`[0-9A-Fa-f]{8}-[0-9A-Fa-f]{4}-[0-9A-Fa-f]{4}-[0-9A-Fa-f]{4}-[0-9A-Fa-f]{12}`)
)

// assertNoEmailOrUUID fails when output holds an email outside the leak
// scan's safe domains or a UUID. It never prints the match.
func assertNoEmailOrUUID(t *testing.T, output string) {
	t.Helper()
	for _, email := range leakEmail.FindAllString(output, -1) {
		_, domain, _ := strings.Cut(email, "@")
		if !slices.Contains([]string{"example.invalid", "example.com"}, strings.ToLower(domain)) {
			t.Error("scrubbed output holds an email")
		}
	}
	if leakUUID.MatchString(output) {
		t.Error("scrubbed output holds a UUID")
	}
}
