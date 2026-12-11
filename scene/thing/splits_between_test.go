package thing

import "testing"

// TestAGlossAboveOneSplitsAsOne
//
//	tests: Material.SplitsBetween
//	behaviour: a gloss above one mirrors no more than one, water on glass
//	added: 2026-11-14
//
// A gloss above one mirrors no more than a gloss of one: SplitsBetween
// holds Gloss to between nought and one. Water against glass, face on.
func TestAGlossAboveOneSplitsAsOne(t *testing.T) {
	relative := picked(t, "splits-between-glass-index") /
		picked(t, "splits-between-water-index")
	full := &Material{Gloss: unity}
	over := &Material{Gloss: picked(t, "splits-between-over-gloss")}
	want := full.SplitsBetween(unity, relative)
	if !(want > nought) {
		t.Fatalf("a full gloss splits off %v face on: nothing to compare", want)
	}
	if got := over.SplitsBetween(unity, relative); got != want {
		t.Errorf("a gloss of 1.7 splits off %v, want a gloss of one's %v",
			got, want)
	}
}

// TestAGlossBelowOneSplitsOffLess
//
//	tests: Material.SplitsBetween
//	behaviour: a gloss below one mirrors less than one, water on glass
//	anti-test of: TestAGlossAboveOneSplitsAsOne
//	added: 2026-12-10
//
// A gloss below one does split off less than a gloss of one: the hold
// at one caps a gloss above it, and does not lift one below it.
func TestAGlossBelowOneSplitsOffLess(t *testing.T) {
	relative := picked(t, "splits-between-glass-index") /
		picked(t, "splits-between-water-index")
	full := &Material{Gloss: unity}
	want := full.SplitsBetween(unity, relative)
	dim := &Material{Gloss: picked(t, "splits-between-half-gloss")}
	if got := dim.SplitsBetween(unity, relative); !(got < want) {
		t.Errorf("a gloss of a half splits off %v, not less than %v", got, want)
	}
}
