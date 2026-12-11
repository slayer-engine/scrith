package thing

import (
	"fmt"
	"strings"
	"testing"
)

// TestShippedPicksReadAndAKnownNameIsFound
//
//	tests: readPicks, pick
//	behaviour: the shipped picks.yaml reads, and a name in it gives its number
//	anti-test of: TestBrokenPicksIdentifyTheAuthoringFault
//	added: 2026-12-10
func TestShippedPicksReadAndAKnownNameIsFound(t *testing.T) {
	const known = "glass-index" // the first pick of the shipped book
	readPicks(picksRaw)
	if got := pick(known); !(got > unity) {
		t.Errorf("the pick %q is %v, want a refractive index above one", known,
			got)
	}
}

// TestBrokenPicksIdentifyTheAuthoringFault
//
//	tests: readPicks, pick
//	behaviour: a broken picks file, or a name not in it, stops by name
//	added: 2026-12-03
//
// Bad embedded material settings fail with a useful startup diagnostic.
func TestBrokenPicksIdentifyTheAuthoringFault(t *testing.T) {
	const missing = "missing-test-pick"
	for _, check := range []struct {
		name, diagnostic string
		load             func()
	}{
		{"broken file", "picks.yaml", func() { readPicks([]byte("[")) }},
		{"absent name", missing, func() { pick(missing) }},
	} {
		t.Run(check.name, func(t *testing.T) {
			defer func() {
				got := recover()
				if !strings.Contains(fmt.Sprint(got), check.diagnostic) {
					t.Errorf("panic = %v, want diagnostic containing %q", got, check.diagnostic)
				}
			}()
			check.load()
		})
	}
}
