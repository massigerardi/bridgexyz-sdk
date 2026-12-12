package bridge

import (
	"go/ast"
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

// godocSkippedDirectories are the module-root directories the godoc walk
// ignores: they hold no SDK code.
var godocSkippedDirectories = []string{"factory", "testdata", ".planning", ".git", "spec"}

func TestExportedIdentifiersHaveGodoc(t *testing.T) {
	root, err := testkit.Root()
	if err != nil {
		t.Fatal(err)
	}
	missing, err := moduleGodocGaps(root)
	if err != nil {
		t.Fatal(err)
	}
	for _, gap := range missing {
		t.Errorf("%s", gap)
	}
}

func TestGodocGaps(t *testing.T) {
	source := `package sample

type Documented struct {
	// Name is documented.
	Name string
	Trailing int // Trailing is documented.
	Bare bool
	embedded
}

// Methods is documented.
type Methods interface {
	// Run is documented.
	Run()
	Stop()
}

func Exported() {}

func (Documented) Method() {}

func (hidden) Method() {}

// Group is documented.
const (
	GroupA = 1
	GroupB = 2
)

var (
	Loose = 1
)
`
	fileSet := token.NewFileSet()
	file, err := parser.ParseFile(fileSet, "sample.go", source, parser.ParseComments)
	if err != nil {
		t.Fatal(err)
	}
	got := fileGodocGaps(fileSet, file)
	want := []string{
		"sample.go:3: type Documented has no doc comment",
		"sample.go:7: field Documented.Bare has no doc comment",
		"sample.go:15: method Methods.Stop has no doc comment",
		"sample.go:18: func Exported has no doc comment",
		"sample.go:20: method Documented.Method has no doc comment",
		"sample.go:31: Loose has no doc comment",
	}
	if !slices.Equal(got, want) {
		t.Errorf("fileGodocGaps() = %q, want %q", got, want)
	}
}

// moduleGodocGaps parses every non-test Go file under root and returns each
// exported identifier without a doc comment and each package without a
// package comment, as "file:line: ..." with paths relative to root.
func moduleGodocGaps(root string) ([]string, error) {
	var gaps []string
	packageDocumented := map[string]bool{}
	fileSet := token.NewFileSet()
	err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() {
			if path != root && slices.Contains(godocSkippedDirectories, entry.Name()) {
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return nil
		}
		relative, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		file, err := parser.ParseFile(fileSet, filepath.ToSlash(relative), nil, parser.ParseComments)
		if err != nil {
			return err
		}
		directory := filepath.ToSlash(filepath.Dir(relative))
		packageDocumented[directory] = packageDocumented[directory] || file.Doc != nil
		gaps = append(gaps, fileGodocGaps(fileSet, file)...)
		return nil
	})
	for _, directory := range slices.Sorted(maps.Keys(packageDocumented)) {
		if !packageDocumented[directory] {
			gaps = append(gaps, directory+": package has no package comment")
		}
	}
	return gaps, err
}

// fileGodocGaps returns the exported identifiers of one file that have no doc
// comment, in source order.
func fileGodocGaps(fileSet *token.FileSet, file *ast.File) []string {
	var gaps []string
	report := func(node ast.Node, description string) {
		position := fileSet.Position(node.Pos())
		gaps = append(gaps, position.Filename+":"+strconv.Itoa(position.Line)+": "+description+" has no doc comment")
	}
	for _, declaration := range file.Decls {
		switch declaration := declaration.(type) {
		case *ast.FuncDecl:
			funcGap(declaration, report)
		case *ast.GenDecl:
			for _, spec := range declaration.Specs {
				specGaps(declaration, spec, report)
			}
		}
	}
	return gaps
}

// funcGap reports an exported func, or an exported method of an exported
// type, without a doc comment.
func funcGap(declaration *ast.FuncDecl, report func(ast.Node, string)) {
	if !declaration.Name.IsExported() || declaration.Doc != nil {
		return
	}
	if declaration.Recv == nil {
		report(declaration, "func "+declaration.Name.Name)
		return
	}
	receiver := receiverTypeName(declaration.Recv.List[0].Type)
	if ast.IsExported(receiver) {
		report(declaration, "method "+receiver+"."+declaration.Name.Name)
	}
}

// receiverTypeName returns the type name of a receiver, without pointer or
// type parameters.
func receiverTypeName(expression ast.Expr) string {
	switch expression := expression.(type) {
	case *ast.StarExpr:
		return receiverTypeName(expression.X)
	case *ast.IndexExpr:
		return receiverTypeName(expression.X)
	case *ast.IndexListExpr:
		return receiverTypeName(expression.X)
	case *ast.Ident:
		return expression.Name
	}
	return ""
}

// specGaps reports the exported names of one type, const or var spec without
// a doc comment. A spec inside a documented group counts as documented, and so
// does a trailing line comment on a const or var.
func specGaps(declaration *ast.GenDecl, spec ast.Spec, report func(ast.Node, string)) {
	groupDocumented := declaration.Doc != nil
	switch spec := spec.(type) {
	case *ast.TypeSpec:
		if !spec.Name.IsExported() {
			return
		}
		if !groupDocumented && spec.Doc == nil {
			report(spec, "type "+spec.Name.Name)
		}
		memberGaps(spec.Name.Name, spec.Type, report)
	case *ast.ValueSpec:
		if groupDocumented || spec.Doc != nil || spec.Comment != nil {
			return
		}
		for _, name := range spec.Names {
			if name.IsExported() {
				report(name, name.Name)
			}
		}
	}
}

// memberGaps reports the exported fields of a struct type, or the exported
// methods of an interface type, that have neither a doc comment nor a trailing
// line comment. Embedded fields are exempt.
func memberGaps(typeName string, expression ast.Expr, report func(ast.Node, string)) {
	var members *ast.FieldList
	kind := "field"
	switch expression := expression.(type) {
	case *ast.StructType:
		members = expression.Fields
	case *ast.InterfaceType:
		members = expression.Methods
		kind = "method"
	default:
		return
	}
	for _, member := range members.List {
		if member.Doc != nil || member.Comment != nil {
			continue
		}
		for _, name := range member.Names {
			if name.IsExported() {
				report(name, kind+" "+typeName+"."+name.Name)
			}
		}
	}
}
