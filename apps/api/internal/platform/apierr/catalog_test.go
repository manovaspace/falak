package apierr

import (
	"go/ast"
	"go/parser"
	"go/token"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
)

// TestCatalogConstantsMatchAll parses every codes_*.go file and requires the
// values of all Code constants to equal All() exactly. A constant that no
// module list includes shows up as missing from All().
func TestCatalogConstantsMatchAll(t *testing.T) {
	files, err := filepath.Glob("codes_*.go")
	if err != nil {
		t.Fatal(err)
	}
	if len(files) == 0 {
		t.Fatal("no codes_*.go files found")
	}

	fset := token.NewFileSet()
	constValues := map[string][]string{} // value -> constant names carrying it
	for _, path := range files {
		file, err := parser.ParseFile(fset, path, nil, parser.SkipObjectResolution)
		if err != nil {
			t.Fatalf("parse %s: %v", path, err)
		}
		for _, decl := range file.Decls {
			gen, ok := decl.(*ast.GenDecl)
			if !ok || gen.Tok != token.CONST {
				continue
			}
			var typ ast.Expr // Go repeats the type of the previous spec in a const group.
			for _, spec := range gen.Specs {
				vs := spec.(*ast.ValueSpec)
				if vs.Type != nil {
					typ = vs.Type
				}
				if !isIdentNamed(typ, "Code") {
					continue
				}
				for i, name := range vs.Names {
					if i >= len(vs.Values) {
						t.Fatalf("%s: const %s of type Code has no value", path, name.Name)
					}
					lit, ok := vs.Values[i].(*ast.BasicLit)
					if !ok || lit.Kind != token.STRING {
						t.Fatalf("%s: const %s of type Code is not a string literal", path, name.Name)
					}
					value, err := strconv.Unquote(lit.Value)
					if err != nil {
						t.Fatalf("%s: const %s: %v", path, name.Name, err)
					}
					constValues[value] = append(constValues[value], name.Name)
				}
			}
		}
	}

	var duplicates []string
	for value, names := range constValues {
		if len(names) > 1 {
			duplicates = append(duplicates, value+" ("+strings.Join(names, ", ")+")")
		}
	}
	if len(duplicates) > 0 {
		slices.Sort(duplicates)
		t.Fatalf("Code constants share a value: %s", strings.Join(duplicates, "; "))
	}

	var missing, extra []string
	catalog := map[string]bool{}
	for _, code := range All() {
		catalog[string(code)] = true
		if _, ok := constValues[string(code)]; !ok {
			extra = append(extra, string(code))
		}
	}
	for value, names := range constValues {
		if !catalog[value] {
			missing = append(missing, value+" ("+strings.Join(names, ", ")+")")
		}
	}
	if len(missing) > 0 || len(extra) > 0 {
		slices.Sort(missing)
		slices.Sort(extra)
		t.Fatalf("Code constants do not equal All(): constants missing from All(): [%s]; All() entries without a constant: [%s]",
			strings.Join(missing, ", "), strings.Join(extra, ", "))
	}
}

func isIdentNamed(expr ast.Expr, name string) bool {
	ident, ok := expr.(*ast.Ident)
	return ok && ident.Name == name
}
