package warp

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// exportedWarpSymbols parses all non-test Go files in this package and collects
// every exported top-level type, function, constant, and variable name.
func exportedWarpSymbols(t *testing.T) map[string]bool {
	t.Helper()
	entries, err := os.ReadDir(".")
	if err != nil {
		t.Fatalf("read warp directory: %v", err)
	}
	fset := token.NewFileSet()
	exports := make(map[string]bool)
	for _, entry := range entries {
		name := entry.Name()
		if entry.IsDir() || !strings.HasSuffix(name, ".go") ||
			strings.HasSuffix(name, "_test.go") {
			continue
		}
		file, err := parser.ParseFile(fset, name, nil, 0)
		if err != nil {
			t.Fatalf("parse %s: %v", name, err)
		}
		for _, decl := range file.Decls {
			switch d := decl.(type) {
			case *ast.FuncDecl:
				if d.Recv == nil && d.Name.IsExported() {
					exports[d.Name.Name] = true
				}
				if d.Recv != nil && d.Name.IsExported() {
					if recv := recvTypeName(d.Recv); recv != "" {
						exports[recv+"."+d.Name.Name] = true
					}
				}
			case *ast.GenDecl:
				for _, spec := range d.Specs {
					switch s := spec.(type) {
					case *ast.TypeSpec:
						if s.Name.IsExported() {
							exports[s.Name.Name] = true
						}
					case *ast.ValueSpec:
						for _, ident := range s.Names {
							if ident.IsExported() {
								exports[ident.Name] = true
							}
						}
					}
				}
			}
		}
	}
	return exports
}

func recvTypeName(list *ast.FieldList) string {
	if len(list.List) == 0 {
		return ""
	}
	expr := list.List[0].Type
	if star, ok := expr.(*ast.StarExpr); ok {
		expr = star.X
	}
	if ident, ok := expr.(*ast.Ident); ok {
		return ident.Name
	}
	return ""
}

var warpSymbolPattern = regexp.MustCompile("`warp\\.([A-Z][A-Za-z0-9_]*(?:\\.[A-Z][A-Za-z0-9_]*)?)`")

func verifyPromptSymbols(doc string, exports map[string]bool) []string {
	matches := warpSymbolPattern.FindAllStringSubmatch(doc, -1)
	var missing []string
	for _, m := range matches {
		sym := m[1]
		if !exports[sym] {
			missing = append(missing, sym)
		}
	}
	return missing
}

// TestSculptingPromptsMatchExportedWarpSymbols
//
//	tests: NewCoonsShell, NewProfileSweep, NewTube, NewSolidGroup, ProbeSeat, CheckEnvelope
//	behaviour: every warp symbol cited in doc/sculpting-prompts.md matches a live exported declaration
//	added: 2026-12-12
func TestSculptingPromptsMatchExportedWarpSymbols(t *testing.T) {
	exports := exportedWarpSymbols(t)
	path := filepath.Join("..", "..", "..", "doc", "sculpting-prompts.md")
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	if !warpSymbolPattern.Match(raw) {
		t.Fatalf("%s cites no backticked warp.* symbols", path)
	}
	if missing := verifyPromptSymbols(string(raw), exports); len(missing) > 0 {
		t.Fatalf("%s cites unexported or nonexistent warp symbols: %v", path, missing)
	}
}

// TestPromptSymbolCheckerCatchesDriftedWarpName
//
//	tests: NewCoonsShell, NewProfileSweep, NewTube, NewSolidGroup, ProbeSeat, CheckEnvelope
//	behaviour: a prompt citing a nonexistent warp symbol is flagged as drifted by the symbol checker
//	anti-test of: TestSculptingPromptsMatchExportedWarpSymbols
//	added: 2026-12-12
func TestPromptSymbolCheckerCatchesDriftedWarpName(t *testing.T) {
	exports := exportedWarpSymbols(t)
	missing := verifyPromptSymbols("Use `warp.GhostPrimitive` to build a car.", exports)
	if len(missing) != 1 || missing[0] != "GhostPrimitive" {
		t.Fatalf("expected [GhostPrimitive] missing, got %v", missing)
	}
}
