package texture

import (
	"testing"

	"github.com/slayer-engine/scrith/maths"
)

// Sums done by hand for the wood's rings, each at a place chosen so that
// one slip in the arithmetic of a ring moves it from one wood to the
// other. A ring a unit wide is early wood until three quarters through,
// late wood from 0.83 to 0.92, and early again by its end.

// TestANarrowerRingComesSooner
//
//	tests: Wood.At
//	behaviour: a ring half as wide has twice as many rings in the same distance, so 0.45 out is late wood
//	anti-test of: TestAWiderRingIsStillEarlyWhereANarrowerOneIsLate
//	added: 2026-11-14
//
// A ring half as wide has twice as many rings in the same distance:
// 0.45 out is nine tenths through its first ring, and late wood.
func TestANarrowerRingComesSooner(t *testing.T) {
	narrow := trueOak()
	narrow.Ring = 0.5
	if got := narrow.At(maths.V(0, 0.45, 0)); !near(got, dark) {
		t.Errorf("0.45 out in rings half a unit wide is %v, not late", got)
	}
}

// TestLateWoodEndsWithItsYear
//
//	tests: Wood.At
//	behaviour: at the very end of a ring the wood has turned back to early
//	anti-test of: TestLateWoodIsLateATenthBeforeItsYearEnds
//	added: 2026-11-14
func TestLateWoodEndsWithItsYear(t *testing.T) {
	if got := trueOak().At(maths.V(0, 0.9999999, 0)); !near(got, pale) {
		t.Errorf("at the very end of a ring the wood is %v, not early", got)
	}
}

// TestHalfWayUpTheTurnIsHalfOfEach
//
//	tests: Wood.At
//	behaviour: half way up the turn from early to late wood, at 0.79 of a ring, the wood is half of each
//	anti-test of: TestTheTurnHasNotStartedWhereItStarts
//	added: 2026-11-14
//
// Half way up the turn from early to late the wood is half of each: the
// turn starts three quarters through a ring and takes 0.08 of it, so its
// middle is at 0.79.
func TestHalfWayUpTheTurnIsHalfOfEach(t *testing.T) {
	half := pale.Scale(0.5).Add(dark.Scale(0.5))
	if got := trueOak().At(maths.V(0, 0.79, 0)); !near(got, half) {
		t.Errorf("half way up the turn the wood is %v, want %v", got, half)
	}
}

// TestAWanderPushesARingOutward
//
//	tests: Wood.At
//	behaviour: a wander pushes a ring outward where its wave is above nought, so early places turn late
//	anti-test of: TestARingWithNoWanderIsNotPushed
//	added: 2026-11-14
//
// Held in full: a wander pushes a ring outward where its wave is above nought,
// so places that are early wood without it are late.
//
// A wander pushes a ring outward where its wave is above nought. One
// unit along the grain the wave is sin 0.7 + 0.35 sin 2.9, which is
// 0.644 + 0.084 = 0.728; with a wander of a half, a place half a ring
// out counts as 0.5 + 0.364 = 0.864 through, and is late wood. Half a
// unit along, the wave is sin 0.35 + 0.35 sin 1.45 = 0.343 + 0.347 =
// 0.690, and 0.53 out counts as 0.875 through: late wood too.
func TestAWanderPushesARingOutward(t *testing.T) {
	wandering := trueOak()
	wandering.Wander = 0.5
	if got := wandering.At(maths.V(1, 0.5, 0)); !near(got, dark) {
		t.Errorf("one unit along, half a ring out in a wandering wood is %v, "+
			"not late", got)
	}
	if got := wandering.At(maths.V(0.5, 0.53, 0)); !near(got, dark) {
		t.Errorf("half a unit along, 0.53 out in a wandering wood is %v, "+
			"not late", got)
	}
}
