package maths_test

import (
	"math"
	"testing"

	"github.com/slayer-engine/scrith/maths"
)

// TestPartsKeepTheirPlaces
//
//	tests: V, RGB
//	behaviour: V and RGB keep their three parts in order, unswapped
//	anti-test of: TestAVectorsArithmetic
//	added: 2026-11-01
func TestPartsKeepTheirPlaces(test *testing.T) {
	first := maths.V(picked(test, "half"), picked(test, "doubling"), picked(test, "within"))
	if first.X != picked(test, "half") || first.Y != picked(test, "doubling") || first.Z != picked(test, "within") {
		test.Errorf("V swapped its parts: %v", first)
	}
	lamp := maths.RGB(picked(test, "half"), picked(test, "doubling"), picked(test, "within"))
	if lamp.R != picked(test, "half") || lamp.G != picked(test, "doubling") || lamp.B != picked(test, "within") {
		test.Errorf("RGB swapped its parts: %v", lamp)
	}
}

// TestAddingIsNotSubtracting
//
//	tests: Vec.Add, Vec.Sub, Vec.Neg
//	behaviour: adding two vectors is not subtracting them, and a vector is not its own negative
//	anti-test of: TestAdditionCommutesAndSubtractionUndoesIt
//	added: 2026-11-01
func TestAddingIsNotSubtracting(test *testing.T) {
	first, second := vector(test, "a"), vector(test, "b")
	if first.Add(second) == first.Sub(second) {
		test.Errorf("add and sub agree on %v and %v", first, second)
	}
	if first.Neg() == first {
		test.Errorf("%v is its own negative", first)
	}
}

// TestScalingByOneIsNothingAndByNoughtIsEverything
//
//	tests: Vec.Scale
//	behaviour: scaling by one leaves a vector as it was, and by nought leaves the origin, which is not one long
//	anti-test of: TestALengthScalesAndADirectionIsOneLong
//	added: 2026-11-01
func TestScalingByOneIsNothingAndByNoughtIsEverything(test *testing.T) {
	first := vector(test, "a")
	exactly(test, "by one", first.Scale(unity), first)
	exactly(test, "by nought", first.Scale(nought), vector(test, "origin"))
}

// TestTheAxesAreAtRightAngles
//
//	tests: Vec.Dot
//	behaviour: the axes are at right angles to one another, not along one another, and each is one long
//	anti-test of: TestTheAxesCrossRightHanded
//	added: 2026-11-01
func TestTheAxesAreAtRightAngles(test *testing.T) {
	if maths.XAxis.Dot(maths.YAxis) != nought || maths.YAxis.Dot(maths.ZAxis) != nought {
		test.Error("the axes are not at right angles")
	}
	if maths.XAxis.Dot(maths.XAxis) != unity {
		test.Error("an axis is not one long")
	}
}

// TestCrossProductOfSwappedVectorsIsOpposite
//
//	tests: Vec.Cross
//	behaviour: the cross product runs one way, swapped vectors give different products, unlike the dot
//	anti-test of: TestADotProductCommutes
//	added: 2026-11-01
func TestCrossProductOfSwappedVectorsIsOpposite(test *testing.T) {
	first, second := vector(test, "a"), vector(test, "b")
	if first.Cross(second) == second.Cross(first) {
		test.Error("the cross product does not mind the order")
	}
}

// TestALengthIsNeverNegative
//
//	tests: Vec.Len
//	behaviour: a length is never negative, and a vector is as long as its negative
//	anti-test of: TestADotProductAndALength
//	added: 2026-11-01
func TestALengthIsNeverNegative(test *testing.T) {
	first := vector(test, "a")
	if first.Len() < nought || first.Len() != first.Neg().Len() {
		test.Errorf("%v is %v long and its negative %v", first, first.Len(), first.Neg().Len())
	}
}

// TestABoxTurnedInsideOutIsNotMetStraightOn
//
//	tests: Box.Hit
//	behaviour: a ray straight down through a box with its corners swapped does not meet it
//	anti-test of: TestABoxIsMetWhereARayCrossesIt
//	added: 2026-11-01
func TestABoxTurnedInsideOutIsNotMetStraightOn(test *testing.T) {
	inverted := maths.Box{Min: vector(test, "box max"), Max: vector(test, "box min")}
	ray := maths.Ray{At: vector(test, "high above"), Dir: vector(test, "down")}
	if _, _, ok := inverted.Hit(ray, nought, plusInf()); ok {
		test.Error("a ray straight down met a box turned inside out")
	}
}

// TestARayFromInsideEntersAtNear
//
//	tests: Box.Hit
//	behaviour: a ray that starts inside the box enters at near and not before it
//	anti-test of: TestAHitLiesInsideTheBoxAndBetweenNearAndFar
//	added: 2026-11-01
func TestARayFromInsideEntersAtNear(test *testing.T) {
	ray := maths.Ray{At: vector(test, "origin"), Dir: vector(test, "down")}
	near := picked(test, "half")
	enter, _, ok := unitBox(test).Hit(ray, near, plusInf())
	if !ok || enter != near {
		test.Errorf("entered at %v, want %v", enter, near)
	}
}

// TestTheBoxOfNoEdgeIsNotAUnitBox
//
//	tests: Everywhere, Box.Hit
//	behaviour: a ray from far away meets the box of no edge and does not meet the unit box
//	anti-test of: TestTheBoxOfNoEdgeCatchesEveryDrawnRay
//	added: 2026-11-01
func TestTheBoxOfNoEdgeIsNotAUnitBox(test *testing.T) {
	ray := maths.Ray{At: vector(test, "beyond everything"), Dir: vector(test, "down")}
	if _, _, ok := maths.Everywhere().Hit(ray, nought, plusInf()); !ok {
		test.Error("a ray from far away missed a box with no edge")
	}
	if _, _, ok := unitBox(test).Hit(ray, nought, plusInf()); ok {
		test.Error("a ray from far away met a box of one unit")
	}
}

// TestAQuarterTurnIsNotNoTurnAndNotLeftHanded
//
//	tests: Rotation
//	behaviour: a quarter turn is not the identity and does not go the left-handed way
//	anti-test of: TestATurnIsRightHanded
//	added: 2026-11-01
func TestAQuarterTurnIsNotNoTurnAndNotLeftHanded(test *testing.T) {
	turn := turned(test, "up from z", quarter)
	if turn == maths.Identity {
		test.Error("a quarter turn is no turn")
	}
	if turn.Out(maths.XAxis).Near(maths.YAxis.Neg(), within(test)) {
		test.Error("a quarter turn about z went the left-handed way")
	}
}

// TestTurnsDoNotCommute
//
//	tests: Orientation.Then
//	behaviour: two turns about different axes do not give the same turn in the other order
//	anti-test of: TestTurnsComposeInTheirOrder
//	added: 2026-11-01
func TestTurnsDoNotCommute(test *testing.T) {
	aboutZ, aboutX := turned(test, "up from z", quarter), turned(test, "one on x", quarter)
	first, second := aboutZ.Then(aboutX), aboutX.Then(aboutZ)
	if first.X.Near(second.X, within(test)) && first.Y.Near(second.Y, within(test)) {
		test.Error("two turns about different axes commute")
	}
}

// TestInIsNotOut
//
//	tests: Orientation.In, Orientation.Out
//	behaviour: for a quarter turn In is the way back and does not agree with Out
//	anti-test of: TestInUndoesOutForAnyTurn
//	added: 2026-11-01
func TestInIsNotOut(test *testing.T) {
	turn, direction := turned(test, "up from z", quarter), vector(test, "one on x")
	if turn.In(direction).Near(turn.Out(direction), within(test)) {
		test.Error("in and out agree on a quarter turn")
	}
}

// TestLookingElsewhereIsATurn
//
//	tests: LookAt
//	behaviour: looking at a target from an eye elsewhere is a turn, not the identity
//	anti-test of: TestNoTurnIsTheIdentity
//	added: 2026-11-01
func TestLookingElsewhereIsATurn(test *testing.T) {
	if maths.LookAt(vector(test, "eye"), vector(test, "target")) == maths.Identity {
		test.Error("looking at the target is no turn")
	}
}

// TestStandingOnSomethingElseIsATurn
//
//	tests: Upright
//	behaviour: standing on a slanted up is a turn, not the identity that the world's up gives
//	anti-test of: TestUprightOnTheAxes
//	added: 2026-11-01
func TestStandingOnSomethingElseIsATurn(test *testing.T) {
	if maths.Upright(vector(test, "upright up")) == maths.Identity {
		test.Error("standing on a slanted up is no turn")
	}
}

// TestAnOriginMovesAPoint
//
//	tests: Subspace.Out, Subspace.In
//	behaviour: a subspace with an origin does not leave a point where it was, going out or in
//	anti-test of: TestAnEmptySubspaceIsItsParent
//	added: 2026-11-01
func TestAnOriginMovesAPoint(test *testing.T) {
	moved := maths.Subspace{Origin: vector(test, "a")}
	point := vector(test, "a point")
	if moved.Out(point) == point || moved.In(point) == point {
		test.Error("a subspace with an origin left a point where it was")
	}
}

// TestADoubleSpaceMakesDistancesLongerGoingOut
//
//	tests: Subspace.Out, Subspace.In
//	behaviour: a double space makes a distance longer going out and shorter coming in, not the reverse
//	anti-test of: TestADistanceInsideIsScaleTimesItOutside
//	added: 2026-11-01
func TestADoubleSpaceMakesDistancesLongerGoingOut(test *testing.T) {
	doubled := maths.Subspace{Scale: picked(test, "doubling")}
	point := vector(test, "a")
	if doubled.Out(point).Len() <= point.Len() || doubled.In(point).Len() >= point.Len() {
		test.Error("a double space shrank going out or grew coming in")
	}
}

// TestARayTakenInKeepsItsDirectionOneLong
//
//	tests: Subspace.RayIn
//	behaviour: a ray taken into a doubled, turned subspace keeps its direction one unit long, not scaled
//	anti-test of: TestASubspaceTakesPointsAndRaysAcross
//	added: 2026-11-01
func TestARayTakenInKeepsItsDirectionOneLong(test *testing.T) {
	doubled := maths.Subspace{Scale: picked(test, "doubling"),
		Orientation: turned(test, "up from z", quarter)}
	ray := maths.Ray{At: vector(test, "a"), Dir: maths.XAxis}
	if got := doubled.RayIn(ray).Dir.Len(); !closeTo(test, got, unity) {
		test.Errorf("the direction is %v long inside", got)
	}
}

// TestASubspaceDoesNotFacePlusZ
//
//	tests: Subspace.Forward
//	behaviour: a subspace with no turn faces its minus z, not its plus z
//	anti-test of: TestASubspaceFacesItsMinusZ
//	added: 2026-11-01
func TestASubspaceDoesNotFacePlusZ(test *testing.T) {
	facing := maths.Subspace{}.Forward()
	if facing == maths.ZAxis {
		test.Error("a subspace faces plus z")
	}
}

// TestTheEyeWeighsGreenMostAndBlueLeast
//
//	tests: Light.Luminance
//	behaviour: green weighs most and blue least with red between, and the weights add to one
//	anti-test of: TestLuminanceIsTheEyesWeighting
//	added: 2026-11-01
//
// The weights add to one so white looks as bright as its number.
func TestTheEyeWeighsGreenMostAndBlueLeast(test *testing.T) {
	red := maths.RGB(unity, nought, nought).Luminance()
	green := maths.RGB(nought, unity, nought).Luminance()
	blue := maths.RGB(nought, nought, unity).Luminance()
	if !(green > red && red > blue) {
		test.Errorf("weights: red %v, green %v, blue %v", red, green, blue)
	}
	if got := maths.Grey(unity).Luminance(); !closeTo(test, got, unity) {
		test.Errorf("white looks %v", got)
	}
}

// TestNoLightAddsNothingAndWhiteChangesNothing
//
//	tests: Light.Add, Light.Times, Light.Scale
//	behaviour: no light added and white multiplied change nothing, add and multiply differ, nought leaves none
//	anti-test of: TestLightsArithmetic
//	added: 2026-11-01
//
// Scaling or multiplying by nought leaves no light.
func TestNoLightAddsNothingAndWhiteChangesNothing(test *testing.T) {
	first := light(test, "a")
	if first.Add(maths.Grey(nought)) != first || first.Times(maths.Grey(unity)) != first {
		test.Error("nothing added or white multiplied changed the light")
	}
	if first.Add(first) == first.Times(first) {
		test.Error("adding and multiplying agree")
	}
	if got := first.Scale(nought); got != maths.Grey(nought) {
		test.Errorf("light scaled by nought is %v", got)
	}
	if got := first.Times(maths.Grey(nought)); got != maths.Grey(nought) {
		test.Errorf("light through nothing is %v", got)
	}
}

// TestAboutDependsOnTheAxis
//
//	tests: About
//	behaviour: a turn about one axis is not the turn by the same angle about another axis
//	anti-test of: TestAboutIsRotationUnderItsOldName
//	added: 2026-11-01
func TestAboutDependsOnTheAxis(test *testing.T) {
	angle := picked(test, "turn-radians")
	if maths.About(maths.XAxis, angle) == maths.About(maths.ZAxis, angle) {
		test.Error("turns about different axes are the same")
	}
}

// TestNothingIsNearWithinLessThanNought
//
//	tests: Vec.Near
//	behaviour: a negative within takes in nothing, so a point is not near itself, as a reflexive near would have it
//	anti-test of: TestNearIsSymmetricAndReflexive
//	added: 2026-11-01
func TestNothingIsNearWithinLessThanNought(test *testing.T) {
	first := vector(test, "a")
	if first.Near(first, -picked(test, "half")) {
		test.Error("a point is near itself within less than nought")
	}
}

// TestADegreeIsASmallPartOfARadian
//
//	tests: package
//	behaviour: a degree is under a radian, and a half turn counted in degrees times Degree is pi
//	added: 2026-11-01
func TestADegreeIsASmallPartOfARadian(test *testing.T) {
	if maths.Degree >= unity {
		test.Errorf("a degree is %v radians", maths.Degree)
	}
	if got := quarter * maths.Degree * picked(test, "doubling"); !closeTo(test, got, math.Pi) {
		test.Errorf("a half turn is %v radians", got)
	}
}

// TestAViewAlongItsOwnUpFallsBack
//
//	tests: LookAtUp
//	behaviour: looking along its own up, a view falls back to another up and keeps unit axes, not nothing
//	anti-test of: TestEachLookIsWorkedOrRecorded
//	added: 2026-11-01
func TestAViewAlongItsOwnUpFallsBack(test *testing.T) {
	look := maths.LookAtUp(vector(test, "origin"), vector(test, "down"), vector(test, "down"))
	for _, axis := range []maths.Vec{look.X, look.Y, look.Z} {
		if !closeTo(test, axis.Len(), unity) {
			test.Errorf("a view along its own up gave %v", look)
		}
	}
}
