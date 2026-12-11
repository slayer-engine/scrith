package texture

import (
	"testing"

	"github.com/slayer-engine/scrith/maths"
)

// TestDustWithNoPatchIsAnEvenFilm
//
//	tests: Dusted.At
//	behaviour: dust of a share and patches of no width lies as an even film of that share everywhere
//	anti-test of: TestDustOfNoShareLeavesTheRockBare
//	added: 2026-12-10
func TestDustWithNoPatchIsAnEvenFilm(t *testing.T) {
	dusted := Dusted{Rock: maths.Grey(0), Dust: maths.Grey(1), Share: .25}
	for _, point := range []maths.Vec{maths.V(0, 0, 0), maths.V(5, 3, -2)} {
		if got := dusted.At(point); got != maths.Grey(.25) {
			t.Errorf("at %v the film is %v, want a quarter", point, got)
		}
	}
}

// TestDustOfNoShareLeavesTheRockBare
//
//	tests: Dusted.At
//	behaviour: no share is no dust, even with patches
//	anti-test of: TestDustWithNoPatchIsAnEvenFilm
//	added: 2026-12-10
func TestDustOfNoShareLeavesTheRockBare(t *testing.T) {
	dusted := Dusted{Rock: maths.Grey(.2), Dust: maths.Grey(1), Patch: 1}
	if got := dusted.At(maths.V(1, 2, 3)); got != maths.Grey(.2) {
		t.Errorf("no share gives %v, want the rock", got)
	}
}

// TestBoardsOfNoHeightAreAPlainConcrete
//
//	tests: Boarded.At
//	behaviour: a board of no height gives the concrete untouched, and a board of some height marks its seams
//	anti-test of: TestTheSeamOfABoardTakesTheJointsShareOfStain
//	added: 2026-12-10
func TestBoardsOfNoHeightAreAPlainConcrete(t *testing.T) {
	concrete := maths.Grey(.5)
	plain := Boarded{Concrete: concrete, Stain: maths.Grey(.1)}
	if got := plain.At(maths.V(0, 3, 0)); got != concrete {
		t.Errorf("a board of no height gives %v, want the concrete", got)
	}
	boarded := Boarded{Concrete: concrete, Stain: maths.Grey(.1), Board: .5, Joint: .02, Seed: 3}
	if boarded.At(maths.V(0, .5, 0)) == concrete {
		t.Error("a board's seam left the concrete plain")
	}
}
