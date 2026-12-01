package main

import (
	"slices"
	"strings"
	"testing"
)

// driftPrefixes start every report line.
var driftPrefixes = []string{
	"added operation: ", "removed operation: ", "changed operation: ",
	"added component: ", "removed component: ", "changed component: ",
}

// driftLines returns the report lines of stdout, in order.
func driftLines(stdout string) []string {
	var lines []string
	for line := range strings.Lines(stdout) {
		line = strings.TrimSuffix(line, "\n")
		if slices.ContainsFunc(driftPrefixes, func(prefix string) bool { return strings.HasPrefix(line, prefix) }) {
			lines = append(lines, line)
		}
	}
	return lines
}

// shaLines returns the values of the vendored and current SHA-256 lines.
func shaLines(t *testing.T, stdout string) (vendored, current string) {
	t.Helper()
	for line := range strings.Lines(stdout) {
		line = strings.TrimSuffix(line, "\n")
		if value, ok := strings.CutPrefix(line, "vendored SHA-256: "); ok {
			vendored = value
		}
		if value, ok := strings.CutPrefix(line, "current SHA-256: "); ok {
			current = value
		}
	}
	if len(vendored) != 64 || len(current) != 64 {
		t.Fatalf("stdout lacks both SHA-256 lines:\n%s", stdout)
	}
	return vendored, current
}

func TestRun(t *testing.T) {
	cases := []struct {
		name      string
		schemaMap string
		change    func(t *testing.T, spec map[string]any)
		wantCode  int
		wantDrift []string
	}{
		{name: "identical specs"},
		{
			name:      "undocumented and pseudo rows are skipped",
			schemaMap: schemaMap(rowFX1, rowCU3, rowTR2, rowTR2d, rowWA8),
		},
		{
			name: "operation summary only",
			change: func(t *testing.T, spec map[string]any) {
				object(t, spec, "paths", "/exchange_rates", "get")["summary"] = "Get the rates"
			},
		},
		{
			name: "component description only",
			change: func(t *testing.T, spec map[string]any) {
				object(t, spec, "components", "schemas", "Customer")["description"] = "Someone"
			},
		},
		{
			name: "description of a property named description only",
			change: func(t *testing.T, spec map[string]any) {
				object(t, spec, "components", "schemas", "Customer", "properties", "description")["description"] = "Notes"
			},
		},
		{
			name: "example and examples only",
			change: func(t *testing.T, spec map[string]any) {
				object(t, spec, "components", "schemas", "B")["example"] = "x"
				object(t, spec, "components", "examples", "RateExample")["value"] = map[string]any{"rate": "2"}
			},
		},
		{
			name: "out-of-scope operation",
			change: func(t *testing.T, spec map[string]any) {
				object(t, spec, "paths", "/cards", "get")["parameters"] = []any{map[string]any{"name": "limit", "in": "query"}}
			},
		},
		{
			name: "out-of-scope component",
			change: func(t *testing.T, spec map[string]any) {
				object(t, spec, "components", "schemas", "Card")["type"] = "string"
			},
		},
		{
			name: "new operation with only out-of-scope tags",
			change: func(t *testing.T, spec map[string]any) {
				object(t, spec, "paths", "/cards")["post"] = map[string]any{"tags": []any{"Cards"}}
			},
		},
		{
			name: "operation parameter list",
			change: func(t *testing.T, spec map[string]any) {
				operation := object(t, spec, "paths", "/exchange_rates", "get")
				operation["parameters"] = append(array(t, operation, "parameters"), map[string]any{"name": "to", "in": "query"})
			},
			wantCode:  exitDrift,
			wantDrift: []string{"changed operation: GET /exchange_rates"},
		},
		{
			name: "path-level parameters",
			change: func(t *testing.T, spec map[string]any) {
				object(t, spec, "paths", "/customers/{customerID}")["parameters"] = []any{}
			},
			wantCode:  exitDrift,
			wantDrift: []string{"changed operation: GET /customers/{customerID}"},
		},
		{
			name: "component two refs away",
			change: func(t *testing.T, spec map[string]any) {
				object(t, spec, "components", "schemas", "B")["enum"] = []any{"x", "y", "z"}
			},
			wantCode:  exitDrift,
			wantDrift: []string{"changed component: schemas/B"},
		},
		{
			name: "referenced parameter",
			change: func(t *testing.T, spec map[string]any) {
				object(t, spec, "components", "parameters", "From")["required"] = true
			},
			wantCode:  exitDrift,
			wantDrift: []string{"changed component: parameters/From"},
		},
		{
			name: "property named description removed",
			change: func(t *testing.T, spec map[string]any) {
				delete(object(t, spec, "components", "schemas", "Customer", "properties"), "description")
			},
			wantCode:  exitDrift,
			wantDrift: []string{"changed component: schemas/Customer"},
		},
		{
			name: "property named description retyped",
			change: func(t *testing.T, spec map[string]any) {
				object(t, spec, "components", "schemas", "Customer", "properties", "description")["type"] = "integer"
			},
			wantCode:  exitDrift,
			wantDrift: []string{"changed component: schemas/Customer"},
		},
		{
			name: "new operation with an in-scope tag",
			change: func(t *testing.T, spec map[string]any) {
				object(t, spec, "paths", "/transfers")["get"] = map[string]any{"tags": []any{"Cards", "Transfers"}}
			},
			wantCode:  exitDrift,
			wantDrift: []string{"added operation: GET /transfers"},
		},
		{
			name: "in-scope operation removed",
			change: func(t *testing.T, spec map[string]any) {
				delete(object(t, spec, "paths"), "/transfers")
			},
			wantCode:  exitDrift,
			wantDrift: []string{"removed operation: POST /transfers"},
		},
		{
			name: "referenced component removed",
			change: func(t *testing.T, spec map[string]any) {
				delete(object(t, spec, "components", "schemas"), "B")
			},
			wantCode:  exitDrift,
			wantDrift: []string{"removed component: schemas/B"},
		},
		{
			name: "newly referenced component added",
			change: func(t *testing.T, spec map[string]any) {
				schemas := object(t, spec, "components", "schemas")
				schemas["C"] = map[string]any{"type": "number"}
				object(t, schemas, "A", "properties")["amount"] = map[string]any{"$ref": "#/components/schemas/C"}
			},
			wantCode:  exitDrift,
			wantDrift: []string{"added component: schemas/C", "changed component: schemas/A"},
		},
	}
	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			mapContent := testCase.schemaMap
			if mapContent == "" {
				mapContent = defaultSchemaMap
			}
			currentSpec := []byte(baseSpec)
			if testCase.change != nil {
				currentSpec = edit(t, currentSpec, func(spec map[string]any) { testCase.change(t, spec) })
			}
			got := runWith(t,
				"-vendored", writeFile(t, "vendored.json", []byte(baseSpec)),
				"-schema-map", writeFile(t, "SCHEMA-MAP.md", []byte(mapContent)),
				"-current", writeFile(t, "current.json", currentSpec))
			if got.code != testCase.wantCode {
				t.Fatalf("exit code = %d, want %d\nstdout:\n%s\nstderr:\n%s", got.code, testCase.wantCode, got.stdout, got.stderr)
			}
			if drift := driftLines(got.stdout); !slices.Equal(drift, testCase.wantDrift) {
				t.Errorf("drift lines = %q, want %q", drift, testCase.wantDrift)
			}
			if got.stderr != "" {
				t.Errorf("stderr = %q, want empty", got.stderr)
			}
			vendoredSHA, currentSHA := shaLines(t, got.stdout)
			switch {
			case testCase.wantCode == exitDrift:
				if strings.Contains(got.stdout, "notice:") || strings.Contains(got.stdout, "no drift") {
					t.Errorf("drift run prints a clean line:\n%s", got.stdout)
				}
			case testCase.change == nil:
				if vendoredSHA != currentSHA || !strings.Contains(got.stdout, "no drift\n") {
					t.Errorf("identical specs: want equal SHA-256 values and no drift, got:\n%s", got.stdout)
				}
			default:
				if vendoredSHA == currentSHA || !strings.Contains(got.stdout, "\nnotice: ") {
					t.Errorf("changed file without drift: want different SHA-256 values and a notice, got:\n%s", got.stdout)
				}
			}
		})
	}
}
