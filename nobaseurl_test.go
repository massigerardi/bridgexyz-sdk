package bridge

import (
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/massigerardi/bridgexyz-sdk/internal/testkit"
)

func TestNoBaseURLOption(t *testing.T) {
	root, err := testkit.Root()
	if err != nil {
		t.Fatal(err)
	}
	var optionConstructors []string
	fileSet := token.NewFileSet()
	err = filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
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
		file, err := parser.ParseFile(fileSet, path, nil, 0)
		if err != nil {
			return err
		}
		for _, name := range exportedNames(file) {
			if strings.Contains(strings.ToLower(name), "baseurl") {
				t.Errorf("%s: exported identifier %s names a base URL", path, name)
			}
		}
		if filepath.Dir(path) == root {
			optionConstructors = append(optionConstructors, optionConstructorNames(file)...)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	slices.Sort(optionConstructors)
	if want := []string{"WithHTTPClient", "WithSandbox"}; !slices.Equal(optionConstructors, want) {
		t.Errorf("Option constructors = %v, want %v", optionConstructors, want)
	}
}

// exportedNames returns the exported funcs, methods, types, consts, vars,
// struct fields and interface methods declared in file.
func exportedNames(file *ast.File) []string {
	var names []string
	addExported := func(identifiers ...*ast.Ident) {
		for _, identifier := range identifiers {
			if identifier.IsExported() {
				names = append(names, identifier.Name)
			}
		}
	}
	ast.Inspect(file, func(node ast.Node) bool {
		switch declaration := node.(type) {
		case *ast.FuncDecl:
			addExported(declaration.Name)
		case *ast.TypeSpec:
			addExported(declaration.Name)
		case *ast.ValueSpec:
			addExported(declaration.Names...)
		case *ast.Field:
			addExported(declaration.Names...)
		}
		return true
	})
	return names
}

// optionConstructorNames returns the exported top-level funcs in file that
// return an Option.
func optionConstructorNames(file *ast.File) []string {
	var names []string
	for _, declaration := range file.Decls {
		function, ok := declaration.(*ast.FuncDecl)
		if !ok || function.Recv != nil || !function.Name.IsExported() || function.Type.Results == nil {
			continue
		}
		for _, result := range function.Type.Results.List {
			if identifier, ok := result.Type.(*ast.Ident); ok && identifier.Name == "Option" {
				names = append(names, function.Name.Name)
				break
			}
		}
	}
	return names
}
