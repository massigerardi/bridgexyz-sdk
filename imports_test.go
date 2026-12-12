package bridge

import (
	"go/parser"
	"go/token"
	"io/fs"
	"maps"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/massigerardi/bridgexyz-sdk/internal/testkit"
)

// modulePath is the import path of the module root.
const modulePath = "github.com/massigerardi/bridgexyz-sdk"

// servicePackages are the 12 packages that mirror Bridge's docs groups.
var servicePackages = []string{
	"customers", "associatedpersons", "kyclinks", "externalaccounts",
	"wallets", "virtualaccounts", "transfers", "liquidationaddresses",
	"staticmemos", "prefundedaccounts", "exchangerates", "webhooks",
}

// importRule reports whether a package may import the module package at the
// given path relative to the module root.
type importRule func(imported string) bool

// allowOnly returns a rule that accepts exactly the listed relative paths.
func allowOnly(allowed ...string) importRule {
	return func(imported string) bool { return slices.Contains(allowed, imported) }
}

// rootRule lets the root package import any module package except the
// inbound webhook packages, which integrators import directly.
func rootRule(imported string) bool {
	return imported != "webhook" && imported != "webhook/webhooktest"
}

// examplesPrefix marks the only package family matched by prefix.
const examplesPrefix = "examples/"

// examplesRule lets examples import the root, shared, the services and the
// .env.test loader.
var examplesRule = allowOnly(append([]string{"", "shared", "internal/dotenv"}, servicePackages...)...)

// layout maps every planned package, by path relative to the module root
// ("" is the root package), to the module packages it may import. It is the
// table AGENTS.md documents under Architecture rules. Only non-test files are
// checked: _test.go files are exempt by design, so tests in any package may
// import internal/testkit, internal/fakeserver and internal/sandboxtest.
var layout = buildLayout()

func buildLayout() map[string]importRule {
	rules := map[string]importRule{
		"":                           rootRule,
		"shared":                     allowOnly(),
		"internal/transport":         allowOnly("shared"),
		"internal/request":           allowOnly("shared"),
		"internal/pagination":        allowOnly("shared"),
		"internal/testkit":           allowOnly("shared"),
		"internal/dotenv":            allowOnly(),
		"internal/schemamap":         allowOnly(),
		"internal/cmd/scrubfixtures": allowOnly(),
		"internal/fakeserver":        allowOnly("internal/testkit"),
		"internal/sandboxtest":       allowOnly("shared", "internal/transport", "internal/dotenv", "internal/testkit"),
		"internal/cmd/specdrift":     allowOnly("internal/schemamap"),
		"webhook":                    allowOnly("shared"),
		"webhook/webhooktest":        allowOnly("webhook", "shared"),
	}
	serviceRule := allowOnly("shared", "internal/transport", "internal/request", "internal/pagination")
	for _, service := range servicePackages {
		rules[service] = serviceRule
	}
	return rules
}

// relativePath strips the module path from a module-internal import path.
func relativePath(importPath string) string {
	if importPath == modulePath {
		return ""
	}
	return strings.TrimPrefix(importPath, modulePath+"/")
}

// ruleFor returns the import rule of the package at the relative path, or
// false when the layout does not classify it.
func ruleFor(relative string) (importRule, bool) {
	if rule, ok := layout[relative]; ok {
		return rule, true
	}
	if strings.HasPrefix(relative, examplesPrefix) {
		return examplesRule, true
	}
	return nil, false
}

// importViolations returns the sorted layout violations of the package at
// packagePath, given its module-internal imports (full import paths).
func importViolations(packagePath string, imports []string) []string {
	rule, ok := ruleFor(relativePath(packagePath))
	if !ok {
		return []string{packagePath + ": unclassified package, add it to the layout in imports_test.go and AGENTS.md"}
	}
	var violations []string
	for _, imported := range imports {
		if !rule(relativePath(imported)) {
			violations = append(violations, packagePath+" imports "+imported+", which the layout does not allow")
		}
	}
	slices.Sort(violations)
	return violations
}

func TestImportViolations(t *testing.T) {
	cases := []struct {
		name        string
		packagePath string
		imports     []string
		want        []string
	}{
		{
			name:        "shared imports transport",
			packagePath: modulePath + "/shared",
			imports:     []string{modulePath + "/internal/transport"},
			want:        []string{modulePath + "/shared imports " + modulePath + "/internal/transport, which the layout does not allow"},
		},
		{
			name:        "webhook imports webhooks",
			packagePath: modulePath + "/webhook",
			imports:     []string{modulePath + "/webhooks"},
			want:        []string{modulePath + "/webhook imports " + modulePath + "/webhooks, which the layout does not allow"},
		},
		{
			name:        "webhook imports shared",
			packagePath: modulePath + "/webhook",
			imports:     []string{modulePath + "/shared"},
		},
		{
			name:        "service imports service",
			packagePath: modulePath + "/customers",
			imports:     []string{modulePath + "/shared", modulePath + "/transfers"},
			want:        []string{modulePath + "/customers imports " + modulePath + "/transfers, which the layout does not allow"},
		},
		{
			name:        "unclassified package",
			packagePath: modulePath + "/misc",
			imports:     []string{modulePath + "/shared"},
			want:        []string{modulePath + "/misc: unclassified package, add it to the layout in imports_test.go and AGENTS.md"},
		},
		{
			name:        "transporttest is not matched by the transport rule",
			packagePath: modulePath + "/internal/transporttest",
			want:        []string{modulePath + "/internal/transporttest: unclassified package, add it to the layout in imports_test.go and AGENTS.md"},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := importViolations(tc.packagePath, tc.imports)
			if !slices.Equal(got, tc.want) {
				t.Errorf("importViolations(%q, %q) = %q, want %q", tc.packagePath, tc.imports, got, tc.want)
			}
		})
	}
}

func TestImportDirection(t *testing.T) {
	root, err := testkit.Root()
	if err != nil {
		t.Fatal(err)
	}
	packages, err := moduleImports(root)
	if err != nil {
		t.Fatal(err)
	}
	if len(packages) == 0 {
		t.Fatal("found no Go packages under the module root")
	}
	for _, packagePath := range slices.Sorted(maps.Keys(packages)) {
		for _, violation := range importViolations(packagePath, packages[packagePath]) {
			t.Errorf("%s", violation)
		}
	}
}

// moduleImports parses every non-test Go file under root and returns each
// package's sorted, de-duplicated module-internal imports, keyed by import path.
func moduleImports(root string) (map[string][]string, error) {
	packages := map[string][]string{}
	fileSet := token.NewFileSet()
	err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() {
			if path != root && skipDirectory(entry.Name()) {
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return nil
		}
		file, err := parser.ParseFile(fileSet, path, nil, parser.ImportsOnly)
		if err != nil {
			return err
		}
		packagePath, err := importPathOf(root, filepath.Dir(path))
		if err != nil {
			return err
		}
		imports := packages[packagePath]
		for _, spec := range file.Imports {
			imported, err := strconv.Unquote(spec.Path.Value)
			if err != nil {
				return err
			}
			if isModuleImport(imported) && !slices.Contains(imports, imported) {
				imports = append(imports, imported)
			}
		}
		slices.Sort(imports)
		packages[packagePath] = imports
		return nil
	})
	return packages, err
}

// skipDirectory reports whether the walk ignores a directory with this name.
func skipDirectory(name string) bool {
	return name == "testdata" || name == "vendor" || strings.HasPrefix(name, ".") || strings.HasPrefix(name, "_")
}

// importPathOf maps a directory under root to its import path.
func importPathOf(root, directory string) (string, error) {
	relative, err := filepath.Rel(root, directory)
	if err != nil {
		return "", err
	}
	if relative == "." {
		return modulePath, nil
	}
	return modulePath + "/" + filepath.ToSlash(relative), nil
}

// isModuleImport reports whether an import path belongs to this module.
func isModuleImport(importPath string) bool {
	return importPath == modulePath || strings.HasPrefix(importPath, modulePath+"/")
}
