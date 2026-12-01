package main

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// baseSpec is a small spec: three in-scope routes (one with path-level
// parameters), an out-of-scope Cards route, a two-hop ref chain A → B, a
// self-referencing Customer with a property named description, and an
// example ref.
const baseSpec = `{
  "openapi": "3.0.2",
  "paths": {
    "/exchange_rates": {
      "get": {
        "tags": ["Exchange Rates"],
        "summary": "Get rates",
        "parameters": [{"$ref": "#/components/parameters/From"}],
        "responses": {"200": {"description": "ok", "content": {"application/json": {
          "schema": {"$ref": "#/components/schemas/A"},
          "examples": {"rate": {"$ref": "#/components/examples/RateExample"}}
        }}}}
      }
    },
    "/customers/{customerID}": {
      "parameters": [{"name": "customerID", "in": "path", "required": true, "schema": {"type": "string"}}],
      "get": {
        "tags": ["Customers"],
        "responses": {"200": {"description": "ok", "content": {"application/json": {"schema": {"$ref": "#/components/schemas/Customer"}}}}}
      }
    },
    "/transfers": {
      "post": {
        "tags": ["Transfers"],
        "responses": {"201": {"description": "created"}}
      }
    },
    "/cards": {
      "get": {
        "tags": ["Cards"],
        "responses": {"200": {"description": "ok", "content": {"application/json": {"schema": {"$ref": "#/components/schemas/Card"}}}}}
      }
    }
  },
  "components": {
    "parameters": {"From": {"name": "from", "in": "query", "description": "Source currency", "schema": {"type": "string"}}},
    "schemas": {
      "A": {"type": "object", "properties": {"rate": {"$ref": "#/components/schemas/B"}}},
      "B": {"type": "string", "enum": ["x", "y"]},
      "Customer": {"type": "object", "description": "A customer", "properties": {
        "description": {"type": "string", "description": "Free text"},
        "parent": {"$ref": "#/components/schemas/Customer"}
      }},
      "Card": {"type": "object", "properties": {"id": {"type": "string"}}}
    },
    "examples": {"RateExample": {"value": {"rate": "1"}}}
  }
}`

const tableHeader = "| Row | Requirement | Method | Path | Spec component | Go package | Go method | Blinx | Spec status |\n" +
	"|---|---|---|---|---|---|---|---|---|\n"

const (
	rowFX1  = "| FX-1 | FX-01 | GET | `/exchange_rates` | — → inline | exchangerates | Get | exchangeRates.get | documented |"
	rowCU3  = "| CU-3 | CUS-02 | GET | `/customers/{customerID}` | — → Customer | customers | Get | customers.get | documented |"
	rowTR2  = "| TR-2 | TRF-01 | POST | `/transfers` | TransferRequest → TransferResponse | transfers | Create | transfers.create | documented |"
	rowTR2d = "| TR-2d | TRF-02 | POST | `/transfers` | TransferRequest → TransferResponse | transfers | DryRun | transfers.dryRun | pseudo |"
	rowWA8  = "| WA-8 | WAL-06 | POST | `/customers/{customerID}/wallets/{bridgeWalletID}/simulate_deposit` | — | wallets | SimulateDeposit | wallets.simulateDeposit | undocumented |"
)

// schemaMap wraps rows in the operations table and its markers.
func schemaMap(rows ...string) string {
	return "# Schema map\n\n<!-- schemamap:operations:begin -->\n" + tableHeader +
		strings.Join(rows, "\n") + "\n<!-- schemamap:operations:end -->\n"
}

// defaultSchemaMap maps the three in-scope routes of baseSpec.
var defaultSchemaMap = schemaMap(rowFX1, rowCU3, rowTR2)

// writeFile writes content to a new file under a test directory and returns
// its path.
func writeFile(t *testing.T, name string, content []byte) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), name)
	if err := os.WriteFile(path, content, 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

// decode decodes a JSON object.
func decode(t *testing.T, data []byte) map[string]any {
	t.Helper()
	var spec map[string]any
	if err := json.Unmarshal(data, &spec); err != nil {
		t.Fatal(err)
	}
	return spec
}

// edit decodes data, applies change and re-encodes the result.
func edit(t *testing.T, data []byte, change func(spec map[string]any)) []byte {
	t.Helper()
	spec := decode(t, data)
	change(spec)
	edited, err := json.Marshal(spec)
	if err != nil {
		t.Fatal(err)
	}
	return edited
}

// object returns the object at the given keys inside spec.
func object(t *testing.T, spec map[string]any, keys ...string) map[string]any {
	t.Helper()
	current := spec
	for _, key := range keys {
		next, ok := current[key].(map[string]any)
		if !ok {
			t.Fatalf("no object at %q in %v", key, keys)
		}
		current = next
	}
	return current
}

// result holds the outputs of one run.
type result struct {
	code   int
	stdout string
	stderr string
}

// runWith calls run with args and a fetch that must not be called.
func runWith(t *testing.T, args ...string) result {
	t.Helper()
	return runFetching(t, func(context.Context) ([]byte, error) {
		t.Error("fetch called although -current is set")
		return nil, nil
	}, args...)
}

// runFetching calls run with args and fetch.
func runFetching(t *testing.T, fetch func(context.Context) ([]byte, error), args ...string) result {
	t.Helper()
	var stdout, stderr bytes.Buffer
	code := run(args, &stdout, &stderr, fetch)
	return result{code: code, stdout: stdout.String(), stderr: stderr.String()}
}

// array returns the array at key inside parent.
func array(t *testing.T, parent map[string]any, key string) []any {
	t.Helper()
	values, ok := parent[key].([]any)
	if !ok {
		t.Fatalf("no array at %q", key)
	}
	return values
}
