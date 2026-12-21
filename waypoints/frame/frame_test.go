package frame_test

import (
	"errors"
	"fmt"
	"math"
	"strings"
	"testing"
	"time"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/waypoints/frame"
)

// The Earth's numbers as the Geodetic Reference System 1980 gives them
// (Moritz, Journal of Geodesy 74, 2000, pages 128 to 133). The first
// three are defining constants of the system, true by definition; the
// rest are derived by it. The package's sources file cites each.
const (
	// grsEquatorial is the equatorial radius a, in metres. Defined.
	grsEquatorial = 6378137.0

	// grsRate is the angular velocity, in radians a second. Defined.
	grsRate = 7292115e-11

	// grsGM is the gravitational parameter, in metres cubed a second
	// squared. Defined.
	grsGM = 3986005e8

	// grsFlattening is one over 298.257222101, worked by hand to
	// fifteen figures: 1 / 298.257222101 = 0.00335281068118232.
	// Derived by the system from its defining constants.
	grsFlattening = 0.00335281068118232

	// grsMeanRadius is R1, the mean of the three semi-axes, in metres.
	// Derived by the system; scrith writes the same value in
	// elements/air/earth.yaml.
	grsMeanRadius = 6371008.7714

	// grsPolar is the polar radius b, in metres, as the system's
	// paper prints it: a times one less the flattening, which by hand
	// is 6356752.31414 to the metre's hundred thousandth.
	grsPolar = 6356752.3141
)

// The tolerances the tests hold answers to. Each was picked by the
// waypoints work, 2026-12-15.
const (
	// lengthWithin is a millimetre, in metres. Picked because it is
	// the height tolerance Geodesy promises, and the numbers worked by
	// hand here are given to a micrometre or better.
	lengthWithin = 1e-3

	// angleWithin is a billionth of a radian. Picked because it is the
	// angle tolerance Geodesy promises; the hand numbers are good to
	// 1e-12.
	angleWithin = 1e-9

	// speedWithin is a micrometre a second. Picked because the ground
	// speeds worked by hand are about 465 metres a second to twelve
	// figures, and the rate is found over two seconds from numbers
	// good to 1e-16.
	speedWithin = 1e-6

	// unitWithin is how near a unit direction or a number of order one
	// must be. Picked at a billionth, a thousand times the rounding of
	// the sines and cosines the answers are worked from.
	unitWithin = 1e-9
)

// The inputs the tests choose, each picked by the waypoints work,
// 2026-12-15, except those said to be defined.
const (
	// sixthOfADay is four hours, a sixth of a day of twenty four
	// hours. Defined. Picked as the gap between the two times the
	// frames are carried at, long enough for the Earth to turn 60
	// degrees.
	sixthOfADay = 4 * time.Hour

	// aDay is twenty four hours. Defined.
	aDay = 24 * time.Hour

	// cosSixth and sinSixth are the cosine and sine of what the Earth
	// turns in a sixth of a day: 7292115e-11 times 14400 seconds is
	// 1.05006456 radians, about 60.164 degrees. Worked by hand to
	// fifteen figures.
	cosSixth = 0.497515046011385
	sinSixth = 0.867455346973139

	// groundSpeed is the speed of a place on the Earth's equator in
	// the inertial frame: the rate times the equatorial radius,
	// 7292115e-11 times 6378137 is 465.101084898 metres a second.
	groundSpeed = 465.101084898

	// farHeight is a hundred mean radii, in metres, the greatest
	// distance Geodesy is promised for: 100 times 6371008.7714.
	farHeight = 637100877.14

	// aDepth is ten kilometres, in metres. Picked as a depth the
	// deepest ocean has, but shallow enough that the place is near the
	// surface for the hand numbers.
	aDepth = 10000.0

	// aHeight is ten kilometres of height, in metres. Picked as the
	// height of a high airliner.
	aHeight = 10000.0

	// aDeepDepth is three thousand kilometres below the surface, in
	// metres, about half way to the middle. Picked as a deep place
	// still above the middle's own ambiguity, which lies within 43
	// kilometres of it.
	aDeepDepth = 3e6
)

// The places hand worked in the comments below. Every coordinate was
// worked by hand from the ellipsoid's equations at 45 degrees north (N
// 6388838.290174, p = N cos 45 = 4517590.878886, y = N (1 - e squared)
// sin 45 = 4487348.408755) and the longitude as said. Picked by the
// waypoints work, 2026-12-15, for the 45 degree latitude where the
// geodetic and geocentric latitudes differ most and the longitude 60
// east, where neither x nor z is nought.
var (
	// midPlace is 45 north, 60 east, on the surface.
	midPlace = maths.V(2258795.439443, 4487348.408755, -3912348.465020)

	// midAbove is the same, 10 kilometres up the normal.
	midAbove = maths.V(2262330.973349, 4494419.476567, -3918472.189377)

	// midBelow is the same, 10 kilometres down the normal.
	midBelow = maths.V(2255259.905537, 4480277.340943, -3906224.740663)

	// southWest is 45 south, 120 west, on the surface.
	southWest = maths.V(-2258795.439443, -4487348.408755, 3912348.465020)

	// farPlace is 30 north, 20 east, a hundred mean radii up the
	// normal.
	farPlace = maths.V(523666078.571960, 321720812.305292, -190598865.295100)

	// nearPole is 89.999 degrees north, on the surface: 112 metres
	// from the axis.
	nearPole = maths.V(111.693979555, 6356752.313165641, 0)
)

// errBroken is the error a brokenBody gives.
var errBroken = errors.New("the body has no state to give")

// ringBody is a hand-written body whose parent is another ringBody, so
// that a chain of parents can be made to come back on itself.
type ringBody struct {
	name string
	next *ringBody
}

// Name is the ring body's name.
func (body *ringBody) Name() string { return body.name }

// Radius is a metre, enough to be a valid body.
func (body *ringBody) Radius() float64 { return 1 }

// Flattening is nought.
func (body *ringBody) Flattening() float64 { return 0 }

// GM is nought.
func (body *ringBody) GM() float64 { return 0 }

// Parent is the next in the ring, or nil at the end of a chain.
func (body *ringBody) Parent() frame.Body {
	if body.next == nil {
		return nil
	}
	return body.next
}

// State is nought: the body stands at its parent's middle.
func (body *ringBody) State(time.Duration) (maths.Vec, maths.Vec, error) {
	return maths.Vec{}, maths.Vec{}, nil
}

// Spin is nought.
func (body *ringBody) Spin(time.Duration) float64 { return 0 }

// Axes is the identity: no tilt.
func (body *ringBody) Axes(time.Duration) maths.Orientation {
	return maths.Identity
}

// brokenBody is a Fixed body that cannot say where it is.
type brokenBody struct{ frame.Fixed }

// State is always errBroken.
func (brokenBody) State(time.Duration) (maths.Vec, maths.Vec, error) {
	return maths.Vec{}, maths.Vec{}, errBroken
}

// wrapBody is a Fixed body whose spin is given between nought and a
// whole turn, as an ephemeris that keeps the angle within one turn.
type wrapBody struct{ frame.Fixed }

// Spin is the Fixed body's, brought back into a whole turn.
func (body wrapBody) Spin(at time.Duration) float64 {
	return math.Mod(body.Fixed.Spin(at), 2*math.Pi)
}

// shiftFrame is a hand-written frame that stands a fixed offset from
// its parent without turning, and notes in a log each time it is asked
// to carry a state. Frames made with their parents set so that they
// loop serve for the chains Carry must refuse.
type shiftFrame struct {
	name   string
	parent frame.Frame
	offset maths.Vec
	log    *[]string
}

// Name is the shift frame's name.
func (shift *shiftFrame) Name() string { return shift.name }

// Parent is the frame it stands in, nil for none.
func (shift *shiftFrame) Parent() frame.Frame { return shift.parent }

// Out adds the offset to the place and notes the call.
func (shift *shiftFrame) Out(at time.Duration, said frame.State) (frame.State,
	error) {
	shift.note("out")
	said.Place = said.Place.Add(shift.offset)
	return said, nil
}

// In takes the offset from the place and notes the call.
func (shift *shiftFrame) In(at time.Duration, said frame.State) (frame.State,
	error) {
	shift.note("in")
	said.Place = said.Place.Sub(shift.offset)
	return said, nil
}

// note adds a call to the log, if the frame has one.
func (shift *shiftFrame) note(way string) {
	if shift.log != nil {
		*shift.log = append(*shift.log, shift.name+"."+way)
	}
}

// nearVec stops the test unless two vectors are within the tolerance.
func nearVec(test *testing.T, what string, got, want maths.Vec, within float64) {
	test.Helper()
	if !(got.Sub(want).Len() <= within) {
		test.Errorf("%s: got %v, want %v (within %g)", what, got, want, within)
	}
}

// nearNumber stops the test unless two numbers are within the tolerance.
func nearNumber(test *testing.T, what string, got, want, within float64) {
	test.Helper()
	if !(math.Abs(got-want) <= within) {
		test.Errorf("%s: got %v, want %v (within %g)", what, got, want, within)
	}
}

// nearTurn stops the test unless two orientations are within the
// tolerance, arrow by arrow.
func nearTurn(test *testing.T, what string, got, want maths.Orientation,
	within float64) {
	test.Helper()
	nearVec(test, what+", x", got.X, want.X, within)
	nearVec(test, what+", y", got.Y, want.Y, within)
	nearVec(test, what+", z", got.Z, want.Z, within)
}

// nearPlace stops the test unless two geodetic places agree to the
// angle and length tolerances.
func nearPlace(test *testing.T, what string, got, want frame.Geodetic) {
	test.Helper()
	nearNumber(test, what+", latitude", got.Latitude, want.Latitude, angleWithin)
	nearNumber(test, what+", longitude", got.Longitude, want.Longitude,
		angleWithin)
	nearNumber(test, what+", height", got.Height, want.Height, lengthWithin)
}

// refused stops the test unless err is an ErrFrame whose words include
// each of the mentions.
func refused(test *testing.T, what string, err error, mentions ...string) {
	test.Helper()
	if err == nil {
		test.Errorf("%s: not refused", what)
		return
	}
	if !errors.Is(err, frame.ErrFrame) {
		test.Errorf("%s: %v is not an ErrFrame", what, err)
	}
	for _, word := range mentions {
		if !strings.Contains(err.Error(), word) {
			test.Errorf("%s: %q does not mention %q", what, err, word)
		}
	}
}

// accepted stops the test if err is not nil.
func accepted(test *testing.T, what string, err error) {
	test.Helper()
	if err != nil {
		test.Errorf("%s: refused: %v", what, err)
	}
}

// madeUp is a body standing still at the root, of the numbers given.
func madeUp(name string, radius, flattening, gm float64) frame.Fixed {
	return frame.Fixed{Called: name, MeanRadius: radius, Flat: flattening,
		Mu: gm}
}

// stateAt is a state at rest at a place, facing as the frame's own axes.
func stateAt(place maths.Vec) frame.State {
	return frame.State{Place: place, Facing: maths.Identity}
}

// inertialOf is the body's inertial frame, or a stop.
func inertialOf(test *testing.T, body frame.Body) frame.Frame {
	test.Helper()
	made, err := frame.Inertial(body)
	if err != nil {
		test.Fatal(err)
	}
	return made
}

// surfaceOf is the body's surface frame, or a stop.
func surfaceOf(test *testing.T, body frame.Body) frame.Frame {
	test.Helper()
	made, err := frame.Surface(body)
	if err != nil {
		test.Fatal(err)
	}
	return made
}

// localOf is a local frame at a place, or a stop.
func localOf(test *testing.T, body frame.Body, at frame.Geodetic) frame.Frame {
	test.Helper()
	made, err := frame.Local(body, at)
	if err != nil {
		test.Fatal(err)
	}
	return made
}

// out carries a state out of a frame, or stops the test.
func out(test *testing.T, from frame.Frame, at time.Duration,
	said frame.State) frame.State {
	test.Helper()
	got, err := from.Out(at, said)
	if err != nil {
		test.Fatal(err)
	}
	return got
}

// in carries a state into a frame from its parent, or stops the test.
func in(test *testing.T, to frame.Frame, at time.Duration,
	said frame.State) frame.State {
	test.Helper()
	got, err := to.In(at, said)
	if err != nil {
		test.Fatal(err)
	}
	return got
}

// carried is Carry, or a stop.
func carried(test *testing.T, at time.Duration, said frame.State, from,
	to frame.Frame) frame.State {
	test.Helper()
	got, err := frame.Carry(at, said, from, to)
	if err != nil {
		test.Fatal(err)
	}
	return got
}

// deg is a geodetic place from latitude and longitude in degrees and a
// height in metres.
func deg(latitude, longitude, height float64) frame.Geodetic {
	return frame.Geodetic{Latitude: latitude * maths.Degree,
		Longitude: longitude * maths.Degree, Height: height}
}

// localAxes is where a local frame's origin is in its parent and which
// way its x, y and z go there, found by carrying a state of no place
// out of it, and then each unit velocity, at a time of nought. The
// local frame stands still in its parent, so a velocity is turned and
// not added to.
func localAxes(test *testing.T, local frame.Frame) (origin, east, up,
	south maths.Vec) {
	test.Helper()
	velocity := func(of maths.Vec) maths.Vec {
		return out(test, local, 0, frame.State{Velocity: of,
			Facing: maths.Identity}).Velocity
	}
	origin = out(test, local, 0, stateAt(maths.Vec{})).Place
	return origin, velocity(maths.XAxis), velocity(maths.YAxis),
		velocity(maths.ZAxis)
}

// haversine is the length of the great circle between two places on a
// sphere of the radius given, worked by the haversine formula: twice
// the arc sine of the root of sin squared of half the latitude gap
// plus cos cos sin squared of half the longitude gap. It is the hand
// formula the great circle tests are checked against.
func haversine(radius float64, from, to frame.Geodetic) float64 {
	half := func(angle float64) float64 { return math.Pow(math.Sin(angle/2), 2) }
	root := half(to.Latitude-from.Latitude) + math.Cos(from.Latitude)*
		math.Cos(to.Latitude)*half(to.Longitude-from.Longitude)
	return 2 * radius * math.Asin(math.Sqrt(root))
}

// aroundBy is an angle's distance from another, between nought and a
// half turn, so that bearings either side of the turn compare.
func aroundBy(a, b float64) float64 {
	gap := math.Mod(math.Abs(a-b), 2*math.Pi)
	return math.Min(gap, 2*math.Pi-gap)
}

// nearBearing stops the test unless two bearings are within the angle
// tolerance of one another, round the turn.
func nearBearing(test *testing.T, what string, got, want float64) {
	test.Helper()
	if !(aroundBy(got, want) <= angleWithin) {
		test.Errorf("%s: bearing %v, want %v", what, got, want)
	}
}

// TestAFixedBodyGivesWhatItWasMadeWith
//
//	tests: Fixed.Name, Fixed.Radius, Fixed.Flattening, Fixed.GM, Fixed.Parent
//	behaviour: a Fixed body gives its name, radius, flattening, gm and parent from its fields
//	added: 2026-12-15
//
// The numbers are made up and all different, so that no method can
// answer with another's field: 1737400, 0.0012 and 4.9e12.
func TestAFixedBodyGivesWhatItWasMadeWith(test *testing.T) {
	sun := madeUp("sun", 1, 0, 0)
	var body frame.Body = frame.Fixed{Called: "moon", MeanRadius: 1737400,
		Flat: 0.0012, Mu: 4.9e12, Around: sun}
	if body.Name() != "moon" || body.Radius() != 1737400 ||
		body.Flattening() != 0.0012 || body.GM() != 4.9e12 {
		test.Errorf("the moon is %q %v %v %v", body.Name(), body.Radius(),
			body.Flattening(), body.GM())
	}
	if body.Parent() == nil || body.Parent().Name() != "sun" {
		test.Errorf("the moon's parent is %v, want the sun", body.Parent())
	}
}

// TestAFixedBodyWithNoAroundHasNoParent
//
//	tests: Fixed.Parent
//	behaviour: a Fixed body with no Around has a nil Parent, not a body holding nothing
//	anti-test of: TestAFixedBodyGivesWhatItWasMadeWith
//	added: 2026-12-15
func TestAFixedBodyWithNoAroundHasNoParent(test *testing.T) {
	if parent := (frame.Fixed{Called: "lone"}).Parent(); parent != nil {
		test.Errorf("a body about nothing has the parent %v", parent)
	}
}

// TestAFixedBodyMovesAtItsVelocityFromWhereItStarted
//
//	tests: Fixed.State
//	behaviour: a Fixed body is at its At plus its Moving for the seconds, before nought as well as after
//	added: 2026-12-15
//
// From 100, 200, 300 at 1, -2, 0.5 a second: after ten seconds it is at
// 110, 180, 305, and ten seconds before nought at 90, 220, 295. The
// velocity is the same at each.
func TestAFixedBodyMovesAtItsVelocityFromWhereItStarted(test *testing.T) {
	body := frame.Fixed{Called: "drifter", MeanRadius: 1,
		At: maths.V(100, 200, 300), Moving: maths.V(1, -2, 0.5)}
	for _, row := range []struct {
		at    time.Duration
		place maths.Vec
	}{{10 * time.Second, maths.V(110, 180, 305)},
		{-10 * time.Second, maths.V(90, 220, 295)}} {
		place, velocity, err := body.State(row.at)
		accepted(test, "state", err)
		nearVec(test, "place", place, row.place, unitWithin)
		nearVec(test, "velocity", velocity, body.Moving, 0)
	}
}

// TestAFixedBodyAtTimeNoughtIsWhereItStarted
//
//	tests: Fixed.State
//	behaviour: at a time of nought a Fixed body is exactly at its At with exactly its Moving velocity
//	anti-test of: TestAFixedBodyMovesAtItsVelocityFromWhereItStarted
//	added: 2026-12-15
func TestAFixedBodyAtTimeNoughtIsWhereItStarted(test *testing.T) {
	body := frame.Fixed{Called: "drifter", MeanRadius: 1,
		At: maths.V(100, 200, 300), Moving: maths.V(1, -2, 0.5)}
	place, velocity, err := body.State(0)
	accepted(test, "state", err)
	if place != body.At || velocity != body.Moving {
		test.Errorf("at nought it is at %v moving %v", place, velocity)
	}
}

// TestAFixedBodyTurnsAtItsRateFromItsPhase
//
//	tests: Fixed.Spin
//	behaviour: a Fixed body's spin is its Phase plus its Rate for the seconds, before nought as well
//	added: 2026-12-15
//
// From a phase of 0.5 at 0.001 a second: after 100 seconds it is 0.6,
// and 100 seconds before nought 0.4.
func TestAFixedBodyTurnsAtItsRateFromItsPhase(test *testing.T) {
	body := frame.Fixed{Called: "top", MeanRadius: 1, Phase: 0.5, Rate: 0.001}
	nearNumber(test, "after", body.Spin(100*time.Second), 0.6, unitWithin)
	nearNumber(test, "before", body.Spin(-100*time.Second), 0.4, unitWithin)
}

// TestAFixedBodyAtTimeNoughtHasJustItsPhase
//
//	tests: Fixed.Spin
//	behaviour: at a time of nought a Fixed body's spin is exactly its Phase
//	anti-test of: TestAFixedBodyTurnsAtItsRateFromItsPhase
//	added: 2026-12-15
func TestAFixedBodyAtTimeNoughtHasJustItsPhase(test *testing.T) {
	body := frame.Fixed{Called: "top", MeanRadius: 1, Phase: 0.5, Rate: 0.001}
	if got := body.Spin(0); got != 0.5 {
		test.Errorf("at nought the spin is %v, want the phase 0.5", got)
	}
}

// TestEarthHasTheNumbersOfTheReferenceSystem
//
//	tests: Earth
//	behaviour: Earth's mean radius, flattening, gm and rate are those of the Geodetic Reference System 1980
//	added: 2026-12-15
//
// The rate is read from the spin after one second, since a Fixed body
// turns its Rate a second from a phase of nought.
func TestEarthHasTheNumbersOfTheReferenceSystem(test *testing.T) {
	earth := frame.Earth()
	if earth.Radius() != grsMeanRadius {
		test.Errorf("radius %v, want %v", earth.Radius(), grsMeanRadius)
	}
	nearNumber(test, "flattening", earth.Flattening(), grsFlattening, 1e-17)
	if earth.GM() != grsGM {
		test.Errorf("gm %v, want %v", earth.GM(), grsGM)
	}
	nearNumber(test, "rate", earth.Spin(time.Second), grsRate, 1e-20)
	if earth.Name() != "earth" {
		test.Errorf("its name is %q, want earth", earth.Name())
	}
}

// TestEarthTurnsOnceInASiderealDayNotASolarDay
//
//	tests: Earth
//	behaviour: Earth turns a whole turn in 86164.100637 seconds, not in the 86400 of a solar day
//	anti-test of: TestEarthHasTheNumbersOfTheReferenceSystem
//	added: 2026-12-15
//
// A whole turn is two pi, 6.283185307179586 radians, over 7292115e-11
// radians a second: 86164.100637 seconds, which is 23 hours 56 minutes
// 4 seconds, a solar day less four minutes. In 86400 seconds it turns
// 6.300387360 radians, more than a turn by 0.0172.
func TestEarthTurnsOnceInASiderealDayNotASolarDay(test *testing.T) {
	earth := frame.Earth()
	nearNumber(test, "a sidereal day", earth.Spin(86164100637*time.Microsecond),
		2*math.Pi, unitWithin)
	nearNumber(test, "a solar day", earth.Spin(aDay), 6.300387360, unitWithin)
}

// TestEarthIsAtTheRootStandingStillAtTimeNought
//
//	tests: Earth
//	behaviour: Earth has no parent, stands at nought with no velocity, and starts with its meridian on x
//	added: 2026-12-15
func TestEarthIsAtTheRootStandingStillAtTimeNought(test *testing.T) {
	earth := frame.Earth()
	place, velocity, err := earth.State(sixthOfADay)
	accepted(test, "state", err)
	if earth.Parent() != nil || place != (maths.Vec{}) || velocity != (maths.Vec{}) {
		test.Errorf("earth is about %v at %v moving %v", earth.Parent(), place,
			velocity)
	}
	if earth.Spin(0) != 0 {
		test.Errorf("its spin at nought is %v", earth.Spin(0))
	}
}

// TestEarthTurnsEastwardAfterNought
//
//	tests: Earth
//	behaviour: though Earth stands still its spin after a second is the rate, above nought, eastward
//	anti-test of: TestEarthIsAtTheRootStandingStillAtTimeNought
//	added: 2026-12-15
func TestEarthTurnsEastwardAfterNought(test *testing.T) {
	if got := frame.Earth().Spin(time.Second); !(got > 0) {
		test.Errorf("the spin after a second is %v, want above nought", got)
	}
}

// TestEquatorialWorksBackFromTheMeanRadiusAndFlattening
//
//	tests: Equatorial
//	behaviour: for Earth the equatorial radius is 6378137 metres to within a millimetre
//	added: 2026-12-15
//
// The mean of the semi-axes a, a and b is a (1 - f/3), so a is the
// mean radius over one less a third of the flattening. By hand
// f/3 = 0.00111760356039411, one less that is 0.998882396439606, and
// 6371008.7714 over that is 6378137.0000199: the reference system's
// 6378137 to 0.02 millimetres.
func TestEquatorialWorksBackFromTheMeanRadiusAndFlattening(test *testing.T) {
	nearNumber(test, "earth", frame.Equatorial(frame.Earth()), grsEquatorial,
		lengthWithin)
}

// TestEquatorialOfASphereIsItsRadiusAndOfAFlatBodyIsLarger
//
//	tests: Equatorial
//	behaviour: a sphere's equatorial radius is its radius, and a body of flattening 0.3 and radius 3000 has 3333.33
//	anti-test of: TestEquatorialWorksBackFromTheMeanRadiusAndFlattening
//	added: 2026-12-15
//
// For a flattening of 0.3 the mean is a (1 - 0.1) = 0.9 a, so a is
// 3000 over 0.9, 3333.333 metres, and the polar radius a (1 - 0.3) is
// 2333.333, whose mean with the equatorial pair is (2 x 3333.333 +
// 2333.333) / 3 = 3000.
func TestEquatorialOfASphereIsItsRadiusAndOfAFlatBodyIsLarger(
	test *testing.T) {
	if got := frame.Equatorial(madeUp("ball", 1000, 0, 0)); got != 1000 {
		test.Errorf("a sphere of 1000 has an equatorial radius of %v", got)
	}
	nearNumber(test, "flat", frame.Equatorial(madeUp("flat", 3000, 0.3, 0)),
		3000/0.9, unitWithin)
}

// TestValidateAcceptsEarth
//
//	tests: Validate
//	behaviour: Earth validates, and so does a body about a parent that validates
//	added: 2026-12-15
func TestValidateAcceptsEarth(test *testing.T) {
	accepted(test, "earth", frame.Validate(frame.Earth()))
	moon := frame.Fixed{Called: "moon", MeanRadius: 1737400, Around: frame.Earth()}
	accepted(test, "the moon about the earth", frame.Validate(moon))
}

// TestValidateRefusesNoBody
//
//	tests: Validate
//	behaviour: no body at all, a nil Body, is refused and the refusal says so
//	anti-test of: TestValidateAcceptsEarth
//	added: 2026-12-15
func TestValidateRefusesNoBody(test *testing.T) {
	refused(test, "nil", frame.Validate(nil), "no body")
}

// TestValidateRefusesABodyWithNoName
//
//	tests: Validate
//	behaviour: a body whose name is empty is refused, and the refusal mentions the name
//	added: 2026-12-15
func TestValidateRefusesABodyWithNoName(test *testing.T) {
	refused(test, "no name", frame.Validate(madeUp("", 1, 0, 0)), "name")
}

// TestValidateAcceptsABodyWithAOneLetterName
//
//	tests: Validate
//	behaviour: a body whose name is one letter is accepted
//	anti-test of: TestValidateRefusesABodyWithNoName
//	added: 2026-12-15
func TestValidateAcceptsABodyWithAOneLetterName(test *testing.T) {
	accepted(test, "one letter", frame.Validate(madeUp("x", 1, 0, 0)))
}

// TestValidateRefusesARadiusOfNoughtOrLessOrNotFinite
//
//	tests: Validate
//	behaviour: a radius of nought, below nought, no number or infinite is refused, naming radius and value
//	added: 2026-12-15
func TestValidateRefusesARadiusOfNoughtOrLessOrNotFinite(test *testing.T) {
	for _, radius := range []float64{0, -1, math.NaN(), math.Inf(1)} {
		refused(test, "radius", frame.Validate(madeUp("x", radius, 0, 0)),
			"radius", fmtNumber(radius))
	}
}

// TestValidateAcceptsTheSmallestRadiusAboveNought
//
//	tests: Validate
//	behaviour: a radius of the smallest number above nought and the largest finite number are accepted
//	anti-test of: TestValidateRefusesARadiusOfNoughtOrLessOrNotFinite
//	added: 2026-12-15
func TestValidateAcceptsTheSmallestRadiusAboveNought(test *testing.T) {
	for _, radius := range []float64{math.SmallestNonzeroFloat64,
		math.MaxFloat64} {
		accepted(test, "radius", frame.Validate(madeUp("x", radius, 0, 0)))
	}
}

// TestValidateRefusesAFlatteningBelowNoughtOrOneOrMore
//
//	tests: Validate
//	behaviour: a flattening below nought, of one or more, or no number is refused, naming it and its value
//	added: 2026-12-15
func TestValidateRefusesAFlatteningBelowNoughtOrOneOrMore(test *testing.T) {
	for _, flattening := range []float64{-math.SmallestNonzeroFloat64, 1, 2,
		math.NaN(), math.Inf(1)} {
		refused(test, "flattening", frame.Validate(madeUp("x", 1, flattening, 0)),
			"flattening", fmtNumber(flattening))
	}
}

// TestValidateAcceptsAFlatteningOfNoughtAndJustUnderOne
//
//	tests: Validate
//	behaviour: a flattening of nought and of the number just below one are accepted
//	anti-test of: TestValidateRefusesAFlatteningBelowNoughtOrOneOrMore
//	added: 2026-12-15
func TestValidateAcceptsAFlatteningOfNoughtAndJustUnderOne(test *testing.T) {
	for _, flattening := range []float64{0, math.Nextafter(1, 0)} {
		accepted(test, "flattening", frame.Validate(madeUp("x", 1, flattening, 0)))
	}
}

// TestValidateRefusesAGMBelowNoughtOrNotFinite
//
//	tests: Validate
//	behaviour: a gm below nought, minus infinity, no number or plus infinity is refused, naming gm and value
//	added: 2026-12-15
func TestValidateRefusesAGMBelowNoughtOrNotFinite(test *testing.T) {
	for _, gm := range []float64{-math.SmallestNonzeroFloat64, math.Inf(-1),
		math.NaN(), math.Inf(1)} {
		refused(test, "gm", frame.Validate(madeUp("x", 1, 0, gm)), "gm",
			fmtNumber(gm))
	}
}

// TestValidateAcceptsAGMOfNoughtAndTheLargestFiniteNumber
//
//	tests: Validate
//	behaviour: a gm of nought and the largest finite number are accepted
//	anti-test of: TestValidateRefusesAGMBelowNoughtOrNotFinite
//	added: 2026-12-15
func TestValidateAcceptsAGMOfNoughtAndTheLargestFiniteNumber(test *testing.T) {
	for _, gm := range []float64{0, math.MaxFloat64} {
		accepted(test, "gm", frame.Validate(madeUp("x", 1, 0, gm)))
	}
}

// TestValidateRefusesAParentThatDoesNotValidate
//
//	tests: Validate
//	behaviour: a body about a parent of radius nought is refused, naming the body, the parent and the radius
//	added: 2026-12-15
func TestValidateRefusesAParentThatDoesNotValidate(test *testing.T) {
	moon := frame.Fixed{Called: "moon", MeanRadius: 1, Around: madeUp("flat", 0, 0, 0)}
	refused(test, "bad parent", frame.Validate(moon), "moon", "flat", "radius")
}

// TestValidateAcceptsAParentThatJustValidates
//
//	tests: Validate
//	behaviour: a body about a parent of the smallest radius above nought is accepted
//	anti-test of: TestValidateRefusesAParentThatDoesNotValidate
//	added: 2026-12-15
func TestValidateAcceptsAParentThatJustValidates(test *testing.T) {
	parent := madeUp("small", math.SmallestNonzeroFloat64, 0, 0)
	accepted(test, "good parent",
		frame.Validate(frame.Fixed{Called: "moon", MeanRadius: 1, Around: parent}))
}

// TestValidateRefusesAChainOfParentsThatComesBackToTheBody
//
//	tests: Validate
//	behaviour: three bodies each the parent of the one before, the last parent of the first, are refused
//	added: 2026-12-15
func TestValidateRefusesAChainOfParentsThatComesBackToTheBody(test *testing.T) {
	first := &ringBody{name: "first"}
	second := &ringBody{name: "second", next: first}
	third := &ringBody{name: "third", next: second}
	first.next = third
	refused(test, "a ring", frame.Validate(first), "first", "parents")
}

// TestValidateAcceptsALongChainOfParentsThatDoesNotLoop
//
//	tests: Validate
//	behaviour: thirty bodies each about the next, the last about nothing, are accepted
//	anti-test of: TestValidateRefusesAChainOfParentsThatComesBackToTheBody
//	added: 2026-12-15
func TestValidateAcceptsALongChainOfParentsThatDoesNotLoop(test *testing.T) {
	const length = 30 // picked: longer than any real chain of moons and planets
	var chain frame.Body
	for count := 0; count < length; count++ {
		chain = frame.Fixed{Called: "link", MeanRadius: 1, Around: chain}
	}
	accepted(test, "a chain", frame.Validate(chain))
}

// fmtNumber is a number as the refusals write it, so that a test can
// look for the value in the words.
func fmtNumber(number float64) string { return fmt.Sprintf("%g", number) }

// The made-up sun and two planets the tests of frames that move are
// worked with. Each number was picked by the waypoints work,
// 2026-12-15, to be round, so that the answers can be worked by hand:
// alpha starts 1.5e11 metres out on x and moves 3e4 metres a second
// along y; beta starts 2e11 metres out on z and moves minus 2.4e4
// metres a second along x. Neither turns.
var (
	// alphaAt and alphaMoving are alpha's place at nought and velocity.
	alphaAt, alphaMoving = maths.V(1.5e11, 0, 0), maths.V(0, 3e4, 0)

	// betaAt and betaMoving are beta's place at nought and velocity.
	betaAt, betaMoving = maths.V(0, 0, 2e11), maths.V(-2.4e4, 0, 0)
)

// theSun is a sun at the root, standing still.
func theSun() frame.Fixed { return madeUp("sun", 6.957e8, 0, 1.327e20) }

// alpha is a planet about the sun, moving.
func alpha() frame.Fixed {
	return frame.Fixed{Called: "alpha", MeanRadius: 6.371e6, Mu: 3.986e14,
		Around: theSun(), At: alphaAt, Moving: alphaMoving}
}

// beta is another planet about the sun, moving.
func beta() frame.Fixed {
	return frame.Fixed{Called: "beta", MeanRadius: 3.39e6, Mu: 4.28e13,
		Around: theSun(), At: betaAt, Moving: betaMoving}
}

// TestInertialIsNamedAfterItsBodyAndHangsOnTheParentsInertial
//
//	tests: Inertial
//	behaviour: alpha's inertial frame is named alpha inertial and its parent is the sun's, named sun inertial
//	added: 2026-12-15
func TestInertialIsNamedAfterItsBodyAndHangsOnTheParentsInertial(
	test *testing.T) {
	made := inertialOf(test, alpha())
	parent := made.Parent()
	if made.Name() != "alpha inertial" || parent == nil ||
		parent.Name() != "sun inertial" || parent.Parent() != nil {
		test.Errorf("the frame is %q about %v", made.Name(), parent)
	}
}

// TestInertialOfARootBodyIsARoot
//
//	tests: Inertial
//	behaviour: Earth's inertial frame is named earth inertial and has no parent
//	anti-test of: TestInertialIsNamedAfterItsBodyAndHangsOnTheParentsInertial
//	added: 2026-12-15
func TestInertialOfARootBodyIsARoot(test *testing.T) {
	made := inertialOf(test, frame.Earth())
	if made.Name() != "earth inertial" || made.Parent() != nil {
		test.Errorf("the frame is %q about %v", made.Name(), made.Parent())
	}
}

// TestInertialOutAddsTheBodysPlaceAndVelocity
//
//	tests: Inertial
//	behaviour: a state 1000 m from alpha at rest is, in the sun's frame, alpha's place and velocity plus its own
//	added: 2026-12-15
//
// At 100 seconds alpha is at 1.5e11 + 0 on x, 100 x 3e4 = 3e6 on y: a
// state 1000 metres out on x at rest is at 150000001000, 3000000, 0,
// moving at alpha's 0, 30000, 0.
func TestInertialOutAddsTheBodysPlaceAndVelocity(test *testing.T) {
	got := out(test, inertialOf(test, alpha()), 100*time.Second,
		stateAt(maths.V(1000, 0, 0)))
	nearVec(test, "place", got.Place, maths.V(150000001000, 3e6, 0), lengthWithin)
	nearVec(test, "velocity", got.Velocity, alphaMoving, speedWithin)
}

// TestInertialInTakesTheBodysPlaceAndVelocityOff
//
//	tests: Inertial
//	behaviour: a state at the sun's 150000001000, 3000000, 0 moving 0, 30000, 0 is 1000 m out from alpha, at rest
//	anti-test of: TestInertialOutAddsTheBodysPlaceAndVelocity
//	added: 2026-12-15
func TestInertialInTakesTheBodysPlaceAndVelocityOff(test *testing.T) {
	said := frame.State{Place: maths.V(150000001000, 3e6, 0),
		Velocity: alphaMoving, Facing: maths.Identity}
	got := in(test, inertialOf(test, alpha()), 100*time.Second, said)
	nearVec(test, "place", got.Place, maths.V(1000, 0, 0), lengthWithin)
	nearVec(test, "velocity", got.Velocity, maths.Vec{}, speedWithin)
}

// TestInertialLeavesTheFacingAlone
//
//	tests: Inertial
//	behaviour: at time nought the facing of a state is the same bit for bit in and out of an inertial frame
//	added: 2026-12-15
func TestInertialLeavesTheFacingAlone(test *testing.T) {
	facing := maths.Rotation(maths.YAxis, 0.7)
	made := inertialOf(test, alpha())
	said := frame.State{Facing: facing}
	if got := out(test, made, 0, said).Facing; got != facing {
		test.Errorf("out turned the facing to %v", got)
	}
	if got := in(test, made, 0, said).Facing; got != facing {
		test.Errorf("in turned the facing to %v", got)
	}
}

// TestInertialLeavesTheFacingAloneHoweverLate
//
//	tests: Inertial
//	behaviour: a day later the facing is still the same bit for bit: the axes are fixed among the stars
//	anti-test of: TestInertialLeavesTheFacingAlone
//	added: 2026-12-15
func TestInertialLeavesTheFacingAloneHoweverLate(test *testing.T) {
	facing := maths.Rotation(maths.YAxis, 0.7)
	made := inertialOf(test, alpha())
	said := frame.State{Facing: facing}
	if got := out(test, made, aDay, said).Facing; got != facing {
		test.Errorf("out turned the facing to %v", got)
	}
	if got := in(test, made, aDay, said).Facing; got != facing {
		test.Errorf("in turned the facing to %v", got)
	}
}

// TestOutAndInOfARootFrameAreRefused
//
//	tests: Inertial
//	behaviour: Earth's inertial frame has no parent, so carrying out of it or in from it is refused by name
//	added: 2026-12-15
func TestOutAndInOfARootFrameAreRefused(test *testing.T) {
	root := inertialOf(test, frame.Earth())
	_, err := root.Out(0, stateAt(maths.Vec{}))
	refused(test, "out", err, "earth inertial", "parent")
	_, err = root.In(0, stateAt(maths.Vec{}))
	refused(test, "in", err, "earth inertial", "parent")
}

// TestOutAndInOfAFrameWithAParentAreAccepted
//
//	tests: Surface
//	behaviour: Earth's surface frame has a parent, so carrying out of it and in from it is accepted
//	anti-test of: TestOutAndInOfARootFrameAreRefused
//	added: 2026-12-15
func TestOutAndInOfAFrameWithAParentAreAccepted(test *testing.T) {
	made := surfaceOf(test, frame.Earth())
	_, err := made.Out(0, stateAt(maths.Vec{}))
	accepted(test, "out", err)
	_, err = made.In(0, stateAt(maths.Vec{}))
	accepted(test, "in", err)
}

// TestInertialRefusesABodyThatDoesNotValidate
//
//	tests: Inertial
//	behaviour: a body of radius nought has no inertial frame, and the refusal names the radius
//	added: 2026-12-15
func TestInertialRefusesABodyThatDoesNotValidate(test *testing.T) {
	_, err := frame.Inertial(madeUp("flat", 0, 0, 0))
	refused(test, "radius nought", err, "radius")
}

// TestInertialAcceptsTheSmallestBodyThatValidates
//
//	tests: Inertial
//	behaviour: a body of the smallest radius above nought has an inertial frame
//	anti-test of: TestInertialRefusesABodyThatDoesNotValidate
//	added: 2026-12-15
func TestInertialAcceptsTheSmallestBodyThatValidates(test *testing.T) {
	_, err := frame.Inertial(madeUp("dust", math.SmallestNonzeroFloat64, 0, 0))
	accepted(test, "smallest radius", err)
}

// TestFramesRefuseAStateWhosePartIsNotFinite
//
//	tests: Inertial, Surface, Local
//	behaviour: each kind of frame, out and in, refuses a place, velocity or facing with no number or infinity
//	added: 2026-12-15
func TestFramesRefuseAStateWhosePartIsNotFinite(test *testing.T) {
	nan, inf := math.NaN(), math.Inf(1)
	badFacing := maths.Orientation{X: maths.V(nan, 0, 0), Y: maths.YAxis,
		Z: maths.ZAxis}
	frames := []frame.Frame{inertialOf(test, alpha()),
		surfaceOf(test, frame.Earth()),
		localOf(test, frame.Earth(), deg(10, 20, 0))}
	for _, row := range []struct {
		what    string
		said    frame.State
		mention string
	}{
		{"place", frame.State{Place: maths.V(nan, 0, 0)}, "place"},
		{"velocity", frame.State{Velocity: maths.V(0, inf, 0)}, "velocity"},
		{"facing", frame.State{Facing: badFacing}, "facing"},
	} {
		for _, made := range frames {
			_, err := made.Out(0, row.said)
			refused(test, made.Name()+" out, "+row.what, err, row.mention,
				made.Name())
			_, err = made.In(0, row.said)
			refused(test, made.Name()+" in, "+row.what, err, row.mention,
				made.Name())
		}
	}
}

// TestFramesAcceptAStateThatIsLargeButFinite
//
//	tests: Inertial, Surface, Local
//	behaviour: each kind of frame, out and in, accepts a place and velocity of 1e100, which is finite
//	anti-test of: TestFramesRefuseAStateWhosePartIsNotFinite
//	added: 2026-12-15
func TestFramesAcceptAStateThatIsLargeButFinite(test *testing.T) {
	big := maths.V(1e100, 1e100, 1e100)
	for _, made := range []frame.Frame{inertialOf(test, alpha()),
		surfaceOf(test, frame.Earth()),
		localOf(test, frame.Earth(), deg(10, 20, 0))} {
		said := frame.State{Place: big, Velocity: big, Facing: maths.Identity}
		_, err := made.Out(0, said)
		accepted(test, made.Name()+" out", err)
		_, err = made.In(0, said)
		accepted(test, made.Name()+" in", err)
	}
}

// TestSurfaceIsNamedAfterItsBodyAndHangsOnItsInertial
//
//	tests: Surface
//	behaviour: Earth's surface frame is named earth surface and its parent is earth inertial
//	added: 2026-12-15
func TestSurfaceIsNamedAfterItsBodyAndHangsOnItsInertial(test *testing.T) {
	made := surfaceOf(test, frame.Earth())
	parent := made.Parent()
	if made.Name() != "earth surface" || parent == nil ||
		parent.Name() != "earth inertial" {
		test.Errorf("the frame is %q about %v", made.Name(), parent)
	}
}

// TestSurfaceRefusesABodyThatDoesNotValidate
//
//	tests: Surface
//	behaviour: a body of radius nought has no surface frame, and the refusal names the radius
//	anti-test of: TestSurfaceIsNamedAfterItsBodyAndHangsOnItsInertial
//	added: 2026-12-15
func TestSurfaceRefusesABodyThatDoesNotValidate(test *testing.T) {
	_, err := frame.Surface(madeUp("flat", 0, 0, 0))
	refused(test, "radius nought", err, "radius")
}

// TestSurfaceOutTurnsAPlaceAboutThePoleBySpin
//
//	tests: Surface
//	behaviour: after a sixth of a day a place on x is turned 60.16 degrees about y, toward minus z, facing too
//	added: 2026-12-15
//
// Earth has turned 7292115e-11 x 14400 = 1.05006456 radians, whose
// cosine is 0.497515046011385 and sine 0.867455346973139. A right-hand
// turn about y takes x to cos, 0, -sin and z to sin, 0, cos, so the
// place a, 0, 0 goes to 3173219.123, 0, -5532749.044 (a is 6378137) and
// a state facing as the axes faces as those turned axes. The ground's
// own speed there is the rate times the distance from the pole's axis,
// crossed so that it goes east: -465.101084898 x 0.867455346973139 =
// -403.454422977 along x and -465.101084898 x 0.497515046011385 =
// -231.394787653 along z.
func TestSurfaceOutTurnsAPlaceAboutThePoleBySpin(test *testing.T) {
	got := out(test, surfaceOf(test, frame.Earth()), sixthOfADay,
		stateAt(maths.V(grsEquatorial, 0, 0)))
	nearVec(test, "place", got.Place,
		maths.V(3173219.123021917, 0, -5532749.044377218), lengthWithin)
	nearTurn(test, "facing", got.Facing, maths.Orientation{
		X: maths.V(cosSixth, 0, -sinSixth), Y: maths.YAxis,
		Z: maths.V(sinSixth, 0, cosSixth)}, unitWithin)
	nearVec(test, "velocity", got.Velocity,
		maths.V(-403.454422977, 0, -231.394787653), speedWithin)
}

// TestSurfaceOutAtTimeNoughtLeavesThePlaceAndTheFacing
//
//	tests: Surface
//	behaviour: at time nought, spin nought, a place and its facing are as they were and only the speed is added
//	anti-test of: TestSurfaceOutTurnsAPlaceAboutThePoleBySpin
//	added: 2026-12-15
func TestSurfaceOutAtTimeNoughtLeavesThePlaceAndTheFacing(test *testing.T) {
	place := maths.V(grsEquatorial, 0, 0)
	got := out(test, surfaceOf(test, frame.Earth()), 0, stateAt(place))
	nearVec(test, "place", got.Place, place, lengthWithin)
	nearTurn(test, "facing", got.Facing, maths.Identity, unitWithin)
}

// TestSurfaceOutAddsTheGroundsSpeedEastward
//
//	tests: Surface
//	behaviour: a state at rest on the equator at longitude nought moves 465.1 m/s along minus z in the stars
//	added: 2026-12-15
//
// The rate times the equatorial radius is 7292115e-11 x 6378137 =
// 465.101084898 metres a second, eastward, which at longitude nought
// is minus z.
func TestSurfaceOutAddsTheGroundsSpeedEastward(test *testing.T) {
	got := out(test, surfaceOf(test, frame.Earth()), 0,
		stateAt(maths.V(grsEquatorial, 0, 0)))
	nearVec(test, "velocity", got.Velocity, maths.V(0, 0, -groundSpeed),
		speedWithin)
}

// TestSurfaceOutAddsNoSpeedOnThePolarAxis
//
//	tests: Surface
//	behaviour: a state at rest on the pole's axis has no velocity in the inertial frame
//	anti-test of: TestSurfaceOutAddsTheGroundsSpeedEastward
//	added: 2026-12-15
func TestSurfaceOutAddsNoSpeedOnThePolarAxis(test *testing.T) {
	got := out(test, surfaceOf(test, frame.Earth()), sixthOfADay,
		stateAt(maths.V(0, grsPolar, 0)))
	nearVec(test, "velocity", got.Velocity, maths.Vec{}, speedWithin)
}

// TestSurfaceInTakesTheGroundsSpeedOff
//
//	tests: Surface
//	behaviour: a state moving with the ground at 465.1 m/s east at the equator is at rest in the surface frame
//	added: 2026-12-15
func TestSurfaceInTakesTheGroundsSpeedOff(test *testing.T) {
	said := frame.State{Place: maths.V(grsEquatorial, 0, 0),
		Velocity: maths.V(0, 0, -groundSpeed), Facing: maths.Identity}
	got := in(test, surfaceOf(test, frame.Earth()), 0, said)
	nearVec(test, "velocity", got.Velocity, maths.Vec{}, speedWithin)
}

// TestSurfaceInOfAStateAtRestInTheStarsMovesWest
//
//	tests: Surface
//	behaviour: a state at rest in the inertial frame moves 465.1 m/s along plus z, west, over the equator
//	anti-test of: TestSurfaceInTakesTheGroundsSpeedOff
//	added: 2026-12-15
func TestSurfaceInOfAStateAtRestInTheStarsMovesWest(test *testing.T) {
	got := in(test, surfaceOf(test, frame.Earth()), 0,
		stateAt(maths.V(grsEquatorial, 0, 0)))
	nearVec(test, "velocity", got.Velocity, maths.V(0, 0, groundSpeed),
		speedWithin)
}

// TestAStateAtRestAtTheStationaryHeightMovesAtTheSpeedOfACircularOrbit
//
//	tests: Surface
//	behaviour: at rest at the stationary radius its inertial speed is the speed of a circular orbit there
//	added: 2026-12-15
//
// Kepler's third law, rate squared x r cubed = gm, gives r = the cube
// root of 3986005e8 / (7292115e-11 squared), 42164174.98 metres. There
// the circular speed is the root of gm over r, 3074.660129 metres a
// second, and the ground's speed is the rate times r, 3074.660129 the
// same. A satellite at rest in the surface frame at that height keeps
// over one place by orbiting, in the inertial frame, at that speed.
func TestAStateAtRestAtTheStationaryHeightMovesAtTheSpeedOfACircularOrbit(
	test *testing.T) {
	radius := math.Cbrt(grsGM / (grsRate * grsRate))
	got := out(test, surfaceOf(test, frame.Earth()), 0,
		stateAt(maths.V(radius, 0, 0)))
	nearNumber(test, "speed", got.Velocity.Len(), math.Sqrt(grsGM/radius),
		speedWithin)
	nearNumber(test, "speed by the rate", got.Velocity.Len(), grsRate*radius,
		speedWithin)
}

// TestAStateAtRestOnePercentLowerIsFasterThanACircularOrbitWouldBe
//
//	tests: Surface
//	behaviour: at rest at 99 percent of that radius its inertial speed is 46 m/s under the circular speed
//	anti-test of: TestAStateAtRestAtTheStationaryHeightMovesAtTheSpeedOfACircularOrbit
//	added: 2026-12-15
//
// At 41742533.233 metres the ground's speed, rate x r, is 3043.913527
// and the circular speed there is 3090.149698: the satellite is slower
// than an orbit and would fall.
func TestAStateAtRestOnePercentLowerIsFasterThanACircularOrbitWouldBe(
	test *testing.T) {
	radius := 0.99 * math.Cbrt(grsGM/(grsRate*grsRate))
	got := out(test, surfaceOf(test, frame.Earth()), 0,
		stateAt(maths.V(radius, 0, 0)))
	nearNumber(test, "speed", got.Velocity.Len(), 3043.913527, 1e-5)
	nearNumber(test, "shortfall", math.Sqrt(grsGM/radius)-got.Velocity.Len(),
		46.236171, 1e-4)
}

// TestAGroundPlaceMovesAtTheRateTimesItsDistanceFromThePolesAxis
//
//	tests: Surface
//	behaviour: at 45 degrees north the inertial speed is the rate times 4517590.9 m from the axis, 329.43 m/s
//	added: 2026-12-15
//
// The place is 45 north, 60 east. Its distance from the y axis is
// p = sqrt(x squared + z squared) = 4517590.878886, and the rate times
// that is 7292115e-11 x 4517590.878886 = 329.427922118 metres a second.
func TestAGroundPlaceMovesAtTheRateTimesItsDistanceFromThePolesAxis(
	test *testing.T) {
	got := out(test, surfaceOf(test, frame.Earth()), sixthOfADay,
		stateAt(midPlace))
	nearNumber(test, "speed", got.Velocity.Len(), 329.427922118, speedWithin)
}

// TestAGroundPlaceDoesNotMoveAtTheRateTimesItsDistanceFromTheMiddle
//
//	tests: Surface
//	behaviour: at 45 degrees north the speed is under 90 percent of the rate times the distance from the middle
//	anti-test of: TestAGroundPlaceMovesAtTheRateTimesItsDistanceFromThePolesAxis
//	added: 2026-12-15
//
// The distance from the middle is 6367489.54 metres, whose rate times
// is 464.32 metres a second; 90 percent of that is 417.9, and the
// ground's 329.43 is below it.
func TestAGroundPlaceDoesNotMoveAtTheRateTimesItsDistanceFromTheMiddle(
	test *testing.T) {
	got := out(test, surfaceOf(test, frame.Earth()), sixthOfADay,
		stateAt(midPlace))
	if limit := 0.9 * grsRate * midPlace.Len(); !(got.Velocity.Len() < limit) {
		test.Errorf("speed %v is not under %v", got.Velocity.Len(), limit)
	}
}

// TestSurfaceInUndoesOutAtTheSameTime
//
//	tests: Surface
//	behaviour: carried out and back in at one time a moving, turned state is as it was
//	added: 2026-12-15
func TestSurfaceInUndoesOutAtTheSameTime(test *testing.T) {
	made := surfaceOf(test, frame.Earth())
	said := frame.State{Place: midPlace, Velocity: maths.V(1, 2, 3),
		Facing: maths.Rotation(maths.ZAxis, 0.5)}
	back := in(test, made, sixthOfADay, out(test, made, sixthOfADay, said))
	nearVec(test, "place", back.Place, said.Place, lengthWithin)
	nearVec(test, "velocity", back.Velocity, said.Velocity, speedWithin)
	nearTurn(test, "facing", back.Facing, said.Facing, unitWithin)
}

// TestSurfaceInAtAnotherTimeDoesNotUndoOut
//
//	tests: Surface
//	behaviour: carried out at nought and back in a sixth of a day later the place is over a million metres off
//	anti-test of: TestSurfaceInUndoesOutAtTheSameTime
//	added: 2026-12-15
//
// The frame has turned 1.05 radians between: the chord at 4517590.9
// metres from the axis is 2 x 4517590.9 x sin(0.525) = 4.5 million.
func TestSurfaceInAtAnotherTimeDoesNotUndoOut(test *testing.T) {
	made := surfaceOf(test, frame.Earth())
	said := stateAt(midPlace)
	back := in(test, made, sixthOfADay, out(test, made, 0, said))
	if off := back.Place.Sub(said.Place).Len(); !(off > 1e6) {
		test.Errorf("the place is only %v off", off)
	}
}

// TestSurfaceFindsTheRateAcrossASpinThatWrapsAtAWholeTurn
//
//	tests: Surface
//	behaviour: a body whose spin is kept under a whole turn still gives the ground its speed as the spin wraps
//	added: 2026-12-15
//
// The wrapping body gives the Earth's spin less whole turns. At the
// moment of a whole turn, 86164.100637 seconds, the spin a second on is
// near nought and a second before near a whole turn, and the rate is
// the same 7292115e-11, so the ground's speed on the equator is as
// before, 465.101084898 along minus z, and the place is a, 0, 0.
func TestSurfaceFindsTheRateAcrossASpinThatWrapsAtAWholeTurn(test *testing.T) {
	made := surfaceOf(test, wrapBody{frame.Earth()})
	got := out(test, made, 86164100637*time.Microsecond,
		stateAt(maths.V(grsEquatorial, 0, 0)))
	nearVec(test, "velocity", got.Velocity, maths.V(0, 0, -groundSpeed),
		speedWithin)
	nearVec(test, "place", got.Place, maths.V(grsEquatorial, 0, 0), lengthWithin)
}

// TestSurfaceOfABodyThatTurnsTheOtherWayMovesTheGroundWest
//
//	tests: Surface
//	behaviour: a body of rate minus 1e-4 and radius 6e6 has its equator moving 600 m/s along plus z
//	anti-test of: TestSurfaceFindsTheRateAcrossASpinThatWrapsAtAWholeTurn
//	added: 2026-12-15
//
// The rate times the radius is 1e-4 x 6e6 = 600 metres a second; the
// body turns westward, as Venus does, so the speed at longitude nought
// is along plus z.
func TestSurfaceOfABodyThatTurnsTheOtherWayMovesTheGroundWest(test *testing.T) {
	body := frame.Fixed{Called: "retro", MeanRadius: 6e6, Rate: -1e-4}
	got := out(test, surfaceOf(test, body), 0, stateAt(maths.V(6e6, 0, 0)))
	nearVec(test, "velocity", got.Velocity, maths.V(0, 0, 600), speedWithin)
}

// root2 is the root of two over two, 0.7071067811865476: the sine and
// cosine of 45 degrees, which the local axes at 45 degrees are made of.
const root2 = math.Sqrt2 / 2

// TestLocalIsNamedByItsPlaceAndHangsOnTheSurface
//
//	tests: Local
//	behaviour: a local frame at 45 north, 60 east is named by its place and hangs on the surface frame
//	added: 2026-12-15
//
// The name is the body's, local, the latitude and longitude in degrees
// to four places and the height in metres to two, with the unit:
// earth local 45.0000 60.0000 0.00m.
func TestLocalIsNamedByItsPlaceAndHangsOnTheSurface(test *testing.T) {
	made := localOf(test, frame.Earth(), deg(45, 60, 0))
	parent := made.Parent()
	if made.Name() != "earth local 45.0000 60.0000 0.00m" || parent == nil ||
		parent.Name() != "earth surface" || parent.Parent() == nil ||
		parent.Parent().Name() != "earth inertial" {
		test.Errorf("the frame is %q about %v", made.Name(), parent)
	}
}

// TestLocalNamesRoundTheDegreesToFourPlacesAndTheHeightToTwo
//
//	tests: Local
//	behaviour: 45.00004 degrees is named 45.0000 and 45.00006 is 45.0001, and a height of 1500.5 is 1500.50m
//	anti-test of: TestLocalIsNamedByItsPlaceAndHangsOnTheSurface
//	added: 2026-12-15
func TestLocalNamesRoundTheDegreesToFourPlacesAndTheHeightToTwo(
	test *testing.T) {
	below := localOf(test, frame.Earth(), deg(45.00004, 60, 1500.5))
	above := localOf(test, frame.Earth(), deg(45.00006, 60, 1500.5))
	if below.Name() != "earth local 45.0000 60.0000 1500.50m" ||
		above.Name() != "earth local 45.0001 60.0000 1500.50m" {
		test.Errorf("the names are %q and %q", below.Name(), above.Name())
	}
}

// TestLocalAxesAtTheEquatorAndPrimeMeridian
//
//	tests: Local
//	behaviour: at latitude 0, longitude 0 east is minus z, up is x, south is minus y, and the origin is a on x
//	added: 2026-12-15
//
// East at the prime meridian is the way longitude grows, which in the
// surface frame is toward minus z; up is the vertical, along x there;
// and south is minus y. They are right-handed: east crossed with up is
// (0,0,-1) x (1,0,0) = (0,-1,0), south.
func TestLocalAxesAtTheEquatorAndPrimeMeridian(test *testing.T) {
	origin, east, up, south := localAxes(test,
		localOf(test, frame.Earth(), deg(0, 0, 0)))
	nearVec(test, "origin", origin, maths.V(grsEquatorial, 0, 0), lengthWithin)
	nearVec(test, "east", east, maths.V(0, 0, -1), unitWithin)
	nearVec(test, "up", up, maths.V(1, 0, 0), unitWithin)
	nearVec(test, "south", south, maths.V(0, -1, 0), unitWithin)
}

// TestLocalAxesOnTheOtherSideOfTheEquatorAreTurnedAround
//
//	tests: Local
//	behaviour: at latitude 0, longitude 180 east is plus z, up is minus x, south is still minus y, origin minus a
//	anti-test of: TestLocalAxesAtTheEquatorAndPrimeMeridian
//	added: 2026-12-15
func TestLocalAxesOnTheOtherSideOfTheEquatorAreTurnedAround(test *testing.T) {
	origin, east, up, south := localAxes(test,
		localOf(test, frame.Earth(), deg(0, 180, 0)))
	nearVec(test, "origin", origin, maths.V(-grsEquatorial, 0, 0), lengthWithin)
	nearVec(test, "east", east, maths.V(0, 0, 1), unitWithin)
	nearVec(test, "up", up, maths.V(-1, 0, 0), unitWithin)
	nearVec(test, "south", south, maths.V(0, -1, 0), unitWithin)
}

// TestLocalAxesAtFortyFiveNorthNinetyEast
//
//	tests: Local
//	behaviour: at 45 north, 90 east east is minus x, up is 0, .707, -.707, south is 0, -.707, -.707
//	added: 2026-12-15
//
// Longitude 90 east is on minus z, so the ground there is on the z
// side and east, the way longitude grows, is toward minus x. Up is the
// vertical, at 45 degrees between y and the place's own side, minus z:
// (0, sin 45, -cos 45). South is down the meridian toward the equator
// and the south pole: (0, -cos 45, -sin 45). The origin has x of nought,
// y of N (1 - e squared) sin 45 = 4487348.408755 and z of minus
// N cos 45 = -4517590.878886, with N = 6388838.290174.
func TestLocalAxesAtFortyFiveNorthNinetyEast(test *testing.T) {
	origin, east, up, south := localAxes(test,
		localOf(test, frame.Earth(), deg(45, 90, 0)))
	nearVec(test, "origin", origin,
		maths.V(0, 4487348.408755, -4517590.878886), lengthWithin)
	nearVec(test, "east", east, maths.V(-1, 0, 0), unitWithin)
	nearVec(test, "up", up, maths.V(0, root2, -root2), unitWithin)
	nearVec(test, "south", south, maths.V(0, -root2, -root2), unitWithin)
}

// TestLocalAxesAtFortyFiveNorthPrimeMeridian
//
//	tests: Local
//	behaviour: at 45 north, 0 east east is minus z, up is .707, .707, 0, south is .707, -.707, 0
//	anti-test of: TestLocalAxesAtFortyFiveNorthNinetyEast
//	added: 2026-12-15
func TestLocalAxesAtFortyFiveNorthPrimeMeridian(test *testing.T) {
	origin, east, up, south := localAxes(test,
		localOf(test, frame.Earth(), deg(45, 0, 0)))
	nearVec(test, "origin", origin,
		maths.V(4517590.878886, 4487348.408755, 0), lengthWithin)
	nearVec(test, "east", east, maths.V(0, 0, -1), unitWithin)
	nearVec(test, "up", up, maths.V(root2, root2, 0), unitWithin)
	nearVec(test, "south", south, maths.V(root2, -root2, 0), unitWithin)
}

// TestLocalAxesAtThePolesTakeEastAlongTheMeridianAQuarterTurnOn
//
//	tests: Local
//	behaviour: at a pole east is the meridian of the longitude plus 90 degrees, and up is plus or minus y
//	added: 2026-12-15
//
// At the north pole on longitude nought, east is the way of longitude
// 90, minus z; up is y; south, down the meridian of longitude nought, is
// plus x. On longitude 90 east is the way of longitude 180, minus x,
// and south is minus z. At the south pole on longitude nought up is
// minus y, east is minus z still and south, toward the north along
// nought's meridian, is minus x. The origins are the poles, polar
// radius up the y axis, 6356752.3141.
func TestLocalAxesAtThePolesTakeEastAlongTheMeridianAQuarterTurnOn(
	test *testing.T) {
	for _, row := range []struct {
		what                string
		at                  frame.Geodetic
		origin, east, up, s maths.Vec
	}{
		{"north, 0", deg(90, 0, 0), maths.V(0, grsPolar, 0), maths.V(0, 0, -1),
			maths.V(0, 1, 0), maths.V(1, 0, 0)},
		{"north, 90", deg(90, 90, 0), maths.V(0, grsPolar, 0), maths.V(-1, 0, 0),
			maths.V(0, 1, 0), maths.V(0, 0, -1)},
		{"south, 0", deg(-90, 0, 0), maths.V(0, -grsPolar, 0), maths.V(0, 0, -1),
			maths.V(0, -1, 0), maths.V(-1, 0, 0)},
	} {
		origin, east, up, south := localAxes(test, localOf(test, frame.Earth(), row.at))
		nearVec(test, row.what+", origin", origin, row.origin, lengthWithin)
		nearVec(test, row.what+", east", east, row.east, unitWithin)
		nearVec(test, row.what+", up", up, row.up, unitWithin)
		nearVec(test, row.what+", south", south, row.s, unitWithin)
	}
}

// TestLocalAxesJustShortOfAPoleAreJustShortOfThePolesAxes
//
//	tests: Local
//	behaviour: a millionth of a radian short of the north pole the axes are within 1e-5 of the pole's
//	anti-test of: TestLocalAxesAtThePolesTakeEastAlongTheMeridianAQuarterTurnOn
//	added: 2026-12-15
//
// Short of the pole by a millionth of a radian the vertical tips by that
// much, so each axis moves by about a millionth; picked as ten
// millionths of room.
func TestLocalAxesJustShortOfAPoleAreJustShortOfThePolesAxes(test *testing.T) {
	short := frame.Geodetic{Latitude: math.Pi/2 - 1e-6, Longitude: 0}
	_, east, up, south := localAxes(test, localOf(test, frame.Earth(), short))
	nearVec(test, "east", east, maths.V(0, 0, -1), 1e-5)
	nearVec(test, "up", up, maths.V(0, 1, 0), 1e-5)
	nearVec(test, "south", south, maths.V(1, 0, 0), 1e-5)
}

// TestLocalRefusesALatitudeBeyondAQuarterTurn
//
//	tests: Local
//	behaviour: a latitude the next number above pi over two, or below minus it, is refused, naming latitude
//	added: 2026-12-15
func TestLocalRefusesALatitudeBeyondAQuarterTurn(test *testing.T) {
	over := math.Nextafter(math.Pi/2, 2)
	for _, latitude := range []float64{over, -over} {
		_, err := frame.Local(frame.Earth(), frame.Geodetic{Latitude: latitude})
		refused(test, "latitude", err, "latitude", fmtNumber(latitude))
	}
}

// TestLocalAcceptsALatitudeOfExactlyAQuarterTurn
//
//	tests: Local
//	behaviour: a latitude of exactly pi over two or minus it is accepted
//	anti-test of: TestLocalRefusesALatitudeBeyondAQuarterTurn
//	added: 2026-12-15
func TestLocalAcceptsALatitudeOfExactlyAQuarterTurn(test *testing.T) {
	for _, latitude := range []float64{math.Pi / 2, -math.Pi / 2} {
		_, err := frame.Local(frame.Earth(), frame.Geodetic{Latitude: latitude})
		accepted(test, "a pole", err)
	}
}

// TestLocalRefusesAPlaceWithAPartThatIsNotFinite
//
//	tests: Local
//	behaviour: a latitude of no number, a longitude of infinity and a height of no number are refused by name
//	added: 2026-12-15
func TestLocalRefusesAPlaceWithAPartThatIsNotFinite(test *testing.T) {
	nan, inf := math.NaN(), math.Inf(1)
	for _, row := range []struct {
		at   frame.Geodetic
		word string
	}{
		{frame.Geodetic{Latitude: nan}, "latitude"},
		{frame.Geodetic{Longitude: inf}, "longitude"},
		{frame.Geodetic{Height: nan}, "height"},
	} {
		_, err := frame.Local(frame.Earth(), row.at)
		refused(test, row.word, err, row.word)
	}
}

// TestLocalAcceptsAPlaceWhosePartsAreLargeButFinite
//
//	tests: Local
//	behaviour: a longitude and a height of 1e300 are finite and accepted
//	anti-test of: TestLocalRefusesAPlaceWithAPartThatIsNotFinite
//	added: 2026-12-15
func TestLocalAcceptsAPlaceWhosePartsAreLargeButFinite(test *testing.T) {
	_, err := frame.Local(frame.Earth(),
		frame.Geodetic{Longitude: 1e300, Height: 1e300})
	accepted(test, "large", err)
}

// TestLocalRefusesABodyThatDoesNotValidate
//
//	tests: Local
//	behaviour: a body of radius nought has no local frame, and the refusal names the radius
//	added: 2026-12-15
func TestLocalRefusesABodyThatDoesNotValidate(test *testing.T) {
	_, err := frame.Local(madeUp("flat", 0, 0, 0), frame.Geodetic{})
	refused(test, "radius nought", err, "radius")
}

// TestLocalAcceptsTheSmallestBodyThatValidates
//
//	tests: Local
//	behaviour: a body of the smallest radius above nought has a local frame
//	anti-test of: TestLocalRefusesABodyThatDoesNotValidate
//	added: 2026-12-15
func TestLocalAcceptsTheSmallestBodyThatValidates(test *testing.T) {
	_, err := frame.Local(madeUp("dust", math.SmallestNonzeroFloat64, 0, 0),
		frame.Geodetic{})
	accepted(test, "smallest radius", err)
}

// TestLocalStandsStillInTheSurfaceFrame
//
//	tests: Local
//	behaviour: a state at rest in a local frame is at rest in the surface frame; 10 m/s east is 10 along minus z
//	added: 2026-12-15
//
// At latitude 0, longitude 0 east is minus z, so ten metres a second
// along the local x is ten along the surface's minus z, and a state at
// rest has the ground's own velocity, which is nought, in the surface
// frame it stands still in.
func TestLocalStandsStillInTheSurfaceFrame(test *testing.T) {
	made := localOf(test, frame.Earth(), deg(0, 0, 0))
	rest := out(test, made, sixthOfADay, stateAt(maths.Vec{}))
	nearVec(test, "at rest", rest.Velocity, maths.Vec{}, speedWithin)
	moving := out(test, made, sixthOfADay, frame.State{
		Velocity: maths.V(10, 0, 0), Facing: maths.Identity})
	nearVec(test, "moving east", moving.Velocity, maths.V(0, 0, -10), speedWithin)
}

// TestACarriedOnStateInTheLocalFrameGainsTheGroundsSpeed
//
//	tests: Local, Carry
//	behaviour: carried on to the inertial frame at nought, a state at rest in the local frame moves 465.1 m/s
//	anti-test of: TestLocalStandsStillInTheSurfaceFrame
//	added: 2026-12-15
func TestACarriedOnStateInTheLocalFrameGainsTheGroundsSpeed(test *testing.T) {
	got := carried(test, 0, stateAt(maths.Vec{}),
		localOf(test, frame.Earth(), deg(0, 0, 0)),
		inertialOf(test, frame.Earth()))
	nearVec(test, "velocity", got.Velocity, maths.V(0, 0, -groundSpeed),
		speedWithin)
}

// TestLocalTurnsTheFacingByItsAxes
//
//	tests: Local
//	behaviour: a state facing as the local axes faces, in the surface frame, as east, up and south there
//	added: 2026-12-15
func TestLocalTurnsTheFacingByItsAxes(test *testing.T) {
	made := localOf(test, frame.Earth(), deg(45, 90, 0))
	got := out(test, made, 0, stateAt(maths.Vec{})).Facing
	nearTurn(test, "facing", got, maths.Orientation{X: maths.V(-1, 0, 0),
		Y: maths.V(0, root2, -root2), Z: maths.V(0, -root2, -root2)}, unitWithin)
}

// TestLocalTakesAFacingBackIntoItsOwnAxes
//
//	tests: Local
//	behaviour: a state facing as east, up and south in the surface frame faces as the identity in the local frame
//	anti-test of: TestLocalTurnsTheFacingByItsAxes
//	added: 2026-12-15
func TestLocalTakesAFacingBackIntoItsOwnAxes(test *testing.T) {
	made := localOf(test, frame.Earth(), deg(45, 90, 0))
	said := frame.State{Facing: maths.Orientation{X: maths.V(-1, 0, 0),
		Y: maths.V(0, root2, -root2), Z: maths.V(0, -root2, -root2)}}
	got := in(test, made, 0, said).Facing
	nearTurn(test, "facing", got, maths.Identity, unitWithin)
}

// TestCarryAFrameToItselfGivesTheStateAsItWas
//
//	tests: Carry
//	behaviour: carrying a state from a frame to one built apart of the same name gives back the very state
//	added: 2026-12-15
func TestCarryAFrameToItselfGivesTheStateAsItWas(test *testing.T) {
	said := frame.State{Place: midPlace, Velocity: maths.V(1, 2, 3),
		Facing: maths.Rotation(maths.ZAxis, 0.5)}
	got := carried(test, sixthOfADay, said, surfaceOf(test, frame.Earth()),
		surfaceOf(test, frame.Earth()))
	if got != said {
		test.Errorf("the state came back %v, want %v", got, said)
	}
}

// TestCarryBetweenTwoFramesOfOneBodyMovesTheState
//
//	tests: Carry
//	behaviour: surface to inertial a sixth of a day in moves the place by over a million metres
//	anti-test of: TestCarryAFrameToItselfGivesTheStateAsItWas
//	added: 2026-12-15
func TestCarryBetweenTwoFramesOfOneBodyMovesTheState(test *testing.T) {
	said := stateAt(midPlace)
	got := carried(test, sixthOfADay, said, surfaceOf(test, frame.Earth()),
		inertialOf(test, frame.Earth()))
	if off := got.Place.Sub(said.Place).Len(); !(off > 1e6) {
		test.Errorf("the place is only %v off", off)
	}
}

// TestCarryFromLocalToInertialAtTwoTimesASixthOfADayApart
//
//	tests: Carry
//	behaviour: the local origin at 0, 0 is at a on x at nought, and 60.16 degrees on a sixth of a day later
//	added: 2026-12-15
//
// At nought the origin is a on x, 6378137, and the ground there moves
// 465.101084898 metres a second along minus z. A sixth of a day on, the
// frame has turned 1.05006456 radians (cos 0.497515046011385, sin
// 0.867455346973139) so the place is a cos, 0, -a sin = 3173219.123,
// 0, -5532749.044 and the velocity, the rate times the place crossed
// with the pole, is -465.101084898 sin = -403.454422977 along x and
// -465.101084898 cos = -231.394787653 along z.
func TestCarryFromLocalToInertialAtTwoTimesASixthOfADayApart(test *testing.T) {
	from, to := localOf(test, frame.Earth(), deg(0, 0, 0)),
		inertialOf(test, frame.Earth())
	first := carried(test, 0, stateAt(maths.Vec{}), from, to)
	nearVec(test, "place at nought", first.Place, maths.V(grsEquatorial, 0, 0),
		lengthWithin)
	nearVec(test, "velocity at nought", first.Velocity,
		maths.V(0, 0, -groundSpeed), speedWithin)
	later := carried(test, sixthOfADay, stateAt(maths.Vec{}), from, to)
	nearVec(test, "place later", later.Place,
		maths.V(3173219.123021917, 0, -5532749.044377218), lengthWithin)
	nearVec(test, "velocity later", later.Velocity,
		maths.V(-403.454422977, 0, -231.394787653), speedWithin)
}

// TestCarryFromInertialToLocalAtTwoTimesASixthOfADayApart
//
//	tests: Carry
//	behaviour: a state at rest at a on x in the stars, seen from the local frame at nought and a sixth of a day on
//	anti-test of: TestCarryFromLocalToInertialAtTwoTimesASixthOfADayApart
//	added: 2026-12-15
//
// At nought the star-fixed state is over the local origin and the ground
// carries the local frame east beneath it, so it moves 465.101084898
// metres a second west: minus x. A sixth of a day later the frame has
// turned 1.05006456 radians; the state is, from the frame's place,
// a (cos - 1) = -3204917.877 up and -a sin = -5532749.044 east, and its
// velocity is minus the ground's, turned: -465.101084898 cos =
// -231.394787653 east and -465.101084898 sin = -403.454422977 up.
func TestCarryFromInertialToLocalAtTwoTimesASixthOfADayApart(test *testing.T) {
	from, to := inertialOf(test, frame.Earth()),
		localOf(test, frame.Earth(), deg(0, 0, 0))
	said := stateAt(maths.V(grsEquatorial, 0, 0))
	first := carried(test, 0, said, from, to)
	nearVec(test, "place at nought", first.Place, maths.Vec{}, lengthWithin)
	nearVec(test, "velocity at nought", first.Velocity,
		maths.V(-groundSpeed, 0, 0), speedWithin)
	later := carried(test, sixthOfADay, said, from, to)
	nearVec(test, "place later", later.Place,
		maths.V(-5532749.044377218, -3204917.876978083, 0), lengthWithin)
	nearVec(test, "velocity later", later.Velocity,
		maths.V(-231.394787653, -403.454422977, 0), speedWithin)
}

// TestCarryBetweenTwoBodiesUnderOneParent
//
//	tests: Carry
//	behaviour: a state 1000 m from alpha at rest is, in beta's frame at 1000 seconds, where the worked sums put it
//	added: 2026-12-15
//
// At 1000 seconds alpha is at 1.5e11, 3e7, 0 and beta at -2.4e7, 0, 2e11.
// A state at 1000, 0, 0 from alpha at rest is in the sun's frame at
// 150000001000, 3e7, 0 moving 0, 3e4, 0; beta's frame moves -2.4e4, 0, 0
// there, so the state in it is at 150000001000 + 2.4e7 = 150024001000,
// 3e7, -2e11 moving 2.4e4, 3e4, 0.
func TestCarryBetweenTwoBodiesUnderOneParent(test *testing.T) {
	got := carried(test, 1000*time.Second, stateAt(maths.V(1000, 0, 0)),
		inertialOf(test, alpha()), inertialOf(test, beta()))
	nearVec(test, "place", got.Place, maths.V(150024001000, 3e7, -2e11),
		lengthWithin)
	nearVec(test, "velocity", got.Velocity, maths.V(2.4e4, 3e4, 0), speedWithin)
}

// TestCarryBetweenTwoBodiesAtTimeNoughtUsesTheirPlacesThen
//
//	tests: Carry
//	behaviour: the same state at time nought is in beta's frame at 150000001000, 0, -2e11
//	anti-test of: TestCarryBetweenTwoBodiesUnderOneParent
//	added: 2026-12-15
//
// At nought alpha is at 1.5e11, 0, 0 and beta at 0, 0, 2e11, so the
// state in the sun's frame is at 150000001000, 0, 0 and in beta's at
// 150000001000, 0, -2e11. Its velocity is alpha's less beta's, the
// same 2.4e4, 3e4, 0.
func TestCarryBetweenTwoBodiesAtTimeNoughtUsesTheirPlacesThen(test *testing.T) {
	got := carried(test, 0, stateAt(maths.V(1000, 0, 0)),
		inertialOf(test, alpha()), inertialOf(test, beta()))
	nearVec(test, "place", got.Place, maths.V(150000001000, 0, -2e11),
		lengthWithin)
	nearVec(test, "velocity", got.Velocity, maths.V(2.4e4, 3e4, 0), speedWithin)
}

// TestCarryRefusesFramesWithNoCommonAncestor
//
//	tests: Carry
//	behaviour: from the Earth's inertial frame to an unrelated body's is refused, naming both frames
//	added: 2026-12-15
func TestCarryRefusesFramesWithNoCommonAncestor(test *testing.T) {
	mars := madeUp("mars", 3.39e6, 0.005, 4.28e13)
	_, err := frame.Carry(0, stateAt(maths.Vec{}), inertialOf(test, frame.Earth()),
		inertialOf(test, mars))
	refused(test, "no ancestor", err, "earth inertial", "mars inertial")
}

// TestCarryTakesTwoFramesBuiltApartOfTheSameNamesAsOne
//
//	tests: Carry
//	behaviour: two Earth inertial frames built apart are the same frame and give the state as it was
//	anti-test of: TestCarryRefusesFramesWithNoCommonAncestor
//	added: 2026-12-15
func TestCarryTakesTwoFramesBuiltApartOfTheSameNamesAsOne(test *testing.T) {
	said := frame.State{Place: midPlace, Velocity: maths.V(1, 2, 3),
		Facing: maths.Rotation(maths.ZAxis, 0.5)}
	got := carried(test, sixthOfADay, said, inertialOf(test, frame.Earth()),
		inertialOf(test, frame.Earth()))
	if got != said {
		test.Errorf("the state came back %v, want %v", got, said)
	}
}

// TestCarryRefusesAChainOfParentsThatLoops
//
//	tests: Carry
//	behaviour: a frame whose parent's parent is itself is refused, from or to, naming it
//	added: 2026-12-15
func TestCarryRefusesAChainOfParentsThatLoops(test *testing.T) {
	first := &shiftFrame{name: "first"}
	second := &shiftFrame{name: "second", parent: first}
	first.parent = second
	earth := inertialOf(test, frame.Earth())
	_, err := frame.Carry(0, stateAt(maths.Vec{}), first, earth)
	refused(test, "from", err, "first", "parents")
	_, err = frame.Carry(0, stateAt(maths.Vec{}), earth, second)
	refused(test, "to", err, "second", "parents")
}

// TestCarryAcceptsALongChainOfParentsThatDoesNotLoop
//
//	tests: Carry
//	behaviour: ten frames a metre apart on x, carried from the first to the last, move the place nine metres
//	anti-test of: TestCarryRefusesAChainOfParentsThatLoops
//	added: 2026-12-15
func TestCarryAcceptsALongChainOfParentsThatDoesNotLoop(test *testing.T) {
	const length = 10 // picked: long, yet nowhere near a loop
	chain := make([]*shiftFrame, length)
	for place := length - 1; place >= 0; place-- {
		chain[place] = &shiftFrame{name: "link" + string(rune('a'+place)),
			offset: maths.XAxis}
		if place < length-1 {
			chain[place].parent = chain[place+1]
		}
	}
	got := carried(test, 0, stateAt(maths.Vec{}), chain[0], chain[length-1])
	nearVec(test, "place", got.Place, maths.V(length-1, 0, 0), unitWithin)
}

// TestCarryGoesOutToTheNearestCommonAncestorAndInFromThere
//
//	tests: Carry
//	behaviour: from a grandchild to its aunt it is carried out to the shared parent, then in, and no further
//	added: 2026-12-15
//
// The shared parent is r, with children a and b, and a has a child c.
// From c to b the steps are out of c, out of a, in to b, and r is never
// asked. The place is moved by c's 100 on z, then a's 1 on x, then b's
// 10 on y taken off: 1, -10, 100.
func TestCarryGoesOutToTheNearestCommonAncestorAndInFromThere(
	test *testing.T) {
	var log []string
	root := &shiftFrame{name: "r", log: &log}
	a := &shiftFrame{name: "a", parent: root, offset: maths.XAxis, log: &log}
	b := &shiftFrame{name: "b", parent: root, offset: maths.YAxis.Scale(10),
		log: &log}
	c := &shiftFrame{name: "c", parent: a, offset: maths.ZAxis.Scale(100),
		log: &log}
	got := carried(test, 0, stateAt(maths.Vec{}), c, b)
	if strings.Join(log, " ") != "c.out a.out b.in" {
		test.Errorf("the steps were %v", log)
	}
	nearVec(test, "place", got.Place, maths.V(1, -10, 100), unitWithin)
}

// TestCarryFromAnAncestorGoesInOnlyAndTopDown
//
//	tests: Carry
//	behaviour: from the root to the grandchild the frames are carried into top down, a then c, and none out of
//	anti-test of: TestCarryGoesOutToTheNearestCommonAncestorAndInFromThere
//	added: 2026-12-15
//
// From r to c: in to a, which takes its 1 on x off, then in to c, which
// takes its 100 on z off: -1, 0, -100.
func TestCarryFromAnAncestorGoesInOnlyAndTopDown(test *testing.T) {
	var log []string
	root := &shiftFrame{name: "r", log: &log}
	a := &shiftFrame{name: "a", parent: root, offset: maths.XAxis, log: &log}
	c := &shiftFrame{name: "c", parent: a, offset: maths.ZAxis.Scale(100),
		log: &log}
	got := carried(test, 0, stateAt(maths.Vec{}), root, c)
	if strings.Join(log, " ") != "a.in c.in" {
		test.Errorf("the steps were %v", log)
	}
	nearVec(test, "place", got.Place, maths.V(-1, 0, -100), unitWithin)
}

// TestCarryRefusesWhenAStepRefusesAndKeepsTheReason
//
//	tests: Carry
//	behaviour: a body that cannot say where it is stops the carrying, with an ErrFrame that keeps its error
//	added: 2026-12-15
func TestCarryRefusesWhenAStepRefusesAndKeepsTheReason(test *testing.T) {
	lost := brokenBody{frame.Fixed{Called: "lost", MeanRadius: 1,
		Around: theSun()}}
	_, err := frame.Carry(0, stateAt(maths.Vec{}), inertialOf(test, lost),
		inertialOf(test, theSun()))
	refused(test, "a broken step", err, "lost")
	if !errors.Is(err, errBroken) {
		test.Errorf("%v lost the reason", err)
	}
	_, err = frame.Carry(0, stateAt(maths.Vec{}), inertialOf(test, theSun()),
		inertialOf(test, lost))
	refused(test, "a broken step in", err, "lost")
}

// TestCarryAcceptsWhenEveryStepWorks
//
//	tests: Carry
//	behaviour: the same carrying with a body that can say where it is is accepted
//	anti-test of: TestCarryRefusesWhenAStepRefusesAndKeepsTheReason
//	added: 2026-12-15
func TestCarryAcceptsWhenEveryStepWorks(test *testing.T) {
	found := frame.Fixed{Called: "found", MeanRadius: 1, Around: theSun()}
	_, err := frame.Carry(0, stateAt(maths.Vec{}), inertialOf(test, found),
		inertialOf(test, theSun()))
	accepted(test, "out", err)
	_, err = frame.Carry(0, stateAt(maths.Vec{}), inertialOf(test, theSun()),
		inertialOf(test, found))
	accepted(test, "in", err)
}

// TestCarryRefusesNoFrame
//
//	tests: Carry
//	behaviour: a nil frame, from or to, is refused and the refusal says there is no frame
//	added: 2026-12-15
func TestCarryRefusesNoFrame(test *testing.T) {
	earth := inertialOf(test, frame.Earth())
	_, err := frame.Carry(0, stateAt(maths.Vec{}), nil, earth)
	refused(test, "from", err, "no frame")
	_, err = frame.Carry(0, stateAt(maths.Vec{}), earth, nil)
	refused(test, "to", err, "no frame")
}

// TestCarryAcceptsTwoFramesThatAreThere
//
//	tests: Carry
//	behaviour: two frames that are there are carried between without refusal
//	anti-test of: TestCarryRefusesNoFrame
//	added: 2026-12-15
func TestCarryAcceptsTwoFramesThatAreThere(test *testing.T) {
	earth := inertialOf(test, frame.Earth())
	_, err := frame.Carry(0, stateAt(maths.Vec{}), earth, earth)
	accepted(test, "both there", err)
}

// TestEveryRefusalIsAnErrFrame
//
//	tests: Validate, Inertial, Surface, Local, Carry
//	behaviour: a refusal from each function that can refuse is an ErrFrame whose message begins with the package
//	added: 2026-12-15
func TestEveryRefusalIsAnErrFrame(test *testing.T) {
	bad := madeUp("flat", 0, 0, 0)
	_, inertialErr := frame.Inertial(bad)
	_, surfaceErr := frame.Surface(bad)
	_, localErr := frame.Local(bad, frame.Geodetic{})
	_, carryErr := frame.Carry(0, frame.State{}, nil, nil)
	for what, err := range map[string]error{"validate": frame.Validate(bad),
		"inertial": inertialErr, "surface": surfaceErr, "local": localErr,
		"carry": carryErr} {
		refused(test, what, err)
		if err != nil && !strings.HasPrefix(err.Error(), "waypoints/frame") {
			test.Errorf("%s: %q does not begin with the package", what, err)
		}
	}
}

// TestNoRefusalIsGivenForTheNearestAcceptedInputs
//
//	tests: Validate, Inertial, Surface, Local, Carry
//	behaviour: for a body of the smallest radius above nought each of the functions gives no error
//	anti-test of: TestEveryRefusalIsAnErrFrame
//	added: 2026-12-15
func TestNoRefusalIsGivenForTheNearestAcceptedInputs(test *testing.T) {
	small := madeUp("dust", math.SmallestNonzeroFloat64, 0, 0)
	accepted(test, "validate", frame.Validate(small))
	inertial, err := frame.Inertial(small)
	accepted(test, "inertial", err)
	_, err = frame.Surface(small)
	accepted(test, "surface", err)
	_, err = frame.Local(small, frame.Geodetic{})
	accepted(test, "local", err)
	_, err = frame.Carry(0, frame.State{}, inertial, inertial)
	accepted(test, "carry", err)
}

// quarterGirth is a quarter of the great circle round the Earth's mean
// sphere: 6371008.7714 x pi / 2 = 10007557.176093 metres. Worked by hand
// to nine figures; the half girth, 20015114.352186, is twice it.
const (
	quarterGirth = 10007557.176093
	halfGirth    = 20015114.352186
)

// TestPlaceAtTheEquatorAndPrimeMeridianIsTheEquatorialRadiusOnX
//
//	tests: Place
//	behaviour: latitude 0, longitude 0 is a on x, and a kilometre up or down is a kilometre further or nearer on x
//	added: 2026-12-15
func TestPlaceAtTheEquatorAndPrimeMeridianIsTheEquatorialRadiusOnX(
	test *testing.T) {
	earth := frame.Earth()
	for _, height := range []float64{0, 1000, -1000} {
		got := frame.Place(earth, frame.Geodetic{Height: height})
		nearVec(test, "place", got, maths.V(grsEquatorial+height, 0, 0), lengthWithin)
	}
}

// TestPlaceAtNinetyEastIsOnMinusZ
//
//	tests: Place
//	behaviour: longitude 90 east on the equator is a on minus z, 90 west is a on plus z, and 180 is minus a on x
//	anti-test of: TestPlaceAtTheEquatorAndPrimeMeridianIsTheEquatorialRadiusOnX
//	added: 2026-12-15
func TestPlaceAtNinetyEastIsOnMinusZ(test *testing.T) {
	earth := frame.Earth()
	for _, row := range []struct {
		longitude float64
		place     maths.Vec
	}{{math.Pi / 2, maths.V(0, 0, -grsEquatorial)},
		{-math.Pi / 2, maths.V(0, 0, grsEquatorial)},
		{math.Pi, maths.V(-grsEquatorial, 0, 0)}} {
		got := frame.Place(earth, frame.Geodetic{Longitude: row.longitude})
		nearVec(test, "place", got, row.place, lengthWithin)
	}
}

// TestPlaceAtAPoleIsThePolarRadiusUpTheYAxis
//
//	tests: Place
//	behaviour: the north pole is 6356752.3141 m up y, a kilometre higher is that much further, the south is minus
//	added: 2026-12-15
//
// The polar radius is a (1 - f) = 6378137 x (1 - 1/298.257222101) =
// 6356752.31414 metres, to the ten thousandth the system prints.
func TestPlaceAtAPoleIsThePolarRadiusUpTheYAxis(test *testing.T) {
	earth := frame.Earth()
	nearVec(test, "north", frame.Place(earth,
		frame.Geodetic{Latitude: math.Pi / 2, Longitude: 0.7}),
		maths.V(0, grsPolar, 0), lengthWithin)
	nearVec(test, "north, a kilometre up", frame.Place(earth,
		frame.Geodetic{Latitude: math.Pi / 2, Height: 1000}),
		maths.V(0, grsPolar+1000, 0), lengthWithin)
	nearVec(test, "south", frame.Place(earth,
		frame.Geodetic{Latitude: -math.Pi / 2}), maths.V(0, -grsPolar, 0),
		lengthWithin)
}

// TestPlaceAtAPoleOfASphereIsItsRadius
//
//	tests: Place
//	behaviour: for a sphere of radius 1000 the pole is 1000 up y, as the equator is 1000 out on x
//	anti-test of: TestPlaceAtAPoleIsThePolarRadiusUpTheYAxis
//	added: 2026-12-15
func TestPlaceAtAPoleOfASphereIsItsRadius(test *testing.T) {
	ball := madeUp("ball", 1000, 0, 0)
	nearVec(test, "pole", frame.Place(ball, frame.Geodetic{Latitude: math.Pi / 2}),
		maths.V(0, 1000, 0), lengthWithin)
	nearVec(test, "equator", frame.Place(ball, frame.Geodetic{}),
		maths.V(1000, 0, 0), lengthWithin)
}

// TestPlaceAtMidLatitudeWithAHeightAndADepthIsAlongTheNormal
//
//	tests: Place
//	behaviour: at 45 north, 60 east, 10 km up, 10 km down and on the surface are the worked points, 45 south too
//	added: 2026-12-15
//
// N at 45 degrees is a over the root of (1 - e squared sin squared) =
// 6388838.290174. On the surface p = N cos 45 = 4517590.878886 from the
// axis, y = N (1 - e squared) sin 45 = 4487348.408755, and with the
// longitude 60 east x = p cos 60 and z = -p sin 60. Ten kilometres up
// the normal adds 10000 cos 45 to p and 10000 sin 45 to y. The surface
// point is on the ellipse: (p/a) squared plus (y/b) squared is one.
func TestPlaceAtMidLatitudeWithAHeightAndADepthIsAlongTheNormal(
	test *testing.T) {
	earth := frame.Earth()
	nearVec(test, "surface", frame.Place(earth, deg(45, 60, 0)), midPlace,
		lengthWithin)
	nearVec(test, "up", frame.Place(earth, deg(45, 60, aHeight)), midAbove,
		lengthWithin)
	nearVec(test, "down", frame.Place(earth, deg(45, 60, -aDepth)), midBelow,
		lengthWithin)
	nearVec(test, "south west", frame.Place(earth, deg(-45, -120, 0)), southWest,
		lengthWithin)
	reach := math.Hypot(midPlace.X, midPlace.Z)
	nearNumber(test, "ellipse", math.Pow(reach/grsEquatorial, 2)+
		math.Pow(midPlace.Y/grsPolar, 2), 1, 1e-9)
}

// TestPlaceAtMidLatitudeIsNotOnTheSphereOfTheEquatorialRadius
//
//	tests: Place
//	behaviour: at 45 north the place's y over its distance from the axis is 0.993305619977, not one
//	anti-test of: TestPlaceAtMidLatitudeWithAHeightAndADepthIsAlongTheNormal
//	added: 2026-12-15
//
// On the surface y over p is (1 - e squared) tan(latitude), where e
// squared is 0.00669438002290079: 0.993305619977 at 45 degrees. A place
// at the geocentric latitude of 45 would have the ratio one.
func TestPlaceAtMidLatitudeIsNotOnTheSphereOfTheEquatorialRadius(
	test *testing.T) {
	got := frame.Place(frame.Earth(), deg(45, 60, 0))
	nearNumber(test, "ratio", got.Y/math.Hypot(got.X, got.Z), 0.993305619977,
		1e-11)
}

// TestPlaceFarOutIsAlongTheNormal
//
//	tests: Place
//	behaviour: at 30 north, 20 east and a hundred mean radii up, the place is the hand worked point
//	added: 2026-12-15
//
// N at 30 degrees is 6383480.917716; with the height 637100877.14 the
// distance from the axis is (N + h) cos 30 = 5.5669e8, and so on:
// x = 523666078.572, y = (N (1 - e squared) + h) sin 30 = 321720812.305,
// z = -190598865.295.
func TestPlaceFarOutIsAlongTheNormal(test *testing.T) {
	got := frame.Place(frame.Earth(), deg(30, 20, farHeight))
	nearVec(test, "far", got, farPlace, lengthWithin)
}

// TestPlaceFarUpAPoleIsFarUpTheYAxis
//
//	tests: Place
//	behaviour: a hundred mean radii above the north pole is the polar radius plus that up y
//	anti-test of: TestPlaceFarOutIsAlongTheNormal
//	added: 2026-12-15
func TestPlaceFarUpAPoleIsFarUpTheYAxis(test *testing.T) {
	got := frame.Place(frame.Earth(),
		frame.Geodetic{Latitude: math.Pi / 2, Height: farHeight})
	nearVec(test, "far pole", got, maths.V(0, grsPolar+farHeight, 0), lengthWithin)
}

// TestGeodesyAtTheEquatorAndTheMiddleOfTheBody
//
//	tests: Geodesy
//	behaviour: a on x is 0, 0, 0; 1000 m further is height 1000; minus z is 90 east; the middle is minus a
//	added: 2026-12-15
func TestGeodesyAtTheEquatorAndTheMiddleOfTheBody(test *testing.T) {
	earth := frame.Earth()
	a := frame.Equatorial(earth)
	nearPlace(test, "equator", frame.Geodesy(earth, maths.V(a, 0, 0)),
		frame.Geodetic{})
	nearPlace(test, "a kilometre up", frame.Geodesy(earth, maths.V(a+1000, 0, 0)),
		frame.Geodetic{Height: 1000})
	nearPlace(test, "ninety east", frame.Geodesy(earth, maths.V(0, 0, -a)),
		frame.Geodetic{Longitude: math.Pi / 2})
	nearPlace(test, "a half turn", frame.Geodesy(earth, maths.V(-a, 0, 0)),
		frame.Geodetic{Longitude: math.Pi})
	nearPlace(test, "the middle", frame.Geodesy(earth, maths.Vec{}),
		frame.Geodetic{Height: -a})
}

// TestGeodesySouthAndWestAreBelowNought
//
//	tests: Geodesy
//	behaviour: the surface place at 45 south, 120 west has a latitude and longitude below nought
//	anti-test of: TestGeodesyAtTheEquatorAndTheMiddleOfTheBody
//	added: 2026-12-15
func TestGeodesySouthAndWestAreBelowNought(test *testing.T) {
	nearPlace(test, "south west", frame.Geodesy(frame.Earth(), southWest),
		deg(-45, -120, 0))
}

// TestGeodesyAtAPoleIsAQuarterTurnWithLongitudeNought
//
//	tests: Geodesy
//	behaviour: on the y axis, the polar radius up is latitude pi over two, longitude nought, and below is a depth
//	added: 2026-12-15
//
// A place a kilometre above the north pole is 1000 metres of height,
// and one on the axis 1000000 metres from the middle is 1000000 - b =
// 5356752.3141 metres under it. The south pole is the same under minus
// a quarter turn.
func TestGeodesyAtAPoleIsAQuarterTurnWithLongitudeNought(test *testing.T) {
	earth := frame.Earth()
	nearPlace(test, "north", frame.Geodesy(earth, maths.V(0, grsPolar, 0)),
		frame.Geodetic{Latitude: math.Pi / 2})
	nearPlace(test, "a kilometre up", frame.Geodesy(earth,
		maths.V(0, grsPolar+1000, 0)),
		frame.Geodetic{Latitude: math.Pi / 2, Height: 1000})
	nearPlace(test, "south", frame.Geodesy(earth, maths.V(0, -grsPolar, 0)),
		frame.Geodetic{Latitude: -math.Pi / 2})
	nearPlace(test, "deep on the axis", frame.Geodesy(earth, maths.V(0, 1e6, 0)),
		frame.Geodetic{Latitude: math.Pi / 2, Height: 1e6 - grsPolar})
}

// TestGeodesyJustOffAPoleIsJustUnderAQuarterTurn
//
//	tests: Geodesy
//	behaviour: the surface place at 89.999 degrees north, 112 m from the axis, has that latitude, not pi over two
//	anti-test of: TestGeodesyAtAPoleIsAQuarterTurnWithLongitudeNought
//	added: 2026-12-15
func TestGeodesyJustOffAPoleIsJustUnderAQuarterTurn(test *testing.T) {
	nearPlace(test, "just off", frame.Geodesy(frame.Earth(), nearPole),
		deg(89.999, 0, 0))
}

// TestGeodesyAtMidLatitudeWithAHeightAndADepth
//
//	tests: Geodesy
//	behaviour: the hand worked points at 45 north, 60 east give back 45, 60 and heights of 0, 10 km and minus 10 km
//	added: 2026-12-15
func TestGeodesyAtMidLatitudeWithAHeightAndADepth(test *testing.T) {
	earth := frame.Earth()
	nearPlace(test, "surface", frame.Geodesy(earth, midPlace), deg(45, 60, 0))
	nearPlace(test, "up", frame.Geodesy(earth, midAbove), deg(45, 60, aHeight))
	nearPlace(test, "down", frame.Geodesy(earth, midBelow), deg(45, 60, -aDepth))
}

// TestGeodesyLatitudeIsGeodeticNotGeocentric
//
//	tests: Geodesy
//	behaviour: the surface place at 45 north is at latitude 45, not the 44.8076 its direction from the middle gives
//	anti-test of: TestGeodesyAtMidLatitudeWithAHeightAndADepth
//	added: 2026-12-15
func TestGeodesyLatitudeIsGeodeticNotGeocentric(test *testing.T) {
	got := frame.Geodesy(frame.Earth(), midPlace)
	geocentric := math.Atan2(midPlace.Y, math.Hypot(midPlace.X, midPlace.Z))
	if !(math.Abs(got.Latitude-geocentric) > 1e-3) {
		test.Errorf("latitude %v is the geocentric %v", got.Latitude, geocentric)
	}
}

// TestGeodesyFarOutHoldsItsAnglesAndHeight
//
//	tests: Geodesy
//	behaviour: the hand worked point a hundred mean radii up at 30 north, 20 east gives back 30, 20 and that height
//	added: 2026-12-15
func TestGeodesyFarOutHoldsItsAnglesAndHeight(test *testing.T) {
	nearPlace(test, "far", frame.Geodesy(frame.Earth(), farPlace),
		deg(30, 20, farHeight))
}

// TestGeodesyFarUpTheAxisIsAQuarterTurn
//
//	tests: Geodesy
//	behaviour: a hundred mean radii up the y axis is latitude pi over two and that height above the pole
//	anti-test of: TestGeodesyFarOutHoldsItsAnglesAndHeight
//	added: 2026-12-15
func TestGeodesyFarUpTheAxisIsAQuarterTurn(test *testing.T) {
	got := frame.Geodesy(frame.Earth(), maths.V(0, grsPolar+farHeight, 0))
	nearPlace(test, "far pole", got,
		frame.Geodetic{Latitude: math.Pi / 2, Height: farHeight})
}

// TestGeodesyIsTheInverseOfPlaceOnAGridOfPlaces
//
//	tests: Geodesy, Place
//	behaviour: for 13 latitudes, 8 longitudes and 8 heights, 3000 km down to 100 radii up, Geodesy of Place is it
//	added: 2026-12-15
//
// The latitudes run from the south pole to the north pole in steps of
// 15 degrees, the longitudes in steps of 45 from 135 west to 180, and
// the heights from 3000 kilometres below the surface to a hundred mean
// radii above it. At a pole the longitude is not asked of it. The
// greatest errors found are logged.
func TestGeodesyIsTheInverseOfPlaceOnAGridOfPlaces(test *testing.T) {
	earth := frame.Earth()
	var worstAngle, worstHeight float64
	heights := []float64{-aDeepDepth, -aDepth, 0, aHeight, 4e5, 3.6e7, 1e8,
		farHeight}
	for latitude := -90.0; latitude <= 90; latitude += 15 {
		for longitude := -135.0; longitude <= 180; longitude += 45 {
			for _, height := range heights {
				put := deg(latitude, longitude, height)
				got := frame.Geodesy(earth, frame.Place(earth, put))
				worstAngle = math.Max(worstAngle, math.Abs(got.Latitude-put.Latitude))
				worstHeight = math.Max(worstHeight, math.Abs(got.Height-put.Height))
				if math.Abs(latitude) < 90 {
					worstAngle = math.Max(worstAngle,
						aroundBy(got.Longitude, put.Longitude))
				}
			}
		}
	}
	test.Logf("greatest error: %g radians, %g metres", worstAngle, worstHeight)
	if !(worstAngle <= angleWithin) || !(worstHeight <= lengthWithin) {
		test.Errorf("errors %g radians and %g metres are too great", worstAngle,
			worstHeight)
	}
}

// TestPlaceOfGeodesyIsThePlaceOnAGridOfPlacesAnywhere
//
//	tests: Geodesy, Place
//	behaviour: for places everywhere, near the middle, on the axes and past 100 radii, Place of Geodesy is it
//	anti-test of: TestGeodesyIsTheInverseOfPlaceOnAGridOfPlaces
//	added: 2026-12-15
//
// Geodesy of Place is the place only where the place has one nearest
// point on the ground, which fails near the middle, within 43
// kilometres of it. The other way round holds everywhere: a place put
// into Geodesy and its answer into Place comes back to the place, to
// a millimetre.
func TestPlaceOfGeodesyIsThePlaceOnAGridOfPlacesAnywhere(test *testing.T) {
	earth := frame.Earth()
	var worst float64
	for _, place := range []maths.Vec{maths.V(1e6, 2e6, -3e6),
		maths.V(-5e6, 1e6, 4e6), maths.V(10, 20, 30), maths.V(30, 0, 0),
		maths.V(0, 20, 0), maths.V(0, 0, 0), maths.V(1e7, -2e7, 5e6),
		maths.V(6e8, 6e8, 6e8), maths.V(grsEquatorial, 0, 0),
		maths.V(0, -4e6, 0), maths.V(3e6, 0, 0), maths.V(0, 0, -7e6)} {
		back := frame.Place(earth, frame.Geodesy(earth, place))
		worst = math.Max(worst, back.Sub(place).Len())
	}
	test.Logf("greatest error: %g metres", worst)
	if !(worst <= lengthWithin) {
		test.Errorf("a place came back %g metres off", worst)
	}
}

// TestGeodesyOfAPlaceWithAPartThatIsNotFiniteIsNoNumbers
//
//	tests: Geodesy
//	behaviour: a place with a part of no number or infinity gives a latitude, longitude and height of no number
//	added: 2026-12-15
func TestGeodesyOfAPlaceWithAPartThatIsNotFiniteIsNoNumbers(test *testing.T) {
	for _, place := range []maths.Vec{maths.V(math.NaN(), 0, 0),
		maths.V(0, math.Inf(1), 0), maths.V(0, 0, math.Inf(-1))} {
		got := frame.Geodesy(frame.Earth(), place)
		if !math.IsNaN(got.Latitude) || !math.IsNaN(got.Longitude) ||
			!math.IsNaN(got.Height) {
			test.Errorf("%v gave %v", place, got)
		}
	}
}

// TestGeodesyOfAVeryFarButFinitePlaceIsAnswered
//
//	tests: Geodesy
//	behaviour: a place 1e15 metres out on x, far past a hundred radii, is on the equator at that height less a
//	anti-test of: TestGeodesyOfAPlaceWithAPartThatIsNotFiniteIsNoNumbers
//	added: 2026-12-15
func TestGeodesyOfAVeryFarButFinitePlaceIsAnswered(test *testing.T) {
	earth := frame.Earth()
	got := frame.Geodesy(earth, maths.V(1e15, 0, 0))
	nearNumber(test, "height", got.Height, 1e15-grsEquatorial, 1)
	nearNumber(test, "latitude", got.Latitude, 0, angleWithin)
}

// TestGreatCircleOfAQuarterOfTheGirthAlongTheEquatorAndAMeridian
//
//	tests: GreatCircle
//	behaviour: a quarter girth east along the equator, north to the pole and west along the equator, bearings right
//	added: 2026-12-15
//
// The girth is 2 pi x 6371008.7714 = 40030228.704373, so a quarter is
// 10007557.176093. East is a quarter turn clockwise from north, pi over
// two; west is three quarters, 3 pi over two, never below nought. The
// heights are left out: a height of 5000 and one of minus 500 do not
// change it.
func TestGreatCircleOfAQuarterOfTheGirthAlongTheEquatorAndAMeridian(
	test *testing.T) {
	earth := frame.Earth()
	from := frame.Geodetic{Height: 5000}
	for _, row := range []struct {
		to      frame.Geodetic
		bearing float64
	}{{frame.Geodetic{Longitude: math.Pi / 2, Height: -500}, math.Pi / 2},
		{frame.Geodetic{Latitude: math.Pi / 2}, 0},
		{frame.Geodetic{Longitude: -math.Pi / 2}, 3 * math.Pi / 2}} {
		length, bearing := frame.GreatCircle(earth, from, row.to)
		nearNumber(test, "length", length, quarterGirth, lengthWithin)
		nearBearing(test, "bearing", bearing, row.bearing)
		if bearing < 0 || bearing >= 2*math.Pi {
			test.Errorf("the bearing %v is not from nought up to a full turn",
				bearing)
		}
	}
}

// TestGreatCircleAlongAParallelIsShorterThanTheParallelAndHeadsPoleward
//
//	tests: GreatCircle
//	behaviour: from 60 north, 0 to 60 north, 90 east is 4604546.232 m on 49.1066 degrees, not along the parallel
//	anti-test of: TestGreatCircleOfAQuarterOfTheGirthAlongTheEquatorAndAMeridian
//	added: 2026-12-15
//
// The haversine of the arc is cos 60 cos 60 sin squared of 45 degrees =
// 0.125, so the arc is 2 asin(root 0.125) = 0.722734247813 radians,
// 4604546.232210 metres, against the parallel's 90 degrees x cos 60 =
// 5003778.588 metres. The bearing is atan2 of cos 60 sin 90 = 0.5
// and cos 60 sin 60 - sin 60 cos 60 cos 90 = 0.4330127: 0.857071947850
// radians, 49.1066 degrees.
func TestGreatCircleAlongAParallelIsShorterThanTheParallelAndHeadsPoleward(
	test *testing.T) {
	length, bearing := frame.GreatCircle(frame.Earth(), deg(60, 0, 0),
		deg(60, 90, 0))
	nearNumber(test, "length", length, 4604546.232210, lengthWithin)
	nearBearing(test, "bearing", bearing, 0.857071947850)
}

// TestGreatCircleOfLondonToNewYorkIsWorkedByTheHaversine
//
//	tests: GreatCircle
//	behaviour: London to New York is 5570229.85 m, as the haversine has it, on an initial bearing of 288.33 degrees
//	added: 2026-12-15
//
// London is 51.5074 north, 0.1278 west; New York 40.7128 north, 74.0060
// west. The haversine is sin squared of half the latitude gap (5.3973
// degrees) plus cos cos sin squared of half the longitude gap (36.9391
// degrees) = 0.179236433527, the arc 2 asin(root of it) = 0.874308927914
// radians and the length 5570229.848651 metres, to the millimetre; the
// figure usually quoted is 5570 kilometres. The bearing, atan2 of
// cos(40.7128) sin(-73.8782) over cos(51.5074) sin(40.7128) -
// sin(51.5074) cos(40.7128) cos(-73.8782), is 5.032302624101 radians,
// 288.3297 degrees.
func TestGreatCircleOfLondonToNewYorkIsWorkedByTheHaversine(test *testing.T) {
	length, bearing := frame.GreatCircle(frame.Earth(), deg(51.5074, -0.1278, 0),
		deg(40.7128, -74.0060, 0))
	nearNumber(test, "length", length, 5570229.848651, lengthWithin)
	nearBearing(test, "bearing", bearing, 5.032302624101)
}

// TestGreatCircleOfTokyoToLosAngelesCrossesTheDateLineTheShortWay
//
//	tests: GreatCircle
//	behaviour: Tokyo to Los Angeles is 8819405.34 m on a bearing of 55.53 degrees: the 102 degree way, not the 258
//	anti-test of: TestGreatCircleOfLondonToNewYorkIsWorkedByTheHaversine
//	added: 2026-12-15
//
// Tokyo is 35.6762 north, 139.6503 east; Los Angeles 34.0522 north,
// 118.2437 west. The longitude gap is -257.894 degrees, which is 102.106
// the short way east. The haversine is 0.407292819538, the arc
// 1.384302808678 radians, the length 8819405.336364 metres and the
// bearing 0.969136139058 radians, 55.5274 degrees.
func TestGreatCircleOfTokyoToLosAngelesCrossesTheDateLineTheShortWay(
	test *testing.T) {
	length, bearing := frame.GreatCircle(frame.Earth(), deg(35.6762, 139.6503, 0),
		deg(34.0522, -118.2437, 0))
	nearNumber(test, "length", length, 8819405.336364, lengthWithin)
	nearBearing(test, "bearing", bearing, 0.969136139058)
}

// TestGreatCircleOfThePlaceToItselfIsNoLengthOnBearingNought
//
//	tests: GreatCircle
//	behaviour: the same place, and that place a whole turn of longitude away, are nought apart on bearing nought
//	added: 2026-12-15
func TestGreatCircleOfThePlaceToItselfIsNoLengthOnBearingNought(
	test *testing.T) {
	earth := frame.Earth()
	for _, to := range []frame.Geodetic{deg(45, 10, 0), deg(45, 370, 0)} {
		length, bearing := frame.GreatCircle(earth, deg(45, 10, 0), to)
		if length != 0 || bearing != 0 {
			test.Errorf("to %v: %v on %v, want nought on nought", to, length, bearing)
		}
	}
}

// TestGreatCircleOfAPlaceTenMicroRadiansNorthIsThatFarDueNorth
//
//	tests: GreatCircle
//	behaviour: a place 1e-5 radians of latitude north is 63.7100877 m away on bearing nought
//	anti-test of: TestGreatCircleOfThePlaceToItselfIsNoLengthOnBearingNought
//	added: 2026-12-15
//
// 1e-5 radians of a sphere of 6371008.7714 metres is 63.710087714
// metres, due north.
func TestGreatCircleOfAPlaceTenMicroRadiansNorthIsThatFarDueNorth(
	test *testing.T) {
	from := deg(45, 10, 0)
	to := from
	to.Latitude += 1e-5
	length, bearing := frame.GreatCircle(frame.Earth(), from, to)
	nearNumber(test, "length", length, 63.710087714, lengthWithin)
	nearBearing(test, "bearing", bearing, 0)
}

// TestGreatCircleToTheAntipodeIsHalfTheGirthDueNorth
//
//	tests: GreatCircle
//	behaviour: from 30 north, 20 east to 30 south, 160 west is half the girth on bearing nought
//	added: 2026-12-15
func TestGreatCircleToTheAntipodeIsHalfTheGirthDueNorth(test *testing.T) {
	length, bearing := frame.GreatCircle(frame.Earth(), deg(30, 20, 0),
		deg(-30, -160, 0))
	nearNumber(test, "length", length, halfGirth, lengthWithin)
	nearBearing(test, "bearing", bearing, 0)
}

// TestGreatCircleOneDegreeFromTheAntipodeIsShortOfHalfTheGirthOnItsOwnBearing
//
//	tests: GreatCircle
//	behaviour: from 30 north, 20 east to 30 south, 159 west is 19918816.89 m on a bearing of 269.75 degrees
//	anti-test of: TestGreatCircleToTheAntipodeIsHalfTheGirthDueNorth
//	added: 2026-12-15
//
// The haversine gives the arc 3.126477706850 radians, 19918816.893930
// metres, 96297 metres short of the half girth, and the bearing
// 4.708025574182 radians, 269.75 degrees: nearly west.
func TestGreatCircleOneDegreeFromTheAntipodeIsShortOfHalfTheGirthOnItsOwnBearing(
	test *testing.T) {
	length, bearing := frame.GreatCircle(frame.Earth(), deg(30, 20, 0),
		deg(-30, -159, 0))
	nearNumber(test, "length", length, 19918816.893930, lengthWithin)
	nearBearing(test, "bearing", bearing, 4.708025574182)
}

// TestGreatCircleFromAPoleIsDueSouthOrDueNorthAlongTheAimedMeridian
//
//	tests: GreatCircle
//	behaviour: from the north pole the bearing is south, pi, from the south pole north, whatever longitude it has
//	added: 2026-12-15
//
// From the north pole to the equator is a quarter girth, to 45 north
// is 45 degrees of arc, 5003778.588047 metres, and to the south pole
// the half girth, the way still being south.
func TestGreatCircleFromAPoleIsDueSouthOrDueNorthAlongTheAimedMeridian(
	test *testing.T) {
	earth := frame.Earth()
	for _, row := range []struct {
		from, to frame.Geodetic
		length   float64
		bearing  float64
	}{
		{deg(90, 17, 0), deg(0, 50, 0), quarterGirth, math.Pi},
		{deg(90, 99, 0), deg(0, 50, 0), quarterGirth, math.Pi},
		{deg(90, 17, 0), deg(45, 50, 0), 5003778.588047, math.Pi},
		{deg(90, 17, 0), deg(-90, 3, 0), halfGirth, math.Pi},
		{deg(-90, 17, 0), deg(0, 50, 0), quarterGirth, 0},
	} {
		length, bearing := frame.GreatCircle(earth, row.from, row.to)
		nearNumber(test, "length", length, row.length, lengthWithin)
		nearBearing(test, "bearing", bearing, row.bearing)
	}
}

// TestGreatCircleFromNearAPoleHeadsByTheLongitudeGap
//
//	tests: GreatCircle
//	behaviour: from 89 north, 0 east to the equator at 90 east is a quarter girth due east, not south
//	anti-test of: TestGreatCircleFromAPoleIsDueSouthOrDueNorthAlongTheAimedMeridian
//	added: 2026-12-15
//
// atan2 of cos 0 sin 90 = 1 and cos 89 sin 0 - sin 89 cos 0 cos 90 = 0
// is a quarter turn, east; and the haversine arc is a quarter turn.
func TestGreatCircleFromNearAPoleHeadsByTheLongitudeGap(test *testing.T) {
	length, bearing := frame.GreatCircle(frame.Earth(), deg(89, 0, 0),
		deg(0, 90, 0))
	nearNumber(test, "length", length, quarterGirth, lengthWithin)
	nearBearing(test, "bearing", bearing, math.Pi/2)
}

// TestAlongIsGreatCirclesInverse
//
//	tests: Along, GreatCircle
//	behaviour: setting out on the hand worked length and bearing arrives at the far city, at the starting height
//	added: 2026-12-15
//
// The lengths and bearings are those of the great circle tests, worked
// by hand with the haversine, and the heights 123 and -50 metres are
// kept.
func TestAlongIsGreatCirclesInverse(test *testing.T) {
	earth := frame.Earth()
	for _, row := range []struct {
		from, to frame.Geodetic
		length   float64
		bearing  float64
	}{
		{deg(51.5074, -0.1278, 123), deg(40.7128, -74.0060, 123), 5570229.848651,
			5.032302624101},
		{deg(35.6762, 139.6503, -50), deg(34.0522, -118.2437, -50), 8819405.336364,
			0.969136139058},
		{deg(0, 0, 0), deg(0, 90, 0), quarterGirth, math.Pi / 2},
	} {
		got, _ := frame.Along(earth, row.from, row.bearing, row.length)
		nearPlace(test, "arrival", got, row.to)
	}
}

// TestAlongALengthShortArrivesThatMuchShort
//
//	tests: Along
//	behaviour: setting out for London to New York a kilometre short ends a kilometre from New York by the haversine
//	anti-test of: TestAlongIsGreatCirclesInverse
//	added: 2026-12-15
func TestAlongALengthShortArrivesThatMuchShort(test *testing.T) {
	to := deg(40.7128, -74.0060, 0)
	got, _ := frame.Along(frame.Earth(), deg(51.5074, -0.1278, 0),
		5.032302624101, 5570229.848651-1000)
	nearNumber(test, "distance left", haversine(grsMeanRadius, got, to), 1000,
		lengthWithin)
}

// TestAlongWithALengthBelowNoughtGoesBackwards
//
//	tests: Along
//	behaviour: minus a quarter girth east along the equator arrives at 90 west, as a quarter girth west does
//	added: 2026-12-15
func TestAlongWithALengthBelowNoughtGoesBackwards(test *testing.T) {
	earth := frame.Earth()
	back, _ := frame.Along(earth, deg(0, 0, 0), math.Pi/2, -quarterGirth)
	west, _ := frame.Along(earth, deg(0, 0, 0), 3*math.Pi/2, quarterGirth)
	nearPlace(test, "backwards", back, deg(0, -90, 0))
	nearPlace(test, "west", west, deg(0, -90, 0))
}

// TestAlongWithALengthAboveNoughtGoesForwards
//
//	tests: Along
//	behaviour: a quarter girth east along the equator arrives at 90 east
//	anti-test of: TestAlongWithALengthBelowNoughtGoesBackwards
//	added: 2026-12-15
func TestAlongWithALengthAboveNoughtGoesForwards(test *testing.T) {
	got, _ := frame.Along(frame.Earth(), deg(0, 0, 0), math.Pi/2, quarterGirth)
	nearPlace(test, "forwards", got, deg(0, 90, 0))
}

// TestAlongAcrossTheDateLineBringsTheLongitudeBack
//
//	tests: Along
//	behaviour: 20 degrees east along the equator from 170 east arrives at 170 west, and back west the other way
//	added: 2026-12-15
//
// Twenty degrees of arc is 6371008.7714 x 20 x pi / 180 = 2223901.594687
// metres; 170 + 20 = 190 east is 170 west.
func TestAlongAcrossTheDateLineBringsTheLongitudeBack(test *testing.T) {
	earth := frame.Earth()
	length := 2223901.594687
	east, _ := frame.Along(earth, deg(0, 170, 0), math.Pi/2, length)
	west, _ := frame.Along(earth, deg(0, -170, 0), 3*math.Pi/2, length)
	nearPlace(test, "east", east, deg(0, -170, 0))
	nearPlace(test, "west", west, deg(0, 170, 0))
}

// TestAlongShortOfTheDateLineKeepsTheLongitude
//
//	tests: Along
//	behaviour: 20 degrees east along the equator from 150 east arrives at 170 east, with no turn
//	anti-test of: TestAlongAcrossTheDateLineBringsTheLongitudeBack
//	added: 2026-12-15
func TestAlongShortOfTheDateLineKeepsTheLongitude(test *testing.T) {
	got, _ := frame.Along(frame.Earth(), deg(0, 150, 0), math.Pi/2, 2223901.594687)
	nearPlace(test, "short", got, deg(0, 170, 0))
}

// TestAlongHoldsTheBearingOnTheEquatorAndAMeridian
//
//	tests: Along
//	behaviour: along the equator the heading stays east and along a meridian it stays north, at arrival
//	added: 2026-12-15
//
// The equator and the meridians are great circles that cross every
// meridian, or the equator, at right angles, so a bearing of east on
// the one and north on the other is kept to the end. From 10 north to
// 30 north is 20 degrees, 2223901.594687 metres.
func TestAlongHoldsTheBearingOnTheEquatorAndAMeridian(test *testing.T) {
	earth := frame.Earth()
	_, onEquator := frame.Along(earth, deg(0, 0, 0), math.Pi/2, quarterGirth)
	_, onMeridian := frame.Along(earth, deg(10, 30, 0), 0, 2223901.594687)
	nearBearing(test, "equator", onEquator, math.Pi/2)
	nearBearing(test, "meridian", onMeridian, 0)
}

// TestAlongTurnsTheHeadingOnAnObliqueGreatCircle
//
//	tests: Along
//	behaviour: the heading at New York of London's great circle is 231.21 degrees, not the 288.33 it set out on
//	anti-test of: TestAlongHoldsTheBearingOnTheEquatorAndAMeridian
//	added: 2026-12-15
//
// The bearing from New York back to London is 51.2126 degrees, so the
// heading arriving is that turned half a turn: 4.035421435734 radians,
// 231.2126 degrees. For Tokyo to Los Angeles it is 2.200374547592
// radians, 126.0722 degrees, against 55.5274 setting out.
func TestAlongTurnsTheHeadingOnAnObliqueGreatCircle(test *testing.T) {
	earth := frame.Earth()
	_, london := frame.Along(earth, deg(51.5074, -0.1278, 0), 5.032302624101,
		5570229.848651)
	_, tokyo := frame.Along(earth, deg(35.6762, 139.6503, 0), 0.969136139058,
		8819405.336364)
	nearBearing(test, "london to new york", london, 4.035421435734)
	nearBearing(test, "tokyo to los angeles", tokyo, 2.200374547592)
}

// TestAlongFromAPoleFollowsTheMeridianOfItsLongitude
//
//	tests: Along
//	behaviour: from a pole on longitude 17 a quarter girth along its meridian arrives on the equator at 17 east
//	added: 2026-12-15
func TestAlongFromAPoleFollowsTheMeridianOfItsLongitude(test *testing.T) {
	earth := frame.Earth()
	south, _ := frame.Along(earth, deg(90, 17, 0), math.Pi, quarterGirth)
	north, _ := frame.Along(earth, deg(-90, 17, 0), 0, quarterGirth)
	nearPlace(test, "from the north pole", south, deg(0, 17, 0))
	nearPlace(test, "from the south pole", north, deg(0, 17, 0))
}

// TestAlongFromAPoleDueEastFollowsTheMeridianAQuarterTurnOn
//
//	tests: Along
//	behaviour: from the north pole on longitude nought due east a quarter girth arrives on the equator at 90 east
//	anti-test of: TestAlongFromAPoleFollowsTheMeridianOfItsLongitude
//	added: 2026-12-15
func TestAlongFromAPoleDueEastFollowsTheMeridianAQuarterTurnOn(test *testing.T) {
	got, _ := frame.Along(frame.Earth(), deg(90, 0, 0), math.Pi/2, quarterGirth)
	nearPlace(test, "east from the pole", got, deg(0, 90, 0))
}

// TestRhumbAlongAParallelIsDueEastOrWestAndTheLongitudeGapTimesTheCosine
//
//	tests: Rhumb
//	behaviour: from 60 north 10 east to 60 north 70 east is 3335852.39 m due east, and back is the same due west
//	added: 2026-12-15
//
// The length is the longitude gap, pi/3, times the radius times cos 60:
// 6371008.7714 x 1.047197551 x 0.5 = 3335852.392031 metres.
func TestRhumbAlongAParallelIsDueEastOrWestAndTheLongitudeGapTimesTheCosine(
	test *testing.T) {
	earth := frame.Earth()
	length, bearing := frame.Rhumb(earth, deg(60, 10, 0), deg(60, 70, 0))
	nearNumber(test, "east length", length, 3335852.392031, lengthWithin)
	nearBearing(test, "east", bearing, math.Pi/2)
	length, bearing = frame.Rhumb(earth, deg(60, 70, 0), deg(60, 10, 0))
	nearNumber(test, "west length", length, 3335852.392031, lengthWithin)
	nearBearing(test, "west", bearing, 3*math.Pi/2)
}

// TestRhumbAlongAParallelIsLongerThanTheGreatCircle
//
//	tests: Rhumb
//	behaviour: the same 60 degree parallel's rhumb is over 100 km longer than its great circle, 3219656.24 m
//	anti-test of: TestRhumbAlongAParallelIsDueEastOrWestAndTheLongitudeGapTimesTheCosine
//	added: 2026-12-15
//
// The great circle by the haversine is 3219656.243740 metres.
func TestRhumbAlongAParallelIsLongerThanTheGreatCircle(test *testing.T) {
	length, _ := frame.Rhumb(frame.Earth(), deg(60, 10, 0), deg(60, 70, 0))
	if !(length-3219656.243740 > 1e5) {
		test.Errorf("the rhumb %v is not over 100 km longer", length)
	}
}

// TestRhumbAlongAMeridianIsDueNorthOrSouthAndTheLatitudeGap
//
//	tests: Rhumb
//	behaviour: from 10 north to 50 north on one meridian is 4447803.19 m due north, and back due south
//	added: 2026-12-15
//
// Forty degrees of arc: 6371008.7714 x 40 x pi / 180 = 4447803.189375.
func TestRhumbAlongAMeridianIsDueNorthOrSouthAndTheLatitudeGap(
	test *testing.T) {
	earth := frame.Earth()
	length, bearing := frame.Rhumb(earth, deg(10, 30, 0), deg(50, 30, 0))
	nearNumber(test, "north length", length, 4447803.189375, lengthWithin)
	nearBearing(test, "north", bearing, 0)
	length, bearing = frame.Rhumb(earth, deg(50, 30, 0), deg(10, 30, 0))
	nearNumber(test, "south length", length, 4447803.189375, lengthWithin)
	nearBearing(test, "south", bearing, math.Pi)
}

// TestRhumbOneDegreeOffTheMeridianIsNotDueNorth
//
//	tests: Rhumb
//	behaviour: from 10 north, 30 east to 50 north, 31 east is 4448774.11 m on a bearing of 1.197 degrees
//	anti-test of: TestRhumbAlongAMeridianIsDueNorthOrSouthAndTheLatitudeGap
//	added: 2026-12-15
//
// The isometric latitude gap is ln tan(70 degrees) - ln tan(50 degrees)
// = 0.835257359031. The bearing is atan2 of the longitude gap, 1 degree
// or 0.017453292520, and that: 0.020892665935 radians. The scale q is
// the latitude gap, 0.698131700798, over it, 0.835828254908, and the
// length is the radius times the root of the latitude gap squared plus
// (q times the longitude gap) squared: 4448774.106768.
func TestRhumbOneDegreeOffTheMeridianIsNotDueNorth(test *testing.T) {
	length, bearing := frame.Rhumb(frame.Earth(), deg(10, 30, 0), deg(50, 31, 0))
	nearNumber(test, "length", length, 4448774.106768, lengthWithin)
	nearBearing(test, "bearing", bearing, 0.020892665935)
}

// TestRhumbAcrossTheDateLineTakesTheShorterWayInLongitude
//
//	tests: Rhumb
//	behaviour: from 40 north 170 east to 170 west is 1703607.46 m east, back is west; half a turn exactly goes east
//	added: 2026-12-15
//
// Twenty degrees of longitude at 40 north: 6371008.7714 x 0.3490658504
// x cos 40 = 1703607.458654 metres. From 0 to a half turn exactly the
// two ways are equal and the way east is taken: a half girth, due east,
// and the same from a half turn back to 0.
func TestRhumbAcrossTheDateLineTakesTheShorterWayInLongitude(test *testing.T) {
	earth := frame.Earth()
	length, bearing := frame.Rhumb(earth, deg(40, 170, 0), deg(40, -170, 0))
	nearNumber(test, "east length", length, 1703607.458654, lengthWithin)
	nearBearing(test, "east", bearing, math.Pi/2)
	length, bearing = frame.Rhumb(earth, deg(40, -170, 0), deg(40, 170, 0))
	nearNumber(test, "west length", length, 1703607.458654, lengthWithin)
	nearBearing(test, "west", bearing, 3*math.Pi/2)
	length, bearing = frame.Rhumb(earth, frame.Geodetic{},
		frame.Geodetic{Longitude: math.Pi})
	nearNumber(test, "half turn length", length, halfGirth, lengthWithin)
	nearBearing(test, "half turn", bearing, math.Pi/2)
	length, bearing = frame.Rhumb(earth, frame.Geodetic{Longitude: math.Pi},
		frame.Geodetic{})
	nearNumber(test, "half turn the other way length", length, halfGirth,
		lengthWithin)
	nearBearing(test, "half turn the other way", bearing, math.Pi/2)
}

// TestRhumbJustPastAHalfTurnOfLongitudeGoesTheOtherWay
//
//	tests: Rhumb
//	behaviour: at 40 north from 0 to 181 east is 179 degrees west, 15247286.75 m, and to 179 east the same due east
//	anti-test of: TestRhumbAcrossTheDateLineTakesTheShorterWayInLongitude
//	added: 2026-12-15
//
// 179 degrees at 40 north: 6371008.7714 x 3.12413936 x cos 40 =
// 15247286.754951 metres.
func TestRhumbJustPastAHalfTurnOfLongitudeGoesTheOtherWay(test *testing.T) {
	earth := frame.Earth()
	length, bearing := frame.Rhumb(earth, deg(40, 0, 0), deg(40, 181, 0))
	nearNumber(test, "west length", length, 15247286.754951, lengthWithin)
	nearBearing(test, "west", bearing, 3*math.Pi/2)
	length, bearing = frame.Rhumb(earth, deg(40, 0, 0), deg(40, 179, 0))
	nearNumber(test, "east length", length, 15247286.754951, lengthWithin)
	nearBearing(test, "east", bearing, math.Pi/2)
}

// TestRhumbToOrFromAPoleIsDueNorthOrSouthTheLatitudeGapLong
//
//	tests: Rhumb
//	behaviour: to or from a pole is due north or south, the latitude gap long; pole to pole is a half girth
//	added: 2026-12-15
//
// Sixty degrees of arc is 6371008.7714 x 60 x pi / 180 = 6671704.784062
// metres.
func TestRhumbToOrFromAPoleIsDueNorthOrSouthTheLatitudeGapLong(test *testing.T) {
	earth := frame.Earth()
	for _, row := range []struct {
		from, to frame.Geodetic
		length   float64
		bearing  float64
	}{
		{deg(30, 10, 0), deg(90, 50, 0), 6671704.784062, 0},
		{deg(90, 17, 0), deg(0, 20, 0), quarterGirth, math.Pi},
		{deg(-90, 17, 0), deg(0, 20, 0), quarterGirth, 0},
		{deg(90, 17, 0), deg(-90, 17, 0), halfGirth, math.Pi},
		{deg(-90, 17, 0), deg(90, 17, 0), halfGirth, 0},
		{deg(90, 17, 0), deg(90, 80, 0), 0, 0},
	} {
		length, bearing := frame.Rhumb(earth, row.from, row.to)
		nearNumber(test, "length", length, row.length, lengthWithin)
		nearBearing(test, "bearing", bearing, row.bearing)
	}
}

// TestRhumbToAPlaceJustShortOfAPoleIsNotDueNorth
//
//	tests: Rhumb
//	behaviour: from 30 north 10 east to 89.99 north 50 east is 6691564.57 m on 4.54 degrees, not due north
//	anti-test of: TestRhumbToOrFromAPoleIsDueNorthOrSouthTheLatitudeGapLong
//	added: 2026-12-15
//
// atan2 of the 40 degree longitude gap and the isometric latitude gap
// gives 0.079192089336 radians; the rhumb spirals toward the pole and is
// longer than the way straight to it, 6691564.565230 metres.
func TestRhumbToAPlaceJustShortOfAPoleIsNotDueNorth(test *testing.T) {
	length, bearing := frame.Rhumb(frame.Earth(), deg(30, 10, 0),
		deg(89.99, 50, 0))
	nearNumber(test, "length", length, 6691564.565230, lengthWithin)
	nearBearing(test, "bearing", bearing, 0.079192089336)
}

// TestRhumbOfASlantedWayIsWorkedByTheMercatorSums
//
//	tests: Rhumb
//	behaviour: from 35 north, 0 to 50 north, 20 east is 2330043.68 m on 44.288 degrees, by isometric latitudes
//	added: 2026-12-15
//
// The isometric latitudes are ln tan(45 + latitude / 2): the gap is
// 0.357846608963. The scale q is the latitude gap, 0.261799387799, over
// it, 0.731596670869. The bearing is atan2 of the longitude gap,
// 0.349065850399, and the isometric gap: 0.772977520784 radians. The
// length is the radius times the root of the latitude gap squared plus
// (q times the longitude gap) squared: 2330043.680097 metres.
func TestRhumbOfASlantedWayIsWorkedByTheMercatorSums(test *testing.T) {
	length, bearing := frame.Rhumb(frame.Earth(), deg(35, 0, 0), deg(50, 20, 0))
	nearNumber(test, "length", length, 2330043.680097, lengthWithin)
	nearBearing(test, "bearing", bearing, 0.772977520784)
}

// TestRhumbKeepsItsBearingAlongTheWay
//
//	tests: Rhumb, AlongRhumb
//	behaviour: from half way along that rhumb the rhumb on to the end has the same bearing and half the length
//	anti-test of: TestRhumbOfASlantedWayIsWorkedByTheMercatorSums
//	added: 2026-12-15
func TestRhumbKeepsItsBearingAlongTheWay(test *testing.T) {
	earth := frame.Earth()
	middle := frame.AlongRhumb(earth, deg(35, 0, 0), 0.772977520784,
		2330043.680097/2)
	length, bearing := frame.Rhumb(earth, middle, deg(50, 20, 0))
	nearNumber(test, "length", length, 2330043.680097/2, lengthWithin)
	nearBearing(test, "bearing", bearing, 0.772977520784)
}

// TestAlongRhumbAlongAParallelStaysOnTheParallel
//
//	tests: AlongRhumb
//	behaviour: due east 3335852.39 m from 60 north, 10 east, at 5000 m, arrives at 60 north, 70 east at 5000 m
//	added: 2026-12-15
func TestAlongRhumbAlongAParallelStaysOnTheParallel(test *testing.T) {
	got := frame.AlongRhumb(frame.Earth(), deg(60, 10, 5000), math.Pi/2,
		3335852.392031)
	nearPlace(test, "parallel", got, deg(60, 70, 5000))
}

// TestAlongRhumbIsNotTheGreatCircleThatSetsOutEast
//
//	tests: AlongRhumb, Along
//	behaviour: the great circle setting out east the same length is at latitude 48.59 degrees, not 60
//	anti-test of: TestAlongRhumbAlongAParallelStaysOnTheParallel
//	added: 2026-12-15
//
// The length is 30 degrees of arc at 60 north. Setting out east on a
// great circle, sin(latitude) = sin 60 cos 30 = 0.75, the latitude is
// asin 0.75 = 0.848062078981 radians, 48.59 degrees.
func TestAlongRhumbIsNotTheGreatCircleThatSetsOutEast(test *testing.T) {
	got, _ := frame.Along(frame.Earth(), deg(60, 10, 0), math.Pi/2, 3335852.392031)
	nearNumber(test, "latitude", got.Latitude, 0.848062078981, angleWithin)
}

// TestAlongRhumbAlongAMeridianChangesOnlyTheLatitude
//
//	tests: AlongRhumb
//	behaviour: due north 4447803.19 m from 10 north, 20 east arrives at 50 north, 20 east, and due south back
//	added: 2026-12-15
func TestAlongRhumbAlongAMeridianChangesOnlyTheLatitude(test *testing.T) {
	earth := frame.Earth()
	nearPlace(test, "north", frame.AlongRhumb(earth, deg(10, 20, 0), 0,
		4447803.189375), deg(50, 20, 0))
	nearPlace(test, "south", frame.AlongRhumb(earth, deg(50, 20, 0), math.Pi,
		4447803.189375), deg(10, 20, 0))
}

// TestAlongRhumbOnASlantedBearingMovesTheLongitudeToo
//
//	tests: AlongRhumb
//	behaviour: a thousand kilometres from 10 north, 20 east on 45 degrees arrives at 16.359 north, 26.535 east
//	anti-test of: TestAlongRhumbAlongAMeridianChangesOnlyTheLatitude
//	added: 2026-12-15
//
// The arc is 1e6 / 6371008.7714 = 0.156960 radians; the latitude gains
// that times cos 45, to 0.285521122918 radians, and the longitude
// gains the arc times sin 45 over the scale q = latitude gap over the
// isometric gap: to 0.463121519942 radians.
func TestAlongRhumbOnASlantedBearingMovesTheLongitudeToo(test *testing.T) {
	got := frame.AlongRhumb(frame.Earth(), deg(10, 20, 0), math.Pi/4, 1e6)
	nearPlace(test, "slanted", got,
		frame.Geodetic{Latitude: 0.285521122918, Longitude: 0.463121519942})
}

// TestAlongRhumbAcrossTheDateLineBringsTheLongitudeBack
//
//	tests: AlongRhumb
//	behaviour: due east 1703607.46 m along 40 north from 170 east arrives at 170 west, and back west the other way
//	added: 2026-12-15
func TestAlongRhumbAcrossTheDateLineBringsTheLongitudeBack(test *testing.T) {
	earth := frame.Earth()
	nearPlace(test, "east", frame.AlongRhumb(earth, deg(40, 170, 0), math.Pi/2,
		1703607.458654), deg(40, -170, 0))
	nearPlace(test, "west", frame.AlongRhumb(earth, deg(40, -170, 0),
		3*math.Pi/2, 1703607.458654), deg(40, 170, 0))
}

// TestAlongRhumbShortOfTheDateLineKeepsTheLongitude
//
//	tests: AlongRhumb
//	behaviour: due east 425901.86 m, five degrees of longitude, along 40 north from 170 east arrives at 175 east
//	anti-test of: TestAlongRhumbAcrossTheDateLineBringsTheLongitudeBack
//	added: 2026-12-15
func TestAlongRhumbShortOfTheDateLineKeepsTheLongitude(test *testing.T) {
	got := frame.AlongRhumb(frame.Earth(), deg(40, 170, 0), math.Pi/2,
		425901.864663)
	nearPlace(test, "short", got, deg(40, 175, 0))
}

// TestAlongRhumbThatWouldPassAPoleStopsAtIt
//
//	tests: AlongRhumb
//	behaviour: past a pole it stops at the pole on the longitude it had, north or south, due or on a slant
//	added: 2026-12-15
//
// From 80 north the pole is 10 degrees, 1111950.797 metres, away. Due
// north for 2000000 metres, or on 45 degrees where the latitude gained
// is 2000000 x cos 45 / 6371008.7714 = 0.222 radians, 12.7 degrees,
// both pass it; the height, 750 metres, is kept.
func TestAlongRhumbThatWouldPassAPoleStopsAtIt(test *testing.T) {
	earth := frame.Earth()
	north := frame.Geodetic{Latitude: math.Pi / 2, Longitude: 30 * maths.Degree,
		Height: 750}
	nearPlace(test, "due north", frame.AlongRhumb(earth, deg(80, 30, 750), 0,
		2e6), north)
	nearPlace(test, "slanted", frame.AlongRhumb(earth, deg(80, 30, 750),
		math.Pi/4, 2e6), north)
	south := frame.Geodetic{Latitude: -math.Pi / 2, Longitude: 30 * maths.Degree,
		Height: 750}
	nearPlace(test, "south", frame.AlongRhumb(earth, deg(-80, 30, 750), math.Pi,
		2e6), south)
}

// TestAlongRhumbThatJustFallsShortOfAPoleDoesNotReachIt
//
//	tests: AlongRhumb
//	behaviour: due north 1100 km from 80 north arrives at 89.8925 north, 11.95 km short of the pole
//	anti-test of: TestAlongRhumbThatWouldPassAPoleStopsAtIt
//	added: 2026-12-15
//
// The pole is 1111950.797 metres on. 1100000 metres is 0.172660 radians,
// 9.8925 degrees: latitude 1.568920517520 radians.
func TestAlongRhumbThatJustFallsShortOfAPoleDoesNotReachIt(test *testing.T) {
	got := frame.AlongRhumb(frame.Earth(), deg(80, 30, 0), 0, 1100000)
	nearPlace(test, "short", got,
		frame.Geodetic{Latitude: 1.568920517520, Longitude: 30 * maths.Degree})
}

// TestAlongRhumbFromAPoleLeavesAlongTheMeridianOfItsLongitude
//
//	tests: AlongRhumb
//	behaviour: due south 1000 km from the north pole on longitude 17 arrives at latitude 1.4138, longitude 17
//	added: 2026-12-15
//
// The latitude is pi over two less 1e6 / 6371008.7714, 1.413835312318.
func TestAlongRhumbFromAPoleLeavesAlongTheMeridianOfItsLongitude(
	test *testing.T) {
	got := frame.AlongRhumb(frame.Earth(), deg(90, 17, 0), math.Pi, 1e6)
	nearPlace(test, "from the pole", got,
		frame.Geodetic{Latitude: 1.413835312318, Longitude: 17 * maths.Degree})
}

// TestAlongRhumbFromJustShortOfAPoleOnASlantedBearingMovesTheLongitude
//
//	tests: AlongRhumb
//	behaviour: from 89 north, 17 east on 135 degrees for 100 km arrives at 88.364 north, 45.20 east
//	anti-test of: TestAlongRhumbFromAPoleLeavesAlongTheMeridianOfItsLongitude
//	added: 2026-12-15
//
// Near the pole a little way in longitude is a long way round, so the
// longitude moves far: the latitude gain, 1e5 / 6371008.7714 cos 135
// degrees, takes it to 1.542244214503 radians, and the longitude, the
// arc times sin 135 over the scale 0.022547342, to 0.788951131219.
func TestAlongRhumbFromJustShortOfAPoleOnASlantedBearingMovesTheLongitude(
	test *testing.T) {
	got := frame.AlongRhumb(frame.Earth(), deg(89, 17, 0), 3*math.Pi/4, 1e5)
	nearPlace(test, "near the pole", got,
		frame.Geodetic{Latitude: 1.542244214503, Longitude: 0.788951131219})
}

// quarterAboutX is a quarter turn about the parent's x axis, the tilt
// the tilted bodies below are given. By the right-hand rule about x it
// takes y to z and z to minus y, so the body's pole, its y, lies along
// the parent's plus z. Picked by the waypoints work, 2026-12-15, as the
// plainest tilt whose effect can be worked by hand.
var quarterAboutX = maths.Rotation(maths.XAxis, math.Pi/2)

// tilter is a body about the sun, standing at 1000, 2000, 3000 in the
// sun's frame and moving 1, 2, 3 metres a second, whose axes are tilted
// by the turn given. The numbers are picked by the waypoints work,
// 2026-12-15, to be different on each axis, so that no axis is mistaken
// for another.
func tilter(tilt maths.Orientation) frame.Fixed {
	return frame.Fixed{Called: "tilter", MeanRadius: 6e6, Flat: 0.003,
		Around: theSun(), At: maths.V(1000, 2000, 3000),
		Moving: maths.V(1, 2, 3), Tilted: tilt}
}

// TestAFixedBodyGivesItsTiltAsItsAxes
//
//	tests: Fixed.Axes
//	behaviour: a Fixed body's Axes are its Tilted, at a time of nought and at any other, bit for bit
//	added: 2026-12-15
func TestAFixedBodyGivesItsTiltAsItsAxes(test *testing.T) {
	body := tilter(quarterAboutX)
	for _, at := range []time.Duration{0, sixthOfADay, -aDay} {
		if got := body.Axes(at); got != quarterAboutX {
			test.Errorf("at %v the axes are %v, want %v", at, got, quarterAboutX)
		}
	}
}

// TestAFixedBodyWithNoTiltHasTheIdentityForAxes
//
//	tests: Fixed.Axes
//	behaviour: a Fixed body whose Tilted is the zero value has the identity for its Axes
//	anti-test of: TestAFixedBodyGivesItsTiltAsItsAxes
//	added: 2026-12-15
func TestAFixedBodyWithNoTiltHasTheIdentityForAxes(test *testing.T) {
	if got := tilter(maths.Orientation{}).Axes(0); got != maths.Identity {
		test.Errorf("the axes are %v, want the identity", got)
	}
}

// TestEarthsAxesAreTheIdentity
//
//	tests: Earth, Fixed.Axes
//	behaviour: Earth's Axes are the identity at time nought: it is at the root and its pole is its frame's y
//	added: 2026-12-15
func TestEarthsAxesAreTheIdentity(test *testing.T) {
	if got := frame.Earth().Axes(0); got != maths.Identity {
		test.Errorf("earth's axes are %v", got)
	}
}

// TestEarthsAxesDoNotTurnWithItsSpin
//
//	tests: Earth, Fixed.Axes
//	behaviour: a sixth of a day later Earth's Axes are still the identity, though its spin has moved
//	anti-test of: TestEarthsAxesAreTheIdentity
//	added: 2026-12-15
func TestEarthsAxesDoNotTurnWithItsSpin(test *testing.T) {
	earth := frame.Earth()
	if got := earth.Axes(sixthOfADay); got != maths.Identity {
		test.Errorf("earth's axes later are %v", got)
	}
	if earth.Spin(sixthOfADay) == earth.Spin(0) {
		test.Error("the spin has not moved")
	}
}

// TestValidateRefusesAxesThatAreNotUnitAndSquare
//
//	tests: Validate
//	behaviour: axes with an arrow a millionth long, or not square, or of no number, are refused, also in a parent
//	added: 2026-12-15
//
// The axes' arrows must each be one long and at right angles. x
// stretched to 1.000001, y leaning 45 degrees toward x, and an x of no
// number are each refused, naming the axes.
func TestValidateRefusesAxesThatAreNotUnitAndSquare(test *testing.T) {
	long := maths.Orientation{X: maths.V(1.000001, 0, 0), Y: maths.YAxis,
		Z: maths.ZAxis}
	leaning := maths.Orientation{X: maths.XAxis,
		Y: maths.V(root2, root2, 0), Z: maths.ZAxis}
	none := maths.Orientation{X: maths.V(math.NaN(), 0, 0), Y: maths.YAxis,
		Z: maths.ZAxis}
	for _, bad := range []maths.Orientation{long, leaning, none} {
		refused(test, "axes", frame.Validate(tilter(bad)), "axes", "tilter")
	}
	moon := frame.Fixed{Called: "moon", MeanRadius: 1, Around: tilter(long)}
	refused(test, "a parent's axes", frame.Validate(moon), "axes", "tilter")
}

// TestValidateAcceptsAxesThatAreASquareTurn
//
//	tests: Validate
//	behaviour: the zero axes, a turn made by Rotation, and arrows 1e-12 off one long are accepted
//	anti-test of: TestValidateRefusesAxesThatAreNotUnitAndSquare
//	added: 2026-12-15
//
// A turn made from a sine and a cosine is square only to the last
// places, and arrows a millionth of a millionth off one long are as
// near as a person can write them, so both are accepted.
func TestValidateAcceptsAxesThatAreASquareTurn(test *testing.T) {
	near := maths.Orientation{X: maths.V(1+1e-12, 0, 0), Y: maths.YAxis,
		Z: maths.ZAxis}
	for _, good := range []maths.Orientation{{}, quarterAboutX,
		maths.Rotation(maths.V(1, 2, 2), 1.2), near} {
		accepted(test, "axes", frame.Validate(tilter(good)))
	}
}

// TestAPlaceOnATiltedBodysPoleLiesAlongPlusZInTheParent
//
//	tests: Inertial
//	behaviour: a place on the pole of a body tilted a quarter about x is, in the parent, up plus z from the body
//	added: 2026-12-15
//
// A right-hand quarter turn about x takes y to plus z. The body is at
// 1000, 2000, 3000 and its pole is 6e6 metres up its own y, so in the
// sun's frame the place is at 1000, 2000, 3000 + 6e6 = 6003000.
func TestAPlaceOnATiltedBodysPoleLiesAlongPlusZInTheParent(test *testing.T) {
	got := out(test, inertialOf(test, tilter(quarterAboutX)), 0,
		stateAt(maths.V(0, 6e6, 0)))
	nearVec(test, "pole", got.Place, maths.V(1000, 2000, 6003000), lengthWithin)
}

// TestAPlaceOnAnUntiltedBodysPoleLiesAlongYInTheParent
//
//	tests: Inertial
//	behaviour: with no tilt the same place is up plus y from the body, at 1000, 6002000, 3000
//	anti-test of: TestAPlaceOnATiltedBodysPoleLiesAlongPlusZInTheParent
//	added: 2026-12-15
func TestAPlaceOnAnUntiltedBodysPoleLiesAlongYInTheParent(test *testing.T) {
	got := out(test, inertialOf(test, tilter(maths.Orientation{})), 0,
		stateAt(maths.V(0, 6e6, 0)))
	nearVec(test, "pole", got.Place, maths.V(1000, 6002000, 3000), lengthWithin)
}

// TestAStatesVelocityAndFacingTurnWithTheTilt
//
//	tests: Inertial
//	behaviour: out of a tilted body, velocity and facing turn with the tilt, then the body's velocity is added
//	added: 2026-12-15
//
// The body moves 1, 2, 3. A velocity of 0, 1, 0 is turned to 0, 0, 1
// and, with the body's, is 1, 2, 4; one of 0, 0, 1 is turned to 0, -1, 0
// and is 1, 1, 3. A facing as the identity is the quarter turn itself.
// A facing of a turn about y by 0.7 radians is the quarter about x
// then that: quarterAboutX.Then of it.
func TestAStatesVelocityAndFacingTurnWithTheTilt(test *testing.T) {
	made := inertialOf(test, tilter(quarterAboutX))
	along := func(velocity maths.Vec) maths.Vec {
		return out(test, made, 0, frame.State{Velocity: velocity,
			Facing: maths.Identity}).Velocity
	}
	nearVec(test, "along y", along(maths.YAxis), maths.V(1, 2, 4), speedWithin)
	nearVec(test, "along z", along(maths.ZAxis), maths.V(1, 1, 3), speedWithin)
	nearTurn(test, "identity facing", out(test, made, 0,
		stateAt(maths.Vec{})).Facing, quarterAboutX, unitWithin)
	faced := maths.Rotation(maths.YAxis, 0.7)
	nearTurn(test, "turned facing", out(test, made, 0,
		frame.State{Facing: faced}).Facing, quarterAboutX.Then(faced), unitWithin)
}

// TestInertialInTurnsBackWhatTheTiltTurned
//
//	tests: Inertial
//	behaviour: in to a tilted body from the parent, what came out comes back, and 1, 2, 6003000 is its pole
//	anti-test of: TestAStatesVelocityAndFacingTurnWithTheTilt
//	added: 2026-12-15
//
// The state out of the body at its pole, moving along y and facing as
// turned about y, comes back from the parent as it was.
func TestInertialInTurnsBackWhatTheTiltTurned(test *testing.T) {
	made := inertialOf(test, tilter(quarterAboutX))
	said := frame.State{Place: maths.V(0, 6e6, 0), Velocity: maths.V(0, 1, 0),
		Facing: maths.Rotation(maths.YAxis, 0.7)}
	back := in(test, made, 0, out(test, made, 0, said))
	nearVec(test, "place", back.Place, said.Place, lengthWithin)
	nearVec(test, "velocity", back.Velocity, said.Velocity, speedWithin)
	nearTurn(test, "facing", back.Facing, said.Facing, unitWithin)
	got := in(test, made, 0, frame.State{Place: maths.V(1000, 2000, 6003000),
		Velocity: maths.V(1, 2, 4), Facing: quarterAboutX})
	nearVec(test, "hand place", got.Place, maths.V(0, 6e6, 0), lengthWithin)
	nearVec(test, "hand velocity", got.Velocity, maths.V(0, 1, 0), speedWithin)
	nearTurn(test, "hand facing", got.Facing, maths.Identity, unitWithin)
}

// spinner is a body about the sun that turns, tilted and placed as
// given, for the carrying between two tilted bodies' surface frames.
// The numbers are picked by the waypoints work, 2026-12-15, to be
// unlike one another.
func spinner(name string, tilt maths.Orientation, at, moving maths.Vec,
	rate, phase float64) frame.Fixed {
	return frame.Fixed{Called: name, MeanRadius: 6e6, Flat: 0.003,
		Around: theSun(), At: at, Moving: moving, Rate: rate, Phase: phase,
		Tilted: tilt}
}

// twoSpinners are two bodies under the sun with the tilts given.
func twoSpinners(first, second maths.Orientation) (frame.Fixed, frame.Fixed) {
	return spinner("one", first, maths.V(1e9, 2e9, -3e9), maths.V(10, -20, 30),
			7e-5, 0.3),
		spinner("two", second, maths.V(-4e9, 5e9, 6e9), maths.V(-40, 50, 60),
			-3e-5, 1.1)
}

// TestCarryBetweenSurfaceFramesOfTwoTiltedBodiesAndBackReturnsTheState
//
//	tests: Carry
//	behaviour: a state carried between two tilted bodies' surface frames and back is as it was
//	added: 2026-12-15
//
// The tilts are 0.4 radians about x and 1.1 about the skew axis one,
// two, two over three, so that neither is a right angle. The bodies
// differ in place, velocity, rate and phase.
func TestCarryBetweenSurfaceFramesOfTwoTiltedBodiesAndBackReturnsTheState(
	test *testing.T) {
	one, two := twoSpinners(maths.Rotation(maths.XAxis, 0.4),
		maths.Rotation(maths.V(1.0/3, 2.0/3, 2.0/3), 1.1))
	from, to := surfaceOf(test, one), surfaceOf(test, two)
	said := frame.State{Place: midPlace, Velocity: maths.V(1, 2, 3),
		Facing: maths.Rotation(maths.ZAxis, 0.5)}
	there := carried(test, sixthOfADay, said, from, to)
	back := carried(test, sixthOfADay, there, to, from)
	nearVec(test, "place", back.Place, said.Place, lengthWithin)
	nearVec(test, "velocity", back.Velocity, said.Velocity, speedWithin)
	nearTurn(test, "facing", back.Facing, said.Facing, unitWithin)
}

// TestCarryBetweenSurfaceFramesOfTiltedBodiesIsNotThatOfUntiltedOnes
//
//	tests: Carry
//	behaviour: the same carrying between the same bodies with no tilts lands over a million metres elsewhere
//	anti-test of: TestCarryBetweenSurfaceFramesOfTwoTiltedBodiesAndBackReturnsTheState
//	added: 2026-12-15
func TestCarryBetweenSurfaceFramesOfTiltedBodiesIsNotThatOfUntiltedOnes(
	test *testing.T) {
	said := stateAt(midPlace)
	tilted1, tilted2 := twoSpinners(maths.Rotation(maths.XAxis, 0.4),
		maths.Rotation(maths.V(1.0/3, 2.0/3, 2.0/3), 1.1))
	flat1, flat2 := twoSpinners(maths.Orientation{}, maths.Orientation{})
	withTilt := carried(test, sixthOfADay, said, surfaceOf(test, tilted1),
		surfaceOf(test, tilted2))
	without := carried(test, sixthOfADay, said, surfaceOf(test, flat1),
		surfaceOf(test, flat2))
	if off := withTilt.Place.Sub(without.Place).Len(); !(off > 1e6) {
		test.Errorf("the tilts moved the place by only %v", off)
	}
}

// TestTwoLocalFramesAMetreApartAreDifferentFrames
//
//	tests: Local, Carry
//	behaviour: two local frames 1 m apart read alike but are two frames, and the state moves a metre
//	added: 2026-12-15
//
// A metre of longitude at the equator is 1 / 6378137 radians. The names
// round to four places of a degree, which is about eleven metres, so
// they read the same. A state at rest at the first frame's origin is, in
// the second, a metre to the west: minus 1 on x, east being its x.
func TestTwoLocalFramesAMetreApartAreDifferentFrames(test *testing.T) {
	first := localOf(test, frame.Earth(), deg(0, 0, 0))
	second := localOf(test, frame.Earth(),
		frame.Geodetic{Longitude: 1 / grsEquatorial})
	if first.Name() != second.Name() {
		test.Fatalf("the names %q and %q differ", first.Name(), second.Name())
	}
	got := carried(test, sixthOfADay, stateAt(maths.Vec{}), first, second)
	nearVec(test, "place", got.Place, maths.V(-1, 0, 0), lengthWithin)
}

// TestTwoLocalFramesAtTheSamePlaceBuiltApartAreOneFrame
//
//	tests: Local, Carry
//	behaviour: two local frames made apart at one place are one frame, and the state is as it was
//	anti-test of: TestTwoLocalFramesAMetreApartAreDifferentFrames
//	added: 2026-12-15
func TestTwoLocalFramesAtTheSamePlaceBuiltApartAreOneFrame(test *testing.T) {
	said := frame.State{Place: maths.V(1, 2, 3), Velocity: maths.V(4, 5, 6),
		Facing: maths.Rotation(maths.ZAxis, 0.5)}
	got := carried(test, sixthOfADay, said,
		localOf(test, frame.Earth(), deg(45, 60, 100)),
		localOf(test, frame.Earth(), deg(45, 60, 100)))
	if got != said {
		test.Errorf("the state came back %v, want %v", got, said)
	}
}

// blankAxesBody is a Fixed body whose hand-written Axes give the zero
// orientation, which maths reads as the identity.
type blankAxesBody struct{ frame.Fixed }

// Axes is the zero orientation.
func (blankAxesBody) Axes(time.Duration) maths.Orientation {
	return maths.Orientation{}
}

// TestValidateTakesTheZeroAxesOfAHandWrittenBodyAsTheIdentity
//
//	tests: Validate
//	behaviour: a body whose Axes give the zero orientation is accepted, as maths reads it as no turn
//	added: 2026-12-15
func TestValidateTakesTheZeroAxesOfAHandWrittenBodyAsTheIdentity(
	test *testing.T) {
	accepted(test, "zero axes", frame.Validate(blankAxesBody{
		frame.Fixed{Called: "blank", MeanRadius: 1}}))
}

// TestValidateRefusesAxesWithAnArrowOfNoLength
//
//	tests: Validate
//	behaviour: axes whose x arrow is the zero vector and whose other two are unit are refused, naming axes
//	anti-test of: TestValidateTakesTheZeroAxesOfAHandWrittenBodyAsTheIdentity
//	added: 2026-12-15
func TestValidateRefusesAxesWithAnArrowOfNoLength(test *testing.T) {
	flat := maths.Orientation{Y: maths.YAxis, Z: maths.ZAxis}
	refused(test, "an arrow of no length", frame.Validate(tilter(flat)), "axes")
}

// TestHangsFindsTheBodyAndTheWayOfEachFrameThePackageMakes
//
//	tests: Hangs
//	behaviour: Hangs gives a made frame's own body and one of the three ways, and a local frame's anchor
//	added: 2026-12-15
//
// The body is the moon, whose parent is the Earth, so that a Hangs that
// gave the parent's body, the root's, would be caught: the answer must
// be "moon" for all three frames. The way is the word the constant
// holds, as the frames' own names spell them: "inertial", "surface" and
// "local". The local frame's anchor is the place it was made at, 45
// degrees north, 60 east, 100 metres up, exactly; the other two have no
//
// anchor and give the zero place.
func TestHangsFindsTheBodyAndTheWayOfEachFrameThePackageMakes(test *testing.T) {
	moon := frame.Fixed{Called: "moon", MeanRadius: 1737400,
		Around: frame.Earth()}
	anchor := deg(45, 60, 100)
	for _, row := range []struct {
		made   frame.Frame
		how    string
		anchor frame.Geodetic
	}{{inertialOf(test, moon), "inertial", frame.Geodetic{}},
		{surfaceOf(test, moon), "surface", frame.Geodetic{}},
		{localOf(test, moon, anchor), "local", anchor}} {
		body, how, at, ok := frame.Hangs(row.made)
		if !ok || body == nil || body.Name() != "moon" || how != row.how ||
			at != row.anchor {
			test.Errorf("%s hangs on %v as %q at %v (%v), want the moon as %q at %v",
				row.made.Name(), body, how, at, ok, row.how, row.anchor)
		}
	}
	if frame.HangsInertial != "inertial" || frame.HangsSurface != "surface" ||
		frame.HangsLocal != "local" {
		test.Errorf("the ways are %q %q %q", frame.HangsInertial,
			frame.HangsSurface, frame.HangsLocal)
	}
}

// TestHangsKnowsNothingOfAFrameACallerWroteOrOfNoFrame
//
//	tests: Hangs
//	behaviour: Hangs gives no body, no way, the zero anchor and false for a hand-written frame and for nil
//	anti-test of: TestHangsFindsTheBodyAndTheWayOfEachFrameThePackageMakes
//	added: 2026-12-15
//
// A hand-written frame that stands in the Earth's surface frame is the
// nearest to a made one: it has a parent that hangs on a body, and
// still hangs on none itself.
func TestHangsKnowsNothingOfAFrameACallerWroteOrOfNoFrame(test *testing.T) {
	ground := surfaceOf(test, frame.Earth())
	for _, row := range []struct {
		what string
		made frame.Frame
	}{{"a root", &shiftFrame{name: "root"}},
		{"a child of a surface frame",
			&shiftFrame{name: "child", parent: ground}},
		{"no frame", nil}} {
		body, how, at, ok := frame.Hangs(row.made)
		if ok || body != nil || how != "" || at != (frame.Geodetic{}) {
			test.Errorf("%s hangs on %v as %q at %v (%v)", row.what, body, how,
				at, ok)
		}
	}
}
