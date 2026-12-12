package schemamap

import (
	"bufio"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/massigerardi/bridgexyz-sdk/internal/testkit"
)

// vendoredSpecSHA256 is the pinned hash of spec/bridge-openapi.json.
// Re-vendoring updates it together with spec/README.md.
const vendoredSpecSHA256 = "a5a7e14bc2d1d79e8bca1690b6254059c8d660d7c71d6c8c9cbaed3aa4eb6b50"

const tableHeader = "| Row | Requirement | Method | Path | Spec component | Go package | Go method | Blinx | Spec status |\n" +
	"|---|---|---|---|---|---|---|---|---|\n"

// table wraps rows in the header and both markers.
func table(rows ...string) string {
	var body strings.Builder
	for _, row := range rows {
		body.WriteString(row + "\n")
	}
	return "# Schema map\n\n" + beginMarker + "\n" + tableHeader + body.String() + endMarker + "\n"
}

const (
	rowFX1     = "| FX-1 | FX-01 | GET | `/exchange_rates` | — → inline | exchangerates | Get | exchangeRates.get | documented |"
	rowCU3     = "| CU-3 | CUS-02 | GET | `/customers/{customerID}` | — → Customer | customers | Get | customers.get | documented |"
	rowCU10    = "| CU-10 | TRF-05 | GET | `/customers/{customerID}/transfers` | — → inline (data: []TransferResponse) | transfers | ListForCustomer / AllForCustomer | — | documented |"
	rowTR2     = "| TR-2 | TRF-01 | POST | `/transfers` | TransferRequest → TransferResponse | transfers | Create | transfers.create | documented |"
	rowTR2d    = "| TR-2d | TRF-02 | POST | `/transfers` | TransferRequest → TransferResponse | transfers | DryRun | transfers.dryRun | pseudo |"
	rowTR2Copy = "| TR-9 | TRF-01 | POST | `/transfers` | TransferRequest → TransferResponse | transfers | Create | — | documented |"
)

func TestParse(t *testing.T) {
	cases := []struct {
		name      string
		input     string
		want      []Operation
		wantInErr []string
	}{
		{
			name:  "valid rows keep document order",
			input: table(rowCU3, rowCU10),
			want: []Operation{
				{Row: "CU-3", Requirement: "CUS-02", Method: "GET", Path: "/customers/{customerID}", SpecComponent: "— → Customer", Package: "customers", GoMethod: "Get", Blinx: "customers.get", SpecStatus: StatusDocumented},
				{Row: "CU-10", Requirement: "TRF-05", Method: "GET", Path: "/customers/{customerID}/transfers", SpecComponent: "— → inline (data: []TransferResponse)", Package: "transfers", GoMethod: "ListForCustomer / AllForCustomer", Blinx: "—", SpecStatus: StatusDocumented},
			},
		},
		{
			name:  "pseudo row shares POST /transfers",
			input: table(rowTR2, rowTR2d),
			want: []Operation{
				{Row: "TR-2", Requirement: "TRF-01", Method: "POST", Path: "/transfers", SpecComponent: "TransferRequest → TransferResponse", Package: "transfers", GoMethod: "Create", Blinx: "transfers.create", SpecStatus: StatusDocumented},
				{Row: "TR-2d", Requirement: "TRF-02", Method: "POST", Path: "/transfers", SpecComponent: "TransferRequest → TransferResponse", Package: "transfers", GoMethod: "DryRun", Blinx: "transfers.dryRun", SpecStatus: StatusPseudo},
			},
		},
		{
			name:      "missing begin marker",
			input:     tableHeader + rowFX1 + "\n" + endMarker + "\n",
			wantInErr: []string{beginMarker},
		},
		{
			name:      "missing end marker",
			input:     beginMarker + "\n" + tableHeader + rowFX1 + "\n",
			wantInErr: []string{endMarker},
		},
		{
			name:      "zero rows",
			input:     table(),
			wantInErr: []string{"no rows"},
		},
		{
			name:      "eight cells",
			input:     table("| FX-1 | FX-01 | GET | `/exchange_rates` | — → inline | exchangerates | Get | documented |"),
			wantInErr: []string{"FX-1", "8 cells"},
		},
		{
			name:      "unknown status",
			input:     table("| FX-1 | FX-01 | GET | `/exchange_rates` | — → inline | exchangerates | Get | exchangeRates.get | planned |"),
			wantInErr: []string{"FX-1", "planned"},
		},
		{
			name:      "bad method",
			input:     table("| FX-1 | FX-01 | PATCH | `/exchange_rates` | — → inline | exchangerates | Get | exchangeRates.get | documented |"),
			wantInErr: []string{"FX-1", "PATCH"},
		},
		{
			name:      "path without backticks",
			input:     table("| FX-1 | FX-01 | GET | /exchange_rates | — → inline | exchangerates | Get | exchangeRates.get | documented |"),
			wantInErr: []string{"FX-1", "/exchange_rates"},
		},
		{
			name:      "path not starting with slash",
			input:     table("| FX-1 | FX-01 | GET | `exchange_rates` | — → inline | exchangerates | Get | exchangeRates.get | documented |"),
			wantInErr: []string{"FX-1", "exchange_rates"},
		},
		{
			name:      "bad row id",
			input:     table("| fx-1 | FX-01 | GET | `/exchange_rates` | — → inline | exchangerates | Get | exchangeRates.get | documented |"),
			wantInErr: []string{"fx-1"},
		},
		{
			name:      "duplicate row id",
			input:     table(rowFX1, strings.Replace(rowCU3, "CU-3", "FX-1", 1)),
			wantInErr: []string{"FX-1", "duplicate"},
		},
		{
			name:      "duplicate method and path",
			input:     table(rowTR2, rowTR2Copy),
			wantInErr: []string{"TR-2", "TR-9", "POST /transfers"},
		},
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			operations, err := Parse(strings.NewReader(test.input))
			if test.wantInErr == nil {
				if err != nil {
					t.Fatalf("Parse: %v", err)
				}
				if !slices.Equal(operations, test.want) {
					t.Fatalf("Parse = %+v, want %+v", operations, test.want)
				}
				return
			}
			if err == nil {
				t.Fatalf("Parse = %+v, want an error", operations)
			}
			if operations != nil {
				t.Errorf("Parse returned %d operations with its error, want nil", len(operations))
			}
			assertError(t, err.Error(), test.wantInErr)
		})
	}
}

// assertError checks the schemamap: prefix and each expected substring.
func assertError(t *testing.T, message string, wantInErr []string) {
	t.Helper()
	if !strings.HasPrefix(message, "schemamap: ") {
		t.Errorf("error %q lacks the schemamap: prefix", message)
	}
	for _, want := range wantInErr {
		if !strings.Contains(message, want) {
			t.Errorf("error %q does not contain %q", message, want)
		}
	}
}

func TestVendoredSpec(t *testing.T) {
	spec, err := os.ReadFile(testkit.Path(t, "spec", "bridge-openapi.json"))
	if err != nil {
		t.Fatal(err)
	}
	sum := sha256.Sum256(spec)
	got := hex.EncodeToString(sum[:])
	if got != vendoredSpecSHA256 {
		t.Errorf("spec/bridge-openapi.json SHA-256 = %s, want %s", got, vendoredSpecSHA256)
	}
	pinned := readmeSHA256(t)
	if got != pinned {
		t.Errorf("spec/bridge-openapi.json SHA-256 = %s, spec/README.md pins %s", got, pinned)
	}
}

// readmeSHA256 returns the hash on the "SHA-256: " line of spec/README.md.
func readmeSHA256(t *testing.T) string {
	t.Helper()
	readme, err := os.Open(testkit.Path(t, "spec", "README.md"))
	if err != nil {
		t.Fatal(err)
	}
	defer readme.Close()
	scanner := bufio.NewScanner(readme)
	for scanner.Scan() {
		if hash, found := strings.CutPrefix(scanner.Text(), "SHA-256: "); found {
			return hash
		}
	}
	if err := scanner.Err(); err != nil {
		t.Fatal(err)
	}
	t.Fatal("spec/README.md has no SHA-256: line")
	return ""
}

func TestSchemaMap(t *testing.T) {
	operations := parseSchemaMap(t)
	if len(operations) != 85 {
		t.Errorf("docs/SCHEMA-MAP.md has %d operations, want 85", len(operations))
	}
	paths := vendoredPaths(t)
	pseudoRows := 0
	for _, operation := range operations {
		pathItem, inSpec := paths[operation.Path].(map[string]any)
		switch operation.SpecStatus {
		case StatusUndocumented:
			if inSpec {
				t.Errorf("row %s: %s is undocumented but the spec has it", operation.Row, operation.Path)
			}
			continue
		case StatusPseudo:
			pseudoRows++
		}
		if _, found := pathItem[strings.ToLower(operation.Method)]; !found {
			t.Errorf("row %s: the spec has no %s %s", operation.Row, operation.Method, operation.Path)
		}
	}
	if pseudoRows != 1 {
		t.Errorf("docs/SCHEMA-MAP.md has %d pseudo rows, want 1", pseudoRows)
	}
}

// parseSchemaMap parses docs/SCHEMA-MAP.md.
func parseSchemaMap(t *testing.T) []Operation {
	t.Helper()
	schemaMap, err := os.Open(testkit.Path(t, "docs", "SCHEMA-MAP.md"))
	if err != nil {
		t.Fatal(err)
	}
	defer schemaMap.Close()
	operations, err := Parse(schemaMap)
	if err != nil {
		t.Fatal(err)
	}
	return operations
}

// vendoredPaths decodes the paths object of spec/bridge-openapi.json.
func vendoredPaths(t *testing.T) map[string]any {
	t.Helper()
	spec, err := os.ReadFile(testkit.Path(t, "spec", "bridge-openapi.json"))
	if err != nil {
		t.Fatal(err)
	}
	var document map[string]any
	if err := json.Unmarshal(spec, &document); err != nil {
		t.Fatal(err)
	}
	paths, ok := document["paths"].(map[string]any)
	if !ok {
		t.Fatal("spec/bridge-openapi.json has no paths object")
	}
	return paths
}
