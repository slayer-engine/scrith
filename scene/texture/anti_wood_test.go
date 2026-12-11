package texture

import (
	"testing"

	"github.com/slayer-engine/scrith/maths"
)

// TestAWiderRingIsStillEarlyWhereANarrowerOneIsLate
//
//	tests: Wood.At
//	behaviour: in rings a unit wide the place 0.45 out is early wood, where rings half as wide have it late
//	anti-test of: TestANarrowerRingComesSooner
//	added: 2026-12-10
func TestAWiderRingIsStillEarlyWhereANarrowerOneIsLate(t *testing.T) {
	if got := trueOak().At(maths.V(0, 0.45, 0)); !near(got, pale) {
		t.Errorf("0.45 out in rings a unit wide is %v, not early", got)
	}
}

// TestLateWoodIsLateATenthBeforeItsYearEnds
//
//	tests: Wood.At
//	behaviour: a tenth of a ring before its end the wood is late still
//	anti-test of: TestLateWoodEndsWithItsYear
//	added: 2026-12-10
func TestLateWoodIsLateATenthBeforeItsYearEnds(t *testing.T) {
	if got := trueOak().At(maths.V(0, 0.9, 0)); !near(got, dark) {
		t.Errorf("a tenth of a ring before its end the wood is %v, not late", got)
	}
}

// TestTheTurnHasNotStartedWhereItStarts
//
//	tests: Wood.At
//	behaviour: where the turn to late wood starts, at three quarters of a ring, the wood is early and no part late
//	anti-test of: TestHalfWayUpTheTurnIsHalfOfEach
//	added: 2026-12-10
//
// Held in full: where the turn from early to late wood starts, at three
// quarters of a ring, the wood is early and no part late.
func TestTheTurnHasNotStartedWhereItStarts(t *testing.T) {
	if got := trueOak().At(maths.V(0, 0.75, 0)); !near(got, pale) {
		t.Errorf("where the turn starts the wood is %v, not early", got)
	}
}

// TestARingWithNoWanderIsNotPushed
//
//	tests: Wood.At
//	behaviour: with no wander the places a wander pushes into late wood are early wood
//	anti-test of: TestAWanderPushesARingOutward
//	added: 2026-12-10
func TestARingWithNoWanderIsNotPushed(t *testing.T) {
	if got := trueOak().At(maths.V(1, 0.5, 0)); !near(got, pale) {
		t.Errorf("half a ring out in a wood with no wander is %v, not early", got)
	}
}

// TestWoodReachesBothOfItsTwoWoods
//
//	tests: Wood.At
//	behaviour: along a line across the rings the wood is its early wood in some places and its late wood in others
//	anti-test of: TestWoodIsAlwaysBetweenItsTwoWoods
//	added: 2026-12-10
func TestWoodReachesBothOfItsTwoWoods(t *testing.T) {
	seenEarly, seenLate := false, false
	for step := range 100 {
		got := trueOak().At(maths.V(0, 0.01*float64(step), 0))
		seenEarly = seenEarly || near(got, pale)
		seenLate = seenLate || near(got, dark)
	}
	if !seenEarly || !seenLate {
		t.Errorf("early wood seen %v, late wood seen %v", seenEarly, seenLate)
	}
}
