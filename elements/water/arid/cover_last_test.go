package arid

import (
	"math"
	"testing"
)

// the numbers the last coverage tests use
const (
	// lastBudgets is how many step limits the search of the collar is tried
	// at, from one up. Picked: past the most steps a crossing takes to be
	// isolated to the end of the floats.
	lastBudgets = 300
	// serpentineWidth and serpentineLength are the columns and rows of a
	// water channel that turns back on itself, a row of water at each even
	// row; land is the height of what walls it, metres.
	serpentineWidth, serpentineLength = 21, 401
	serpentineLand, serpentineWater   = 5.0, -5.0
)

// TestASearchAtAnyStepLimitFindsNoHitBeforeNear
//
//	tests: InfiniteMeanContinuation.hitCoreOrCollar
//	behaviour: at every step limit, a ray whose only crossing lies before near is given up on and never a hit
//	anti-test of: TestACrossingInTheCollarIsFoundAtTheDefaultLimit
//	added: 2026-12-10
func TestASearchAtAnyStepLimitFindsNoHitBeforeNear(t *testing.T) {
	surface := slopedInfinite(t)
	for budget := 1; budget <= lastBudgets; budget++ {
		limited := *surface
		limited.steps = budget
		if along, hit := limited.hitCoreOrCollar(acrossCollar(), fallbackReach,
			0, fallbackReach); hit {
			t.Fatalf("limit %d: a crossing before near was a hit at %g",
				budget, along)
		}
	}
}

// TestACrossingInTheCollarIsFoundAtTheDefaultLimit
//
//	tests: InfiniteMeanContinuation.hitCoreOrCollar
//	behaviour: at the default step limit the same ray, with near before its crossing, meets the surface
//	anti-test of: TestASearchAtAnyStepLimitFindsNoHitBeforeNear
//	added: 2026-12-10
func TestACrossingInTheCollarIsFoundAtTheDefaultLimit(t *testing.T) {
	surface := slopedInfinite(t)
	ray := acrossCollar()
	along, hit := surface.hitCoreOrCollar(ray, 0, 0, fallbackReach)
	if !hit || math.Abs(surface.Distance(ray.Point(along))) > coverTolerance {
		t.Errorf("the crossing was met at (%g, %t)", along, hit)
	}
}

// TestAFlatContinuationThatIsNilIsNeverHit
//
//	tests: FlatMeanContinuation.Hit
//	behaviour: a finite continuation that is nil, or has no core, is met by no ray
//	anti-test of: TestAFlatCoreAtTheMeanIsOnePlaneAtEveryDistance
//	added: 2026-12-10
func TestAFlatContinuationThatIsNilIsNeverHit(t *testing.T) {
	var none *FlatMeanContinuation
	coreless := &FlatMeanContinuation{}
	made, err := NewFlatMeanContinuation(continuationCore(t, true), 0, 2)
	if err != nil {
		t.Fatal(err)
	}
	for name, surface := range map[string]*FlatMeanContinuation{
		"nil": none, "coreless": coreless} {
		if along, hit := surface.Hit(downward(), 0, coverReach); hit {
			t.Errorf("a %s continuation was hit at %g", name, along)
		}
	}
	if _, hit := made.Hit(downward(), 0, coverReach); !hit {
		t.Error("a made continuation was not hit by a ray down at it")
	}
}

// serpentineHeight is the ground of a water channel that turns back on
// itself: water along each even row, and at the ends of the odd rows, in
// turn, one sample that joins it to the next. Only the first row meets the
// west edge, so the waves enter by it alone.
func serpentineHeight(column, row int) float64 {
	last := serpentineWidth - 1
	if row%2 == 0 {
		if column == last || column == 0 && row != 0 {
			return serpentineLand
		}
		return serpentineWater
	}
	open := last - 1
	if (row/2)%2 == 1 {
		open = 1
	}
	if column == open {
		return serpentineWater
	}
	return serpentineLand
}

// TestAChannelThatTurnsBackOnItselfIsNotSweptInTheRoundsThereAre
//
//	tests: coast.lag
//	behaviour: a channel with more turns than the rounds can follow is swept every round and left unsettled
//	anti-test of: TestBendOverDeepWaterLagsNothing
//	added: 2026-12-10
func TestAChannelThatTurnsBackOnItselfIsNotSweptInTheRoundsThereAre(t *testing.T) {
	shore := testCoast(t, shaped(serpentineWidth, serpentineLength, 1,
		serpentineHeight))
	if _, rounds := shore.lag(0.1, 0, 0.5, [2]float64{1, 0}); rounds !=
		sweepRounds {
		t.Errorf("the channel was swept in %d rounds, want all %d", rounds,
			sweepRounds)
	}
}
