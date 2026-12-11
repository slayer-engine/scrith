package maths_test

import (
	"math"
	"strconv"
	"testing"

	"github.com/slayer-engine/scrith/maths"
)

// TestAFlatBoxIsMissedByARayBesideIt
//
//	tests: Box.Hit
//	behaviour: a box flat on every axis is not met by a ray that runs along x one unit beside it
//	anti-test of: TestAFlatBoxIsMetAtTheZerosItIsGiven
//	added: 2026-12-10
func TestAFlatBoxIsMissedByARayBesideIt(test *testing.T) {
	flat := maths.Box{}
	ray := maths.Ray{At: maths.V(nought, unity, nought), Dir: maths.XAxis}
	if _, _, ok := flat.Hit(ray, -unity, unity); ok {
		test.Error("a ray beside a flat box met it")
	}
}

// TestMeetsMissesWhatHitsCsvSaysMisses
//
//	tests: Box.Meets
//	behaviour: for every ray hits.csv says misses the unit box, Meets says it misses too
//	anti-test of: TestMeetsAgreesAtTheFacesOfAUnitBox
//	added: 2026-12-10
func TestMeetsMissesWhatHitsCsvSaysMisses(test *testing.T) {
	counted := nought
	for _, row := range read(test, hitsFile) {
		met, err := strconv.ParseBool(row["ok"])
		if err != nil {
			test.Fatal(err)
		}
		if met {
			continue
		}
		counted++
		ray := maths.Ray{At: vector(test, row["at"]), Dir: vector(test, row["dir"])}
		if unitBox(test).Meets(ray, ray.Dir.Inverse(), float(test, row, "near"),
			float(test, row, "far")) {
			test.Errorf("%s: Meets says met", row["name"])
		}
	}
	if counted == nought {
		test.Fatal("hits.csv has no rows that miss")
	}
}

// TestMeetsIsFalseForARayPointingAwayFromTheBox
//
//	tests: Box.Meets
//	behaviour: a ray that starts far above the unit box and points up meets nothing
//	anti-test of: TestMeetsIsHitsAnswerForEveryRay
//	added: 2026-12-10
func TestMeetsIsFalseForARayPointingAwayFromTheBox(test *testing.T) {
	ray := maths.Ray{At: maths.V(nought, picked(test, "coordinate-most"), nought),
		Dir: maths.YAxis}
	if unitBox(test).Meets(ray, ray.Dir.Inverse(), nought, plusInf()) {
		test.Error("a ray pointing away met the box")
	}
}

// TestBisectOfAFieldTrueEverywhereStaysAtTheFarEnd
//
//	tests: Bisect
//	behaviour: where the test holds at every middle the bracket closes on the high end, for the same calls
//	anti-test of: TestBisectKeepsTheCrossingAndEvaluationBudget
//	added: 2026-12-10
//
// The budget of calls is the same as in the test it contrasts.
func TestBisectOfAFieldTrueEverywhereStaysAtTheFarEnd(test *testing.T) {
	calls := nought
	low, high := maths.Bisect(nought, unity, 6, func(float64) bool { calls++; return true })
	if calls != 6 || low != 0.984375 || high != unity {
		test.Fatalf("bracket [%v,%v] after %d calls", low, high, calls)
	}
}

// TestSegmentBoxWithNoMarginIsTight
//
//	tests: SegmentBox
//	behaviour: with no margin the box is the least that holds both ends; a margin of a half widens each side
//	anti-test of: TestSegmentBoxRetainsBothEndpointsAndMargin
//	added: 2026-12-10
//
// A margin of a half widens each side by a half.
func TestSegmentBoxWithNoMarginIsTight(test *testing.T) {
	from, to := maths.V(1, 2, 3), maths.V(4, 0, 5)
	tight := maths.Box{Min: maths.V(1, 0, 3), Max: maths.V(4, 2, 5)}
	if got := maths.SegmentBox(from, to, nought); got != tight {
		test.Errorf("no margin gave %v, want %v", got, tight)
	}
	wider := maths.Box{Min: maths.V(0.5, -0.5, 2.5), Max: maths.V(4.5, 2.5, 5.5)}
	if got := maths.SegmentBox(from, to, picked(test, "half")); got != wider {
		test.Errorf("a half margin gave %v, want %v", got, wider)
	}
}

// TestGreyOfTwoAmountsDiffers
//
//	tests: Grey
//	behaviour: grey of two different amounts is two different lights
//	anti-test of: TestGreyIsTheSameOfAllThree
//	added: 2026-12-10
func TestGreyOfTwoAmountsDiffers(test *testing.T) {
	if maths.Grey(picked(test, "half")) == maths.Grey(unity) {
		test.Error("two amounts of grey are one light")
	}
}

// TestCountBetweenJustBelowABoundaryStaysInItsBucket
//
//	tests: CountBetween
//	behaviour: a share just under a bucket boundary selects the count below it
//	anti-test of: TestCountBetweenIncludesBothEnds
//	added: 2026-12-10
func TestCountBetweenJustBelowABoundaryStaysInItsBucket(test *testing.T) {
	for _, example := range []struct {
		share float64
		want  int
	}{{0.24, 3}, {0.49, 4}, {0.74, 5}} {
		if got := maths.CountBetween(3, 6, example.share); got != example.want {
			test.Errorf("share %g selected %d, want %d", example.share, got,
				example.want)
		}
	}
}

// TestVectorFinitenessRefusesNonFiniteOnEveryAxis
//
//	tests: Vec.Finite
//	behaviour: a NaN or an infinity in any one part makes a vector not finite
//	anti-test of: TestVectorFinitenessChecksEveryAxis
//	added: 2026-12-10
func TestVectorFinitenessRefusesNonFiniteOnEveryAxis(test *testing.T) {
	for _, bad := range []float64{math.NaN(), math.Inf(unity), math.Inf(-unity)} {
		for _, vector := range []maths.Vec{maths.V(bad, 0, 0), maths.V(0, bad, 0),
			maths.V(0, 0, bad)} {
			if vector.Finite() {
				test.Errorf("accepted nonfinite vector %v", vector)
			}
		}
	}
}

// TestWithinInTheOtherOrderIsAnotherSubspace
//
//	tests: Subspace.Within
//	behaviour: the ship in the planet is not the planet in the ship
//	anti-test of: TestWithinComposesATurnedChild
//	added: 2026-12-10
func TestWithinInTheOtherOrderIsAnotherSubspace(test *testing.T) {
	planet, ship := space(test, "planet"), space(test, "ship")
	if ship.Within(planet) == planet.Within(ship) {
		test.Error("Within does not mind which is the parent")
	}
}

// TestWithinAChildInAnEmptyParentIsTheChild
//
//	tests: Subspace.Within
//	behaviour: in a parent that sets nothing a child keeps its origin and its scale
//	anti-test of: TestWithinComposesAChildInItsParent
//	added: 2026-12-10
func TestWithinAChildInAnEmptyParentIsTheChild(test *testing.T) {
	ship := space(test, "ship")
	got := ship.Within(space(test, "empty"))
	near(test, "origin", got.Origin, ship.Origin)
	if got.Scale != ship.Scale {
		test.Errorf("the scale is %v, not the child's %v", got.Scale, ship.Scale)
	}
}

// TestOutIsNotInForATiltedSubspace
//
//	tests: Subspace.Out, Subspace.In
//	behaviour: going out of a tilted subspace is not going in to it, for a far point
//	anti-test of: TestInUndoesOut
//	added: 2026-12-10
func TestOutIsNotInForATiltedSubspace(test *testing.T) {
	tilted, point := space(test, "tilted"), vector(test, "a far point")
	if tilted.Out(point).Near(tilted.In(point), within(test)) {
		test.Error("out and in agree on a tilted subspace")
	}
}

// TestThenOfTwoQuarterTurnsIsNeitherAlone
//
//	tests: Orientation.Then
//	behaviour: a quarter turn about z then one about x is neither of the two alone
//	anti-test of: TestThenIsOneTurnAfterTheOther
//	added: 2026-12-10
func TestThenOfTwoQuarterTurnsIsNeitherAlone(test *testing.T) {
	aboutZ, aboutX := turned(test, "up from z", quarter), turned(test, "one on x", quarter)
	both := aboutZ.Then(aboutX)
	if both == aboutZ || both == aboutX {
		test.Error("two turns made only one of them")
	}
}

// TestUprightAcrossTheEdgeChangesThePairing
//
//	tests: Upright
//	behaviour: the orientations recorded at and past the nine-tenths edge are not the same turn
//	anti-test of: TestUprightPairsWithXUpToExactlyNineTenths
//	added: 2026-12-10
func TestUprightAcrossTheEdgeChangesThePairing(test *testing.T) {
	at := maths.Upright(vector(test, "edge stand"))
	past := maths.Upright(vector(test, "past edge stand"))
	if at == past {
		test.Error("an up at the edge and one past it stand the same")
	}
}

// TestAHalfTurnInDegreesIsNotPiRadians
//
//	tests: package
//	behaviour: a half turn counted in degrees, one hundred and eighty, is not pi until it is multiplied by Degree
//	anti-test of: TestADegreeIsASmallPartOfARadian
//	added: 2026-12-10
func TestAHalfTurnInDegreesIsNotPiRadians(test *testing.T) {
	if closeTo(test, quarter*picked(test, "doubling"), math.Pi) {
		test.Error("a half turn in degrees is pi")
	}
}
