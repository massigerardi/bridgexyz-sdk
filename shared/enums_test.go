package shared_test

import (
	"encoding/json"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/massigerardi/bridgexyz-sdk/internal/testkit"
	"github.com/massigerardi/bridgexyz-sdk/shared"
)

// enumCase holds the typed operations the enum tests run on one enum type.
type enumCase struct {
	isKnown func(value string) bool
	// decode unmarshals data into the enum type and returns the decoded value.
	decode func(data []byte) (value string, known bool, err error)
	// roundTrip unmarshals data into the enum type and marshals it back.
	roundTrip func(data []byte) ([]byte, error)
	// sample is a known value, upper-cased by the open-set test.
	sample string
}

type knownEnum interface {
	~string
	IsKnown() bool
}

func enumCaseOf[T knownEnum](sample T) enumCase {
	return enumCase{
		isKnown: func(value string) bool { return T(value).IsKnown() },
		decode: func(data []byte) (string, bool, error) {
			var value T
			err := json.Unmarshal(data, &value)
			return string(value), value.IsKnown(), err
		},
		roundTrip: func(data []byte) ([]byte, error) {
			var value T
			if err := json.Unmarshal(data, &value); err != nil {
				return nil, err
			}
			return json.Marshal(value)
		},
		sample: string(sample),
	}
}

// enumCases is keyed by the schema map's Go type column.
var enumCases = map[string]enumCase{
	"shared.Currency":                       enumCaseOf(shared.CurrencyUSD),
	"shared.Chain":                          enumCaseOf(shared.ChainEthereum),
	"shared.PaymentRail":                    enumCaseOf(shared.PaymentRailACH),
	"shared.Endorsement":                    enumCaseOf(shared.EndorsementSEPA),
	"shared.ChargeBearer":                   enumCaseOf(shared.ChargeBearerOUR),
	"shared.TravelRuleWalletType":           enumCaseOf(shared.TravelRuleWalletTypeHosted),
	"shared.PaymentScheme":                  enumCaseOf(shared.PaymentSchemeSEPACredit),
	"shared.TransferRailReferenceType":      enumCaseOf(shared.TransferRailReferenceTypeIMAD),
	"shared.CoBankTransferDocumentType":     enumCaseOf(shared.CoBankTransferDocumentTypeCC),
	"shared.VirtualAccountActivationStatus": enumCaseOf(shared.VirtualAccountActivationStatusActivated),
	"shared.KYCStatus":                      enumCaseOf(shared.KYCStatusApproved),
	"shared.IdentificationType":             enumCaseOf(shared.IdentificationTypePassport),
	"shared.DocumentPurpose":                enumCaseOf(shared.DocumentPurposeProofOfAddress),
}

func TestEnumSchemaMapCoverage(t *testing.T) {
	values := schemaMapSharedEnumValues(t)
	if len(values) == 0 {
		t.Fatal("no shared enum rows found in docs/SCHEMA-MAP.md")
	}
	for goType, typeValues := range values {
		test, ok := enumCases[goType]
		if !ok {
			t.Errorf("schema map type %s has no enum test entry", goType)
			continue
		}
		for _, value := range typeValues {
			if !test.isKnown(value) {
				t.Errorf("%s(%q).IsKnown() = false, want true", goType, value)
			}
		}
	}
}

// schemaMapSharedEnumValues returns the Notes values of every shared-types row
// whose Go home is shared, keyed by Go type, skipping object rows (Notes
// starting with "Object:").
func schemaMapSharedEnumValues(t *testing.T) map[string][]string {
	t.Helper()
	content, err := os.ReadFile(testkit.Path(t, "docs", "SCHEMA-MAP.md"))
	if err != nil {
		t.Fatal(err)
	}
	_, table, found := strings.Cut(string(content), "<!-- schemamap:shared-types:begin -->")
	if !found {
		t.Fatal("shared-types begin marker not found")
	}
	table, _, found = strings.Cut(table, "<!-- schemamap:shared-types:end -->")
	if !found {
		t.Fatal("shared-types end marker not found")
	}
	values := map[string][]string{}
	for line := range strings.Lines(table) {
		cells := strings.Split(strings.Trim(strings.TrimSpace(line), "|"), "|")
		if len(cells) != 5 {
			continue
		}
		goType, goHome, notes := strings.TrimSpace(cells[1]), strings.TrimSpace(cells[2]), strings.TrimSpace(cells[4])
		if goHome != "shared" || strings.HasPrefix(notes, "Object:") {
			continue
		}
		values[goType] = append(values[goType], strings.Split(notes, ", ")...)
	}
	return values
}

func TestEnumConstantDiscovery(t *testing.T) {
	constants := sharedStringConstants(t)
	if len(constants) == 0 {
		t.Fatal("no enum constants found in shared/")
	}
	for typeName, typeConstants := range constants {
		goType := "shared." + typeName
		test, ok := enumCases[goType]
		if !ok {
			t.Errorf("enum type %s has no enum test entry", goType)
			continue
		}
		for name, value := range typeConstants {
			if !strings.HasPrefix(name, typeName) {
				t.Errorf("constant %s does not start with its type name %s", name, typeName)
			}
			if !test.isKnown(value) {
				t.Errorf("%s = %q: IsKnown() = false, want true", name, value)
			}
		}
	}
	for goType := range enumCases {
		if _, ok := constants[strings.TrimPrefix(goType, "shared.")]; !ok {
			t.Errorf("enum test entry %s has no constants in shared/", goType)
		}
	}
}

// sharedStringConstants parses the non-test Go files in shared/ and returns,
// for every `type X string`, its typed constants as name to value.
func sharedStringConstants(t *testing.T) map[string]map[string]string {
	t.Helper()
	paths, err := filepath.Glob(testkit.Path(t, "shared", "*.go"))
	if err != nil {
		t.Fatal(err)
	}
	fileSet := token.NewFileSet()
	stringTypes := map[string]bool{}
	var constSpecs []*ast.ValueSpec
	for _, path := range paths {
		if strings.HasSuffix(path, "_test.go") {
			continue
		}
		file, err := parser.ParseFile(fileSet, path, nil, 0)
		if err != nil {
			t.Fatal(err)
		}
		for _, declaration := range file.Decls {
			general, ok := declaration.(*ast.GenDecl)
			if !ok {
				continue
			}
			for _, spec := range general.Specs {
				switch spec := spec.(type) {
				case *ast.TypeSpec:
					if underlying, ok := spec.Type.(*ast.Ident); ok && underlying.Name == "string" {
						stringTypes[spec.Name.Name] = true
					}
				case *ast.ValueSpec:
					if general.Tok == token.CONST {
						constSpecs = append(constSpecs, spec)
					}
				}
			}
		}
	}
	return typedConstants(t, stringTypes, constSpecs)
}

// typedConstants groups the constants declared with one of stringTypes by
// type name.
func typedConstants(t *testing.T, stringTypes map[string]bool, specs []*ast.ValueSpec) map[string]map[string]string {
	t.Helper()
	constants := map[string]map[string]string{}
	for _, spec := range specs {
		typeIdent, ok := spec.Type.(*ast.Ident)
		if !ok || !stringTypes[typeIdent.Name] {
			continue
		}
		for index, name := range spec.Names {
			literal, ok := spec.Values[index].(*ast.BasicLit)
			if !ok || literal.Kind != token.STRING {
				t.Errorf("constant %s is not a string literal", name.Name)
				continue
			}
			value, err := strconv.Unquote(literal.Value)
			if err != nil {
				t.Fatal(err)
			}
			if constants[typeIdent.Name] == nil {
				constants[typeIdent.Name] = map[string]string{}
			}
			constants[typeIdent.Name][name.Name] = value
		}
	}
	return constants
}

func TestEnumOpenSet(t *testing.T) {
	for goType, test := range enumCases {
		inputs := []string{"zzz_new_value", "suspended", "", strings.ToUpper(test.sample)}
		for _, input := range inputs {
			value, known, err := test.decode([]byte(strconv.Quote(input)))
			if err != nil {
				t.Errorf("%s: decoding %q failed: %v", goType, input, err)
				continue
			}
			if value != input {
				t.Errorf("%s: decoding %q gave %q", goType, input, value)
			}
			if known {
				t.Errorf("%s(%q).IsKnown() = true, want false", goType, input)
			}
		}
	}
}

func TestEnumByteIdentity(t *testing.T) {
	for goType, test := range enumCases {
		for _, input := range []string{`"refunded transfer"`, `"usdé"`} {
			encoded, err := test.roundTrip([]byte(input))
			if err != nil {
				t.Errorf("%s: round trip of %s failed: %v", goType, input, err)
				continue
			}
			if string(encoded) != input {
				t.Errorf("%s: %s re-encoded as %s", goType, input, encoded)
			}
		}
	}
}
