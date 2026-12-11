package autopopulate

import "testing"

// limit is one authored number of the selection policy, in the file's
// own shape.
func limit(name, value string) string {
	return "  - name: " + name + "\n    value: " + value +
		"\n    says: a limit\n    kind: picked\n    by: a test\n"
}

// TestDefaultBudgetRefusesABrokenPolicy
//
//	tests: DefaultBudget
//	behaviour: a policy that is no file, lacks a limit or states a bad one is refused
//	added: 2026-12-10
func TestDefaultBudgetRefusesABrokenPolicy(t *testing.T) {
	defer func(kept []byte) { policyRaw = kept }(policyRaw)
	head := "numbers:\n"
	for name, body := range map[string]string{
		"not a policy":   "numbers: [",
		"no candidates":  head + limit("cells", "4"),
		"no cells":       head + limit("candidates", "4"),
		"none":           head + limit("cells", "0") + limit("candidates", "4"),
		"fractional":     head + limit("cells", "4") + limit("candidates", "2.5"),
		"negative":       head + limit("cells", "-3") + limit("candidates", "4"),
		"past an int":    head + limit("cells", "1e30") + limit("candidates", "4"),
		"no such number": head + limit("cells", "4") + limit("other", "4"),
	} {
		policyRaw = []byte(body)
		if got, err := DefaultBudget(); err == nil || got != (Budget{}) {
			t.Errorf("%s: got %+v, %v, want a refusal", name, got, err)
		}
	}
}

// TestDefaultBudgetTakesAWholePositiveLimit
//
//	tests: DefaultBudget
//	behaviour: a policy of whole positive limits is read as stated
//	anti-test of: TestDefaultBudgetRefusesABrokenPolicy, TestDefaultBudgetReadsThePolicyFile
//	added: 2026-12-10
func TestDefaultBudgetTakesAWholePositiveLimit(t *testing.T) {
	defer func(kept []byte) { policyRaw = kept }(policyRaw)
	policyRaw = []byte("numbers:\n" + limit("cells", "4") +
		limit("candidates", "9"))
	got, err := DefaultBudget()
	if err != nil || got != (Budget{Cells: 4, Candidates: 9}) {
		t.Errorf("got %+v, %v, want 4 cells and 9 candidates", got, err)
	}
}

// TestARoundedUpDrawTakesTheLastSpecies
//
//	tests: Region.recipe
//	behaviour: a draw of exactly one, which rounding can reach, takes the last species
//	added: 2026-12-10
func TestARoundedUpDrawTakesTheLastSpecies(t *testing.T) {
	region := &Region{weight: 3, definition: Definition{Species: []Species{
		{Recipe: "oak", Weight: 1}, {Recipe: "ash", Weight: 2}}}}
	if got := region.recipe(1); got != "ash" {
		t.Errorf("a draw of one gave %s, want ash", got)
	}
}

// TestADrawOfNothingTakesTheFirstSpecies
//
//	tests: Region.recipe
//	behaviour: a draw of nothing takes the first species
//	anti-test of: TestARoundedUpDrawTakesTheLastSpecies
//	added: 2026-12-10
func TestADrawOfNothingTakesTheFirstSpecies(t *testing.T) {
	region := &Region{weight: 3, definition: Definition{Species: []Species{
		{Recipe: "oak", Weight: 1}, {Recipe: "ash", Weight: 2}}}}
	if got := region.recipe(0); got != "oak" {
		t.Errorf("a draw of nothing gave %s, want oak", got)
	}
}
