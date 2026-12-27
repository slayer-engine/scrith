package medium

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"strings"
	"testing"
)

// TestPublicFunctionsHaveDocumentation checks that every public function
// in this package, which a scene calls when it builds its own geometry and
// media, has a Go documentation comment that starts with its name.
func TestPublicFunctionsHaveDocumentation(t *testing.T) {
	entries, err := os.ReadDir(".")
	if err != nil {
		t.Fatal(err)
	}
	found := 0
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".go") ||
			strings.HasSuffix(entry.Name(), "_test.go") {
			continue
		}
		file, err := parser.ParseFile(token.NewFileSet(), entry.Name(), nil, parser.ParseComments)
		if err != nil {
			t.Fatalf("%s: %v", entry.Name(), err)
		}
		for _, declaration := range file.Decls {
			function, ok := declaration.(*ast.FuncDecl)
			if !ok || function.Recv != nil || !function.Name.IsExported() {
				continue
			}
			found++
			if function.Doc == nil || !strings.HasPrefix(function.Doc.Text(), function.Name.Name+" ") {
				t.Errorf("%s: public function %s needs a Go documentation comment",
					entry.Name(), function.Name.Name)
			}
		}
	}
	if found == 0 {
		t.Fatal("no public functions were inspected")
	}
}
