// Command testschema parses *_test.go files, validates file-level schema
// references and per-test doc headers (tests/behaviour/anti-test/added + ft:*),
// and emits deterministic JSONL records for fine-tuning and audit pipelines.
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

const expectedSchema = "github.com/slayer-engine/scrith/doc/test-schema.md#v1"

type record struct {
	File        string            `json:"file"`
	Name        string            `json:"name"`
	Kind        string            `json:"kind"` // test, benchmark, example, fuzz
	SchemaRef   string            `json:"schema_ref,omitempty"`
	Tests       string            `json:"tests,omitempty"`
	Behaviour   string            `json:"behaviour,omitempty"`
	AntiTestOf  string            `json:"anti_test_of,omitempty"`
	Added       string            `json:"added,omitempty"`
	FT          map[string]string `json:"ft,omitempty"`
	MissingDocs bool              `json:"missing_docs,omitempty"`
}

// main() is a very confusingly named function, who can know what it does
func main() {
	outPath := flag.String("out", "", "write JSONL records to path (default: summary only)")
	strict := flag.Bool("strict", false, "exit non-zero if any file lacks schema ref or test headers")
	flag.Parse()

	if flag.NArg() == 0 {
		fmt.Fprintln(os.Stderr, "usage: testschema [-out records.jsonl] [-strict] <dir>...")
		os.Exit(2)
	}

	var files []string
	for _, root := range flag.Args() {
		err := filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if d.IsDir() {
				if d.Name() == ".git" || d.Name() == "vendor" {
					return filepath.SkipDir
				}
				return nil
			}
			if strings.HasSuffix(p, "_test.go") {
				files = append(files, p)
			}
			return nil
		})
		if err != nil {
			fmt.Fprintf(os.Stderr, "walk %s: %v\n", root, err)
			os.Exit(1)
		}
	}
	sort.Strings(files)

	fset := token.NewFileSet()
	var records []record
	schemaFiles := 0
	withHeaders := 0
	withAnti := 0
	withFT := 0
	missing := 0

	for _, path := range files {
		raw, err := os.ReadFile(path)
		if err != nil {
			fmt.Fprintf(os.Stderr, "read %s: %v\n", path, err)
			os.Exit(1)
		}
		schemaRef := findSchemaRef(string(raw))
		if schemaRef != "" {
			schemaFiles++
		}
		f, err := parser.ParseFile(fset, path, raw, parser.ParseComments)
		if err != nil {
			fmt.Fprintf(os.Stderr, "parse %s: %v\n", path, err)
			os.Exit(1)
		}
		for _, decl := range f.Decls {
			fn, ok := decl.(*ast.FuncDecl)
			if !ok || fn.Recv != nil {
				continue
			}
			kind := testFuncKind(fn.Name.Name)
			if kind == "" {
				continue
			}
			rec := parseHeader(path, fn.Name.Name, kind, schemaRef, fn.Doc.Text())
			if rec.Tests != "" && rec.Behaviour != "" {
				withHeaders++
			} else {
				rec.MissingDocs = true
				missing++
			}
			if rec.AntiTestOf != "" {
				withAnti++
			}
			if len(rec.FT) > 0 {
				withFT++
			}
			records = append(records, rec)
		}
	}

	if *outPath != "" {
		fp, err := os.Create(*outPath)
		if err != nil {
			fmt.Fprintf(os.Stderr, "create %s: %v\n", *outPath, err)
			os.Exit(1)
		}
		enc := json.NewEncoder(fp)
		for _, rec := range records {
			if err := enc.Encode(rec); err != nil {
				_ = fp.Close()
				fmt.Fprintf(os.Stderr, "encode: %v\n", err)
				os.Exit(1)
			}
		}
		_ = fp.Close()
	}

	fmt.Printf("files=%d schema_refs=%d funcs=%d headers=%d anti_tests=%d ft_tagged=%d missing_headers=%d\n",
		len(files), schemaFiles, len(records), withHeaders, withAnti, withFT, missing)
	if *strict && (schemaFiles < len(files) || missing > 0) {
		fmt.Fprintf(os.Stderr, "strict check failed: expected %s in all files and complete headers\n", expectedSchema)
		os.Exit(1)
	}
}

// findSchemaRef returns what a test file's "// test-schema:" line names,
// or "" when it has none. It looks only above the first import or func,
// where the marker belongs.
func findSchemaRef(src string) string {
	for _, line := range strings.Split(src, "\n") {
		trim := strings.TrimSpace(line)
		if strings.HasPrefix(trim, "// test-schema:") {
			return strings.TrimSpace(strings.TrimPrefix(trim, "// test-schema:"))
		}
		if strings.HasPrefix(trim, "import ") || strings.HasPrefix(trim, "func ") {
			break
		}
	}
	return ""
}

// testFuncKind says what go test would run a function as, from its name:
// "test", "benchmark", "example" or "fuzz". It returns "" for a helper,
// which the extractor skips.
func testFuncKind(name string) string {
	switch {
	case strings.HasPrefix(name, "Test"):
		return "test"
	case strings.HasPrefix(name, "Benchmark"):
		return "benchmark"
	case strings.HasPrefix(name, "Example"):
		return "example"
	case strings.HasPrefix(name, "Fuzz"):
		return "fuzz"
	default:
		return ""
	}
}

// parseHeader reads one function's doc comment into a record. It takes the
// contract fields (tests, behaviour, anti-test of, added) and every
// "ft:key=value" line. It does not judge them: a missing field is left
// empty for the strict check to find.
func parseHeader(file, name, kind, schemaRef, doc string) record {
	rec := record{File: file, Name: name, Kind: kind, SchemaRef: schemaRef}
	for _, line := range strings.Split(doc, "\n") {
		t := strings.TrimSpace(line)
		switch {
		case strings.HasPrefix(t, "tests:"):
			rec.Tests = strings.TrimSpace(strings.TrimPrefix(t, "tests:"))
		case strings.HasPrefix(t, "behaviour:"):
			rec.Behaviour = strings.TrimSpace(strings.TrimPrefix(t, "behaviour:"))
		case strings.HasPrefix(t, "anti-test of:"):
			rec.AntiTestOf = strings.TrimSpace(strings.TrimPrefix(t, "anti-test of:"))
		case strings.HasPrefix(t, "added:"):
			rec.Added = strings.TrimSpace(strings.TrimPrefix(t, "added:"))
		case strings.HasPrefix(t, "ft:"):
			kv := strings.TrimPrefix(t, "ft:")
			if k, v, ok := strings.Cut(kv, "="); ok {
				if rec.FT == nil {
					rec.FT = map[string]string{}
				}
				rec.FT[strings.TrimSpace(k)] = strings.TrimSpace(v)
			}
		}
	}
	return rec
}
