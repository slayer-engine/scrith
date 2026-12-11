package medium_test

import (
	"math"
	"testing"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/scene/medium"
)

// antiWakesBigger is how many times the reach of a wake the bigger ball is
// taken, to give a span that is not the wake's.
const antiWakesBigger = 2

// antiWakesBeyond is how many times its reach a point is taken from a
// wake's middle.
const antiWakesBeyond = 2

// TestEveryOtherWakeIsClearBeyondItsReach
//
//	tests: Wake.Density
//	behaviour: for every wake but the orbital one, a point twice its reach from the middle has no gas
//	anti-test of: TestWakeIsClearOutsideItsReachAndHasGasInside
//	added: 2026-12-10
func TestEveryOtherWakeIsClearBeyondItsReach(t *testing.T) {
	for _, each := range otherWakes(t) {
		made, _ := built(t, each)
		beyond := maths.V(antiWakesBeyond*each.reach, nought, nought)
		if got := made.Density(beyond); got != nought {
			t.Errorf("%s: gas %v beyond its reach", each.name, got)
		}
	}
}

// TestAWakesPathsReadAreEveryOneItWasMadeWith
//
//	tests: Wake.Paths
//	behaviour: the paths a wake gives are every one it was made with, in order, each with its radius
//	anti-test of: TestWakePathsAreCopies
//	added: 2026-12-10
//
// A copy a reader may overwrite is still the whole of the paths, not an
// empty or a shortened one.
func TestAWakesPathsReadAreEveryOneItWasMadeWith(t *testing.T) {
	each := orbitalWake(t)
	made, _ := built(t, each)
	paths := made.Paths()
	if len(paths) != len(each.radii) {
		t.Fatalf("a wake made with %d paths gives %d", len(each.radii),
			len(paths))
	}
	for place, path := range paths {
		if path.Radius() != each.radii[place] {
			t.Errorf("path %d has radius %v, made with %v", place,
				path.Radius(), each.radii[place])
		}
	}
}

// TestTwoReadingsOfAWakesPathsAreAlike
//
//	tests: Wake.Paths
//	behaviour: two readings of a wake's paths have the same radius in each path though they share none
//	anti-test of: TestTwoReadingsOfAWakesPathsAreApart
//	added: 2026-12-10
func TestTwoReadingsOfAWakesPathsAreAlike(t *testing.T) {
	made, _ := built(t, orbitalWake(t))
	first, second := made.Paths(), made.Paths()
	for index := range first {
		if first[index].Radius() != second[index].Radius() {
			t.Errorf("path %d is %v and %v in two readings", index,
				first[index].Radius(), second[index].Radius())
		}
	}
}

// TestAWakeSpanIsNotABiggerBallsSpan
//
//	tests: Wake.Span
//	behaviour: for some ray the wake's span is not the span of a ball of twice its reach
//	anti-test of: TestWakeSpanIsTheSharedSphere
//	added: 2026-12-10
func TestAWakeSpanIsNotABiggerBallsSpan(t *testing.T) {
	each := orbitalWake(t)
	made, _ := built(t, each)
	bigger := medium.Puff{Radius: antiWakesBigger * each.reach,
		Thick: picked(t, "wake-contract-ball-thick")}
	far := picked(t, "wake-contract-far") * each.reach
	for _, ray := range wakeContractRays(t, each) {
		gotEnter, gotLeave, gotHit := made.Span(ray, nought, far)
		wantEnter, wantLeave, wantHit := bigger.Span(ray, nought, far)
		if gotHit != wantHit || math.Float64bits(gotEnter) !=
			math.Float64bits(wantEnter) ||
			math.Float64bits(gotLeave) != math.Float64bits(wantLeave) {
			return
		}
	}
	t.Error("a wake's span is a ball of twice its reach for every ray")
}

// TestAWakeIsNotAPlainPuffOfItsReach
//
//	tests: Wake.Density
//	behaviour: at some point of the wake the density is not a plain puff's of the wake's reach
//	anti-test of: TestWakeMatchesItsLonghand
//	added: 2026-12-10
func TestAWakeIsNotAPlainPuffOfItsReach(t *testing.T) {
	each := orbitalWake(t)
	made, _ := built(t, each)
	puff := medium.Puff{Radius: each.reach,
		Thick: picked(t, "wake-contract-ball-thick")}
	for _, point := range wakePoints(t, each, pickedCount(t,
		"wake-contract-points")) {
		if made.Density(point) != puff.Density(point) {
			return
		}
	}
	t.Error("a wake is a plain puff at every point")
}
