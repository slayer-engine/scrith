package texture

import (
	"math"
	"testing"

	"github.com/slayer-engine/scrith/maths"
)

// TestTheSeamOfABoardTakesTheJointsShareOfStain
//
//	tests: Boarded.At
//	behaviour: within a joint of a board's foot the concrete darkens toward the stain by the joint's share
//	anti-test of: TestBoardsOfNoHeightAreAPlainConcrete
//	added: 2026-12-10
//
// Held in full: at the foot of a board, within a joint of its edge, the
// concrete is darkened toward the stain by the joint's share.
func TestTheSeamOfABoardTakesTheJointsShareOfStain(t *testing.T) {
	boarded := Boarded{Concrete: maths.Grey(.5), Stain: maths.Grey(.1),
		Board: .2, Joint: .02, Seed: 3}
	want := boarded.Concrete.Scale(1 - jointShare).Add(boarded.Stain.Scale(jointShare))
	if got := boarded.At(maths.V(0, .2, 0)); !near(got, want) {
		t.Errorf("the seam is %v; want %v", got, want)
	}
}

// TestABoardOfNoUsableHeightIsAPlainConcreteWhateverItsJoint
//
//	tests: Boarded.At
//	behaviour: a board height that is negative or not a number gives the concrete untouched, however wide its joint
//	anti-test of: TestABoardOfUsableHeightMarksItsSeam
//	added: 2026-12-10
func TestABoardOfNoUsableHeightIsAPlainConcreteWhateverItsJoint(t *testing.T) {
	for _, height := range []float64{-.2, math.NaN()} {
		boarded := Boarded{Concrete: maths.Grey(.5), Stain: maths.Grey(.1),
			Board: height, Joint: .02, Seed: 3}
		if got := boarded.At(maths.V(0, .2, 0)); got != boarded.Concrete {
			t.Errorf("a board of height %v gives %v; want the concrete", height, got)
		}
	}
}
