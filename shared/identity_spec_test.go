package shared_test

import (
	"encoding/json"
	"os"
	"slices"
	"testing"

	"github.com/massigerardi/bridgexyz-sdk/internal/testkit"
	"github.com/massigerardi/bridgexyz-sdk/shared"
)

// specArraySchema is the part of an array schema that holds the identity enums.
type specArraySchema struct {
	Items struct {
		Properties struct {
			Type struct {
				Enum []string `json:"enum"`
			} `json:"type"`
			Purposes struct {
				Items struct {
					Enum []string `json:"enum"`
				} `json:"items"`
			} `json:"purposes"`
		} `json:"properties"`
	} `json:"items"`
}

// specIdentitySchemas reads the IdentifyingInformation, IndividualDocuments
// and BusinessDocuments schemas from the vendored spec.
func specIdentitySchemas(t *testing.T) map[string]specArraySchema {
	t.Helper()
	content, err := os.ReadFile(testkit.Path(t, "spec", "bridge-openapi.json"))
	if err != nil {
		t.Fatal(err)
	}
	var spec struct {
		Components struct {
			Schemas map[string]json.RawMessage `json:"schemas"`
		} `json:"components"`
	}
	if err := json.Unmarshal(content, &spec); err != nil {
		t.Fatal(err)
	}
	schemas := map[string]specArraySchema{}
	for _, name := range []string{"IdentifyingInformation", "IndividualDocuments", "BusinessDocuments"} {
		var schema specArraySchema
		if err := json.Unmarshal(spec.Components.Schemas[name], &schema); err != nil {
			t.Fatalf("schema %s: %v", name, err)
		}
		schemas[name] = schema
	}
	return schemas
}

func TestIdentificationTypeSpecValues(t *testing.T) {
	values := specIdentitySchemas(t)["IdentifyingInformation"].Items.Properties.Type.Enum
	if len(values) == 0 {
		t.Fatal("IdentifyingInformation type enum not found in the spec")
	}
	for _, value := range values {
		if !shared.IdentificationType(value).IsKnown() {
			t.Errorf("IdentificationType(%q).IsKnown() = false, want true", value)
		}
	}
	if got := len(sharedStringConstants(t)["IdentificationType"]); got != len(values) {
		t.Errorf("IdentificationType has %d constants, want %d", got, len(values))
	}
}

func TestDocumentPurposeSpecValues(t *testing.T) {
	schemas := specIdentitySchemas(t)
	var union []string
	for _, schema := range []string{"IndividualDocuments", "BusinessDocuments"} {
		values := schemas[schema].Items.Properties.Purposes.Items.Enum
		if len(values) == 0 {
			t.Fatalf("%s purposes enum not found in the spec", schema)
		}
		for _, value := range values {
			if !slices.Contains(union, value) {
				union = append(union, value)
			}
		}
	}
	for _, value := range union {
		if !shared.DocumentPurpose(value).IsKnown() {
			t.Errorf("DocumentPurpose(%q).IsKnown() = false, want true", value)
		}
	}
	if got := len(sharedStringConstants(t)["DocumentPurpose"]); got != len(union) {
		t.Errorf("DocumentPurpose has %d constants, want %d", got, len(union))
	}
}
