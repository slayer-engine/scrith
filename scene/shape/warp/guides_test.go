package warp_test

// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// guides are the pages whose code is a piece of an example that is run, by their way from doc/.
var guides = []string{
	"warp-authoring.md", "warp-refining-assets.md", "warp-on-gpu.md", "warp-mechanical-and-organic.md",
	"../AGENTS.md",
}

// examples are the files the guides' code is run in.
const examples = "example_*test.go"

// linesOf is what a text says, a line at a time: no blank lines, and nothing before or after
// the words on one.
func linesOf(text string) []string {
	var lines []string
	for line := range strings.Lines(text) {
		if line = strings.TrimSpace(line); line != "" {
			lines = append(lines, line)
		}
	}
	return lines
}

// unchecked is code without the three lines that follow a call and give its error back. The
// guides leave them out.
func unchecked(lines []string) []string {
	var left []string
	for at := 0; at < len(lines); at++ {
		if lines[at] == "if err != nil {" && at+2 < len(lines) && lines[at+2] == "}" {
			at += 2
			continue
		}
		left = append(left, lines[at])
	}
	return left
}

// blocksOf is every fenced block of one kind on a page: a "go" one is code, and a "text" one
// is what a program printed.
func blocksOf(page, kind string) [][]string {
	var found [][]string
	var block []string
	within := ""
	for _, line := range linesOf(page) {
		fence, fenced := strings.CutPrefix(line, "```")
		switch {
		case !fenced:
			block = append(block, line)
		case within == "":
			within, block = fence, nil
		default:
			if within == kind {
				found = append(found, block)
			}
			within = ""
		}
	}
	return found
}

// runsIn is whether a block's lines come one after another somewhere in a file.
func runsIn(block, file []string) bool {
	for at := 0; at+len(block) <= len(file); at++ {
		if slices.Equal(file[at:at+len(block)], block) {
			return true
		}
	}
	return false
}

// strayOf is the first line of each block on a page that no file of examples has: code that
// isn't run, or words that no example prints.
func strayOf(page string, files []string) []string {
	run := make([][]string, len(files))
	for index, file := range files {
		run[index] = unchecked(linesOf(file))
	}
	var stray []string
	look := func(kind, before string) {
		for _, block := range blocksOf(page, kind) {
			for index := range block {
				block[index] = before + block[index]
			}
			if !slices.ContainsFunc(run, func(file []string) bool { return runsIn(block, file) }) {
				stray = append(stray, block[0])
			}
		}
	}
	look("go", "")
	look("text", "// ") // as it stands under an example's Output
	return stray
}

// TestTheGuidesShowWhatIsRun
//
//	tests: NewCurve, NewSweep, NewTube, NewDifference, NewCoonsShell, NewSmoothUnion
//	behaviour: every piece of code in the guides, and all it prints, is in an example that is run
//	added: 2026-12-28
//
//	ft:id=warp.guides.show_what_is_run
//	ft:role=correctness
//	ft:inputs=fixture:doc
//	ft:constraints=deterministic
//	ft:objective=none
func TestTheGuidesShowWhatIsRun(t *testing.T) {
	t.Parallel()
	names, err := filepath.Glob(examples)
	if err != nil || len(names) == 0 {
		t.Fatalf("no examples: %v", err)
	}
	files := make([]string, len(names))
	for index, name := range names {
		raw, err := os.ReadFile(name)
		if err != nil {
			t.Fatal(err)
		}
		files[index] = string(raw)
	}
	for _, name := range guides {
		raw, err := os.ReadFile(filepath.Join("..", "..", "..", "doc", name))
		if err != nil {
			t.Fatal(err)
		}
		if len(blocksOf(string(raw), "go")) == 0 {
			t.Errorf("%s: there's no code on it", name)
		}
		for _, stray := range strayOf(string(raw), files) {
			t.Errorf("%s: no example has the piece that begins %q", name, stray)
		}
	}
}

// TestAGuideThatHasDriftedIsCaught
//
//	tests: NewCurve, NewSweep, NewTube, NewDifference, NewCoonsShell, NewSmoothUnion
//	behaviour: code on a page that no example runs is found, and so are words that none prints
//	anti-test of: TestTheGuidesShowWhatIsRun
//	added: 2026-12-28
//
//	ft:id=warp.guides.drift_is_caught
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAGuideThatHasDriftedIsCaught(t *testing.T) {
	t.Parallel()
	file := []string{"one, err := first()\n\tif err != nil {\n\t\treturn err\n\t}\n\n" +
		"\ttwo, err := second(one)\n\t// Output:\n\t// 2"}
	for name, each := range map[string]struct {
		page  string
		stray []string
	}{
		"as it is run":        {"```go\none, err := first()\ntwo, err := second(one)\n```\n```text\n2\n```", nil},
		"another number":      {"```go\ntwo, err := second(1)\n```", []string{"two, err := second(1)"}},
		"a line left out":     {"```go\none, err := first()\n// Output:\n```", []string{"one, err := first()"}},
		"something not said":  {"```text\n3\n```", []string{"// 3"}},
		"no kind, so no code": {"```\nthree := 3\n```", nil},
	} {
		if got := strayOf(each.page, file); !slices.Equal(got, each.stray) {
			t.Errorf("%s: %q", name, got)
		}
	}
}
