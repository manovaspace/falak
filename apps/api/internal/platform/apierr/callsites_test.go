package apierr

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"path/filepath"
	"strings"
	"testing"
)

// callsiteRoots are the trees scanned for error call sites, relative to this package.
var callsiteRoots = []string{"../..", "../../../cmd"}

// respondErrorCodeArg is the index of the code argument in middleware.RespondError(c, status, code, message, ...).
const respondErrorCodeArg = 2

// newCodeArg is the index of the code argument in apierr.New(status, code, message).
const newCodeArg = 1

func TestCallsitesUseCatalogCodes(t *testing.T) {
	pkgDir, err := filepath.Abs(".")
	if err != nil {
		t.Fatal(err)
	}
	var violations []string
	for _, root := range callsiteRoots {
		err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if d.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
				return nil
			}
			abs, err := filepath.Abs(path)
			if err != nil {
				return err
			}
			inApierr := filepath.Dir(abs) == pkgDir
			violations = append(violations, scanFile(t, abs, inApierr)...)
			return nil
		})
		if err != nil {
			t.Fatalf("walk %s: %v", root, err)
		}
	}
	if len(violations) > 0 {
		t.Fatalf("%d error call site(s) bypass the apierr catalog:\n%s", len(violations), strings.Join(violations, "\n"))
	}
}

// scanFile parses the file at path and reports every guard violation in it.
func scanFile(t *testing.T, path string, inApierr bool) []string {
	t.Helper()
	return scanSource(t, path, nil, inApierr)
}

// scanSource parses src (or the file at path when src is nil) and reports every
// guard violation. Each entry is "path:line: message".
func scanSource(t *testing.T, path string, src any, inApierr bool) []string {
	t.Helper()
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, path, src, parser.SkipObjectResolution)
	if err != nil {
		t.Fatalf("parse %s: %v", path, err)
	}
	var out []string
	report := func(node ast.Node, msg string) {
		out = append(out, fmt.Sprintf("%s:%d: %s", path, fset.Position(node.Pos()).Line, msg))
	}
	ast.Inspect(file, func(n ast.Node) bool {
		switch node := n.(type) {
		case *ast.CallExpr:
			if isQualifiedCall(node.Fun, "fiber", "NewError") {
				report(node, "fiber.NewError call; return apierr.New with a catalog code instead")
			}
			if idx, ok := codeArgIndex(node.Fun); ok && len(node.Args) > idx && isLiteralCode(node.Args[idx]) {
				report(node, "error code argument is a string literal; use an apierr constant")
			}
			if !inApierr && isQualifiedCall(node.Fun, "apierr", "Code") && len(node.Args) == 1 && isStringLiteral(node.Args[0]) {
				report(node, "apierr.Code conversion of a string literal outside the apierr package; use an apierr constant")
			}
		case *ast.CompositeLit:
			if isFailureType(node.Type) && hasLiteralCodeField(node) {
				report(node, "Failure literal with a string literal Code; use an apierr constant")
			}
		}
		return true
	})
	return out
}

// isQualifiedCall reports whether fun is pkg.name, such as fiber.NewError.
func isQualifiedCall(fun ast.Expr, pkg, name string) bool {
	sel, ok := fun.(*ast.SelectorExpr)
	if !ok || sel.Sel.Name != name {
		return false
	}
	x, ok := sel.X.(*ast.Ident)
	return ok && x.Name == pkg
}

// codeArgIndex returns the code argument position for the error writers the guard checks.
func codeArgIndex(fun ast.Expr) (int, bool) {
	switch f := fun.(type) {
	case *ast.Ident:
		if f.Name == "RespondError" {
			return respondErrorCodeArg, true
		}
	case *ast.SelectorExpr:
		if f.Sel.Name == "RespondError" {
			return respondErrorCodeArg, true
		}
		if isQualifiedCall(f, "apierr", "New") {
			return newCodeArg, true
		}
	}
	return 0, false
}

// isFailureType reports whether typ names Failure, bare or qualified as apierr.Failure or middleware.Failure.
func isFailureType(typ ast.Expr) bool {
	switch t := typ.(type) {
	case *ast.Ident:
		return t.Name == "Failure"
	case *ast.SelectorExpr:
		return t.Sel.Name == "Failure"
	}
	return false
}

// hasLiteralCodeField reports whether a composite literal sets its Code field to a literal code.
func hasLiteralCodeField(lit *ast.CompositeLit) bool {
	for _, elt := range lit.Elts {
		kv, ok := elt.(*ast.KeyValueExpr)
		if !ok {
			continue
		}
		key, ok := kv.Key.(*ast.Ident)
		if ok && key.Name == "Code" && isLiteralCode(kv.Value) {
			return true
		}
	}
	return false
}

// isLiteralCode reports whether expr is a string literal or apierr.Code("...") conversion of one.
func isLiteralCode(expr ast.Expr) bool {
	if isStringLiteral(expr) {
		return true
	}
	call, ok := expr.(*ast.CallExpr)
	return ok && isQualifiedCall(call.Fun, "apierr", "Code") && len(call.Args) == 1 && isStringLiteral(call.Args[0])
}

func isStringLiteral(expr ast.Expr) bool {
	lit, ok := expr.(*ast.BasicLit)
	return ok && lit.Kind == token.STRING
}

// TestCallsiteGuardDetectsViolations proves the guard reports each bad shape and
// stays quiet on the catalog-constant form. Fixtures are parsed, never built.
func TestCallsiteGuardDetectsViolations(t *testing.T) {
	const header = "package fixture\n\nimport (\n\t\"github.com/gofiber/fiber/v3\"\n\t\"x/apierr\"\n\t\"x/middleware\"\n)\n\nvar _ = fiber.StatusOK\nvar _ = apierr.InvalidBody\nvar _ = middleware.RespondError\n\n"
	tests := []struct {
		name      string
		body      string
		inApierr  bool
		wantCount int
		wantText  string
	}{
		{"fiber.NewError", `func f() { _ = fiber.NewError(400, "x") }`, false, 1, "fiber.NewError"},
		{"RespondError literal code", `func f(c fiber.Ctx) { _ = middleware.RespondError(c, 400, "x", "m") }`, false, 1, "string literal"},
		{"apierr.New literal code", `func f() { _ = apierr.New(400, "x", "m") }`, false, 1, "string literal"},
		{"apierr.Code conversion", `func f() { _ = apierr.Code("x") }`, false, 1, "apierr.Code conversion"},
		{"apierr.Code conversion inside RespondError", `func f(c fiber.Ctx) { _ = middleware.RespondError(c, 400, apierr.Code("x"), "m") }`, false, 2, "string literal"},
		{"Failure literal, address-of", `func f() { _ = &apierr.Failure{Status: 400, Code: "x"} }`, false, 1, "Failure literal"},
		{"Failure literal, value, bare type", `func f() { _ = Failure{Code: apierr.Code("x")} }`, false, 2, "Failure literal"},
		{"Failure literal, middleware", `func f() { _ = middleware.Failure{Code: "x"} }`, false, 1, "Failure literal"},
		{"catalog constant in RespondError", `func f(c fiber.Ctx) { _ = middleware.RespondError(c, 400, apierr.InvalidBody, "m") }`, false, 0, ""},
		{"catalog constant in apierr.New", `func f() { _ = apierr.New(400, apierr.InvalidBody, "m") }`, false, 0, ""},
		{"catalog constant in Failure", `func f() { _ = &apierr.Failure{Status: 400, Code: apierr.InvalidBody} }`, false, 0, ""},
		{"apierr.Code literal allowed inside apierr", `func f() { _ = apierr.Code("x") }`, true, 0, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			src := header + tt.body + "\n"
			got := scanSource(t, "fixture.go", src, tt.inApierr)
			if len(got) != tt.wantCount {
				t.Fatalf("got %d violations, want %d: %v", len(got), tt.wantCount, got)
			}
			if tt.wantCount > 0 {
				found := false
				for _, v := range got {
					found = found || strings.Contains(v, tt.wantText)
				}
				if !found {
					t.Fatalf("no violation contains %q: %v", tt.wantText, got)
				}
			}
		})
	}
}
