package maths_test

import (
	"math"
	"testing"

	"github.com/slayer-engine/scrith/maths"
)

// TestATurnIsRightHanded
//
//	tests: Rotation
//	behaviour: each case of turns.csv, worked by hand from the right-hand rule, is right-handed, and In undoes it
//	added: 2026-11-01
func TestATurnIsRightHanded(test *testing.T) {
	for _, row := range read(test, turnsFile) {
		turn := turned(test, row["axis"], float(test, row, "degrees"))
		direction, goesTo := vector(test, row["direction"]), vector(test, row["goes to"])
		near(test, row["name"], turn.Out(direction), goesTo)
		near(test, row["name"]+", and back", turn.In(goesTo), direction)
	}
}

// TestAboutIsRotationUnderItsOldName
//
//	tests: About, Rotation
//	behaviour: About gives the same turn as Rotation for the same axis and angle
//	added: 2026-11-01
func TestAboutIsRotationUnderItsOldName(test *testing.T) {
	axis, angle := maths.ZAxis, picked(test, "turn-radians")
	if maths.About(axis, angle) != maths.Rotation(axis, angle) {
		test.Error("About is not Rotation")
	}
}

// TestTurnsComposeInTheirOrder
//
//	tests: Orientation.Then
//	behaviour: one turn then another is worked by hand from where the axes go, and is not the other then the one
//	added: 2026-11-01
func TestTurnsComposeInTheirOrder(test *testing.T) {
	aboutZ := turned(test, "up from z", quarter)
	aboutX := turned(test, "one on x", quarter)
	nearTurn(test, "z then x", aboutZ.Then(aboutX), orientation(test, "z then x"))
	nearTurn(test, "x then z", aboutX.Then(aboutZ), orientation(test, "x then z"))
}

// TestNoTurnIsTheIdentity
//
//	tests: Rotation
//	behaviour: with no turn at all, a turn is the identity
//	added: 2026-11-01
func TestNoTurnIsTheIdentity(test *testing.T) {
	if maths.Identity != orientation(test, "no turn") {
		test.Errorf("the identity is %v", maths.Identity)
	}
}

// TestUprightOnTheAxes
//
//	tests: Upright
//	behaviour: standing on the world's up is no turn, and standing on x takes the near-x branch, worked by hand
//	added: 2026-11-01
//
// The answers are worked by hand and right-handed.
func TestUprightOnTheAxes(test *testing.T) {
	if got := maths.Upright(maths.Up); got != maths.Identity {
		test.Errorf("upright on up is %v", got)
	}
	if got, want := maths.Upright(maths.XAxis), orientation(test, "standing on x"); got != want {
		test.Errorf("upright on x is %v, want %v", got, want)
	}
}

// TestUprightPairsWithXUpToExactlyNineTenths
//
//	tests: Upright
//	behaviour: an up whose x is exactly 0.9 pairs with x, one whose x is the next number up pairs with z
//	added: 2026-11-01
//
// The pairings are as recorded.
func TestUprightPairsWithXUpToExactlyNineTenths(test *testing.T) {
	for _, row := range []struct{ name, up, want string }{
		{"at the edge", "edge stand", "standing at the edge of along x"},
		{"past the edge", "past edge stand", "standing past the edge of along x"},
	} {
		up := vector(test, row.up)
		got := maths.Upright(up)
		nearTurn(test, row.name, got, orientation(test, row.want))
		if got.Y != up {
			test.Errorf("%s: y is %v, want the up %v", row.name, got.Y, up)
		}
	}
}

// TestUprightStandsOnItsUpAndIsSquare
//
//	tests: Upright
//	behaviour: Upright stands on the up it is given, with square, right-handed axes
//	added: 2026-11-01
func TestUprightStandsOnItsUpAndIsSquare(test *testing.T) {
	up := vector(test, "upright up")
	got := maths.Upright(up)
	tight := picked(test, "tight")
	if got.Y.Sub(up.Unit()).Len() > tight {
		test.Fatalf("y is %v, not up", got.Y)
	}
	if abs(got.X.Dot(got.Y)) > tight || abs(got.X.Dot(got.Z)) > tight ||
		abs(got.Y.Dot(got.Z)) > tight {
		test.Fatal("the axes are not square")
	}
	if got.X.Cross(got.Y).Sub(got.Z).Len() > tight {
		test.Fatal("the axes are left-handed")
	}
}

// TestLookAtFacesTheTargetAndStaysLevel
//
//	tests: LookAt
//	behaviour: a camera faces its target, stays level, and has its up above nought
//	added: 2026-11-01
func TestLookAtFacesTheTargetAndStaysLevel(test *testing.T) {
	from, to := vector(test, "eye"), vector(test, "target")
	look := maths.LookAt(from, to)
	if look.Y.Y <= nought {
		test.Errorf("looking at it, up is %v", look.Y)
	}
	space := maths.Subspace{Origin: from, Orientation: look}
	near(test, "forward", space.Forward(), to.Sub(from).Unit())
	if right := space.Orientation.Out(maths.XAxis); abs(right.Y) > within(test) {
		test.Errorf("its right tilts: %v", right)
	}
}

// TestEachLookIsWorkedOrRecorded
//
//	tests: LookAtUp
//	behaviour: each look of looks.csv is the orientation of someone at from facing to, with its up or the world's
//	added: 2026-11-01
func TestEachLookIsWorkedOrRecorded(test *testing.T) {
	for _, row := range read(test, looksFile) {
		from, to := vector(test, row["from"]), vector(test, row["to"])
		got := maths.LookAtUp(from, to, upOf(test, row))
		nearTurn(test, row["name"], got, orientation(test, row["orientation"]))
	}
}

// upOf is the up a row of looks.csv gives, or the world's when it gives
// none.
func upOf(test reporter, row map[string]string) maths.Vec {
	test.Helper()
	if row["up"] == "" {
		return maths.Up
	}
	return vector(test, row["up"])
}

// TestLookAtUpKeepsTheUpGiven
//
//	tests: LookAtUp
//	behaviour: LookAtUp faces the target with the up it is given, not the world's
//	added: 2026-11-01
func TestLookAtUpKeepsTheUpGiven(test *testing.T) {
	look := maths.LookAtUp(vector(test, "side"), vector(test, "origin"),
		vector(test, "up from z"))
	if look.Z.Sub(maths.XAxis).Len() > picked(test, "tight") {
		test.Fatalf("back is %v, not +x", look.Z)
	}
	if abs(look.Y.Dot(maths.ZAxis)-unity) > picked(test, "tight") {
		test.Fatalf("up is %v, not +z", look.Y)
	}
}

// The numbers the tests of Apart and Toward are worked with. Each was
// picked by the waypoints work, 2026-12-15, except those said to be
// defined.
const (
	// turnWithin is how near two numbers or two arrows must be to count
	// as the same. The turn between orientations is worked from nine
	// products and a few sums, each good to about 1e-16, so a ten
	// thousandth of a millionth leaves room for the rounding of a few
	// steps and still tells a turn of a millionth of a radian from none.
	turnWithin = 1e-12

	// turnSmallStep is the smallest turn the tests expect Apart to find.
	// It is picked at 1e-8 radians: above the 1e-12 below which two
	// orientations are taken as the same, and small enough that the
	// sine of it is the angle to the last place.
	turnSmallStep = 1e-8

	// turnAxisWithin is how near the axis of that small turn must be.
	// An arrow is read from numbers good to 1e-16, a turn of 1e-8 is
	// 1e-8 long, so the arrow is good to about 1e-8. Picked at 1e-6
	// to leave a hundredfold room.
	turnAxisWithin = 1e-6

	// turnQuarter is a quarter turn in radians. Defined: pi over two.
	turnQuarter = math.Pi / 2

	// turnHalf is a half turn in radians. Defined: pi.
	turnHalf = math.Pi

	// turnFull is a whole turn in radians. Defined: two pi.
	turnFull = 2 * math.Pi

	// turnAngle is the angle most of the tests turn by: 1.2 radians,
	// about 69 degrees. Picked as under a quarter turn, so no test
	// reaches it by luck of a right angle.
	turnAngle = 1.2

	// turnFirst is a second angle, 0.4 radians. Picked to turn the
	// starting orientation of tests that must not start at the identity.
	turnFirst = 0.4

	// turnJustShort is how far under a half turn the anti-tests of the
	// half turn's axis rule stand: 0.1 radians. Picked as far enough
	// under, about 5.7 degrees, that the sine is 0.0998 and the axis is
	// read from it as for any other angle, and near enough to be the
	// nearest turn that is not a half turn.
	turnJustShort = 0.1

	// turnLittle is the share of a turn the tests of the ends of
	// Toward stand a thousandth off: 0.001. Picked so the distance off
	// the end, 0.0012 radians at the angle above, is a million times
	// the tolerance.
	turnLittle = 0.001
)

// turnSkew is an axis along none of the three: one, two, two, over
// three. Its length is one because one and four and four make nine.
// Picked by the waypoints work, 2026-12-15, so that no test finds it
// from a right angle.
var turnSkew = maths.V(1.0/3, 2.0/3, 2.0/3)

// turnSkewOther is a second such axis: minus two, one, two, over three,
// of length one because four and one and four make nine. Picked by the
// waypoints work, 2026-12-15, for a second direction that has a part
// below nought.
var turnSkewOther = maths.V(-2.0/3, 1.0/3, 2.0/3)

// turnSlant is an axis whose first part that is not nought is below
// nought: nought, minus one, one. It is as long as the root of two.
// Picked by the waypoints work, 2026-12-15, for the half turn's axis
// rule, which wants the first such part above nought.
var turnSlant = maths.V(0, -1, 1)

// turnSlantRule is turnSlant as the rule wants it, a unit arrow:
// nought, one, minus one, each over the root of two, which is
// 0.7071067811865476.
var turnSlantRule = maths.V(0, math.Sqrt2/2, -math.Sqrt2/2)

// turnSlantAsIs is turnSlant as a unit arrow, not turned over.
var turnSlantAsIs = maths.V(0, -math.Sqrt2/2, math.Sqrt2/2)

// turnTilted is an axis whose largest part is below nought: one, minus
// three, nought, as long as the root of ten. Picked by the waypoints
// work, 2026-12-15, so that the column of the turn that is best
// conditioned points against the rule and has to be turned over.
var turnTilted = maths.V(1, -3, 0)

// turnTiltedRule is turnTilted as a unit arrow, whose first part is
// above nought already: one, minus three, nought, over the root of ten.
var turnTiltedRule = maths.V(1/math.Sqrt(10), -3/math.Sqrt(10), 0)

// turnNear stops the test unless two arrows are within turnWithin.
func turnNear(test *testing.T, what string, got, want maths.Vec) {
	test.Helper()
	if !(got.Sub(want).Len() <= turnWithin) {
		test.Errorf("%s: got %v, want %v", what, got, want)
	}
}

// turnNearNumber stops the test unless two numbers are within the
// tolerance given.
func turnNearNumber(test *testing.T, what string, got, want, within float64) {
	test.Helper()
	if !(math.Abs(got-want) <= within) {
		test.Errorf("%s: got %v, want %v", what, got, want)
	}
}

// turnNearTurn stops the test unless two orientations are within
// turnWithin, arrow by arrow.
func turnNearTurn(test *testing.T, what string, got, want maths.Orientation) {
	test.Helper()
	turnNear(test, what+", x", got.X, want.X)
	turnNear(test, what+", y", got.Y, want.Y)
	turnNear(test, what+", z", got.Z, want.Z)
}

// turnApartIs stops the test unless the turn from one orientation to
// another is the axis and angle wanted. The axis is held to axisWithin,
// the angle to turnWithin.
func turnApartIs(test *testing.T, what string, from, other maths.Orientation,
	wantAxis maths.Vec, wantAngle, axisWithin float64) {
	test.Helper()
	axis, angle := from.Apart(other)
	if !(axis.Sub(wantAxis).Len() <= axisWithin) {
		test.Errorf("%s: axis %v, want %v", what, axis, wantAxis)
	}
	turnNearNumber(test, what+", angle", angle, wantAngle, turnWithin)
}

// turnSquare stops the test unless an orientation's arrows are one
// unit long, at right angles to one another, and right-handed.
func turnSquare(test *testing.T, what string, turn maths.Orientation) {
	test.Helper()
	for name, arrow := range map[string]maths.Vec{"x": turn.X, "y": turn.Y, "z": turn.Z} {
		turnNearNumber(test, what+", length of "+name, arrow.Len(), 1, turnWithin)
	}
	turnNearNumber(test, what+", x.y", turn.X.Dot(turn.Y), 0, turnWithin)
	turnNearNumber(test, what+", x.z", turn.X.Dot(turn.Z), 0, turnWithin)
	turnNearNumber(test, what+", y.z", turn.Y.Dot(turn.Z), 0, turnWithin)
	turnNear(test, what+", x cross y is z", turn.X.Cross(turn.Y), turn.Z)
}

// TestApartOfTheSameOrientationIsNoTurnAboutX
//
//	tests: Orientation.Apart
//	behaviour: the same orientation, the zero one read as the identity, is apart by nought about the x axis
//	added: 2026-12-15
//
// Four pairs of the same orientation: the identity, the zero value
// against the identity both ways round, and a skew turn against itself,
// whose arrows carry the rounding of a sine and a cosine.
func TestApartOfTheSameOrientationIsNoTurnAboutX(test *testing.T) {
	skew := maths.Rotation(turnSkew, turnAngle)
	for _, row := range []struct {
		name        string
		from, other maths.Orientation
	}{
		{"identity", maths.Identity, maths.Identity},
		{"zero against identity", maths.Orientation{}, maths.Identity},
		{"identity against zero", maths.Identity, maths.Orientation{}},
		{"skew against itself", skew, skew},
	} {
		axis, angle := row.from.Apart(row.other)
		if axis != maths.XAxis || angle != 0 {
			test.Errorf("%s: apart by %v about %v, want 0 about the x axis",
				row.name, angle, axis)
		}
	}
}

// TestApartOfOrientationsASmallStepAwayIsThatStep
//
//	tests: Orientation.Apart
//	behaviour: orientations 1e-8 radians apart are apart by that angle about the axis, not by nought
//	anti-test of: TestApartOfTheSameOrientationIsNoTurnAboutX
//	added: 2026-12-15
//
// The nearest turn to none that is a turn: 1e-8 radians about z, which
// is 1e-4 of a micro radian, a hundred times what separates two
// orientations that are the same.
func TestApartOfOrientationsASmallStepAwayIsThatStep(test *testing.T) {
	step := maths.Rotation(maths.ZAxis, turnSmallStep)
	turnApartIs(test, "from the identity", maths.Identity, step, maths.ZAxis,
		turnSmallStep, turnAxisWithin)
	skew := maths.Rotation(turnSkew, turnAngle)
	turnApartIs(test, "from a skew turn", skew, step.Then(skew), maths.ZAxis,
		turnSmallStep, turnAxisWithin)
}

// TestApartAQuarterTurnAboutEachAxisIsThatAxis
//
//	tests: Orientation.Apart
//	behaviour: a quarter turn about x, y or z from the identity is apart by pi over two about that axis
//	added: 2026-12-15
//
// A quarter turn is pi over two, 1.5707963267948966 radians. By the
// right-hand rule about y it takes x to minus z and z to x, and half
// the sum of each axis crossed with where it goes is (0, 1, 0) there:
// the sine of the turn, one, times its axis, y.
func TestApartAQuarterTurnAboutEachAxisIsThatAxis(test *testing.T) {
	for name, axis := range map[string]maths.Vec{
		"x": maths.XAxis, "y": maths.YAxis, "z": maths.ZAxis} {
		turnApartIs(test, name, maths.Identity,
			maths.Rotation(axis, turnQuarter), axis, turnQuarter, turnWithin)
	}
}

// TestApartTheQuarterTurnBackIsAboutTheOppositeAxis
//
//	tests: Orientation.Apart
//	behaviour: from a quarter turn back to the identity is pi over two about minus the axis, not minus pi over two
//	anti-test of: TestApartAQuarterTurnAboutEachAxisIsThatAxis
//	added: 2026-12-15
//
// The angle is never below nought: the turn the other way is the same
// angle about the opposite axis.
func TestApartTheQuarterTurnBackIsAboutTheOppositeAxis(test *testing.T) {
	for name, axis := range map[string]maths.Vec{
		"x": maths.XAxis, "y": maths.YAxis, "z": maths.ZAxis} {
		turnApartIs(test, name, maths.Rotation(axis, turnQuarter),
			maths.Identity, axis.Neg(), turnQuarter, turnWithin)
	}
}

// TestApartGivesTheAxisInTheParentsSpace
//
//	tests: Orientation.Apart
//	behaviour: a quarter turn about the parent's x axis after a start is about x, however the start is turned
//	added: 2026-12-15
//
// The start is a quarter turn about y, which takes its own x axis to
// minus z. The other is the start then turned a quarter about the
// parent's x, which is Rotation(x).Then(start): the turn between them
// is that quarter about x, in the parent's space.
func TestApartGivesTheAxisInTheParentsSpace(test *testing.T) {
	start := maths.Rotation(maths.YAxis, turnQuarter)
	other := maths.Rotation(maths.XAxis, turnQuarter).Then(start)
	turnApartIs(test, "after the start", start, other, maths.XAxis,
		turnQuarter, turnWithin)
}

// TestApartOfATurnInsideTheChildIsAboutTheChildsAxisAsTheParentSees
//
//	tests: Orientation.Apart
//	behaviour: a quarter turn about the start's own x is about minus z in the parent, where the start's x goes
//	anti-test of: TestApartGivesTheAxisInTheParentsSpace
//	added: 2026-12-15
//
// The same start, turned by a quarter about its own x: start.Then of
// Rotation(x). Its own x axis is minus z in the parent, so the axis
// given is 0, 0, -1, and not x.
func TestApartOfATurnInsideTheChildIsAboutTheChildsAxisAsTheParentSees(
	test *testing.T) {
	start := maths.Rotation(maths.YAxis, turnQuarter)
	other := start.Then(maths.Rotation(maths.XAxis, turnQuarter))
	turnApartIs(test, "inside the start", start, other,
		maths.V(0, 0, -1), turnQuarter, turnWithin)
}

// TestApartAHalfTurnGivesTheAxisWhoseFirstPartIsAboveNought
//
//	tests: Orientation.Apart
//	behaviour: a half turn about an axis or its opposite is given about the one whose first part is above nought
//	added: 2026-12-15
//
// Half a turn about y is y, and about minus y is the same orientation:
// both give y. The axis nought, minus one, one is the same turn as
// nought, one, minus one, and the second has its first part that is
// not nought above nought. A half turn the other way, minus pi, is the
// same half turn, and gives the same axis.
func TestApartAHalfTurnGivesTheAxisWhoseFirstPartIsAboveNought(
	test *testing.T) {
	turnApartIs(test, "about y", maths.Identity,
		maths.Rotation(maths.YAxis, turnHalf), maths.YAxis, turnHalf, turnWithin)
	turnApartIs(test, "about minus y", maths.Identity,
		maths.Rotation(maths.YAxis.Neg(), turnHalf), maths.YAxis, turnHalf,
		turnWithin)
	turnApartIs(test, "by minus pi about y", maths.Identity,
		maths.Rotation(maths.YAxis, -turnHalf), maths.YAxis, turnHalf, turnWithin)
	turnApartIs(test, "about the slant", maths.Identity,
		maths.Rotation(turnSlant, turnHalf), turnSlantRule, turnHalf, turnWithin)
	turnApartIs(test, "about the slant turned over", maths.Identity,
		maths.Rotation(turnSlant.Neg(), turnHalf), turnSlantRule, turnHalf,
		turnWithin)
	turnApartIs(test, "about the tilt", maths.Identity,
		maths.Rotation(turnTilted, turnHalf), turnTiltedRule, turnHalf, turnWithin)
	skew := maths.Rotation(turnSkew, turnFirst)
	turnApartIs(test, "from a skew start", skew,
		maths.Rotation(turnSlant, turnHalf).Then(skew), turnSlantRule, turnHalf,
		turnWithin)
}

// TestApartJustShortOfAHalfTurnKeepsTheAxisItHas
//
//	tests: Orientation.Apart
//	behaviour: a turn 0.1 radians short of a half about 0, -1, 1 is given about that axis, not turned over
//	anti-test of: TestApartAHalfTurnGivesTheAxisWhoseFirstPartIsAboveNought
//	added: 2026-12-15
//
// The rule is for a half turn only. At pi minus a tenth the sine is
// 0.0998, a turn with one axis only, and that is the axis given.
func TestApartJustShortOfAHalfTurnKeepsTheAxisItHas(test *testing.T) {
	turnApartIs(test, "just short", maths.Identity,
		maths.Rotation(turnSlant, turnHalf-turnJustShort), turnSlantAsIs,
		turnHalf-turnJustShort, turnWithin)
}

// TestApartRecoversAnyAxisAndAnAngleUnderAHalfTurn
//
//	tests: Orientation.Apart
//	behaviour: for skew axes and angles from 0.5 to 3.1 radians, from the identity or a start, they come back
//	added: 2026-12-15
//
// The other is Rotation(axis, angle).Then(start), so the turn between
// them is the axis and angle put in. The angles run either side of a
// quarter turn, 0.5 and 1.5 under it and 2.5 and 3.1 over, so the
// turn is read both from its sine and, past a quarter, from its
// cosine.
func TestApartRecoversAnyAxisAndAnAngleUnderAHalfTurn(test *testing.T) {
	for _, start := range []maths.Orientation{maths.Identity,
		maths.Rotation(maths.ZAxis, turnFirst)} {
		for _, axis := range []maths.Vec{turnSkew, turnSkewOther, maths.YAxis} {
			for _, angle := range []float64{0.5, 1.5, 2.5, 3.1} {
				turnApartIs(test, "recovered", start,
					maths.Rotation(axis, angle).Then(start), axis, angle, turnWithin)
			}
		}
	}
}

// TestApartAnAngleOverAHalfTurnIsTheShortWayRound
//
//	tests: Orientation.Apart
//	behaviour: a turn of 3.2, 4.0 or 5.5 radians is given as the opposite axis and two pi less the angle
//	anti-test of: TestApartRecoversAnyAxisAndAnAngleUnderAHalfTurn
//	added: 2026-12-15
//
// Turning past a half turn is the same as turning the other way by what
// is left of a whole turn: 3.2 is 3.083185307179586 the other way
// (two pi is 6.283185307179586), 4.0 is 2.283185307179586, and 5.5 is
// 0.783185307179586.
func TestApartAnAngleOverAHalfTurnIsTheShortWayRound(test *testing.T) {
	for _, row := range []struct{ angle, short float64 }{
		{3.2, turnFull - 3.2}, {4.0, turnFull - 4.0}, {5.5, turnFull - 5.5}} {
		for _, axis := range []maths.Vec{turnSkew, maths.YAxis} {
			turnApartIs(test, "the short way", maths.Identity,
				maths.Rotation(axis, row.angle), axis.Neg(), row.short, turnWithin)
		}
	}
}

// TestTowardAtNoughtIsThisOrientation
//
//	tests: Orientation.Toward
//	behaviour: a share of nought is the orientation it started from, bit for bit
//	added: 2026-12-15
func TestTowardAtNoughtIsThisOrientation(test *testing.T) {
	start := maths.Rotation(maths.ZAxis, turnFirst)
	other := maths.Rotation(maths.XAxis, turnAngle).Then(start)
	if got := start.Toward(other, 0); got != start {
		test.Errorf("a share of nought is %v, want the start %v", got, start)
	}
}

// TestTowardJustPastNoughtHasMovedAlongTheWay
//
//	tests: Orientation.Toward
//	behaviour: a share of 0.001 of 0.6 radians about z is 0.0006 radians about z
//	anti-test of: TestTowardAtNoughtIsThisOrientation
//	added: 2026-12-15
//
// A thousandth of 0.6 radians is 0.0006, and is no longer the start.
func TestTowardJustPastNoughtHasMovedAlongTheWay(test *testing.T) {
	other := maths.Rotation(maths.ZAxis, 0.6)
	got := maths.Identity.Toward(other, turnLittle)
	turnNearTurn(test, "a thousandth", got, maths.Rotation(maths.ZAxis, 0.0006))
	if got == maths.Identity {
		test.Error("a thousandth of the way has not moved")
	}
}

// TestTowardAtOneIsTheOther
//
//	tests: Orientation.Toward
//	behaviour: a share of one is the other orientation, from a start, the identity or the zero value
//	added: 2026-12-15
func TestTowardAtOneIsTheOther(test *testing.T) {
	start := maths.Rotation(maths.ZAxis, turnFirst)
	other := maths.Rotation(turnSkew, turnAngle).Then(start)
	turnNearTurn(test, "from a start", start.Toward(other, 1), other)
	turnNearTurn(test, "from the identity", maths.Identity.Toward(other, 1), other)
	turnNearTurn(test, "from the zero value", maths.Orientation{}.Toward(other, 1),
		other)
}

// TestTowardJustShortOfOneIsShortByThatShare
//
//	tests: Orientation.Toward
//	behaviour: a share of 0.999 of 1.2 radians leaves 0.0012 radians still to go about the same axis
//	anti-test of: TestTowardAtOneIsTheOther
//	added: 2026-12-15
//
// A thousandth of 1.2 radians is 0.0012.
func TestTowardJustShortOfOneIsShortByThatShare(test *testing.T) {
	start := maths.Rotation(maths.ZAxis, turnFirst)
	other := maths.Rotation(turnSkew, turnAngle).Then(start)
	got := start.Toward(other, 1-turnLittle)
	turnApartIs(test, "what is left", got, other, turnSkew,
		turnLittle*turnAngle, turnAxisWithin)
}

// TestTowardAtAHalfIsHalfTheAngleAboutTheSameAxis
//
//	tests: Orientation.Toward
//	behaviour: a share of a half of a turn of 1.2 radians about a skew axis is 0.6 radians about it
//	added: 2026-12-15
//
// Half of 1.2 is 0.6, from the identity and from a start.
func TestTowardAtAHalfIsHalfTheAngleAboutTheSameAxis(test *testing.T) {
	whole := maths.Rotation(turnSkew, turnAngle)
	turnNearTurn(test, "from the identity", maths.Identity.Toward(whole, 0.5),
		maths.Rotation(turnSkew, turnAngle/2))
	start := maths.Rotation(maths.ZAxis, turnFirst)
	turnNearTurn(test, "from a start", start.Toward(whole.Then(start), 0.5),
		maths.Rotation(turnSkew, turnAngle/2).Then(start))
}

// TestTowardAtAHalfOfMoreThanAHalfTurnGoesTheShortWay
//
//	tests: Orientation.Toward
//	behaviour: halfway to a turn of 1.1 pi about z is minus 0.45 pi about z, the short way, not 0.55 pi
//	anti-test of: TestTowardAtAHalfIsHalfTheAngleAboutTheSameAxis
//	added: 2026-12-15
//
// 1.1 pi about z is 0.9 pi the other way, minus z, and half of that is
// 0.45 pi the other way: minus 0.45 pi about z. Half of the long way
// round would be 0.55 pi about z, which is not it.
func TestTowardAtAHalfOfMoreThanAHalfTurnGoesTheShortWay(test *testing.T) {
	other := maths.Rotation(maths.ZAxis, 1.1*turnHalf)
	got := maths.Identity.Toward(other, 0.5)
	turnNearTurn(test, "the short way", got,
		maths.Rotation(maths.ZAxis, -0.45*turnHalf))
}

// TestTowardBeyondOneTurnsOnAtTheSameRate
//
//	tests: Orientation.Toward
//	behaviour: shares of 1.001, 1.5, 2 and minus 1 of 0.3 radians about z turn on and back at the same rate
//	added: 2026-12-15
//
// The shares of 0.3 radians are 0.3003, 0.45, 0.6 and minus 0.3.
func TestTowardBeyondOneTurnsOnAtTheSameRate(test *testing.T) {
	other := maths.Rotation(maths.ZAxis, 0.3)
	for _, row := range []struct{ share, angle float64 }{
		{1 + turnLittle, 0.3003}, {1.5, 0.45}, {2, 0.6}, {-1, -0.3}} {
		turnNearTurn(test, "beyond", maths.Identity.Toward(other, row.share),
			maths.Rotation(maths.ZAxis, row.angle))
	}
}

// TestTowardJustUnderOneHasNotPassedTheOther
//
//	tests: Orientation.Toward
//	behaviour: at 0.999 of 0.3 radians the other is still ahead about plus z, at 1.001 it is behind about minus z
//	anti-test of: TestTowardBeyondOneTurnsOnAtTheSameRate
//	added: 2026-12-15
//
// A thousandth either side of one is 0.0003 radians either side of the
// other: ahead is about z and past is about minus z.
func TestTowardJustUnderOneHasNotPassedTheOther(test *testing.T) {
	other := maths.Rotation(maths.ZAxis, 0.3)
	turnApartIs(test, "under", maths.Identity.Toward(other, 1-turnLittle), other,
		maths.ZAxis, 0.0003, turnAxisWithin)
	turnApartIs(test, "over", maths.Identity.Toward(other, 1+turnLittle), other,
		maths.ZAxis.Neg(), 0.0003, turnAxisWithin)
}

// TestTowardGivesUnitSquareRightHandedAxes
//
//	tests: Orientation.Toward
//	behaviour: for shares from minus 0.7 to 3 the axes are one unit long, at right angles, and right-handed
//	added: 2026-12-15
func TestTowardGivesUnitSquareRightHandedAxes(test *testing.T) {
	start := maths.Rotation(maths.ZAxis, turnFirst)
	other := maths.Rotation(turnSkew, 2.0).Then(start)
	for _, share := range []float64{-0.7, 0.3, 0.5, 1, 1.7, 3} {
		turnSquare(test, "share", start.Toward(other, share))
	}
}

// TestTowardTurnsAtAnEvenRateNotByBlendingAxes
//
//	tests: Orientation.Toward
//	behaviour: a third of a quarter turn about z puts x at 30 degrees, where blending the axes would put it at 26.6
//	anti-test of: TestTowardGivesUnitSquareRightHandedAxes
//	added: 2026-12-15
//
// A third of 90 degrees is 30, so x is at cos 30, sin 30, which is
// 0.8660254037844386, 0.5. Taking a third of the way along the chord
// from x to y, and making it one unit long, would give 26.57 degrees,
// whose tangent is a half over a share of two thirds.
func TestTowardTurnsAtAnEvenRateNotByBlendingAxes(test *testing.T) {
	got := maths.Identity.Toward(maths.Rotation(maths.ZAxis, turnQuarter), 1.0/3)
	turnNear(test, "x", got.X, maths.V(math.Sqrt(3)/2, 0.5, 0))
	turnNear(test, "y", got.Y, maths.V(-0.5, math.Sqrt(3)/2, 0))
}

// TestTowardAHalfAppliedTwiceIsTheWhole
//
//	tests: Orientation.Toward, Orientation.Apart
//	behaviour: the turn from a start to its half way point, made again from there, arrives at the other
//	added: 2026-12-15
//
// The other is a turn of 1.0 about x after the start, so the turn to
// the half way point is 0.5 about x. Made twice it is 1.0.
func TestTowardAHalfAppliedTwiceIsTheWhole(test *testing.T) {
	start := maths.Rotation(maths.ZAxis, turnFirst)
	other := maths.Rotation(maths.XAxis, 1.0).Then(start)
	middle := start.Toward(other, 0.5)
	axis, angle := start.Apart(middle)
	turnNearNumber(test, "the first half", angle, 0.5, turnWithin)
	twice := maths.Rotation(axis, angle).Then(middle)
	turnNearTurn(test, "twice", twice, other)
}

// TestTowardAHalfAppliedOnceIsStillHalfShort
//
//	tests: Orientation.Toward, Orientation.Apart
//	behaviour: after one half of a turn of 1.0 about x, 0.5 radians about x are still to go
//	anti-test of: TestTowardAHalfAppliedTwiceIsTheWhole
//	added: 2026-12-15
func TestTowardAHalfAppliedOnceIsStillHalfShort(test *testing.T) {
	start := maths.Rotation(maths.ZAxis, turnFirst)
	other := maths.Rotation(maths.XAxis, 1.0).Then(start)
	turnApartIs(test, "still to go", start.Toward(other, 0.5), other,
		maths.XAxis, 0.5, turnWithin)
}

// TestTowardAHalfTurnGoesAboutTheAxisApartGives
//
//	tests: Orientation.Toward
//	behaviour: halfway to a half turn about nought, minus one, one is a quarter turn about nought, one, minus one
//	added: 2026-12-15
//
// Apart gives that half turn about nought, one, minus one, so a half
// of it is a quarter turn about that, which is the opposite turn from a
// quarter turn about nought, minus one, one.
func TestTowardAHalfTurnGoesAboutTheAxisApartGives(test *testing.T) {
	other := maths.Rotation(turnSlant, turnHalf)
	got := maths.Identity.Toward(other, 0.5)
	turnNearTurn(test, "a quarter", got, maths.Rotation(turnSlantRule, turnQuarter))
}

// TestTowardJustShortOfAHalfTurnGoesAboutItsOwnAxis
//
//	tests: Orientation.Toward
//	behaviour: halfway to a turn 0.1 short of a half about nought, minus one, one is about that axis
//	anti-test of: TestTowardAHalfTurnGoesAboutTheAxisApartGives
//	added: 2026-12-15
func TestTowardJustShortOfAHalfTurnGoesAboutItsOwnAxis(test *testing.T) {
	short := turnHalf - turnJustShort
	other := maths.Rotation(turnSlant, short)
	got := maths.Identity.Toward(other, 0.5)
	turnNearTurn(test, "short", got, maths.Rotation(turnSlantAsIs, short/2))
}
