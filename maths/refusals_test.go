package maths_test

import (
	"math"
	"strconv"
	"testing"

	"github.com/slayer-engine/scrith/maths"
	"pgregory.net/rapid"
)

// TestABoxIsNotMetWhereARayDoesNotCrossIt
//
//	tests: Box.Hit
//	behaviour: the rays hits.csv says miss meet nothing: beside, behind, outside a face, too short, no number
//	anti-test of: TestABoxIsMetWhereARayCrossesIt
//	added: 2026-11-01
func TestABoxIsNotMetWhereARayDoesNotCrossIt(test *testing.T) {
	for _, row := range read(test, hitsFile) {
		met, err := strconv.ParseBool(row["ok"])
		if err != nil {
			test.Fatal(err)
		}
		if met {
			continue
		}
		if enter, left, ok := hit(test, row); ok {
			test.Errorf("%s: met, from %v to %v", row["name"], enter, left)
		}
	}
}

// TestAStillRayMeetsNothingBetweenAFarBeforeANear
//
//	tests: Box.Hit
//	behaviour: a ray with no direction inside the box meets nothing when its far is before its near
//	anti-test of: TestABoxIsMetWhereARayCrossesIt
//	added: 2026-11-01
func TestAStillRayMeetsNothingBetweenAFarBeforeANear(test *testing.T) {
	still := maths.Ray{At: vector(test, "origin"), Dir: vector(test, "origin")}
	box := unitBox(test)
	if _, _, ok := box.Hit(still, picked(test, "coordinate-most"), nought); ok {
		test.Error("a still ray met the box between a near past its far")
	}
}

// TestNoDirectionIsNoTurn
//
//	tests: Rotation, Upright, LookAt
//	behaviour: a turn about nothing, standing on nothing and looking at where you stand are the identity
//	anti-test of: TestATurnKeepsLengthsAndAxesSquare
//	added: 2026-11-01
//
// A turn about nothing leaves a direction where it was.
func TestNoDirectionIsNoTurn(test *testing.T) {
	nothing, place := vector(test, "origin"), vector(test, "a")
	turn := picked(test, "turn-radians")
	if got := maths.Rotation(nothing, turn); got != maths.Identity {
		test.Errorf("a turn about nothing is %v", got)
	}
	if got := maths.Upright(nothing); got != maths.Identity {
		test.Errorf("standing on nothing is %v", got)
	}
	if got := maths.LookAt(place, place); got != maths.Identity {
		test.Errorf("looking at yourself is %v", got)
	}
	exactly(test, "a turn about nothing, out", maths.Rotation(nothing, turn).Out(place), place)
}

// TestAnUpOfNothingIsTheWorlds
//
//	tests: LookAtUp
//	behaviour: the up of nothing is the world's up, not the up given in LookAtUp
//	anti-test of: TestLookAtUpKeepsTheUpGiven
//	added: 2026-11-01
func TestAnUpOfNothingIsTheWorlds(test *testing.T) {
	from, to := vector(test, "eye"), vector(test, "target")
	got := maths.LookAtUp(from, to, vector(test, "origin"))
	if want := maths.LookAt(from, to); got != want {
		test.Errorf("an up of nothing is %v, not the world's %v", got, want)
	}
}

// TestTooShortToMeasureIsNoDirection
//
//	tests: Rotation, Upright, LookAtUp
//	behaviour: what Len measures as zero, exact zero or too short, has no direction; one Len can measure has one
//	anti-test of: TestUprightStandsOnItsUpAndIsSquare
//	added: 2026-11-01
func TestTooShortToMeasureIsNoDirection(test *testing.T) {
	eye, target := vector(test, "eye"), vector(test, "target")
	turn, origin := picked(test, "turn-radians"), vector(test, "origin")
	for _, name := range []string{"origin", "a hair", "short"} {
		none := vector(test, name)
		if got := maths.Rotation(none, turn); got != maths.Identity {
			test.Errorf("%s: a turn about it is %v", name, got)
		}
		if got := maths.Upright(none); got != maths.Identity {
			test.Errorf("%s: standing on it is %v", name, got)
		}
		if got, want := maths.LookAtUp(eye, target, none), maths.LookAt(eye, target); got != want {
			test.Errorf("%s: an up of it is %v, not the world's %v", name, got, want)
		}
		if got := maths.LookAtUp(none, origin, maths.Up); got != maths.Identity {
			test.Errorf("%s: looking at a place that near is %v", name, got)
		}
	}
	barely := vector(test, "barely measured")
	if got := maths.Rotation(barely, turn); got == maths.Identity {
		test.Error("a turn about a vector Len just measures is no turn")
	}
	if got := maths.LookAtUp(barely, origin, maths.Up); got == maths.Identity {
		test.Error("looking from a place Len just measures is no turn")
	}
	long := vector(test, "measured in full")
	nearTurn(test, "standing on a measurable x", maths.Upright(long),
		orientation(test, "standing on x"))
	if got, world := maths.LookAtUp(eye, target, long), maths.LookAt(eye, target); got == world {
		test.Error("an up Len can measure was read as the world's")
	}
}

// TestLookingFromInfinityToItselfIsNoTurn
//
//	tests: LookAtUp
//	behaviour: looking from infinity to itself is no turn, while looking from infinity to the origin is a turn
//	anti-test of: TestLookAtFacesTheTargetFromAnywhere
//	added: 2026-11-01
//
// The two infinities subtract to no number.
func TestLookingFromInfinityToItselfIsNoTurn(test *testing.T) {
	place := vector(test, "infinite on x")
	if got := maths.LookAtUp(place, place, maths.Up); got != maths.Identity {
		test.Errorf("looking from %v to itself is %v", place, got)
	}
	if got := maths.LookAtUp(place, vector(test, "origin"), maths.Up); got == maths.Identity {
		test.Error("looking from infinity to the origin is no turn")
	}
}

// TestTheZeroOrientationIsNotACollapse
//
//	tests: Orientation
//	behaviour: the zero orientation is no turn, not a collapse of every direction to nothing
//	added: 2026-11-01
func TestTheZeroOrientationIsNotACollapse(test *testing.T) {
	direction := vector(test, "a")
	var zero maths.Orientation
	exactly(test, "out", zero.Out(direction), direction)
	exactly(test, "in", zero.In(direction), direction)
	exactly(test, "then", zero.Then(zero).Out(direction), direction)
}

// TestASubspaceOfNoScaleIsOneUnit
//
//	tests: Subspace.Out, Subspace.In, Subspace.Within
//	behaviour: a subspace that says no scale is one unit and does not divide by zero
//	anti-test of: TestWithinIsOutOfEachInTurn
//	added: 2026-11-01
func TestASubspaceOfNoScaleIsOneUnit(test *testing.T) {
	empty := maths.Subspace{Origin: vector(test, "origin")}
	point := vector(test, "a point")
	exactly(test, "out", empty.Out(point), point)
	exactly(test, "in", empty.In(point), point)
	if got := empty.Within(empty).Scale; got != unity {
		test.Errorf("an empty space in an empty space is scaled %v", got)
	}
}

// TestATurnByNoNumberIsNoNumbers
//
//	tests: Rotation
//	behaviour: turning by no number, or about one, gives no numbers and is not hidden as no turn
//	anti-test of: TestTheZeroOrientationIsNotACollapse
//	added: 2026-11-01
func TestATurnByNoNumberIsNoNumbers(test *testing.T) {
	up, nan := maths.Up, math.NaN()
	for name, turn := range map[string]maths.Orientation{
		"by NaN":         maths.Rotation(up, nan),
		"by infinity":    maths.Rotation(up, plusInf()),
		"about NaN":      maths.Rotation(vector(test, "nan axis"), unity),
		"about infinity": maths.Rotation(vector(test, "infinite axis"), unity),
	} {
		if !math.IsNaN(turn.X.X) {
			test.Errorf("a turn %s is %v", name, turn)
		}
	}
}

// TestPastAFloatALengthIsEndlessAndADirectionIsNought
//
//	tests: Vec.Len, Vec.Unit
//	behaviour: past what a float can square a length is endless and a direction is nought
//	anti-test of: TestALengthAndADirectionAtEverySize
//	added: 2026-11-01
func TestPastAFloatALengthIsEndlessAndADirectionIsNought(test *testing.T) {
	long := vector(test, "long")
	if got := long.Len(); !math.IsInf(got, unity) {
		test.Errorf("%v is %v long", long, got)
	}
	exactly(test, "direction", long.Unit(), vector(test, "origin"))
}

// TestLenAtTheSmallEndIsAsMeasured
//
//	tests: Vec.Len
//	behaviour: Len at the small end gives the bits in shorts.csv, which agree with the figures in Len's doc
//	added: 2026-11-01
func TestLenAtTheSmallEndIsAsMeasured(test *testing.T) {
	for _, row := range read(test, shortsFile) {
		x, want := float(test, row, "x"), float(test, row, "want")
		if got := maths.V(x, nought, nought).Len(); got != want {
			test.Errorf("%s: Len of %v is %v, want %v", row["name"], x, got, want)
		}
	}
}

// TestBelowAFloatALengthIsNoughtAndADirectionIsUnchanged
//
//	tests: Vec.Len, Vec.Unit
//	behaviour: below what a float can square a length is nought and a direction is the vector as it was
//	anti-test of: TestLenAtTheSmallEndIsAsMeasured
//	added: 2026-11-01
func TestBelowAFloatALengthIsNoughtAndADirectionIsUnchanged(test *testing.T) {
	short := vector(test, "short")
	if got := short.Len(); got != nought {
		test.Errorf("%v is %v long", short, got)
	}
	exactly(test, "direction", short.Unit(), short)
}

// TestNothingPointsNowhere
//
//	tests: Vec.Unit
//	behaviour: the direction of nothing is nothing
//	anti-test of: TestALengthScalesAndADirectionIsOneLong
//	added: 2026-11-01
func TestNothingPointsNowhere(test *testing.T) {
	nothing := vector(test, "origin")
	exactly(test, "direction", nothing.Unit(), nothing)
}

// TestNearIsNotMoreThanWithin
//
//	tests: Vec.Near
//	behaviour: two points a tenth apart are not within a little less than a tenth
//	anti-test of: TestNearIsWithin
//	added: 2026-11-01
func TestNearIsNotMoreThanWithin(test *testing.T) {
	origin, along := vector(test, "origin"), vector(test, "a tenth along x")
	if origin.Near(along, picked(test, "near-not-enough")) {
		test.Error("two points a tenth apart are near a little under a tenth")
	}
}

// TestParallelVectorsHaveNoCrossProduct
//
//	tests: Vec.Cross
//	behaviour: two vectors along one line have the origin for a cross product
//	anti-test of: TestACrossProductIsAtRightAnglesToBoth
//	added: 2026-11-01
func TestParallelVectorsHaveNoCrossProduct(test *testing.T) {
	first := vector(test, "a")
	doubled := first.Scale(picked(test, "doubling"))
	exactly(test, "cross", first.Cross(doubled), vector(test, "origin"))
}

// TestWorkingWithAnAxisLeavesItAlone
//
//	tests: Vec.Add, Vec.Scale, Vec.Neg
//	behaviour: the axes are not changed by working with them, since Add and Scale make new vectors
//	anti-test of: TestTheAxesAreWhatTheyAreNamed
//	added: 2026-11-01
func TestWorkingWithAnAxisLeavesItAlone(test *testing.T) {
	_ = maths.XAxis.Add(maths.YAxis).Scale(picked(test, "doubling")).Neg()
	exactly(test, "x", maths.XAxis, vector(test, "one on x"))
	exactly(test, "y", maths.YAxis, vector(test, "one on y"))
	exactly(test, "z", maths.ZAxis, vector(test, "up from z"))
}

// TestSmoothNeverLeavesTheUnit
//
//	tests: Smooth
//	behaviour: the step stays in zero to one, and given a start above its end it is a plain step, not a fall
//	anti-test of: TestSmoothStaysInTheUnitAndNeverFalls
//	added: 2026-11-01
//
// Given a start above its end the step is a plain step at the start.
func TestSmoothNeverLeavesTheUnit(test *testing.T) {
	rapid.Check(test, smoothStaysIn)
}

func smoothStaysIn(test *rapid.T) {
	most := picked(test, "coordinate-most")
	start := rapid.Float64Range(-most, most).Draw(test, "start")
	end := rapid.Float64Range(-most, most).Draw(test, "end")
	x := rapid.Float64Range(-most, most).Draw(test, "x")
	if got := maths.Smooth(start, end, x); got < nought || got > unity {
		test.Fatalf("Smooth(%v, %v, %v) is %v", start, end, x, got)
	}
	if start >= end {
		want := float64(unity)
		if x <= start {
			want = nought
		}
		if got := maths.Smooth(start, end, x); got != want {
			test.Fatalf("a step at %v given the end %v is %v at %v", start, end, got, x)
		}
	}
}

// TestLightHasNoCeiling
//
//	tests: Light.Scale
//	behaviour: light has no ceiling, so white scaled by a large number twice is not clipped
//	anti-test of: TestLightsAddAndMultiplyInAnyOrder
//	added: 2026-11-01
func TestLightHasNoCeiling(test *testing.T) {
	big := picked(test, "coordinate-most")
	got := maths.Grey(big).Scale(big)
	if got.R != big*big || got.G != big*big || got.B != big*big {
		test.Errorf("light was clipped to %v", got)
	}
}

// TestLookingStraightAlongAnUpIsStillAnOrientation
//
//	tests: LookAtUp
//	behaviour: looking straight along the only up given, the axes are each one long and at right angles
//	anti-test of: TestLookAtUpKeepsTheUpGiven
//	added: 2026-11-01
//
// The axes are not nothing, and not no numbers.
func TestLookingStraightAlongAnUpIsStillAnOrientation(test *testing.T) {
	look := maths.LookAtUp(vector(test, "overhead"), vector(test, "origin"),
		vector(test, "up from z"))
	for _, axis := range []maths.Vec{look.X, look.Y, look.Z} {
		if !closeTo(test, axis.Len(), unity) {
			test.Errorf("an axis of %v is %v long", look, axis.Len())
		}
	}
	if !closeTo(test, look.X.Dot(look.Y), nought) || !closeTo(test, look.Y.Dot(look.Z), nought) ||
		!closeTo(test, look.X.Dot(look.Z), nought) {
		test.Errorf("the axes of %v are not at right angles", look)
	}
}

// TestARayAtNoDistanceIsAtItsStart
//
//	tests: Ray.Point
//	behaviour: a ray is at its start after no distance, whichever way it points
//	anti-test of: TestARayIsAtAPointAfterADistance
//	added: 2026-11-01
func TestARayAtNoDistanceIsAtItsStart(test *testing.T) {
	for _, way := range []string{"down", "a", "slanted way"} {
		ray := maths.Ray{At: vector(test, "b"), Dir: vector(test, way)}
		exactly(test, "point along "+way, ray.Point(nought), ray.At)
	}
}

// TestAnInfiniteDirectionIsNoNumber
//
//	tests: Vec.Unit
//	behaviour: the direction of a vector infinite on x is no number on x and zero on y and z
//	anti-test of: TestADirectionIsAsItWasWorkedBefore
//	added: 2026-11-01
func TestAnInfiniteDirectionIsNoNumber(test *testing.T) {
	got := vector(test, "infinite axis").Unit()
	if !math.IsNaN(got.X) || got.Y != nought || got.Z != nought {
		test.Errorf("the direction of an infinite vector is %v, want no number, 0, 0", got)
	}
}

// TestABoxWithNoNumberForACornerMeetsNothing
//
//	tests: Box.Hit
//	behaviour: a box with a corner that is no number is met by nothing
//	anti-test of: TestARayAimedAtAPointInsideMeetsTheBox
//	added: 2026-11-01
func TestABoxWithNoNumberForACornerMeetsNothing(test *testing.T) {
	box := maths.Box{Min: vector(test, "nan corner"), Max: vector(test, "box max")}
	ray := maths.Ray{At: vector(test, "high above"), Dir: vector(test, "down")}
	if _, _, ok := box.Hit(ray, nought, plusInf()); ok {
		test.Error("a box with a corner of no number was met")
	}
}

// TestASubspaceOfNoNumberForAScaleGivesNoNumbers
//
//	tests: Subspace.Out
//	behaviour: a scale that is no number is not read as one, and gives no number
//	anti-test of: TestInUndoesOutForAnySubspace
//	added: 2026-11-01
func TestASubspaceOfNoNumberForAScaleGivesNoNumbers(test *testing.T) {
	space := maths.Subspace{Scale: math.NaN()}
	got := space.Out(vector(test, "a"))
	if !math.IsNaN(got.X) {
		test.Errorf("a scale of no number gave %v", got)
	}
}

// TestSmoothOfNoNumberIsNoNumber
//
//	tests: Smooth
//	behaviour: the step at no number is no number
//	anti-test of: TestSmoothIsTheStepWithNoCorner
//	added: 2026-11-01
func TestSmoothOfNoNumberIsNoNumber(test *testing.T) {
	got := maths.Smooth(nought, unity, math.NaN())
	if !math.IsNaN(got) {
		test.Errorf("the step at no number is %v", got)
	}
}

// TestLightOfNoNumberHasNoLuminance
//
//	tests: Light.Luminance
//	behaviour: light of no number does not look like any amount
//	anti-test of: TestLuminanceIsLinearAndAGreyKeepsItsAmount
//	added: 2026-11-01
func TestLightOfNoNumberHasNoLuminance(test *testing.T) {
	got := maths.RGB(math.NaN(), nought, nought).Luminance()
	if !math.IsNaN(got) {
		test.Errorf("light of no number looks %v", got)
	}
}

// TestUprightOnNoNumberIsNotNoTurn
//
//	tests: Upright
//	behaviour: standing on no number gives no numbers, not the identity that standing on nothing gives
//	anti-test of: TestUprightStandsOnAnyUp
//	added: 2026-11-01
func TestUprightOnNoNumberIsNotNoTurn(test *testing.T) {
	got := maths.Upright(vector(test, "nan axis"))
	if !math.IsNaN(got.Y.X) || !math.IsNaN(got.Y.Y) || !math.IsNaN(got.Y.Z) {
		test.Errorf("standing on no number gave y %v, want no number", got.Y)
	}
}

// TestLookingAtNoNumberIsNotNoTurn
//
//	tests: LookAt
//	behaviour: facing no number gives no numbers, not the identity that facing where you stand gives
//	anti-test of: TestLookAtFacesTheTargetAndStaysLevel
//	added: 2026-11-01
func TestLookingAtNoNumberIsNotNoTurn(test *testing.T) {
	got := maths.LookAt(vector(test, "origin"), vector(test, "nan axis"))
	if !math.IsNaN(got.Z.X) || !math.IsNaN(got.Z.Y) || !math.IsNaN(got.Z.Z) {
		test.Errorf("looking at no number gave back %v, want no number", got.Z)
	}
}
