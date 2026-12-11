package thing

import (
	"math"
	"testing"
	"time"

	"github.com/slayer-engine/scrith/maths"
)

// What the orbit anti-tests work with, each chosen for the test that asks.
const (
	// orbitPastAlong is how far along x a unit axis is that is past the
	// 0.9 orbit.go holds, so that the orbit takes z as its first axis.
	orbitPastAlong = 0.95
	// orbitPastLight is a share of the speed of light past the whole of
	// it, a speed that no beam has.
	orbitPastLight = 1.5
)

// A shrinking thing before its birth, worked by hand: at a rate of -3 and
// a birth at one second, nought seconds on is an age of -1 second, and the
// product of the two is 3, which the old code showed as a scale of 3.
const (
	// birthRate is the rate, a second, of the thing that is not yet born.
	birthRate = 3
	// birthSecond is when it is born, in seconds.
	birthSecond = 1
)

// TestAShrinkingGrowingIsNothingBeforeItsBirth
//
//	tests: Growing.At
//	behaviour: a growing subspace of negative rate is as good as nothing before its birth
//	regression of: Growing.At gave rate times a negative age, a positive scale, before birth (2026-12-10)
//	added: 2026-12-10
func TestAShrinkingGrowingIsNothingBeforeItsBirth(t *testing.T) {
	shrinking := Growing{From: birthSecond * time.Second, Rate: -birthRate}
	birth := picked(t, "orbit-birth-tolerance")
	if scale := shrinking.At(nought).Scale; !(scale > nought) || scale > birth {
		t.Errorf("before its birth, at a rate of -%d, the scale is %v",
			birthRate, scale)
	}
}

// TestAGrowingOfPositiveRateIsNothingBeforeItsBirthAndRateAfter
//
//	tests: Growing.At
//	behaviour: a positive rate is nothing a second before birth and the rate itself a second after
//	anti-test of: TestAShrinkingGrowingIsNothingBeforeItsBirth
//	added: 2026-12-10
func TestAGrowingOfPositiveRateIsNothingBeforeItsBirthAndRateAfter(t *testing.T) {
	growing := Growing{From: birthSecond * time.Second, Rate: birthRate}
	birth := picked(t, "orbit-birth-tolerance")
	if scale := growing.At(nought).Scale; scale > birth {
		t.Errorf("a second before its birth the scale is %v", scale)
	}
	if scale := growing.At(pair * birthSecond * time.Second).Scale; scale != birthRate {
		t.Errorf("a second after its birth the scale is %v, want %d",
			scale, birthRate)
	}
}

// TestAnOrbitOfNoRadiusStaysAtItsCentre
//
//	tests: Orbit.At
//	behaviour: an orbit of no radius is at its centre at every time
//	anti-test of: TestOrbitGoesRound
//	added: 2026-12-10
//
// An orbit goes round its centre at its radius; with no radius there is
// nothing to go round at, and it stays on the centre.
func TestAnOrbitOfNoRadiusStaysAtItsCentre(t *testing.T) {
	centre := orbitPoint(t, "centre")
	idle := Orbit{Centre: centre, Period: time.Second}
	for _, at := range []time.Duration{nought, time.Second / pair, time.Hour} {
		if got := idle.At(at).Origin; !got.Near(centre, orbitTight(t)) {
			t.Errorf("at %v an orbit of no radius is at %v", at, got)
		}
	}
}

// TestAnUnlockedOrbitKeepsItsFacingAllTheWayRound
//
//	tests: Orbit.At
//	behaviour: an unlocked orbit keeps the thing's facing at every quarter
//	anti-test of: TestALockedOrbitKeepsOneFaceToTheCentre
//	added: 2026-12-10
//
// An unlocked orbit does not turn the thing as it goes round: the face
// that a locked moon keeps to the centre stays where it was.
func TestAnUnlockedOrbitKeepsItsFacingAllTheWayRound(t *testing.T) {
	unlocked := orbitMoon(t, false)
	away := maths.XAxis.Neg()
	for k := range pickedCount(t, "orbit-moon-quarters") {
		state := unlocked.At(time.Duration(k) * time.Second)
		if face := state.Orientation.Out(away); face.Sub(away).Len() >
			orbitTight(t) {
			t.Fatalf("at %d s an unlocked orbit turned its thing: %v", k, face)
		}
	}
}

// TestNestedInAStillParentDoesNotGoRound
//
//	tests: Nested
//	behaviour: a subspace in a parent that stands still stays where put
//	anti-test of: TestNestedGoesRoundWithItsParent
//	added: 2026-12-10
//
// A nested subspace goes round with its parent only when the parent goes
// round: in a parent that stands still it stays where it was put.
func TestNestedInAStillParentDoesNotGoRound(t *testing.T) {
	start := orbitPoint(t, "nested-start")
	nested := Nested{Of: Still(maths.Local()), In: orbitFrameAt(start)}
	for _, at := range []time.Duration{nought, time.Second, time.Hour} {
		if got := nested.At(at).Origin; !got.Near(start, orbitTolerance(t)) {
			t.Errorf("at %v the nested point is at %v, not %v", at, got, start)
		}
	}
}

// TestASpinOfNoPeriodDoesNotTurn
//
//	tests: Spin.At
//	behaviour: a spin with no period does not turn, whatever the time
//	anti-test of: TestSpinTurnsInPlace
//	added: 2026-12-10
//
// A spin turns a quarter turn a quarter of a period; with no period there
// is no turn, and x stays x.
func TestASpinOfNoPeriodDoesNotTurn(t *testing.T) {
	idle := Spin{In: orbitFrameAt(orbitPoint(t, "centre"))}
	for _, at := range []time.Duration{time.Second, time.Hour} {
		x := idle.At(at).Orientation.Out(maths.XAxis)
		if x.Sub(maths.XAxis).Len() > orbitTight(t) {
			t.Errorf("at %v a spin of no period took x to %v", at, x)
		}
	}
}

// TestAGrowingOfNoRateNeverGrows
//
//	tests: Growing.At
//	behaviour: a growing subspace of no rate is as good as nothing after birth
//	anti-test of: TestGrowingGrowsFromItsBirth
//	added: 2026-12-10
//
// A growing subspace grows at its rate from its birth; at no rate it is
// as good as nothing a long time after its birth, as it was before it.
func TestAGrowingOfNoRateNeverGrows(t *testing.T) {
	idle := Growing{Of: orbitMoon(t, false), From: time.Second}
	birth := picked(t, "orbit-birth-tolerance")
	for _, at := range []time.Duration{nought, orbitSeconds(t,
		"orbit-growing-seconds"), time.Hour} {
		if scale := idle.At(at).Scale; scale > birth {
			t.Errorf("at %v with no rate the scale is %v", at, scale)
		}
	}
}

// TestAGrowingOfANegativeRateNeverShowsAScale
//
//	tests: Growing.At
//	behaviour: a growing subspace of negative rate stays as good as nothing
//	anti-test of: TestGrowingScaleIsRateTimesAge
//	added: 2026-12-10
//
// The scale is the rate times the age; after the birth a negative rate
// would give a scale below nought, which is held at nothing instead.
func TestAGrowingOfANegativeRateNeverShowsAScale(t *testing.T) {
	shrinking := Growing{From: time.Second,
		Rate: -picked(t, "orbit-worked-growth-rate")}
	birth := picked(t, "orbit-birth-tolerance")
	for _, at := range []time.Duration{pair * time.Second, time.Hour} {
		if scale := shrinking.At(at).Scale; !(scale > nought) ||
			scale > birth {
			t.Errorf("at %v with a negative rate the scale is %v", at, scale)
		}
	}
}

// TestABeamAtRestOrPastLightBoostsNothing
//
//	tests: Beam.Boost
//	behaviour: a beam at rest, or at light's speed or past it, boosts nothing
//	anti-test of: TestBeamBoostsTowardTheEye
//	added: 2026-12-10
//
// A beam boosts what comes toward the eye by its speed; with no speed, a
// speed below nought, or one at or past the speed of light, there is no
// boost to give, and the answer is one.
func TestABeamAtRestOrPastLightBoostsNothing(t *testing.T) {
	upper := orbitPoint(t, "beam-upper")
	speed := picked(t, "orbit-beam-speed")
	for _, each := range []float64{nought, -speed, unity, orbitPastLight} {
		got := (Beam{Speed: each}).Boost(maths.Up, upper)
		if got != unity {
			t.Errorf("a beam at %v boosts %v, not one", each, got)
		}
	}
}

// TestARoundBeamOnItsAxisBoostsNothing
//
//	tests: Beam.Boost
//	behaviour: a round beam boosts nothing on its axis, where it flows nowhere
//	anti-test of: TestARoundBeamBoostsTheSideComing
//	added: 2026-12-10
//
// A round beam boosts the side of a disc coming toward the eye; on the
// axis there is no side, no flow, and so no boost.
func TestARoundBeamOnItsAxisBoostsNothing(t *testing.T) {
	beam := orbitRoundBeam(t, "orbit-round-beam-speed")
	towardEye := orbitPoint(t, "minus-z")
	if got := beam.Boost(towardEye, maths.Up); got != unity {
		t.Errorf("on its axis a round beam boosts %v, not one", got)
	}
}

// TestARoundBeamWithNoAtDoesNotSlowOutside
//
//	tests: Beam.Flow
//	behaviour: a round beam with no At flows at its own speed at every radius
//	anti-test of: TestABeamFlows
//	added: 2026-12-10
//
// A round beam slows outside At by the square root; with no At set it
// has nothing to slow from, and flows at its own speed everywhere.
func TestARoundBeamWithNoAtDoesNotSlowOutside(t *testing.T) {
	speed := picked(t, "orbit-flow-speed")
	round := Beam{Speed: speed, Round: true}
	for _, name := range []string{"plus-x", "four-x"} {
		if _, got := round.Flow(orbitPoint(t, name)); got != speed {
			t.Errorf("at %s a round beam with no At flows at %v, not %v",
				name, got, speed)
		}
	}
}

// TestAnAngleBeforeTheStartTurnsBackward
//
//	tests: Orbit.Angle
//	behaviour: the angle is the phase at the start and goes back before it
//	anti-test of: TestAngleIsPhaseAndTurns
//	added: 2026-12-10
//
// The angle is Phase and a turn every Period; at the start it is the
// phase, and a quarter period before the start it is a quarter turn
// short of it, not past it.
func TestAnAngleBeforeTheStartTurnsBackward(t *testing.T) {
	phase := picked(t, "orbit-worked-phase")
	tolerance := picked(t, "orbit-worked-angle-tolerance")
	period := orbitWorkedSeconds(t, "orbit-worked-short-period")
	orbit := Orbit{Period: period, Phase: phase}
	if got := orbit.Angle(nought); got != phase {
		t.Errorf("at the start the angle is %v, not the phase %v", got, phase)
	}
	got, want := orbit.Angle(-time.Second), phase-math.Pi/pair
	if !(math.Abs(got-want) <= tolerance) {
		t.Errorf("a quarter before the start: %v, want %v", got, want)
	}
}

// TestAnOrbitAboutMinusXGoesFromZToPlusY
//
//	tests: Orbit.At
//	behaviour: about minus x the orbit goes from z to plus y, not minus y
//	anti-test of: TestAnOrbitAboutXGoesFromZToMinusY
//	added: 2026-12-10
//
// Turned the other way about the axis, the same orbit goes the other way
// round: about minus x the plane's first axis is still z, and z goes to
// plus y, where about x it went to minus y.
//
// at a radius of 3: (0, 0, 3), then (0, 3, 0), then (0, 0, -3).
func TestAnOrbitAboutMinusXGoesFromZToPlusY(t *testing.T) {
	radius := picked(t, "orbit-worked-wide-radius")
	period := orbitWorkedSeconds(t, "orbit-worked-short-period")
	orbit := Orbit{Radius: radius, Axis: maths.XAxis.Neg(), Period: period}
	near(t, "the start", orbit.At(nought).Origin,
		maths.V(nought, nought, radius))
	near(t, "a quarter on", orbit.At(time.Second).Origin,
		maths.V(nought, radius, nought))
	near(t, "half on", orbit.At(pair*time.Second).Origin,
		maths.V(nought, nought, -radius))
}

// TestAnOrbitAboutTheMirroredTiltGoesRoundTheMirroredPlane
//
//	tests: Orbit.At
//	behaviour: about (1, -1, 0) the orbit starts at (sqrt 2, sqrt 2, 0)
//	anti-test of: TestATiltedOrbitGoesRoundItsOwnPlane
//	added: 2026-12-10
//
// A tilted axis gives the plane square to it, and a different tilt gives
// a different plane. about (1, -1, 0), n = (1, -1, 0)/sqrt 2, the first
// axis is e = (1, 1, 0)/sqrt 2 and f = n cross e = (0, 0, 1).
//
// at a radius of 2 the start is (sqrt 2, sqrt 2, 0), an eighth on is
// (1, 1, sqrt 2), a quarter on is (0, 0, 2).
func TestAnOrbitAboutTheMirroredTiltGoesRoundTheMirroredPlane(
	t *testing.T) {
	radius := picked(t, "orbit-worked-small-radius")
	axis := maths.V(unity, -unity, nought)
	period := orbitWorkedSeconds(t, "orbit-worked-long-period")
	orbit := Orbit{Radius: radius, Axis: axis, Period: period}
	rootTwo := math.Sqrt2
	near(t, "the start", orbit.At(nought).Origin,
		maths.V(rootTwo, rootTwo, nought))
	near(t, "an eighth on", orbit.At(time.Second).Origin,
		maths.V(unity, unity, rootTwo))
	near(t, "a quarter on", orbit.At(pair*time.Second).Origin,
		maths.V(nought, nought, radius))
}

// TestAnAxisPastNineTenthsAlongXTakesZAsItsFirstAxis
//
//	tests: Orbit.At
//	behaviour: an axis past 0.9 along x takes z as first axis, starting at z
//	anti-test of: TestAnAxisJustUnderNineTenthsAlongXKeepsX
//	added: 2026-12-10
//
// The first axis is x less its part along the axis, unless the axis is
// past 0.9 along x, when it is z. an axis of (0.95, s, 0), s the root of
// what 0.95 leaves of a unit, starts at z, (0, 0, 1), and a quarter on is
// f = n cross z = (s, -0.95, 0).
func TestAnAxisPastNineTenthsAlongXTakesZAsItsFirstAxis(t *testing.T) {
	side := math.Sqrt(unity - orbitPastAlong*orbitPastAlong)
	axis := maths.V(orbitPastAlong, side, nought)
	period := orbitWorkedSeconds(t, "orbit-worked-short-period")
	orbit := Orbit{Radius: unity, Axis: axis, Period: period}
	near(t, "the start", orbit.At(nought).Origin,
		maths.V(nought, nought, unity))
	near(t, "a quarter on", orbit.At(time.Second).Origin,
		maths.V(side, -orbitPastAlong, nought))
}

// TestAnOrbitOfNoPhaseStartsAtPlusX
//
//	tests: Orbit.At
//	behaviour: an orbit with no phase starts at plus x, a quarter on at minus z
//	anti-test of: TestAnOrbitStartsAtItsPhase
//	added: 2026-12-10
//
// With no Phase the orbit starts at the first axis, +x about up, and goes
// toward -z: at a radius of 3 and a period of 8 s, the start is (3, 0, 0)
// and 2 s on is (0, 0, -3).
func TestAnOrbitOfNoPhaseStartsAtPlusX(t *testing.T) {
	radius := picked(t, "orbit-worked-wide-radius")
	period := orbitWorkedSeconds(t, "orbit-worked-long-period")
	orbit := Orbit{Radius: radius, Period: period}
	near(t, "the start", orbit.At(nought).Origin,
		maths.V(radius, nought, nought))
	near(t, "2 s on", orbit.At(pair*time.Second).Origin,
		maths.V(nought, nought, -radius))
}

// TestAnUnlockedOrbitKeepsItsFacingFromItsPhase
//
//	tests: Orbit.At
//	behaviour: an unlocked orbit with phase and facing keeps its facing
//	anti-test of: TestALockedOrbitTurnsFromItsPhase
//	added: 2026-12-10
//
// A locked orbit turns the thing as far as it has gone round; an unlocked
// one, with the same Phase and Facing, keeps Facing: a quarter turn about
// x, which takes y to z, z to -y and leaves x, at the start and a quarter
// on alike.
func TestAnUnlockedOrbitKeepsItsFacingFromItsPhase(t *testing.T) {
	period := orbitWorkedSeconds(t, "orbit-worked-short-period")
	orbit := Orbit{Radius: picked(t, "orbit-worked-small-radius"),
		Period: period, Phase: math.Pi / pair,
		Facing: maths.Rotation(maths.XAxis, math.Pi/pair)}
	for _, at := range []time.Duration{nought, time.Second} {
		turned := orbit.At(at).Orientation
		near(t, "y", turned.Out(maths.YAxis), maths.ZAxis)
		near(t, "z", turned.Out(maths.ZAxis), maths.YAxis.Neg())
		near(t, "x", turned.Out(maths.XAxis), maths.XAxis)
	}
}
