package waypoints_test

import (
	"errors"
	"math"
	"strings"
	"testing"
	"time"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/scene/thing"
	"github.com/slayer-engine/scrith/waypoints"
	"github.com/slayer-engine/scrith/waypoints/frame"
)

// The Earth's numbers as the Geodetic Reference System 1980 gives them
// (Moritz, Journal of Geodesy 74, 2000, pages 128 to 133), as package
// frame cites them. The equatorial radius, the gravitational parameter
// and the rate are defining constants of the system, true by definition;
// the mean radius is derived by it.
const (
	// earthEquatorial is the equatorial radius a, in metres. Defined.
	earthEquatorial = 6378137.0

	// earthPolar is the polar radius b, in metres, as the system's paper
	// prints it: a times one less the flattening, 6356752.31414 by hand.
	earthPolar = 6356752.3141

	// earthMeanRadius is R1, the mean of the three semi-axes, in metres.
	// Derived by the system. Great circles and rhumb lines are worked on a
	// sphere of this radius.
	earthMeanRadius = 6371008.7714

	// groundSpeed is the speed of a place on the Earth's equator in the
	// inertial frame: 7292115e-11 radians a second times 6378137 metres is
	// 465.101084898 metres a second, worked by hand. Derived from two
	// defined numbers.
	groundSpeed = 465.101084898
)

// The tolerances the tests hold answers to. Each was picked by the
// waypoints work, 2026-12-15.
const (
	// placeWithin is two centimetres, in metres. Picked as twenty times
	// the millimetre frame.Geodesy promises for height, to allow for its
	// billionth of a radian, six millimetres on the Earth, and for the
	// rounding of the hand figures below.
	placeWithin = 0.02

	// speedWithin is a micrometre a second. Picked because the speeds
	// worked by hand are given to twelve figures, and the legs' times are
	// whole nanoseconds.
	speedWithin = 1e-6

	// unitWithin is how near a unit direction, or an angle, or a number
	// of order one must be. Picked at a billionth, a thousand times the
	// rounding of the sines and cosines the answers are worked from.
	unitWithin = 1e-9

	// timeWithin is a microsecond. Picked because a leg's duration is
	// worked in seconds as a float and rounded to a nanosecond, and the
	// hand figures are good to far better than a microsecond.
	timeWithin = time.Microsecond

	// pullWithin is a ten thousandth of a metre a second squared. Picked
	// because the pulls are worked by hand to eight figures, about 1e-7,
	// and a thousandth of that again is more than the tolerance needs.
	pullWithin = 1e-4

	// curveHeight is five centimetres, in metres. Picked because the
	// Earth falls away from a flat local plane by x squared over twice the
	// radius: 600 metres out is 0.028 metres, and no test goes further.
	curveHeight = 0.05

	// curveSpeed is five centimetres a second. Picked because a flat
	// local plane's vertical, 600 metres out, is 9.4e-5 radians from the
	// Earth's, which turns a 120 metres a second ground speed into
	// 0.011 metres a second of climb, less than this.
	curveSpeed = 0.05

	// curveDegrees is a hundredth of a degree. Picked because the same
	// 9.4e-5 radians is 0.0054 degrees of pitch, less than this.
	curveDegrees = 0.01

	// curveRadians is ten millionths of a radian. Picked because a flat
	// local plane turns a heading read 500 metres north by less than a
	// millionth of a radian, the 7.8e-5 of latitude times the drift.
	curveRadians = 1e-5

	// nearLongitude is a tenth of a degree. Picked to tell a leg that
	// sets out along one meridian, 90 degrees, from one that sets out
	// along another a degree off, 89, with a margin of ten times.
	nearLongitude = 0.1 * maths.Degree
)

// The inputs the tests choose, each picked by the waypoints work,
// 2026-12-15, except those said to be defined.
const (
	// flightSpeed is 250 metres a second. Picked as a speed an airliner
	// flies, and one that divides the quarter girth to a figure easy to
	// check by hand.
	flightSpeed = 250.0

	// quarterGirth is a quarter of the great circle of a sphere of the
	// Earth's mean radius, in metres: 6371008.7714 times pi over two,
	// which by hand is 10007557.176. The legs of a quarter turn are this
	// long, since great circles are worked on that sphere.
	quarterGirth = earthMeanRadius * math.Pi / 2

	// sixthGirth is the length of a leg of sixty degrees: 6371008.7714
	// times pi over three, which by hand is 6671704.783.
	sixthGirth = earthMeanRadius * math.Pi / 3

	// parallelGirth is the length of the rhumb line along the 45 degree
	// parallel through a quarter turn of longitude: the radius times the
	// cosine of 45 degrees times pi over two, 6371008.7714 times
	// 0.70710678 times 1.57079633, which by hand is 7076404.9.
	parallelGirth = earthMeanRadius * math.Sqrt2 / 2 * math.Pi / 2

	// onDiagonal is the equatorial radius over the root of two: the x
	// and the minus z of a place on the equator at 45 degrees of
	// longitude. 6378137 times 0.70710678 is 4510023.92 by hand.
	onDiagonal = earthEquatorial * math.Sqrt2 / 2

	// rhumbTurn is atan of the root of two in radians, 54.7356103172
	// degrees: the bearing a great circle from 45 degrees north, 0 east,
	// to 45 north, 90 east, sets out on, since tan of it is the sine of
	// the gap over cos 45 sin 45, 0.70710678 over 0.5. Worked by hand.
	rhumbTurn = 0.9553166181245093

	// shortLeg is a leg's length of a thousand metres. Picked as a short
	// leg, where the Earth's curve is a few centimetres.
	shortLeg = 1000.0

	// sixthOfADay is four hours, a sixth of a day of twenty four hours.
	// Defined. Picked as a time at which the Earth has turned 60 degrees.
	sixthOfADay = 4 * time.Hour

	// cosSixth and sinSixth are the cosine and sine of what the Earth
	// turns in a sixth of a day: 7292115e-11 times 14400 seconds is
	// 1.05006456 radians. Worked by hand to fifteen figures.
	cosSixth = 0.497515046011385
	sinSixth = 0.867455346973139

	// surfacePull is the pull at the Earth's mean radius, in metres a
	// second squared: 3986005e8 over 6371008.7714 squared. The square is
	// 4.0589752765e13 by hand, and the quotient 9.82022488.
	surfacePull = 9.82022488

	// twinGM and twinGap are the gravitational parameter of each of two
	// equal bodies and how far each is from the middle between them:
	// 1e14 and 1e7 metres, so that one body's pull at the middle is
	// exactly one metre a second squared, 1e14 over 1e14.
	twinGM  = 1e14
	twinGap = 1e7
)

// root2 is one over the root of two, the sine and cosine of 45
// degrees. Defined.
var root2 = math.Sqrt2 / 2

// quarterTime is how long a quarter of the great circle takes at the
// flight speed: 10007557.176 over 250 is 40030.228704 seconds.
var quarterTime = seconds(quarterGirth / flightSpeed)

// seconds is a number of seconds as a duration.
func seconds(count float64) time.Duration {
	return time.Duration(count * float64(time.Second))
}

// errMine is the error of the hand-written regime that fails.
var errMine = errors.New("the hand-written regime refuses")

// errHand is the error of a hand-written frame that will not carry.
var errHand = errors.New("the hand-written frame refuses")

// errBroken is the error a brokenBody gives.
var errBroken = errors.New("the body has no state to give")

// handFrame is a hand-written frame that stands in its parent unmoved
// and unturned, and so hangs on no body whatever its parent is. A root
// has no parent to carry to and refuses. Until, when above nought, is
// the last time its In carries: later it refuses.
type handFrame struct {
	name   string
	parent frame.Frame
	until  time.Duration
}

// Name is the hand-written frame's name.
func (hand handFrame) Name() string { return hand.name }

// Parent is the frame it stands in, nil for a root.
func (hand handFrame) Parent() frame.Frame { return hand.parent }

// Out is the state as it was, or errHand for a root.
func (hand handFrame) Out(at time.Duration, said frame.State) (frame.State,
	error) {
	if hand.parent == nil {
		return frame.State{}, errHand
	}
	return said, nil
}

// In is the state as it was, or errHand for a root or after Until.
func (hand handFrame) In(at time.Duration, said frame.State) (frame.State,
	error) {
	if hand.parent == nil || hand.until > 0 && at > hand.until {
		return frame.State{}, errHand
	}
	return said, nil
}

// brokenBody is a Fixed body that cannot say where it is.
type brokenBody struct{ frame.Fixed }

// State is always errBroken.
func (brokenBody) State(time.Duration) (maths.Vec, maths.Vec, error) {
	return maths.Vec{}, maths.Vec{}, errBroken
}

// lineRegime is a hand-written regime: a straight line in the frame of
// the plan, from the plan's start to the waypoint, flown in taking, at the
// velocity that takes, facing as facing says, or as the plan's start did
// when facing is the zero orientation. It notes each plan it is handed
// in the log, if it has one. It is the same kind of thing as the
// package's own regimes, written by a caller.
type lineRegime struct {
	called string
	taking time.Duration
	facing maths.Orientation
	log    *[]waypoints.Plan
}

// Name is called, or the word line.
func (line lineRegime) Name() string {
	if line.called != "" {
		return line.called
	}
	return "line"
}

// Leg is the straight line, after noting the plan.
func (line lineRegime) Leg(plan waypoints.Plan) (waypoints.Leg, error) {
	if line.log != nil {
		*line.log = append(*line.log, plan)
	}
	facing := line.facing
	if facing == (maths.Orientation{}) {
		facing = plan.From.Facing
	}
	return lineLeg{plan: plan, taking: line.taking, facing: facing,
		velocity: plan.To.Place.Sub(plan.From.Place).
			Scale(1 / line.taking.Seconds())}, nil
}

// lineLeg is the leg a lineRegime works out.
type lineLeg struct {
	plan     waypoints.Plan
	taking   time.Duration
	facing   maths.Orientation
	velocity maths.Vec
}

// Takes is how long the line takes.
func (leg lineLeg) Takes() time.Duration { return leg.taking }

// In is the frame the plan was in.
func (leg lineLeg) In() frame.Frame { return leg.plan.In }

// At is the state a time into the line, held at the ends.
func (leg lineLeg) At(into time.Duration) frame.State {
	into = min(max(into, 0), leg.taking)
	return frame.State{Place: leg.plan.From.Place.Add(
		leg.velocity.Scale(into.Seconds())), Velocity: leg.velocity,
		Facing: leg.facing}
}

// failingRegime is a hand-written regime that gives err and no leg, or,
// when err is nil, no leg and no error.
type failingRegime struct{ err error }

// Name is the word failing.
func (failingRegime) Name() string { return "failing" }

// Leg is no leg, and err.
func (regime failingRegime) Leg(waypoints.Plan) (waypoints.Leg, error) {
	return nil, regime.err
}

// thinAir is a hand-written field with no pull and air of one density and
// speed of sound everywhere. It notes the name of each frame it is asked
// the air in, if it has a log.
type thinAir struct {
	density, sound float64
	log            *[]string
}

// Pull is nought.
func (thinAir) Pull(time.Duration, frame.Frame, maths.Vec) (maths.Vec, error) {
	return maths.Vec{}, nil
}

// Air is the density and the speed of sound, and true.
func (air thinAir) Air(at time.Duration, in frame.Frame,
	place maths.Vec) (density, sound float64, there bool) {
	if air.log != nil {
		*air.log = append(*air.log, in.Name())
	}
	return air.density, air.sound, true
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

// nearAngle stops the test unless two angles are within the tolerance of
// one another, round the turn.
func nearAngle(test *testing.T, what string, got, want, within float64) {
	test.Helper()
	gap := math.Abs(math.Remainder(got-want, 2*math.Pi))
	if !(gap <= within) {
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

// nearDuration stops the test unless two durations are within the
// time tolerance.
func nearDuration(test *testing.T, what string, got, want time.Duration) {
	test.Helper()
	if gap := got - want; gap > timeWithin || gap < -timeWithin {
		test.Errorf("%s: got %v, want %v (within %v)", what, got, want,
			timeWithin)
	}
}

// nearState stops the test unless a state has the place, velocity and
// facing given.
func nearState(test *testing.T, what string, got frame.State, place,
	velocity maths.Vec, facing maths.Orientation) {
	test.Helper()
	nearVec(test, what+": place", got.Place, place, placeWithin)
	nearVec(test, what+": velocity", got.Velocity, velocity, speedWithin)
	nearTurn(test, what+": facing", got.Facing, facing, unitWithin)
}

// refusedWith stops the test unless err is an ErrRoute whose words
// include each of the mentions.
func refusedWith(test *testing.T, what string, err error, mentions ...string) {
	test.Helper()
	if err == nil {
		test.Errorf("%s: not refused", what)
		return
	}
	if !errors.Is(err, waypoints.ErrRoute) {
		test.Errorf("%s: %v is not an ErrRoute", what, err)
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

// deg is a geodetic place from latitude and longitude in degrees and a
// height in metres.
func deg(latitude, longitude, height float64) frame.Geodetic {
	return frame.Geodetic{Latitude: latitude * maths.Degree,
		Longitude: longitude * maths.Degree, Height: height}
}

// onEarth is a waypoint on the Earth at a place in degrees, or a stop.
func onEarth(test *testing.T, name string, latitude, longitude,
	height float64) waypoints.Waypoint {
	test.Helper()
	point, err := waypoints.On(frame.Earth(), name,
		deg(latitude, longitude, height))
	if err != nil {
		test.Fatal(err)
	}
	return point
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

// localOf is a local frame on the body at a place, or a stop.
func localOf(test *testing.T, body frame.Body, at frame.Geodetic) frame.Frame {
	test.Helper()
	made, err := frame.Local(body, at)
	if err != nil {
		test.Fatal(err)
	}
	return made
}

// planFor is the plan for a leg from one waypoint to another, leaving at
// nought from rest at the first, with no field.
func planFor(from, to waypoints.Waypoint, envelope waypoints.Envelope) waypoints.Plan {
	return waypoints.Plan{From: frame.State{Place: from.Place,
		Facing: maths.Identity}, In: from.In, To: to, Envelope: envelope,
		Field: waypoints.Empty{}}
}

// legOf is the leg a regime works out of a plan, or a stop.
func legOf(test *testing.T, regime waypoints.Regime,
	plan waypoints.Plan) waypoints.Leg {
	test.Helper()
	leg, err := regime.Leg(plan)
	if err != nil {
		test.Fatal(err)
	}
	return leg
}

// routeOf is a route named voyage of the waypoints and regimes, leaving
// at nought, with no envelope and no field.
func routeOf(points []waypoints.Waypoint, regimes ...waypoints.Regime) waypoints.Route {
	return waypoints.Route{Name: "voyage", Points: points, Legs: regimes}
}

// trackOf is the route worked out, or a stop.
func trackOf(test *testing.T, route waypoints.Route) *waypoints.Track {
	test.Helper()
	track, err := route.Track()
	if err != nil {
		test.Fatal(err)
	}
	return track
}

// eastNorthUp is the unit vectors east, north and up at a latitude and
// longitude, in the Earth's surface frame, worked from the frame's own
// definition: x through latitude and longitude nought, east longitude 90
// degrees on minus z, y through the north pole. Written out here so
// that no test asks the code under test for its own axes.
func eastNorthUp(latitude, longitude float64) (east, north, up maths.Vec) {
	sinLat, cosLat := math.Sincos(latitude)
	sinLon, cosLon := math.Sincos(longitude)
	return maths.V(-sinLon, 0, -cosLon),
		maths.V(-sinLat*cosLon, cosLat, sinLat*sinLon),
		maths.V(cosLat*cosLon, sinLat, -cosLat*sinLon)
}

// headingOf is the heading, clockwise from north, of a state's velocity
// over the Earth, read at the place the state is at.
func headingOf(state frame.State) float64 {
	where := frame.Geodesy(frame.Earth(), state.Place)
	east, north, _ := eastNorthUp(where.Latitude, where.Longitude)
	return math.Atan2(state.Velocity.Dot(east), state.Velocity.Dot(north))
}

// TestOnPlacesAWaypointAtAGeodeticPlaceInTheEarthsSurfaceFrame
//
//	tests: On
//	behaviour: On gives a named waypoint at the geodetic place, in the surface frame, asking nothing else
//	added: 2026-12-15
//
// On the equator at longitude nought the place is the equatorial radius
// out on x: (6378137, 0, 0). At 90 east and 100 metres up it is on minus
// z, 100 metres further out: (0, 0, -6378237). At the pole itself, a
// latitude of exactly a quarter turn, the nearest latitude accepted, it
// is the polar radius up on y: (0, 6356752.3141, 0). At a longitude of
// seven radians, past a half turn, the nearest the numbers can go
//
// before they are anything but finite, it is the equatorial radius round
// seven radians: x is 6378137 cos 7 and z is minus 6378137 sin 7, with
// cos 7 = 0.7539022543 and sin 7 = 0.6569865987.
func TestOnPlacesAWaypointAtAGeodeticPlaceInTheEarthsSurfaceFrame(
	test *testing.T) {
	for _, row := range []struct {
		what  string
		at    frame.Geodetic
		place maths.Vec
	}{{"the equator", deg(0, 0, 0), maths.V(earthEquatorial, 0, 0)},
		{"90 east, 100 up", deg(0, 90, 100), maths.V(0, 0, -earthEquatorial-100)},
		{"the pole", frame.Geodetic{Latitude: math.Pi / 2},
			maths.V(0, earthPolar, 0)},
		{"seven radians east", frame.Geodetic{Longitude: 7},
			maths.V(earthEquatorial*math.Cos(7), 0,
				-earthEquatorial*math.Sin(7))}} {
		got, err := waypoints.On(frame.Earth(), "ridge", row.at)
		accepted(test, row.what, err)
		nearVec(test, row.what, got.Place, row.place, placeWithin)
		if got.Name != "ridge" || got.In == nil ||
			got.In.Name() != "earth surface" {
			test.Errorf("%s: named %q in %v", row.what, got.Name, got.In)
		}
		if got.Timed || got.When != 0 || got.Speed != 0 || got.Headed ||
			got.Heading != 0 || got.Hold != 0 {
			test.Errorf("%s: asks something of the vehicle: %+v", row.what, got)
		}
	}
}

// TestOnRefusesWhatCannotBeAPlaceAndNamesTheWaypoint
//
//	tests: On
//	behaviour: On refuses a latitude past a quarter turn, a number not finite and a bad body, naming the waypoint
//	anti-test of: TestOnPlacesAWaypointAtAGeodeticPlaceInTheEarthsSurfaceFrame
//	added: 2026-12-15
//
// The latitudes are the floating point numbers next above and below a
// quarter turn and its minus, the nearest to the accepted pole. A body
// of no radius, and no body, do not validate.
func TestOnRefusesWhatCannotBeAPlaceAndNamesTheWaypoint(test *testing.T) {
	pastNorth := math.Nextafter(math.Pi/2, 4)
	pastSouth := -pastNorth
	flat := frame.Fixed{Called: "flat"}
	for _, row := range []struct {
		what string
		body frame.Body
		at   frame.Geodetic
	}{{"past the north pole", frame.Earth(), frame.Geodetic{Latitude: pastNorth}},
		{"past the south pole", frame.Earth(), frame.Geodetic{Latitude: pastSouth}},
		{"a latitude that is no number", frame.Earth(),
			frame.Geodetic{Latitude: math.NaN()}},
		{"a longitude that is infinite", frame.Earth(),
			frame.Geodetic{Longitude: math.Inf(1)}},
		{"a height that is no number", frame.Earth(),
			frame.Geodetic{Height: math.NaN()}},
		{"a body of no radius", flat, frame.Geodetic{}},
		{"no body", nil, frame.Geodetic{}}} {
		got, err := waypoints.On(row.body, "ridge", row.at)
		refusedWith(test, row.what, err, "ridge")
		if got.In != nil || got.Name != "" {
			test.Errorf("%s: gave the waypoint %+v with the refusal", row.what, got)
		}
	}
}

// TestTheRegimesNameThemselvesWithALowerCaseWord
//
//	tests: Surface.Name, Transfer.Name, Assist.Name
//	behaviour: Surface, Transfer and Assist are named surface, transfer and assist
//	added: 2026-12-15
func TestTheRegimesNameThemselvesWithALowerCaseWord(test *testing.T) {
	var surface, transfer, assist waypoints.Regime = waypoints.Surface{},
		waypoints.Transfer{}, waypoints.Assist{}
	if surface.Name() != "surface" || transfer.Name() != "transfer" ||
		assist.Name() != "assist" {
		test.Errorf("the names are %q, %q and %q", surface.Name(),
			transfer.Name(), assist.Name())
	}
}

// TestARegimesNameDoesNotChangeWithWhatItIsSetTo
//
//	tests: Surface.Name, Assist.Name
//	behaviour: a Surface set to a rhumb and a speed, and an Assist given a body, keep their names
//	anti-test of: TestTheRegimesNameThemselvesWithALowerCaseWord
//	added: 2026-12-15
func TestARegimesNameDoesNotChangeWithWhatItIsSetTo(test *testing.T) {
	surface := waypoints.Surface{Rhumb: true, Speed: 12}
	assist := waypoints.Assist{By: frame.Earth()}
	if surface.Name() != "surface" || assist.Name() != "assist" {
		test.Errorf("the names are %q and %q", surface.Name(), assist.Name())
	}
}

// TestEmptyPullsNothingAndHasNoAirAnywhere
//
//	tests: Empty.Pull, Empty.Air
//	behaviour: Empty gives no pull and no air at the Earth's surface, as it does anywhere
//	added: 2026-12-15
func TestEmptyPullsNothingAndHasNoAirAnywhere(test *testing.T) {
	var field waypoints.Field = waypoints.Empty{}
	where := maths.V(earthEquatorial, 0, 0)
	pull, err := field.Pull(sixthOfADay, surfaceOf(test, frame.Earth()), where)
	accepted(test, "pull", err)
	if pull != (maths.Vec{}) {
		test.Errorf("the pull is %v, want none", pull)
	}
	density, sound, there := field.Air(sixthOfADay, nil, where)
	if density != 0 || sound != 0 || there {
		test.Errorf("the air is %v, %v, %v, want none", density, sound, there)
	}
}

// TestGravityPullsAtTheEarthsSurfaceWhereEmptyDoesNotAndHasNoAir
//
//	tests: Gravity.Pull, Gravity.Air
//	behaviour: at a place where Empty pulls nothing Gravity pulls, and yet it has no air there either
//	anti-test of: TestEmptyPullsNothingAndHasNoAirAnywhere
//	added: 2026-12-15
func TestGravityPullsAtTheEarthsSurfaceWhereEmptyDoesNotAndHasNoAir(
	test *testing.T) {
	var field waypoints.Field = waypoints.Gravity{Of: []frame.Body{frame.Earth()}}
	where := maths.V(0, earthMeanRadius, 0)
	inertial := inertialOf(test, frame.Earth())
	pull, err := field.Pull(0, inertial, where)
	accepted(test, "pull", err)
	if !(pull.Len() > surfacePull/2) {
		test.Errorf("the pull is %v, want about %v", pull, surfacePull)
	}
	density, sound, there := field.Air(0, inertial, where)
	if density != 0 || sound != 0 || there {
		test.Errorf("the air is %v, %v, %v, want none", density, sound, there)
	}
}

// TestGravityAtTheEarthsSurfaceIsGMOverRSquaredStraightDown
//
//	tests: Gravity.Pull
//	behaviour: the pull at the Earth's mean radius is GM over the radius squared, straight down
//	added: 2026-12-15
//
// 3986005e8 over 6371008.7714 squared: the square is 4.0589752765e13,
// so the pull is 9.82022488 metres a second squared, a little above the
// 9.80 of the standard gravity since the mean radius is shorter than the
// radius at the equator, where 9.78 is felt after the spin is taken
// off. It is straight down: toward the middle, along minus y from a
// place on the y axis.
func TestGravityAtTheEarthsSurfaceIsGMOverRSquaredStraightDown(
	test *testing.T) {
	field := waypoints.Gravity{Of: []frame.Body{frame.Earth()}}
	pull, err := field.Pull(0, inertialOf(test, frame.Earth()),
		maths.V(0, earthMeanRadius, 0))
	accepted(test, "pull", err)
	nearVec(test, "pull", pull, maths.V(0, -surfacePull, 0), pullWithin)
}

// TestGravityAtTwiceTheRadiusIsAQuarterAsStrong
//
//	tests: Gravity.Pull
//	behaviour: the pull at twice the Earth's mean radius is a quarter of the pull at the surface
//	anti-test of: TestGravityAtTheEarthsSurfaceIsGMOverRSquaredStraightDown
//	added: 2026-12-15
//
// An inverse square law at twice the distance is a quarter:
// 9.82022488 over four is 2.45505622. A law that fell as the distance,
// not its square, would give a half, 4.91.
func TestGravityAtTwiceTheRadiusIsAQuarterAsStrong(test *testing.T) {
	field := waypoints.Gravity{Of: []frame.Body{frame.Earth()}}
	pull, err := field.Pull(0, inertialOf(test, frame.Earth()),
		maths.V(0, 2*earthMeanRadius, 0))
	accepted(test, "pull", err)
	nearVec(test, "pull", pull, maths.V(0, -surfacePull/4, 0), pullWithin)
}

// TestGravityAtTheMidPointBetweenTwoEqualBodiesIsNought
//
//	tests: Gravity.Pull
//	behaviour: between two equal bodies, at their mid point, the pulls cancel and the field gives nought
//	added: 2026-12-15
//
// Two bodies of gm 1e14 stand 1e7 metres either side of a mid point
// that is the origin of their sun's inertial frame. Each pulls with
// 1e14 over 1e14, one metre a second squared, toward itself: plus x and
// minus x, which sum to nothing.
func TestGravityAtTheMidPointBetweenTwoEqualBodiesIsNought(test *testing.T) {
	sun, left, right := twins()
	field := waypoints.Gravity{Of: []frame.Body{left, right}}
	pull, err := field.Pull(0, inertialOf(test, sun), maths.Vec{})
	accepted(test, "pull", err)
	nearVec(test, "pull", pull, maths.Vec{}, pullWithin)
}

// TestGravityBetweenTwoBodiesNearerOneIsPulledToIt
//
//	tests: Gravity.Pull
//	behaviour: a quarter of the way between two equal bodies the pulls add to 32 ninths toward the nearer
//	anti-test of: TestGravityAtTheMidPointBetweenTwoEqualBodiesIsNought
//	added: 2026-12-15
//
// At x of 5e6, half way to the right body at 1e7: it is 5e6 away and
// pulls with 1e14 over 2.5e13, four metres a second squared, toward plus
// x. The left body is 1.5e7 away, 1e14 over 2.25e14, four ninths, toward
// minus x. The sum is four less four ninths, 32 over 9, 3.5555556,
// toward plus x.
func TestGravityBetweenTwoBodiesNearerOneIsPulledToIt(test *testing.T) {
	sun, left, right := twins()
	field := waypoints.Gravity{Of: []frame.Body{left, right}}
	pull, err := field.Pull(0, inertialOf(test, sun), maths.V(twinGap/2, 0, 0))
	accepted(test, "pull", err)
	nearVec(test, "pull", pull, maths.V(32.0/9, 0, 0), pullWithin)
}

// twins is a sun at the root and two equal bodies about it, left at
// minus twinGap on x and right at plus, each of gm twinGM and a radius of a
// metre.
func twins() (sun, left, right frame.Fixed) {
	sun = frame.Fixed{Called: "sun", MeanRadius: 1}
	left = frame.Fixed{Called: "left", MeanRadius: 1, Mu: twinGM, Around: sun,
		At: maths.V(-twinGap, 0, 0)}
	right = frame.Fixed{Called: "right", MeanRadius: 1, Mu: twinGM,
		Around: sun, At: maths.V(twinGap, 0, 0)}
	return sun, left, right
}

// TestGravityWithinABodyIsThePullAtItsSurfaceAndNoneAtItsMiddle
//
//	tests: Gravity.Pull
//	behaviour: within the radius the pull is the surface pull, straight down, and nought at the middle
//	added: 2026-12-15
//
// Half a radius from the middle the pull is held at the surface's,
// 9.82022488, straight down, where an inverse square would give four
// times that. At the middle there is no down, and the pull is nought.
func TestGravityWithinABodyIsThePullAtItsSurfaceAndNoneAtItsMiddle(
	test *testing.T) {
	field := waypoints.Gravity{Of: []frame.Body{frame.Earth()}}
	inertial := inertialOf(test, frame.Earth())
	inside, err := field.Pull(0, inertial, maths.V(0, earthMeanRadius/2, 0))
	accepted(test, "inside", err)
	nearVec(test, "inside", inside, maths.V(0, -surfacePull, 0), pullWithin)
	middle, err := field.Pull(0, inertial, maths.Vec{})
	accepted(test, "middle", err)
	nearVec(test, "middle", middle, maths.Vec{}, pullWithin)
}

// TestGravityJustOutsideABodyFallsOffAsTheSquareOfTheDistance
//
//	tests: Gravity.Pull
//	behaviour: at one per cent above the radius the pull is the surface pull over 1.0201, not the surface's
//	anti-test of: TestGravityWithinABodyIsThePullAtItsSurfaceAndNoneAtItsMiddle
//	added: 2026-12-15
//
// 1.01 squared is 1.0201, and 9.82022488 over 1.0201 is 9.6267277 by
// hand.
func TestGravityJustOutsideABodyFallsOffAsTheSquareOfTheDistance(
	test *testing.T) {
	field := waypoints.Gravity{Of: []frame.Body{frame.Earth()}}
	pull, err := field.Pull(0, inertialOf(test, frame.Earth()),
		maths.V(0, 1.01*earthMeanRadius, 0))
	accepted(test, "pull", err)
	nearVec(test, "pull", pull, maths.V(0, -surfacePull/1.0201, 0), pullWithin)
}

// TestGravityAskedInTheSurfaceFrameIsTurnedIntoItsAxes
//
//	tests: Gravity.Pull
//	behaviour: in the Earth's surface frame, four hours on, the pull at (R, 0, 0) is still minus x
//	added: 2026-12-15
//
// A place that stands still at (R, 0, 0) in the surface frame is, four
// hours on, in the inertial frame at (R cos t, 0, -R sin t) with t the
// 1.05006456 radians the Earth has turned, and is pulled toward the
// middle there. Said back in the surface frame, which has turned with
// it, the pull is straight down again: (-9.82022488, 0, 0).
func TestGravityAskedInTheSurfaceFrameIsTurnedIntoItsAxes(test *testing.T) {
	field := waypoints.Gravity{Of: []frame.Body{frame.Earth()}}
	pull, err := field.Pull(sixthOfADay, surfaceOf(test, frame.Earth()),
		maths.V(earthMeanRadius, 0, 0))
	accepted(test, "pull", err)
	nearVec(test, "pull", pull, maths.V(-surfacePull, 0, 0), pullWithin)
}

// TestGravityAskedInTheInertialFrameIsNotTurnedWithTheEarth
//
//	tests: Gravity.Pull
//	behaviour: in the inertial frame, four hours on, the same place's pull points along the turned axes
//	anti-test of: TestGravityAskedInTheSurfaceFrameIsTurnedIntoItsAxes
//	added: 2026-12-15
//
// The same place, said in the inertial frame at the same time, is at
// (R cos t, 0, -R sin t), and the pull toward the middle is g times
// (-cos t, 0, sin t): (-4.8857, 0, 8.5186), where the surface frame's
// answer is (-9.82, 0, 0).
func TestGravityAskedInTheInertialFrameIsNotTurnedWithTheEarth(
	test *testing.T) {
	field := waypoints.Gravity{Of: []frame.Body{frame.Earth()}}
	pull, err := field.Pull(sixthOfADay, inertialOf(test, frame.Earth()),
		maths.V(earthMeanRadius*cosSixth, 0, -earthMeanRadius*sinSixth))
	accepted(test, "pull", err)
	nearVec(test, "pull", pull, maths.V(-surfacePull*cosSixth, 0,
		surfacePull*sinSixth), pullWithin)
}

// TestGravityOfNoBodiesAndOfABodyWithNoGMPullsNothing
//
//	tests: Gravity.Pull
//	behaviour: a Gravity of no bodies, and of a body whose gm is nought, gives nought and no error
//	added: 2026-12-15
//
// A gm of nought is a valid body that pulls nothing: the nearest
// accepted to the bodies Pull refuses.
func TestGravityOfNoBodiesAndOfABodyWithNoGMPullsNothing(test *testing.T) {
	inertial := inertialOf(test, frame.Earth())
	where := maths.V(0, earthMeanRadius, 0)
	for _, field := range []waypoints.Gravity{{},
		{Of: []frame.Body{frame.Fixed{Called: "stone", MeanRadius: 1,
			Around: frame.Earth()}}}} {
		pull, err := field.Pull(0, inertial, where)
		accepted(test, "pull", err)
		if pull != (maths.Vec{}) {
			test.Errorf("the pull is %v, want none", pull)
		}
	}
}

// TestGravityRefusesABodyThatIsNotValidAPlaceNotFiniteAndFramesApart
//
//	tests: Gravity.Pull
//	behaviour: Pull refuses a bad body, a place that is no number and a frame sharing nothing with the body's
//	anti-test of: TestGravityOfNoBodiesAndOfABodyWithNoGMPullsNothing
//	added: 2026-12-15
func TestGravityRefusesABodyThatIsNotValidAPlaceNotFiniteAndFramesApart(
	test *testing.T) {
	earth := frame.Earth()
	inertial := inertialOf(test, earth)
	where := maths.V(0, earthMeanRadius, 0)
	moon := frame.Fixed{Called: "moon", MeanRadius: 1737400, Mu: 4.9e12}
	ruin := brokenBody{frame.Fixed{Called: "ruin", MeanRadius: 1, Around: earth}}
	for _, row := range []struct {
		what  string
		field waypoints.Gravity
		in    frame.Frame
		place maths.Vec
		word  string
	}{{"a body of no radius", waypoints.Gravity{Of: []frame.Body{
		frame.Fixed{Called: "flat"}}}, inertial, where, "flat"},
		{"no body", waypoints.Gravity{Of: []frame.Body{nil}}, inertial, where,
			"body"},
		{"a place that is no number", waypoints.Gravity{Of: []frame.Body{earth}},
			inertial, maths.V(0, math.NaN(), 0), "finite"},
		{"a body that cannot say where it is", waypoints.Gravity{Of: []frame.Body{ruin}},
			inertial, where, "ruin"},
		{"a frame apart", waypoints.Gravity{Of: []frame.Body{moon}},
			inertial, where, "moon"},
		{"no frame", waypoints.Gravity{Of: []frame.Body{earth}}, nil, where,
			"earth"}} {
		pull, err := row.field.Pull(0, row.in, row.place)
		refusedWith(test, row.what, err, row.word)
		if pull != (maths.Vec{}) {
			test.Errorf("%s: gave the pull %v with the refusal", row.what, pull)
		}
	}
}

// TestASurfaceLegAQuarterOfTheEquatorEastIsFlownAtItsSpeed
//
//	tests: Surface.Leg
//	behaviour: a quarter of the equator east at 250 metres a second takes 40030 seconds, due east throughout
//	added: 2026-12-15
//
// The leg is a quarter of the sphere's great circle, 10007557.176
// metres, so at 250 metres a second it takes 40030.228704 seconds. At
// half that time it is half way, 45 degrees east on the equator: x and
// minus z are each 6378137 times the root of a half, 4510023.92. It
// is heading due east, which at longitude lambda is the direction
// (-sin lambda, 0, -cos lambda): at 45 degrees (-0.7071, 0, -0.7071)
//
// times 250, so its velocity is (-176.7767, 0, -176.7767). It looks east
// with its up away from the middle, (0.7071, 0, -0.7071), and its right
// hand, east crossed with up, south, (0, -1, 0); its z arrow is the way
// behind it, west. At the start, longitude nought, it is at (a, 0, 0)
// moving at (0, 0, -250) with up on x; at the end, 90 east, at (0, 0, -a)
// moving at (-250, 0, 0) with up on minus z. Before nought and after the
//
// leg's time it is held at the first and last of these.
func TestASurfaceLegAQuarterOfTheEquatorEastIsFlownAtItsSpeed(
	test *testing.T) {
	plan := planFor(onEarth(test, "start", 0, 0, 0),
		onEarth(test, "finish", 0, 90, 0), waypoints.Envelope{})
	leg := legOf(test, waypoints.Surface{Speed: flightSpeed}, plan)
	nearDuration(test, "takes", leg.Takes(), quarterTime)
	if leg.In().Name() != "earth surface" {
		test.Errorf("the leg is said in %q", leg.In().Name())
	}
	start := maths.Orientation{X: maths.V(0, -1, 0), Y: maths.XAxis,
		Z: maths.ZAxis}
	nearState(test, "start", leg.At(0), maths.V(earthEquatorial, 0, 0),
		maths.V(0, 0, -flightSpeed), start)
	nearState(test, "half time", leg.At(leg.Takes()/2),
		maths.V(onDiagonal, 0, -onDiagonal),
		maths.V(-flightSpeed*root2, 0, -flightSpeed*root2),
		maths.Orientation{X: maths.V(0, -1, 0), Y: maths.V(root2, 0, -root2),
			Z: maths.V(root2, 0, root2)})
	end := maths.Orientation{X: maths.V(0, -1, 0), Y: maths.V(0, 0, -1),
		Z: maths.V(1, 0, 0)}
	nearState(test, "end", leg.At(leg.Takes()), maths.V(0, 0, -earthEquatorial),
		maths.V(-flightSpeed, 0, 0), end)
	nearState(test, "held before", leg.At(-time.Hour),
		maths.V(earthEquatorial, 0, 0), maths.V(0, 0, -flightSpeed), start)
	nearState(test, "held after", leg.At(leg.Takes()+time.Hour),
		maths.V(0, 0, -earthEquatorial), maths.V(-flightSpeed, 0, 0), end)
}

// TestASurfaceLegAQuarterOfTheEquatorWestIsFlownDueWest
//
//	tests: Surface.Leg
//	behaviour: a quarter of the equator west takes as long, half way is 45 west, heading due west
//	anti-test of: TestASurfaceLegAQuarterOfTheEquatorEastIsFlownAtItsSpeed
//	added: 2026-12-15
//
// The same length and time. At 45 west the place is (4510023.92, 0,
// +4510023.92). West is the other way from east, east being
// (0.7071, 0, -0.7071) at that longitude: the velocity is
// 250 times (-0.7071, 0, 0.7071). Up is (0.7071, 0, 0.7071), the right
// hand, forward crossed with up, is north, (0, 1, 0), and the z arrow,
// behind, is east. At the start the velocity is (0, 0, +250).
func TestASurfaceLegAQuarterOfTheEquatorWestIsFlownDueWest(test *testing.T) {
	plan := planFor(onEarth(test, "start", 0, 0, 0),
		onEarth(test, "finish", 0, -90, 0), waypoints.Envelope{})
	leg := legOf(test, waypoints.Surface{Speed: flightSpeed}, plan)
	nearDuration(test, "takes", leg.Takes(), quarterTime)
	nearState(test, "half time", leg.At(leg.Takes()/2),
		maths.V(onDiagonal, 0, onDiagonal),
		maths.V(-flightSpeed*root2, 0, flightSpeed*root2),
		maths.Orientation{X: maths.V(0, 1, 0), Y: maths.V(root2, 0, root2),
			Z: maths.V(root2, 0, -root2)})
	nearVec(test, "start velocity", leg.At(0).Velocity,
		maths.V(0, 0, flightSpeed), speedWithin)
	nearVec(test, "end place", leg.At(leg.Takes()).Place,
		maths.V(0, 0, earthEquatorial), placeWithin)
}

// TestASurfaceLegAlongAMeridianNorthIsFlownDueNorth
//
//	tests: Surface.Leg
//	behaviour: a leg from the equator to 60 north on one meridian heads due north, at 30 north half way
//	added: 2026-12-15
//
// 60 degrees of great circle is 6671704.783 metres, 33358.52 seconds at
// 200 metres a second. Half way it is at 30 north, 0 east. The place on
// the ellipsoid there is worked by hand from N = a over the root of one
// less e squared sin squared, e squared 0.0066943800229: N is
// 6383480.93, so x is N cos 30 = 5528256.65 and y is
// N (1 - e squared) sin 30 = 3170373.74. North at latitude phi and
//
// longitude nought is (-sin phi, cos phi, 0): at 30, (-0.5, 0.8660254,
// 0), so the velocity is (-100, 173.2051, 0). Up is (0.8660254, 0.5, 0), the
// right hand is east, (0, 0, -1), and the z arrow, behind, is south,
// (0.5, -0.8660254, 0). At the start it moves at (0, 200, 0), and at the
// end, at 60, at 200 times (-0.8660254, 0.5, 0).
func TestASurfaceLegAlongAMeridianNorthIsFlownDueNorth(test *testing.T) {
	plan := planFor(onEarth(test, "start", 0, 0, 0),
		onEarth(test, "finish", 60, 0, 0), waypoints.Envelope{})
	leg := legOf(test, waypoints.Surface{Speed: 200}, plan)
	nearDuration(test, "takes", leg.Takes(), seconds(sixthGirth/200))
	half := leg.At(leg.Takes() / 2)
	nearVec(test, "half time place by hand", half.Place,
		maths.V(5528256.65, 3170373.74, 0), 1)
	// frame.Place, held by its own tests, turns the worked place into a
	// vector exactly; the hand figures above agree with it to a metre.
	nearState(test, "half time", half, frame.Place(frame.Earth(),
		deg(30, 0, 0)), maths.V(-100, 200*math.Sqrt(3)/2, 0),
		maths.Orientation{X: maths.V(0, 0, -1),
			Y: maths.V(math.Sqrt(3)/2, 0.5, 0),
			Z: maths.V(0.5, -math.Sqrt(3)/2, 0)})
	nearVec(test, "start velocity", leg.At(0).Velocity, maths.V(0, 200, 0),
		speedWithin)
	nearVec(test, "end velocity", leg.At(leg.Takes()).Velocity,
		maths.V(-200*math.Sqrt(3)/2, 100, 0), speedWithin)
}

// TestASurfaceLegAlongAMeridianSouthIsFlownDueSouth
//
//	tests: Surface.Leg
//	behaviour: a leg from 60 north to the equator on one meridian heads due south, at 30 north half way
//	anti-test of: TestASurfaceLegAlongAMeridianNorthIsFlownDueNorth
//	added: 2026-12-15
//
// The same length and time. South is minus north: at 30 degrees the
// velocity is (100, -173.2051, 0), and the right hand is west, (0, 0,
// 1). At the start, at 60 north, it moves at 200 times (0.8660254,
// -0.5, 0), and at the end, on the equator, at (0, -200, 0).
func TestASurfaceLegAlongAMeridianSouthIsFlownDueSouth(test *testing.T) {
	plan := planFor(onEarth(test, "start", 60, 0, 0),
		onEarth(test, "finish", 0, 0, 0), waypoints.Envelope{})
	leg := legOf(test, waypoints.Surface{Speed: 200}, plan)
	nearDuration(test, "takes", leg.Takes(), seconds(sixthGirth/200))
	nearState(test, "half time", leg.At(leg.Takes()/2), frame.Place(
		frame.Earth(), deg(30, 0, 0)), maths.V(100, -200*math.Sqrt(3)/2, 0),
		maths.Orientation{X: maths.V(0, 0, 1), Y: maths.V(math.Sqrt(3)/2, 0.5, 0),
			Z: maths.V(-0.5, math.Sqrt(3)/2, 0)})
	nearVec(test, "start velocity", leg.At(0).Velocity,
		maths.V(200*math.Sqrt(3)/2, -100, 0), speedWithin)
	nearVec(test, "end velocity", leg.At(leg.Takes()).Velocity,
		maths.V(0, -200, 0), speedWithin)
}

// TestARhumbLegAlongAParallelIsLongerThanTheGreatCircleAndHoldsItsHeading
//
//	tests: Surface.Leg
//	behaviour: on a parallel the rhumb is longer and holds east, the great circle is shorter and its heading turns
//	added: 2026-12-15
//
// From 45 north, 0 east to 45 north, 90 east. The great circle: the
// central angle has cosine sin squared 45 plus cos squared 45 times cos
// 90, a half, so 60 degrees, 6671704.783 metres. The rhumb line along
// the parallel is the radius times cos 45 times a quarter turn,
// 7076404.9 metres, longer. At 200 metres a second those are 33358.52
// and 35382.02 seconds. The rhumb holds due east, 90 degrees, at the
//
// start, half way and the end, and half way is at 45 north, 45 east.
// The great circle sets out at atan of the root of two, 54.7356 degrees
// (tan is sin 90 cos 45 over cos 45 sin 45 less nothing, which is
// 0.7071 over 0.5), is due east at its middle, which is the top of the
// circle, at 54.7356 north, 45 east (cos of that latitude is cos 45
// sin 54.7356, 0.57735), and ends on the mirror of its start, 180 less
//
// 54.7356, 125.2644 degrees.
func TestARhumbLegAlongAParallelIsLongerThanTheGreatCircleAndHoldsItsHeading(
	test *testing.T) {
	plan := planFor(onEarth(test, "start", 45, 0, 0),
		onEarth(test, "finish", 45, 90, 0), waypoints.Envelope{})
	great := legOf(test, waypoints.Surface{Speed: 200}, plan)
	rhumb := legOf(test, waypoints.Surface{Rhumb: true, Speed: 200}, plan)
	nearDuration(test, "great circle takes", great.Takes(),
		seconds(sixthGirth/200))
	nearDuration(test, "rhumb takes", rhumb.Takes(), seconds(parallelGirth/200))
	if !(great.Takes() < rhumb.Takes()) {
		test.Errorf("the great circle takes %v, the rhumb %v", great.Takes(),
			rhumb.Takes())
	}
	for _, share := range []time.Duration{0, 2, 1} {
		at := rhumb.Takes()
		if share > 0 {
			at /= share
		} else {
			at = 0
		}
		nearAngle(test, "rhumb heading", headingOf(rhumb.At(at)), math.Pi/2,
			unitWithin)
	}
	nearVec(test, "rhumb middle", rhumb.At(rhumb.Takes()/2).Place,
		frame.Place(frame.Earth(), deg(45, 45, 0)), placeWithin)
	nearAngle(test, "great start heading", headingOf(great.At(0)), rhumbTurn,
		unitWithin)
	middle := great.At(great.Takes() / 2)
	nearAngle(test, "great middle heading", headingOf(middle), math.Pi/2,
		unitWithin)
	nearVec(test, "great middle", middle.Place, frame.Place(frame.Earth(),
		frame.Geodetic{Latitude: rhumbTurn, Longitude: math.Pi / 4}), placeWithin)
	nearAngle(test, "great end heading", headingOf(great.At(great.Takes())),
		math.Pi-rhumbTurn, unitWithin)
}

// TestARhumbLegAlongAMeridianIsTheGreatCircleItself
//
//	tests: Surface.Leg
//	behaviour: between two places on one meridian the rhumb and the great circle take as long and agree
//	anti-test of: TestARhumbLegAlongAParallelIsLongerThanTheGreatCircleAndHoldsItsHeading
//	added: 2026-12-15
//
// From the equator to 60 north on longitude nought both are 60 degrees,
// 6671704.783 metres, 33358.52 seconds at 200 metres a second, due
// north, and half way both are at 30 north.
func TestARhumbLegAlongAMeridianIsTheGreatCircleItself(test *testing.T) {
	plan := planFor(onEarth(test, "start", 0, 0, 0),
		onEarth(test, "finish", 60, 0, 0), waypoints.Envelope{})
	for _, regime := range []waypoints.Surface{{Speed: 200},
		{Rhumb: true, Speed: 200}} {
		leg := legOf(test, regime, plan)
		nearDuration(test, "takes", leg.Takes(), seconds(sixthGirth/200))
		for _, at := range []time.Duration{0, leg.Takes() / 2, leg.Takes()} {
			nearAngle(test, "heading", headingOf(leg.At(at)), 0, unitWithin)
		}
		nearVec(test, "middle", leg.At(leg.Takes()/2).Place,
			frame.Place(frame.Earth(), deg(30, 0, 0)), placeWithin)
	}
}

// TestATimedWaypointSetsTheSpeedThatArrivesAtItsTime
//
//	tests: Surface.Leg
//	behaviour: a timed waypoint sets the leg's speed to arrive on time, whatever other speeds are given
//	added: 2026-12-15
//
// The leg leaves at 100 seconds for a waypoint timed at 40100: it takes
// 40000 seconds exactly. A quarter girth in 40000 seconds is
// 10007557.176 over 40000, 250.1889294 metres a second, though the
// waypoint's own speed is 10, the regime's 20 and the envelope's 30.
// Half way is at 45 degrees east.
func TestATimedWaypointSetsTheSpeedThatArrivesAtItsTime(test *testing.T) {
	plan := planFor(onEarth(test, "start", 0, 0, 0),
		onEarth(test, "finish", 0, 90, 0), waypoints.Envelope{Speed: 30})
	plan.Leaves = 100 * time.Second
	plan.To.Timed, plan.To.When, plan.To.Speed = true, 40100*time.Second, 10
	leg := legOf(test, waypoints.Surface{Speed: 20}, plan)
	if leg.Takes() != 40000*time.Second {
		test.Errorf("the leg takes %v, want 40000s", leg.Takes())
	}
	nearNumber(test, "speed", leg.At(0).Velocity.Len(), quarterGirth/40000,
		speedWithin)
	nearVec(test, "half way", leg.At(leg.Takes()/2).Place,
		maths.V(onDiagonal, 0, -onDiagonal), placeWithin)
}

// TestATimedWaypointNotAfterTheLegLeavesIsRefused
//
//	tests: Surface.Leg
//	behaviour: a timed waypoint at the time the leg leaves, or before, is refused; a nanosecond after is not
//	anti-test of: TestATimedWaypointSetsTheSpeedThatArrivesAtItsTime
//	added: 2026-12-15
//
// A nanosecond after the leaving time the leg takes one nanosecond.
func TestATimedWaypointNotAfterTheLegLeavesIsRefused(test *testing.T) {
	plan := planFor(onEarth(test, "start", 0, 0, 0),
		onEarth(test, "finish", 0, 90, 0), waypoints.Envelope{Speed: 30})
	plan.Leaves = 100 * time.Second
	plan.To.Timed = true
	for _, when := range []time.Duration{100 * time.Second,
		99 * time.Second, 0, -time.Second} {
		plan.To.When = when
		leg, err := waypoints.Surface{Speed: 20}.Leg(plan)
		refusedWith(test, "a waypoint timed at "+when.String(), err, "finish")
		if leg != nil {
			test.Errorf("a leg came with the refusal: %v", leg)
		}
	}
	plan.To.When = plan.Leaves + time.Nanosecond
	leg := legOf(test, waypoints.Surface{Speed: 20}, plan)
	if leg.Takes() != time.Nanosecond {
		test.Errorf("the leg takes %v, want 1ns", leg.Takes())
	}
}

// TestATimedWaypointAsksMoreThanTheEnvelopeAllowsAndIsFlownAnyway
//
//	tests: Surface.Leg
//	behaviour: a timed waypoint that needs more than the envelope's speed is flown at that speed, not refused
//	added: 2026-12-15
//
// The leg takes 40000 seconds exactly, so it needs 250.1889294 metres a
// second against an envelope of 200, and a regime that gives its best
// leg flies it.
func TestATimedWaypointAsksMoreThanTheEnvelopeAllowsAndIsFlownAnyway(
	test *testing.T) {
	plan := planFor(onEarth(test, "start", 0, 0, 0),
		onEarth(test, "finish", 0, 90, 0), waypoints.Envelope{Speed: 200})
	plan.To.Timed, plan.To.When = true, 40000*time.Second
	leg := legOf(test, waypoints.Surface{}, plan)
	if leg.Takes() != 40000*time.Second {
		test.Errorf("the leg takes %v, want 40000s", leg.Takes())
	}
	if speed := leg.At(0).Velocity.Len(); !(speed > 250) {
		test.Errorf("the speed is %v, want 250.1889294", speed)
	}
}

// TestAnUntimedLegIsFlownAtTheEnvelopesSpeedAndNoFaster
//
//	tests: Surface.Leg
//	behaviour: with no time and no other speed the leg is flown at the envelope's speed exactly
//	anti-test of: TestATimedWaypointAsksMoreThanTheEnvelopeAllowsAndIsFlownAnyway
//	added: 2026-12-15
//
// 10007557.176 metres at 200 metres a second is 50037.78588 seconds.
func TestAnUntimedLegIsFlownAtTheEnvelopesSpeedAndNoFaster(test *testing.T) {
	plan := planFor(onEarth(test, "start", 0, 0, 0),
		onEarth(test, "finish", 0, 90, 0), waypoints.Envelope{Speed: 200})
	leg := legOf(test, waypoints.Surface{}, plan)
	nearDuration(test, "takes", leg.Takes(), seconds(quarterGirth/200))
	nearNumber(test, "speed", leg.At(0).Velocity.Len(), 200, speedWithin)
}

// TestTheLegsSpeedIsTheWaypointsThenTheRegimesThenTheEnvelopes
//
//	tests: Surface.Leg
//	behaviour: the speed is the first above nought of the waypoint's, the regime's and the envelope's
//	added: 2026-12-15
//
// Each speed is picked to tell the three apart: 100, 150 and 200. A
// quarter girth, 10007557.176 metres, takes 100075.57 seconds at 100,
// 66717.05 at 150 and 50037.79 at 200. A speed that is not above nought,
// nought or below it, is passed over to the next.
func TestTheLegsSpeedIsTheWaypointsThenTheRegimesThenTheEnvelopes(
	test *testing.T) {
	for _, row := range []struct {
		what                string
		waypoint, regime, e float64
		want                float64
	}{{"all three", 100, 150, 200, 100},
		{"the waypoint's nought", 0, 150, 200, 150},
		{"the waypoint's below nought", -5, 150, 200, 150},
		{"the regime's nought", 0, 0, 200, 200},
		{"the regime's below nought", 0, -1, 200, 200},
		{"the waypoint alone", 100, 0, 0, 100},
		{"slow but not too slow", 0, 0, 1, 1}} {
		plan := planFor(onEarth(test, "start", 0, 0, 0),
			onEarth(test, "finish", 0, 90, 0),
			waypoints.Envelope{Speed: row.e})
		plan.To.Speed = row.waypoint
		leg := legOf(test, waypoints.Surface{Speed: row.regime}, plan)
		nearDuration(test, row.what, leg.Takes(), seconds(quarterGirth/row.want))
		nearNumber(test, row.what, leg.At(0).Velocity.Len(), row.want,
			speedWithin)
	}
}

// TestALegWithNoSpeedAboveNoughtAnywhereOrTooSlowToTimeIsRefused
//
//	tests: Surface.Leg
//	behaviour: a leg with no speed above nought anywhere, or a speed too slow for a duration, is refused
//	anti-test of: TestTheLegsSpeedIsTheWaypointsThenTheRegimesThenTheEnvelopes
//	added: 2026-12-15
//
// The nearest accepted is the slowest row of the test above, a metre a
// second. A speed of a billionth of a metre a second needs 1e16 seconds,
// more than the 9.2e9 a duration holds, 292 years.
func TestALegWithNoSpeedAboveNoughtAnywhereOrTooSlowToTimeIsRefused(
	test *testing.T) {
	nan := math.NaN()
	for _, row := range []struct {
		what                string
		waypoint, regime, e float64
	}{{"nought everywhere", 0, 0, 0}, {"below nought everywhere", -1, -2, -3},
		{"no number everywhere", nan, nan, nan},
		{"too slow for a duration", 0, 0, 1e-9}} {
		plan := planFor(onEarth(test, "start", 0, 0, 0),
			onEarth(test, "finish", 0, 90, 0),
			waypoints.Envelope{Speed: row.e})
		plan.To.Speed = row.waypoint
		leg, err := waypoints.Surface{Speed: row.regime}.Leg(plan)
		refusedWith(test, row.what, err, "finish")
		if leg != nil {
			test.Errorf("%s: a leg came with the refusal: %v", row.what, leg)
		}
	}
}

// TestALegWhoseHeightRunsUpGrowsItEvenlyAndClimbsAtAPositiveRate
//
//	tests: Surface.Leg, Route.Track, Track.Height, Track.Climb
//	behaviour: a leg from 0 to 10000 metres high has half that height half way and a positive climb
//	added: 2026-12-15
//
// Along the equator a quarter turn at 250 metres a second takes
// 40030.2287 seconds: the height is 0 at the start, 5000 half way and
// 10000 at the end, and the climb is 10000 over 40030.2287, 0.24981
// metres a second, up.
func TestALegWhoseHeightRunsUpGrowsItEvenlyAndClimbsAtAPositiveRate(
	test *testing.T) {
	track := trackOf(test, routeOf([]waypoints.Waypoint{
		onEarth(test, "start", 0, 0, 0), onEarth(test, "finish", 0, 90, 10000)},
		waypoints.Surface{Speed: flightSpeed}))
	middle := (track.Start() + track.End()) / 2
	nearNumber(test, "height at the start", track.Height(track.Start()), 0,
		placeWithin)
	nearNumber(test, "height half way", track.Height(middle), 5000, placeWithin)
	nearNumber(test, "height at the end", track.Height(track.End()), 10000,
		placeWithin)
	nearNumber(test, "climb", track.Climb(middle),
		10000/(quarterGirth/flightSpeed), speedWithin)
}

// TestALegWhoseHeightRunsDownClimbsAtANegativeRateAndALevelOneNotAtAll
//
//	tests: Surface.Leg, Route.Track, Track.Height, Track.Climb
//	behaviour: a leg from 10000 to 2000 metres has 6000 half way and a negative climb; a level leg has none
//	anti-test of: TestALegWhoseHeightRunsUpGrowsItEvenlyAndClimbsAtAPositiveRate
//	added: 2026-12-15
//
// Half way between 10000 and 2000 is 6000, and the climb is minus 8000
// over 40030.2287 seconds, minus 0.199849. A leg from 2000 to 2000 is 2000
// high throughout, and climbs at nought.
func TestALegWhoseHeightRunsDownClimbsAtANegativeRateAndALevelOneNotAtAll(
	test *testing.T) {
	down := trackOf(test, routeOf([]waypoints.Waypoint{
		onEarth(test, "start", 0, 0, 10000), onEarth(test, "finish", 0, 90, 2000)},
		waypoints.Surface{Speed: flightSpeed}))
	middle := (down.Start() + down.End()) / 2
	nearNumber(test, "height half way", down.Height(middle), 6000, placeWithin)
	nearNumber(test, "climb", down.Climb(middle),
		-8000/(quarterGirth/flightSpeed), speedWithin)
	level := trackOf(test, routeOf([]waypoints.Waypoint{
		onEarth(test, "start", 0, 0, 2000), onEarth(test, "finish", 0, 90, 2000)},
		waypoints.Surface{Speed: flightSpeed}))
	for _, at := range []time.Duration{level.Start(),
		(level.Start() + level.End()) / 2, level.End()} {
		nearNumber(test, "level height", level.Height(at), 2000, placeWithin)
		nearNumber(test, "level climb", level.Climb(at), 0, speedWithin)
	}
}

// TestALegFromAPoleSetsOutAlongTheMeridianOfTheWaypoint
//
//	tests: Surface.Leg
//	behaviour: a leg from the north pole to 90 east sets out due south down that meridian, 45 north half way
//	added: 2026-12-15
//
// A pole has no longitude, and the leg takes that of the place aimed at,
// 90 east. A quarter girth at 250 metres a second, 40030.2287 seconds.
// The first heading is south, so the velocity is 250 times minus the
// north there, which at the pole on longitude 90 degrees is (0, 0, 1):
// (0, 0, -250). Up is y, the right hand is x and the arrow behind is z.
//
// Half way it is at 45 north, 90 east, on the meridian and not a
// degree off it.
func TestALegFromAPoleSetsOutAlongTheMeridianOfTheWaypoint(test *testing.T) {
	pole, err := waypoints.On(frame.Earth(), "pole",
		frame.Geodetic{Latitude: math.Pi / 2})
	accepted(test, "the pole", err)
	plan := planFor(pole, onEarth(test, "finish", 0, 90, 0),
		waypoints.Envelope{})
	leg := legOf(test, waypoints.Surface{Speed: flightSpeed}, plan)
	nearDuration(test, "takes", leg.Takes(), quarterTime)
	start := leg.At(0)
	nearVec(test, "start velocity", start.Velocity, maths.V(0, 0, -flightSpeed),
		speedWithin)
	nearTurn(test, "start facing", start.Facing, maths.Orientation{
		X: maths.XAxis, Y: maths.YAxis, Z: maths.ZAxis}, unitWithin)
	middle := leg.At(leg.Takes() / 2)
	nearVec(test, "middle", middle.Place, frame.Place(frame.Earth(),
		deg(45, 90, 0)), placeWithin)
	nearAngle(test, "middle longitude",
		frame.Geodesy(frame.Earth(), middle.Place).Longitude, math.Pi/2,
		nearLongitude)
}

// TestALegFromOneDegreeOffAPoleKeepsItsOwnLongitude
//
//	tests: Surface.Leg
//	behaviour: a leg from 89 north, 0 east to 90 east on the equator sets out east and passes 89 east
//	anti-test of: TestALegFromAPoleSetsOutAlongTheMeridianOfTheWaypoint
//	added: 2026-12-15
//
// The midpoint of the great circle has longitude atan of By over cos 89
// plus Bx, with By = cos 0 sin 90 = 1 and Bx = 0: atan2(1, 0.0174524),
// 89.00015 degrees, and latitude 44.9913. Its first heading, from the
// formula tan = sin 90 cos 0 over (cos 89 sin 0 less sin 89 cos 0 cos
// 90), is 1 over 0, due east. That is not a leg down the 90 east
// meridian, which is where a pole's leg goes: a degree away.
func TestALegFromOneDegreeOffAPoleKeepsItsOwnLongitude(test *testing.T) {
	plan := planFor(onEarth(test, "start", 89, 0, 0),
		onEarth(test, "finish", 0, 90, 0), waypoints.Envelope{})
	leg := legOf(test, waypoints.Surface{Speed: flightSpeed}, plan)
	nearAngle(test, "first heading", headingOf(leg.At(0)), math.Pi/2, unitWithin)
	middle := frame.Geodesy(frame.Earth(), leg.At(leg.Takes()/2).Place)
	nearAngle(test, "middle longitude", middle.Longitude, 89*maths.Degree,
		nearLongitude)
	nearAngle(test, "middle latitude", middle.Latitude, 44.9913*maths.Degree,
		nearLongitude)
}

// TestASurfaceLegJoinsPlacesSaidInFramesOfOneBody
//
//	tests: Surface.Leg
//	behaviour: a leg from a Local frame to a place in the Earth's inertial frame is the leg between the places
//	added: 2026-12-15
//
// The Local frame is at 0 north, 0 east, and a state at its origin is at
// (a, 0, 0) in the surface frame. The finish is the place at 90 east,
// (0, 0, -a), said in the inertial frame: at a leaving time of nought
// the Earth has not turned, so the same place; at four hours it has
// turned 1.05006456 radians, and the inertial place that is above 90 east
// then is (-a sin t, 0, -a cos t), the surface place turned about y. Both
//
// legs are the quarter turn, 40030.2287 seconds, said in the surface
// frame.
func TestASurfaceLegJoinsPlacesSaidInFramesOfOneBody(test *testing.T) {
	earth := frame.Earth()
	local := localOf(test, earth, deg(0, 0, 0))
	for _, row := range []struct {
		leaves time.Duration
		finish maths.Vec
	}{{0, maths.V(0, 0, -earthEquatorial)},
		{sixthOfADay, maths.V(-earthEquatorial*sinSixth, 0,
			-earthEquatorial*cosSixth)}} {
		plan := waypoints.Plan{From: frame.State{Facing: maths.Identity},
			In: local, Leaves: row.leaves, Field: waypoints.Empty{},
			To: waypoints.Waypoint{Name: "finish", In: inertialOf(test, earth),
				Place: row.finish}}
		leg := legOf(test, waypoints.Surface{Speed: flightSpeed}, plan)
		nearDuration(test, "takes", leg.Takes(), quarterTime)
		if leg.In().Name() != "earth surface" {
			test.Errorf("the leg is said in %q", leg.In().Name())
		}
		nearVec(test, "start", leg.At(0).Place, maths.V(earthEquatorial, 0, 0),
			placeWithin)
		nearVec(test, "end", leg.At(leg.Takes()).Place,
			maths.V(0, 0, -earthEquatorial), placeWithin)
	}
}

// TestASurfaceLegRefusesPlacesThatDoNotHangOnOneBodyOrCannotBeCarried
//
//	tests: Surface.Leg
//	behaviour: a leg is refused between two bodies, from or to a frame on no body, or from a place not finite
//	anti-test of: TestASurfaceLegJoinsPlacesSaidInFramesOfOneBody
//	added: 2026-12-15
//
// A hand-written frame stands in the Earth's surface frame yet hangs on
// no body. The nearest accepted is a Local frame and an inertial frame
// of the one body, in the test above. A start that is no number, said
// in a Local frame, cannot be carried out of it.
func TestASurfaceLegRefusesPlacesThatDoNotHangOnOneBodyOrCannotBeCarried(
	test *testing.T) {
	earth := frame.Earth()
	moon := frame.Fixed{Called: "moon", MeanRadius: 1737400, Around: earth}
	onMoon, err := waypoints.On(moon, "finish", deg(0, 0, 0))
	accepted(test, "a place on the moon", err)
	hand := handFrame{name: "hand", parent: surfaceOf(test, earth)}
	local := localOf(test, earth, deg(0, 0, 0))
	here := onEarth(test, "start", 0, 0, 0)
	there := onEarth(test, "finish", 0, 90, 0)
	for _, row := range []struct {
		what string
		from waypoints.Waypoint
		to   waypoints.Waypoint
		in   frame.Frame
		word string
	}{{"two bodies", here, onMoon, here.In, "moon"},
		{"a start in a frame on no body", here, there, hand, "hand"},
		{"a finish in a frame on no body", here,
			waypoints.Waypoint{Name: "finish", In: hand}, here.In, "hand"},
		{"a finish in no frame", here, waypoints.Waypoint{Name: "finish"},
			here.In, "finish"},
		{"a start in no frame", here, there, nil, "finish"},
		{"a start that is not a place", waypoints.Waypoint{Name: "start",
			In: local, Place: maths.V(math.NaN(), 0, 0)}, there, local,
			"earth"}} {
		plan := planFor(row.from, row.to, waypoints.Envelope{})
		plan.In = row.in
		leg, err := waypoints.Surface{Speed: flightSpeed}.Leg(plan)
		refusedWith(test, row.what, err, "finish", row.word)
		if leg != nil {
			test.Errorf("%s: a leg came with the refusal: %v", row.what, leg)
		}
	}
}

// TestASurfaceLegOfNoLengthTakesNoTime
//
//	tests: Surface.Leg
//	behaviour: a leg from a place to itself takes no time and holds there, at no speed
//	added: 2026-12-15
func TestASurfaceLegOfNoLengthTakesNoTime(test *testing.T) {
	here := onEarth(test, "here", 30, 60, 100)
	leg := legOf(test, waypoints.Surface{Speed: flightSpeed},
		planFor(here, here, waypoints.Envelope{}))
	if leg.Takes() != 0 {
		test.Errorf("the leg takes %v, want nothing", leg.Takes())
	}
	for _, at := range []time.Duration{0, time.Hour} {
		state := leg.At(at)
		nearVec(test, "place", state.Place, here.Place, placeWithin)
		nearVec(test, "velocity", state.Velocity, maths.Vec{}, speedWithin)
	}
}

// TestASurfaceLegOfAMetreTakesAsLongAsAMetreAtItsSpeed
//
//	tests: Surface.Leg
//	behaviour: a leg of one metre at two metres a second takes half a second, and moves at that speed
//	anti-test of: TestASurfaceLegOfNoLengthTakesNoTime
//	added: 2026-12-15
//
// A longitude of one over the mean radius is a metre on the sphere.
func TestASurfaceLegOfAMetreTakesAsLongAsAMetreAtItsSpeed(test *testing.T) {
	away, err := waypoints.On(frame.Earth(), "away",
		frame.Geodetic{Longitude: 1 / earthMeanRadius})
	accepted(test, "a metre away", err)
	leg := legOf(test, waypoints.Surface{Speed: 2},
		planFor(onEarth(test, "here", 0, 0, 0), away, waypoints.Envelope{}))
	nearDuration(test, "takes", leg.Takes(), 500*time.Millisecond)
	nearNumber(test, "speed", leg.At(0).Velocity.Len(), 2, speedWithin)
}

// holdRoute is a route along the equator through 90 east to 180 east,
// every leg a Surface leg with its speed from the times: leaving the
// first waypoint at 1000 seconds, reaching the second at 41000 and
// holding there as given, reaching the third at last.
func holdRoute(test *testing.T, hold, last time.Duration) waypoints.Route {
	test.Helper()
	second := onEarth(test, "second", 0, 90, 0)
	second.Timed, second.When, second.Hold = true, 41000*time.Second, hold
	third := onEarth(test, "third", 0, 180, 0)
	third.Timed, third.When = true, last
	route := routeOf([]waypoints.Waypoint{onEarth(test, "first", 0, 0, 0),
		second, third}, waypoints.Surface{}, waypoints.Surface{})
	route.Starts = 1000 * time.Second
	return route
}

// partOf stops the test unless a track puts a time in the leg and part
// given.
func partOf(test *testing.T, track *waypoints.Track, at time.Duration,
	index int, part string) {
	test.Helper()
	if gotIndex, gotPart := track.Leg(at); gotIndex != index || gotPart != part {
		test.Errorf("at %v the track is in leg %d, %q, want leg %d, %q", at,
			gotIndex, gotPart, index, part)
	}
}

// TestAHoldBetweenTwoLegsHoldsTheVehicleAtRestAtTheWaypoint
//
//	tests: Route.Track, Track.Leg, Track.At
//	behaviour: the parts of a track are before, flying, holding, flying and after, the hold at rest
//	added: 2026-12-15
//
// The route leaves at 1000 seconds, reaches 90 east at 41000, holds 500
// seconds and leaves at 41500, reaching 180 east at 81500. All are
// whole seconds because timed waypoints make the legs 40000 seconds
// exactly. The hold belongs to leg 0, which reached the waypoint. The
// instants are those either side of each edge. In the hold the vehicle is
// at (0, 0, -a), the second waypoint, with no velocity, facing east
//
// still, and said in the surface frame.
func TestAHoldBetweenTwoLegsHoldsTheVehicleAtRestAtTheWaypoint(
	test *testing.T) {
	track := trackOf(test, holdRoute(test, 500*time.Second, 81500*time.Second))
	if track.Start() != 1000*time.Second || track.End() != 81500*time.Second ||
		track.Legs() != 2 {
		test.Errorf("start %v, end %v, legs %d", track.Start(), track.End(),
			track.Legs())
	}
	for _, row := range []struct {
		at    time.Duration
		index int
		part  string
	}{{1000*time.Second - 1, 0, waypoints.Before},
		{1000 * time.Second, 0, waypoints.Flying},
		{20000 * time.Second, 0, waypoints.Flying},
		{41000*time.Second - 1, 0, waypoints.Flying},
		{41000 * time.Second, 0, waypoints.Holding},
		{41250 * time.Second, 0, waypoints.Holding},
		{41500*time.Second - 1, 0, waypoints.Holding},
		{41500 * time.Second, 1, waypoints.Flying},
		{81500 * time.Second, 1, waypoints.Flying},
		{81500*time.Second + 1, 1, waypoints.After}} {
		partOf(test, track, row.at, row.index, row.part)
	}
	state, in := track.At(41250 * time.Second)
	nearState(test, "in the hold", state, maths.V(0, 0, -earthEquatorial),
		maths.Vec{}, maths.Orientation{X: maths.V(0, -1, 0),
			Y: maths.V(0, 0, -1), Z: maths.V(1, 0, 0)})
	if in.Name() != "earth surface" {
		test.Errorf("the hold is said in %q", in.Name())
	}
}

// TestWithNoHoldTheNextLegBeginsAtTheInstantTheLastEnds
//
//	tests: Route.Track, Track.Leg, Track.At
//	behaviour: with no hold the next leg begins on arrival, still moving, and the track is never holding
//	anti-test of: TestAHoldBetweenTwoLegsHoldsTheVehicleAtRestAtTheWaypoint
//	added: 2026-12-15
//
// The same route with the hold at nought and the last waypoint at
// 81000, so the legs are the same 40000 seconds. At 41000 seconds the
// vehicle is in leg 1 already, flying at the speed that takes it
// 250.1889 metres a second, and not at rest.
func TestWithNoHoldTheNextLegBeginsAtTheInstantTheLastEnds(test *testing.T) {
	track := trackOf(test, holdRoute(test, 0, 81000*time.Second))
	partOf(test, track, 41000*time.Second-1, 0, waypoints.Flying)
	partOf(test, track, 41000*time.Second, 1, waypoints.Flying)
	partOf(test, track, 41000*time.Second+1, 1, waypoints.Flying)
	state, _ := track.At(41000 * time.Second)
	nearNumber(test, "speed", state.Velocity.Len(), quarterGirth/40000,
		speedWithin)
	if track.End() != 81000*time.Second {
		test.Errorf("the track ends at %v, want 81000s", track.End())
	}
}

// TestBeforeItsStartATrackIsAtItsFirstStateAndAfterItsEndAtItsLast
//
//	tests: Route.Track, Track.Leg, Track.At
//	behaviour: before the start the track is at the first place, after the end at the last, at rest, saying which
//	added: 2026-12-15
//
// A quarter of the equator east leaving at 1000 seconds. Before, at 500
// seconds, the vehicle waits at (a, 0, 0); after, an hour past the end,
// it stays at (0, 0, -a). Neither is moving: it holds.
func TestBeforeItsStartATrackIsAtItsFirstStateAndAfterItsEndAtItsLast(
	test *testing.T) {
	route := routeOf([]waypoints.Waypoint{onEarth(test, "start", 0, 0, 0),
		onEarth(test, "finish", 0, 90, 0)}, waypoints.Surface{Speed: flightSpeed})
	route.Starts = 1000 * time.Second
	track := trackOf(test, route)
	nearDuration(test, "end", track.End(), 1000*time.Second+quarterTime)
	partOf(test, track, 500*time.Second, 0, waypoints.Before)
	before, in := track.At(500 * time.Second)
	nearVec(test, "before: place", before.Place, maths.V(earthEquatorial, 0, 0),
		placeWithin)
	nearVec(test, "before: velocity", before.Velocity, maths.Vec{}, speedWithin)
	if in.Name() != "earth surface" {
		test.Errorf("before the start the frame is %q", in.Name())
	}
	later := track.End() + time.Hour
	partOf(test, track, later, 0, waypoints.After)
	after, _ := track.At(later)
	nearVec(test, "after: place", after.Place, maths.V(0, 0, -earthEquatorial),
		placeWithin)
	nearVec(test, "after: velocity", after.Velocity, maths.Vec{}, speedWithin)
}

// TestAtTheStartAndTheEndATrackIsFlyingNotHeld
//
//	tests: Route.Track, Track.Leg, Track.At
//	behaviour: at its start and at its end instants the track is flying, at the speed of the leg
//	anti-test of: TestBeforeItsStartATrackIsAtItsFirstStateAndAfterItsEndAtItsLast
//	added: 2026-12-15
//
// At the start the vehicle is at (a, 0, 0) moving at (0, 0, -250); at the
// end, with no hold, at (0, 0, -a) moving at (-250, 0, 0).
func TestAtTheStartAndTheEndATrackIsFlyingNotHeld(test *testing.T) {
	route := routeOf([]waypoints.Waypoint{onEarth(test, "start", 0, 0, 0),
		onEarth(test, "finish", 0, 90, 0)}, waypoints.Surface{Speed: flightSpeed})
	route.Starts = 1000 * time.Second
	track := trackOf(test, route)
	partOf(test, track, track.Start(), 0, waypoints.Flying)
	partOf(test, track, track.End(), 0, waypoints.Flying)
	start, _ := track.At(track.Start())
	nearVec(test, "start velocity", start.Velocity,
		maths.V(0, 0, -flightSpeed), speedWithin)
	end, _ := track.At(track.End())
	nearVec(test, "end place", end.Place, maths.V(0, 0, -earthEquatorial),
		placeWithin)
	nearVec(test, "end velocity", end.Velocity, maths.V(-flightSpeed, 0, 0),
		speedWithin)
}

// TestATrackStartsWhenTheVehicleLeavesAndEndsAfterTheLastHold
//
//	tests: Route.Track, Track.Start, Track.End, Track.Legs
//	behaviour: Start is the leaving time whatever the first hold, End includes the last hold, Legs counts legs
//	added: 2026-12-15
//
// Leaving at 1000 seconds, reaching 90 east at 2000 and holding 100,
// reaching 180 east at 5000 and holding 60: the track ends at 5060. The
// first waypoint's hold of 500 seconds is the wait before the vehicle
// leaves, which Starts has said is over: it moves nothing.
func TestATrackStartsWhenTheVehicleLeavesAndEndsAfterTheLastHold(
	test *testing.T) {
	first := onEarth(test, "first", 0, 0, 0)
	first.Hold = 500 * time.Second
	second := onEarth(test, "second", 0, 90, 0)
	second.Timed, second.When, second.Hold = true, 2000*time.Second,
		100*time.Second
	third := onEarth(test, "third", 0, 180, 0)
	third.Timed, third.When, third.Hold = true, 5000*time.Second,
		60*time.Second
	route := routeOf([]waypoints.Waypoint{first, second, third},
		waypoints.Surface{}, waypoints.Surface{})
	route.Starts = 1000 * time.Second
	track := trackOf(test, route)
	if track.Start() != 1000*time.Second || track.End() != 5060*time.Second ||
		track.Legs() != 2 {
		test.Errorf("start %v, end %v, legs %d, want 1000s, 5060s, 2",
			track.Start(), track.End(), track.Legs())
	}
}

// TestATrackWithNoHoldEndsOnArrivalAndCountsLegsNotWaypoints
//
//	tests: Route.Track, Track.Start, Track.End, Track.Legs
//	behaviour: with no holds End is the last arrival, and two waypoints are one leg
//	anti-test of: TestATrackStartsWhenTheVehicleLeavesAndEndsAfterTheLastHold
//	added: 2026-12-15
func TestATrackWithNoHoldEndsOnArrivalAndCountsLegsNotWaypoints(
	test *testing.T) {
	finish := onEarth(test, "finish", 0, 90, 0)
	finish.Timed, finish.When = true, 5000*time.Second
	route := routeOf([]waypoints.Waypoint{onEarth(test, "start", 0, 0, 0),
		finish}, waypoints.Surface{})
	route.Starts = 1000 * time.Second
	track := trackOf(test, route)
	if track.Start() != 1000*time.Second || track.End() != 5000*time.Second ||
		track.Legs() != 1 {
		test.Errorf("start %v, end %v, legs %d, want 1000s, 5000s, 1",
			track.Start(), track.End(), track.Legs())
	}
}

// TestATrackSaysWhereItIsInTheInertialFrameAddingTheGroundsSpeed
//
//	tests: Route.Track, Track.In
//	behaviour: in the inertial frame, four hours in, an eastbound vehicle moves the ground's speed faster
//	added: 2026-12-15
//
// Leaving at four hours at 200 metres a second along the equator east
// from longitude nought. The Earth has turned t = 1.05006456 radians,
// so the place (a, 0, 0) is at (a cos t, 0, -a sin t) in the inertial
// frame. East there is (-sin t, 0, -cos t), and the vehicle's 200 is
// along it, with the ground's own 465.101084898 along it as well:
//
// 665.101084898 times (-sin t, 0, -cos t). The vehicle's up is the
// place's direction, (cos t, 0, -sin t).
func TestATrackSaysWhereItIsInTheInertialFrameAddingTheGroundsSpeed(
	test *testing.T) {
	route := routeOf([]waypoints.Waypoint{onEarth(test, "start", 0, 0, 0),
		onEarth(test, "finish", 0, 90, 0)}, waypoints.Surface{Speed: 200})
	route.Starts = sixthOfADay
	track := trackOf(test, route)
	state, err := track.In(sixthOfADay, inertialOf(test, frame.Earth()))
	accepted(test, "in", err)
	nearVec(test, "place", state.Place, maths.V(earthEquatorial*cosSixth, 0,
		-earthEquatorial*sinSixth), placeWithin)
	nearVec(test, "velocity", state.Velocity, maths.V(
		-(200+groundSpeed)*sinSixth, 0, -(200+groundSpeed)*cosSixth),
		speedWithin)
	nearVec(test, "up", state.Facing.Y, maths.V(cosSixth, 0, -sinSixth),
		unitWithin)
}

// TestATrackInItsOwnFrameIsTheStateItWasFlownAs
//
//	tests: Route.Track, Track.In, Track.At
//	behaviour: In the leg's own frame gives At's state, with no ground speed added
//	anti-test of: TestATrackSaysWhereItIsInTheInertialFrameAddingTheGroundsSpeed
//	added: 2026-12-15
func TestATrackInItsOwnFrameIsTheStateItWasFlownAs(test *testing.T) {
	route := routeOf([]waypoints.Waypoint{onEarth(test, "start", 0, 0, 0),
		onEarth(test, "finish", 0, 90, 0)}, waypoints.Surface{Speed: 200})
	route.Starts = sixthOfADay
	track := trackOf(test, route)
	flown, in := track.At(sixthOfADay)
	got, err := track.In(sixthOfADay, in)
	accepted(test, "in", err)
	if got != flown {
		test.Errorf("In the leg's frame the state is %v, At gave %v", got, flown)
	}
	nearVec(test, "velocity", got.Velocity, maths.V(0, 0, -200), speedWithin)
}

// TestATrackSaysWhereItIsInAFrameStandingInItsOwn
//
//	tests: Route.Track, Track.In
//	behaviour: In a hand-written frame that stands unmoved in the leg's frame the state is the leg's
//	added: 2026-12-15
func TestATrackSaysWhereItIsInAFrameStandingInItsOwn(test *testing.T) {
	route := routeOf([]waypoints.Waypoint{onEarth(test, "start", 0, 0, 0),
		onEarth(test, "finish", 0, 90, 0)}, waypoints.Surface{Speed: 200})
	track := trackOf(test, route)
	flown, in := track.At(track.End() / 2)
	got, err := track.In(track.End()/2, handFrame{name: "near", parent: in})
	accepted(test, "in", err)
	if got != flown {
		test.Errorf("in the near frame the state is %v, want %v", got, flown)
	}
}

// TestATrackRefusesToSayWhereItIsInAFrameSharingNothingWithItsOwn
//
//	tests: Route.Track, Track.In
//	behaviour: In a frame with no ancestor in common with the leg's frame is an ErrRoute
//	anti-test of: TestATrackSaysWhereItIsInAFrameStandingInItsOwn
//	added: 2026-12-15
func TestATrackRefusesToSayWhereItIsInAFrameSharingNothingWithItsOwn(
	test *testing.T) {
	route := routeOf([]waypoints.Waypoint{onEarth(test, "start", 0, 0, 0),
		onEarth(test, "finish", 0, 90, 0)}, waypoints.Surface{Speed: 200})
	track := trackOf(test, route)
	got, err := track.In(track.End()/2, handFrame{name: "apart"})
	refusedWith(test, "a frame apart", err, "apart")
	if got != (frame.State{}) {
		test.Errorf("a state came with the refusal: %v", got)
	}
}

// TestARegimeIsHandedTheLegsPlaceInTheRouteTheEpochTheFieldAndTheEnvelope
//
//	tests: Route.Track
//	behaviour: each regime gets its leg's number, leaving time, start, waypoint, epoch, envelope and field
//	added: 2026-12-15
//
// A route leaving at 7 seconds, of two ten second legs and a hold of 100
// seconds at the middle waypoint: leg 0 leaves at 7, leg 1 at 7 plus 10
// plus 100, 117. The first starts at rest at the first waypoint; the
// second at the middle waypoint, which the first leg ended at, at rest
// since the vehicle held there. Each is said in the first leg's frame.
func TestARegimeIsHandedTheLegsPlaceInTheRouteTheEpochTheFieldAndTheEnvelope(
	test *testing.T) {
	local := localOf(test, frame.Earth(), deg(0, 0, 0))
	var plans []waypoints.Plan
	line := lineRegime{taking: 10 * time.Second, log: &plans}
	epoch := waypoints.Epoch{At: time.Date(2026, 12, 15, 0, 0, 0, 0, time.UTC)}
	envelope := waypoints.Envelope{Speed: 300, Climb: 20}
	field := thinAir{density: 1.2, sound: 340}
	route := waypoints.Route{Name: "voyage", Epoch: &epoch,
		Starts: 7 * time.Second, Envelope: envelope, Field: field,
		Points: []waypoints.Waypoint{{Name: "a", In: local},
			{Name: "b", In: local, Place: maths.V(600, 250, 0),
				Hold: 100 * time.Second},
			{Name: "c", In: local, Place: maths.V(1200, 500, 0)}},
		Legs: []waypoints.Regime{line, line}}
	trackOf(test, route)
	if len(plans) != 2 {
		test.Fatalf("the regimes were handed %d plans, want 2", len(plans))
	}
	for index, row := range []struct {
		leaves time.Duration
		start  maths.Vec
		to     string
	}{{7 * time.Second, maths.Vec{}, "b"},
		{117 * time.Second, maths.V(600, 250, 0), "c"}} {
		plan := plans[index]
		if plan.Index != index || plan.Leaves != row.leaves ||
			plan.To.Name != row.to || plan.Epoch != &epoch ||
			plan.Envelope != envelope || plan.Field != waypoints.Field(field) {
			test.Errorf("plan %d is %+v", index, plan)
		}
		nearVec(test, "start place", plan.From.Place, row.start, placeWithin)
		nearVec(test, "start velocity", plan.From.Velocity, maths.Vec{},
			speedWithin)
		if plan.In == nil || plan.In.Name() != local.Name() {
			test.Errorf("plan %d is said in %v", index, plan.In)
		}
	}
}

// TestARegimeAfterNoHoldStartsMovingAndGetsNoEpochAndTheEmptyField
//
//	tests: Route.Track
//	behaviour: with no hold the next leg starts moving, and a route with no epoch or field gives nil and Empty
//	anti-test of: TestARegimeIsHandedTheLegsPlaceInTheRouteTheEpochTheFieldAndTheEnvelope
//	added: 2026-12-15
//
// The first leg takes ten seconds along (600, 250, 0), at (60, 25, 0) a
// second, and the second leg starts in that state at 17 seconds, with
// nothing to take its velocity off.
func TestARegimeAfterNoHoldStartsMovingAndGetsNoEpochAndTheEmptyField(
	test *testing.T) {
	local := localOf(test, frame.Earth(), deg(0, 0, 0))
	var plans []waypoints.Plan
	line := lineRegime{taking: 10 * time.Second, log: &plans}
	trackOf(test, waypoints.Route{Name: "voyage", Points: []waypoints.Waypoint{
		{Name: "a", In: local}, {Name: "b", In: local, Place: maths.V(600, 250, 0)},
		{Name: "c", In: local, Place: maths.V(1200, 500, 0)}},
		Legs: []waypoints.Regime{line, line}})
	if len(plans) != 2 {
		test.Fatalf("the regimes were handed %d plans, want 2", len(plans))
	}
	if plans[1].Leaves != 10*time.Second {
		test.Errorf("leg 1 leaves at %v, want 10s", plans[1].Leaves)
	}
	nearVec(test, "start velocity", plans[1].From.Velocity,
		maths.V(60, 25, 0), speedWithin)
	for index, plan := range plans {
		_, empty := plan.Field.(waypoints.Empty)
		if plan.Epoch != nil || !empty {
			test.Errorf("plan %d has the epoch %v and the field %v", index,
				plan.Epoch, plan.Field)
		}
	}
}

// facingOf is the facing the first leg of a route is started with: the
// first plan a recording regime is handed. The route has two waypoints,
// the second a place away from the first in the same frame.
func facingOf(test *testing.T, first waypoints.Waypoint,
	starts time.Duration) maths.Orientation {
	test.Helper()
	second := first
	second.Name, second.Headed = "second", false
	second.Place = first.Place.Add(maths.V(1000, 0, 0))
	var plans []waypoints.Plan
	route := routeOf([]waypoints.Waypoint{first, second},
		lineRegime{taking: time.Second, log: &plans})
	route.Starts = starts
	trackOf(test, route)
	return plans[0].From.Facing
}

// TestTheFirstLegStartsFacingItsWaypointsHeadingLevelWithUpAwayFromTheBody
//
//	tests: Route.Track
//	behaviour: a headed first waypoint is faced due east, level, in the surface frame and in the inertial frame
//	added: 2026-12-15
//
// Headed east, 90 degrees, at (a, 0, 0): looking along east, (0, 0, -1),
// with up (1, 0, 0), the right hand, east crossed with up, is (0, -1, 0)
// and the z arrow, behind, (0, 0, 1). In the inertial frame four hours
// later, with the same place on the ground, everything is turned by the
// Earth's 1.05006456 radians about y: place (a cos t, 0, -a sin t),
// looking along (-sin t, 0, -cos t), up (cos t, 0, -sin t), right hand
//
// (0, -1, 0) still, the pole's side, and the arrow behind (sin t, 0,
// cos t).
func TestTheFirstLegStartsFacingItsWaypointsHeadingLevelWithUpAwayFromTheBody(
	test *testing.T) {
	headed := onEarth(test, "first", 0, 0, 0)
	headed.Headed, headed.Heading = true, math.Pi/2
	nearTurn(test, "surface frame", facingOf(test, headed, 0), maths.Orientation{
		X: maths.V(0, -1, 0), Y: maths.XAxis, Z: maths.ZAxis}, unitWithin)
	inertial := waypoints.Waypoint{Name: "first", In: inertialOf(test,
		frame.Earth()), Place: maths.V(earthEquatorial*cosSixth, 0,
		-earthEquatorial*sinSixth), Headed: true, Heading: math.Pi / 2}
	nearTurn(test, "inertial frame", facingOf(test, inertial, sixthOfADay),
		maths.Orientation{X: maths.V(0, -1, 0), Y: maths.V(cosSixth, 0, -sinSixth),
			Z: maths.V(sinSixth, 0, cosSixth)}, unitWithin)
}

// TestTheFirstLegStartsFacingNorthWhenItsWaypointIsNotHeaded
//
//	tests: Route.Track
//	behaviour: a first waypoint that is not headed is faced north, as one headed 0, level, up away from the body
//	anti-test of: TestTheFirstLegStartsFacingItsWaypointsHeadingLevelWithUpAwayFromTheBody
//	added: 2026-12-15
//
// At (a, 0, 0) north is (0, 1, 0), up is (1, 0, 0), the right hand, north
// crossed with up, is east, (0, 0, -1), and the arrow behind, south, is
// (0, -1, 0).
func TestTheFirstLegStartsFacingNorthWhenItsWaypointIsNotHeaded(
	test *testing.T) {
	north := maths.Orientation{X: maths.V(0, 0, -1), Y: maths.XAxis,
		Z: maths.V(0, -1, 0)}
	plain := onEarth(test, "first", 0, 0, 0)
	nearTurn(test, "not headed", facingOf(test, plain, 0), north, unitWithin)
	plain.Headed = true
	nearTurn(test, "headed nought", facingOf(test, plain, 0), north, unitWithin)
}

// TestARegimeAWriterMakesFliesThroughTheRouteLikeThePackagesOwn
//
//	tests: Route.Track, Track.Leg, Track.At, Track.Speed
//	behaviour: a hand-written regime's leg is run, timed and read by the track, and a Surface leg follows it
//	added: 2026-12-15
//
// A straight line east in a Local frame, 1200 metres in 10 seconds, then
// a Surface leg to 90 east on the equator at 250 metres a second. The
// line's end is where its place is carried to in the surface frame:
//
// the Local frame's origin is (a, 0, 0) and east is minus z, so
// (a, 0, -1200). The Surface leg is from there to the quarter turn, a
// quarter girth less the 1200 metres of surface already travelled, which
// on the mean radius's sphere is 1200 times 6371008.77 over 6378137, 1198.659
// metres, so it ends at 10 seconds plus 10006358.517 over 250,
// 40035.43 seconds.
func TestARegimeAWriterMakesFliesThroughTheRouteLikeThePackagesOwn(
	test *testing.T) {
	local := localOf(test, frame.Earth(), deg(0, 0, 0))
	track := trackOf(test, routeOf([]waypoints.Waypoint{
		{Name: "origin", In: local},
		{Name: "line end", In: local, Place: maths.V(1200, 0, 0)},
		onEarth(test, "quarter", 0, 90, 0)},
		lineRegime{taking: 10 * time.Second}, waypoints.Surface{Speed: flightSpeed}))
	nearDuration(test, "end", track.End(), 10*time.Second+
		seconds((quarterGirth-earthMeanRadius*1200/earthEquatorial)/flightSpeed))
	partOf(test, track, 5*time.Second, 0, waypoints.Flying)
	partOf(test, track, 10*time.Second, 1, waypoints.Flying)
	middle, in := track.At(5 * time.Second)
	nearVec(test, "line place", middle.Place, maths.V(600, 0, 0), placeWithin)
	if in.Name() != local.Name() {
		test.Errorf("the line is said in %q, want %q", in.Name(), local.Name())
	}
	nearNumber(test, "line speed", track.Speed(5*time.Second), 120, speedWithin)
	joined, in := track.At(10 * time.Second)
	nearVec(test, "joint", joined.Place, maths.V(earthEquatorial, 0, -1200),
		placeWithin)
	if in.Name() != "earth surface" {
		test.Errorf("the second leg is said in %q", in.Name())
	}
	nearNumber(test, "surface speed", track.Speed(20*time.Second), flightSpeed,
		speedWithin)
}

// TestARegimeThatRefusesOrGivesNoLegFailsTheRouteNamingTheLeg
//
//	tests: Route.Track
//	behaviour: a regime's error, or no leg and no error, is an ErrRoute naming the leg, regime and waypoints
//	anti-test of: TestARegimeAWriterMakesFliesThroughTheRouteLikeThePackagesOwn
//	added: 2026-12-15
//
// The regime's own error is still found inside the route's.
func TestARegimeThatRefusesOrGivesNoLegFailsTheRouteNamingTheLeg(
	test *testing.T) {
	points := []waypoints.Waypoint{onEarth(test, "here", 0, 0, 0),
		onEarth(test, "there", 0, 90, 0), onEarth(test, "yonder", 0, 180, 0)}
	for _, row := range []struct {
		what  string
		legs  []waypoints.Regime
		leg   string
		cause error
	}{{"an error", []waypoints.Regime{waypoints.Surface{Speed: flightSpeed},
		failingRegime{err: errMine}}, "leg 1", errMine},
		{"no leg and no error", []waypoints.Regime{failingRegime{},
			waypoints.Surface{Speed: flightSpeed}}, "leg 0", nil}} {
		track, err := routeOf(points, row.legs...).Track()
		refusedWith(test, row.what, err, "voyage", row.leg, "failing")
		if track != nil {
			test.Errorf("%s: a track came with the refusal", row.what)
		}
		if row.cause != nil && !errors.Is(err, row.cause) {
			test.Errorf("%s: %v does not wrap %v", row.what, err, row.cause)
		}
	}
	_, err := routeOf(points, failingRegime{err: errMine},
		waypoints.Surface{}).Track()
	refusedWith(test, "the waypoints", err, "here", "there")
}

// TestARouteOfTwoWaypointsAndOneRegimeIsWorkedOut
//
//	tests: Route.Track
//	behaviour: two waypoints and one regime make a track of one leg, from the first leaving time
//	added: 2026-12-15
func TestARouteOfTwoWaypointsAndOneRegimeIsWorkedOut(test *testing.T) {
	route := routeOf([]waypoints.Waypoint{onEarth(test, "start", 0, 0, 0),
		onEarth(test, "finish", 0, 90, 0)}, waypoints.Surface{Speed: flightSpeed})
	route.Starts = 3 * time.Second
	track := trackOf(test, route)
	if track.Legs() != 1 || track.Start() != 3*time.Second {
		test.Errorf("legs %d, start %v", track.Legs(), track.Start())
	}
}

// TestARouteMissingSomethingItNeedsIsRefusedNamingIt
//
//	tests: Route.Track
//	behaviour: too few waypoints, the wrong number of regimes, a missing frame or regime, or a bad place is refused
//	anti-test of: TestARouteOfTwoWaypointsAndOneRegimeIsWorkedOut
//	added: 2026-12-15
//
// Each row changes one thing from the accepted route above.
func TestARouteMissingSomethingItNeedsIsRefusedNamingIt(test *testing.T) {
	good := onEarth(test, "good", 0, 0, 0)
	other := onEarth(test, "other", 0, 90, 0)
	surface := waypoints.Surface{Speed: flightSpeed}
	at := func(name string, place maths.Vec, hold time.Duration) waypoints.Waypoint {
		return waypoints.Waypoint{Name: name, In: good.In, Place: place,
			Hold: hold}
	}
	for _, row := range []struct {
		what   string
		points []waypoints.Waypoint
		legs   []waypoints.Regime
		word   string
	}{{"no waypoints", nil, nil, "voyage"},
		{"one waypoint", []waypoints.Waypoint{good}, nil, "voyage"},
		{"a regime too few", []waypoints.Waypoint{good, other, good},
			[]waypoints.Regime{surface}, "voyage"},
		{"a regime too many", []waypoints.Waypoint{good, other},
			[]waypoints.Regime{surface, surface}, "voyage"},
		{"a waypoint with no frame", []waypoints.Waypoint{{Name: "nowhere"}, good},
			[]waypoints.Regime{surface}, "nowhere"},
		{"a place that is no number", []waypoints.Waypoint{good,
			at("lost", maths.V(math.NaN(), 0, 0), 0)},
			[]waypoints.Regime{surface}, "lost"},
		{"a place that is infinite", []waypoints.Waypoint{good,
			at("far", maths.V(0, math.Inf(-1), 0), 0)},
			[]waypoints.Regime{surface}, "far"},
		{"a hold below nought", []waypoints.Waypoint{good,
			at("late", good.Place, -time.Second)},
			[]waypoints.Regime{surface}, "late"},
		{"a regime that is nil", []waypoints.Waypoint{good, other},
			[]waypoints.Regime{nil}, "leg 0"}} {
		track, err := routeOf(row.points, row.legs...).Track()
		refusedWith(test, row.what, err, "voyage", row.word)
		if track != nil {
			test.Errorf("%s: a track came with the refusal", row.what)
		}
	}
}

// The facings the hand-written lines fly with, worked by hand in a Local
// frame, whose x is east, y up and z south. Looking east and level, the
// forward arrow, minus z of the vehicle, is +x, the right hand is south,
// +z, and up is y. A pitch up of 30 degrees is a turn of the vehicle about
// its own x, and a bank with the right side down of 20 degrees a turn
// about its own z, the other way round: after both the forward arrow
//
// is (0.8660254, 0.5, 0), the right hand (0.1710101, -0.2961981, 0.9396926)
// and the vehicle's up (-0.4698463, 0.8137977, 0.3420201). Picked by the
// waypoints work, 2026-12-15, as angles that no mix of the arrows' signs
// can be mistaken for another.
var (
	// eastLevel faces east, level.
	eastLevel = maths.Orientation{X: maths.V(0, 0, 1), Y: maths.V(0, 1, 0),
		Z: maths.V(-1, 0, 0)}

	// climbingEast is eastLevel pitched up 30 degrees and banked with the
	// right side down 20 degrees.
	climbingEast = eastLevel.Then(maths.Rotation(maths.XAxis, 30*maths.Degree)).
			Then(maths.Rotation(maths.ZAxis, -20*maths.Degree))

	// westLevel faces west, level: the right hand is north, minus z.
	westLevel = maths.Orientation{X: maths.V(0, 0, -1), Y: maths.V(0, 1, 0),
		Z: maths.V(1, 0, 0)}

	// divingWest is westLevel pitched down 30 degrees and banked with the
	// left side down 20 degrees.
	divingWest = westLevel.Then(maths.Rotation(maths.XAxis, -30*maths.Degree)).
			Then(maths.Rotation(maths.ZAxis, 20*maths.Degree))
)

// lineTrack is the track of a hand-written line, ten seconds long, from
// one place to another in a frame, with the facing given, in air of 340
// metres a second.
func lineTrack(test *testing.T, in frame.Frame, from, to maths.Vec,
	facing maths.Orientation) *waypoints.Track {
	test.Helper()
	route := routeOf([]waypoints.Waypoint{{Name: "from", In: in, Place: from},
		{Name: "to", In: in, Place: to}},
		lineRegime{taking: 10 * time.Second, facing: facing})
	route.Field = thinAir{density: 1.2, sound: 340}
	return trackOf(test, route)
}

// TestAHandWrittenClimbAndBankAreReadAsSpeedHeightHeadingPitchAndRoll
//
//	tests: Track.Speed, Track.Height, Track.Climb, Track.Heading, Track.HeadingDegrees, Track.PitchDegrees, Track.RollDegrees
//	behaviour: a line east, up and banked, in a Local frame, reads 130 m/s, 250 high, 90, 30 and 20 degrees
//	added: 2026-12-15
//
// The line is 1200 metres east and 500 up in ten seconds, velocity (120,
// 50, 0): 5, 12, 13 make the speed 130 exactly. Half way, at five
// seconds, it is 600 east and 250 up, 250 metres high plus the Earth's
// fall away from the flat plane, 600 squared over twice the radius,
// 0.028. Its climb is 50, plus 120 times the 9.4e-5 radians the vertical
// has turned, 0.011. Its heading is east, a quarter turn, 90 degrees,
//
// exactly, since the place stays on the equator. Its facing is the one
// worked above: a pitch of 30 degrees and a roll of 20, each given
// 0.0054 degrees by the turn of the vertical, less than the tolerance.
func TestAHandWrittenClimbAndBankAreReadAsSpeedHeightHeadingPitchAndRoll(
	test *testing.T) {
	local := localOf(test, frame.Earth(), deg(0, 0, 0))
	track := lineTrack(test, local, maths.Vec{}, maths.V(1200, 500, 0),
		climbingEast)
	at := 5 * time.Second
	nearNumber(test, "speed", track.Speed(at), 130, unitWithin)
	nearNumber(test, "height", track.Height(at), 250, curveHeight)
	nearNumber(test, "climb", track.Climb(at), 50, curveSpeed)
	nearAngle(test, "heading", track.Heading(at), math.Pi/2, unitWithin)
	nearNumber(test, "heading in degrees", track.HeadingDegrees(at), 90,
		unitWithin)
	nearNumber(test, "pitch", track.PitchDegrees(at), 30, curveDegrees)
	nearNumber(test, "roll", track.RollDegrees(at), 20, curveDegrees)
}

// TestAHandWrittenDiveWestBankedLeftReadsTheOtherSigns
//
//	tests: Track.Speed, Track.Height, Track.Climb, Track.Heading, Track.HeadingDegrees, Track.PitchDegrees, Track.RollDegrees
//	behaviour: a line west, down and banked the other way reads 270 degrees, pitch -30, roll -20, climb -50
//	anti-test of: TestAHandWrittenClimbAndBankAreReadAsSpeedHeightHeadingPitchAndRoll
//	added: 2026-12-15
//
// From 500 up to the ground 1200 metres west in ten seconds: velocity
// (-120, -50, 0), speed 130, 250 high half way, climbing at minus 50,
// heading west, three quarters of a turn, 270 degrees, nose down 30,
// left side down 20, so a roll of minus 20.
func TestAHandWrittenDiveWestBankedLeftReadsTheOtherSigns(test *testing.T) {
	local := localOf(test, frame.Earth(), deg(0, 0, 0))
	track := lineTrack(test, local, maths.V(0, 500, 0), maths.V(-1200, 0, 0),
		divingWest)
	at := 5 * time.Second
	nearNumber(test, "speed", track.Speed(at), 130, unitWithin)
	nearNumber(test, "height", track.Height(at), 250, curveHeight)
	nearNumber(test, "climb", track.Climb(at), -50, curveSpeed)
	nearAngle(test, "heading", track.Heading(at), 3*math.Pi/2, unitWithin)
	nearNumber(test, "heading in degrees", track.HeadingDegrees(at), 270,
		unitWithin)
	nearNumber(test, "pitch", track.PitchDegrees(at), -30, curveDegrees)
	nearNumber(test, "roll", track.RollDegrees(at), -20, curveDegrees)
}

// TestAVehicleInAFrameOnNoBodyHasNoHeightOrHeadingAndLevelIsItsOwnUp
//
//	tests: Route.Track, Track.Speed, Track.Height, Track.Climb, Track.Heading, Track.PitchDegrees, Track.RollDegrees, Track.Mach
//	behaviour: in a frame on no body, or with a state that cannot be carried, height, climb and heading are nought
//	added: 2026-12-15
//
// The line of the test above in a hand-written root frame, and again in
// a Local frame with a facing that is no number, which cannot be carried
// to the surface frame and is read as in a frame of its own. The first is
// read with its own axes as a local frame's: y up, x east, so its pitch
// is 30 and its roll 20 exactly, as the flat plane has no curve; the
// speed is 130 and Mach, in air of 340, 130 over 340, 0.382353. A first
//
// waypoint headed east is faced looking along +x. The second has no
// ground to read against, so reads nothing but the speed and Mach.
func TestAVehicleInAFrameOnNoBodyHasNoHeightOrHeadingAndLevelIsItsOwnUp(
	test *testing.T) {
	plain := handFrame{name: "plain"}
	track := lineTrack(test, plain, maths.Vec{}, maths.V(1200, 500, 0),
		climbingEast)
	unreadable := maths.V(math.NaN(), 0, 0)
	adrift := lineTrack(test, localOf(test, frame.Earth(), deg(0, 0, 0)),
		maths.Vec{}, maths.V(1200, 500, 0), maths.Orientation{X: unreadable,
			Y: maths.YAxis, Z: maths.ZAxis})
	at := 5 * time.Second
	for _, row := range []struct {
		what   string
		track  *waypoints.Track
		angles bool
	}{{"a frame on no body", track, true},
		{"a state that cannot be carried", adrift, false}} {
		nearNumber(test, row.what+": speed", row.track.Speed(at), 130, unitWithin)
		nearNumber(test, row.what+": height", row.track.Height(at), 0, 0)
		nearNumber(test, row.what+": climb", row.track.Climb(at), 0, 0)
		nearNumber(test, row.what+": heading", row.track.Heading(at), 0, 0)
		nearNumber(test, row.what+": heading degrees",
			row.track.HeadingDegrees(at), 0, 0)
		if row.angles {
			nearNumber(test, row.what+": pitch", row.track.PitchDegrees(at), 30,
				unitWithin)
			nearNumber(test, row.what+": roll", row.track.RollDegrees(at), 20,
				unitWithin)
		}
		mach, there := row.track.Mach(at)
		nearNumber(test, row.what+": mach", mach, 130.0/340, unitWithin)
		if !there {
			test.Errorf("%s: there is no air", row.what)
		}
	}
	headed := waypoints.Waypoint{Name: "from", In: plain, Headed: true,
		Heading: math.Pi / 2}
	nearTurn(test, "headed in a plain frame", facingOf(test, headed, 0),
		eastLevel, unitWithin)
}

// TestTheSameLineInALocalFrameReadsAHeadingAHeightAndAClimb
//
//	tests: Route.Track, Track.Height, Track.Climb, Track.Heading
//	behaviour: the line of the plain frame flown in a Local frame has a heading of 90, a height and a climb
//	anti-test of: TestAVehicleInAFrameOnNoBodyHasNoHeightOrHeadingAndLevelIsItsOwnUp
//	added: 2026-12-15
//
// A headed first waypoint at a Local frame's origin, east, looks along
// +x as in the plain frame: east, level.
func TestTheSameLineInALocalFrameReadsAHeadingAHeightAndAClimb(
	test *testing.T) {
	local := localOf(test, frame.Earth(), deg(0, 0, 0))
	track := lineTrack(test, local, maths.Vec{}, maths.V(1200, 500, 0),
		climbingEast)
	at := 5 * time.Second
	nearAngle(test, "heading", track.Heading(at), math.Pi/2, unitWithin)
	nearNumber(test, "height", track.Height(at), 250, curveHeight)
	nearNumber(test, "climb", track.Climb(at), 50, curveSpeed)
	headed := waypoints.Waypoint{Name: "from", In: local, Headed: true,
		Heading: math.Pi / 2}
	nearTurn(test, "headed in a local frame", facingOf(test, headed, 0),
		eastLevel, unitWithin)
}

// TestMachIsTheSpeedOverTheSpeedOfSoundWhereThereIsAir
//
//	tests: Route.Track, Track.Mach
//	behaviour: at 170 metres a second in air with sound at 340 the Mach number is a half, and there is air
//	added: 2026-12-15
//
// 170 over 340. The field is asked in the leg's own frame, the surface
// frame.
func TestMachIsTheSpeedOverTheSpeedOfSoundWhereThereIsAir(test *testing.T) {
	var asked []string
	route := routeOf([]waypoints.Waypoint{onEarth(test, "start", 0, 0, 0),
		onEarth(test, "finish", 0, 90, 0)}, waypoints.Surface{Speed: 170})
	route.Field = thinAir{density: 1.2, sound: 340, log: &asked}
	track := trackOf(test, route)
	mach, there := track.Mach(track.End() / 2)
	nearNumber(test, "mach", mach, 0.5, unitWithin)
	if !there {
		test.Errorf("there is no air")
	}
	if len(asked) == 0 || asked[len(asked)-1] != "earth surface" {
		test.Errorf("the air was asked in the frames %v", asked)
	}
}

// TestMachIsNoughtAndThereIsNoAirWithNoField
//
//	tests: Route.Track, Track.Mach
//	behaviour: with no field, or the empty one, Mach is nought and there is no air, at any speed
//	anti-test of: TestMachIsTheSpeedOverTheSpeedOfSoundWhereThereIsAir
//	added: 2026-12-15
func TestMachIsNoughtAndThereIsNoAirWithNoField(test *testing.T) {
	route := routeOf([]waypoints.Waypoint{onEarth(test, "start", 0, 0, 0),
		onEarth(test, "finish", 0, 90, 0)}, waypoints.Surface{Speed: 170})
	for _, field := range []waypoints.Field{nil, waypoints.Empty{}} {
		route.Field = field
		track := trackOf(test, route)
		if mach, there := track.Mach(track.End() / 2); mach != 0 || there {
			test.Errorf("with the field %v mach is %v, air %v", field, mach, there)
		}
	}
}

// TestMachTakesTheAirAsStandingStillOnItsBody
//
//	tests: Route.Track, Track.Mach
//	behaviour: a vehicle at rest in the inertial frame is moving through air at the ground's speed over 340
//	added: 2026-12-15
//
// At rest at (a, 0, 0) in the Earth's inertial frame, the ground under
// it, which the air turns with, goes past at 465.101084898 metres a second:
// over 340 is 1.367944.
func TestMachTakesTheAirAsStandingStillOnItsBody(test *testing.T) {
	inertial := inertialOf(test, frame.Earth())
	here := maths.V(earthEquatorial, 0, 0)
	track := lineTrack(test, inertial, here, here, eastLevel)
	mach, there := track.Mach(5 * time.Second)
	nearNumber(test, "mach", mach, groundSpeed/340, unitWithin)
	if !there {
		test.Errorf("there is no air")
	}
	nearNumber(test, "its own speed", track.Speed(5*time.Second), 0, unitWithin)
}

// TestMachOfAVehicleStillOnTheGroundIsNoughtThoughThereIsAir
//
//	tests: Route.Track, Track.Mach
//	behaviour: a vehicle at rest on the ground, in a Local frame, has a Mach number of nought, with air
//	anti-test of: TestMachTakesTheAirAsStandingStillOnItsBody
//	added: 2026-12-15
func TestMachOfAVehicleStillOnTheGroundIsNoughtThoughThereIsAir(
	test *testing.T) {
	local := localOf(test, frame.Earth(), deg(0, 0, 0))
	track := lineTrack(test, local, maths.Vec{}, maths.Vec{}, eastLevel)
	mach, there := track.Mach(5 * time.Second)
	nearNumber(test, "mach", mach, 0, unitWithin)
	if !there {
		test.Errorf("there is no air")
	}
}

// shortFlight is the track of a leg of a thousand metres east along the
// equator at a hundred metres a second, ten seconds.
func shortFlight(test *testing.T) *waypoints.Track {
	test.Helper()
	finish, err := waypoints.On(frame.Earth(), "finish",
		frame.Geodetic{Longitude: shortLeg / earthMeanRadius})
	accepted(test, "the finish", err)
	return trackOf(test, routeOf([]waypoints.Waypoint{
		onEarth(test, "start", 0, 0, 0), finish}, waypoints.Surface{Speed: 100}))
}

// TestMotionInALocalFrameStartsAtItsOriginAndFliesEastAlongX
//
//	tests: Track.Motion
//	behaviour: in a Local frame at the start the first pose is at the origin, and after the leg it is east of it
//	added: 2026-12-15
//
// A leg of 1000 metres on the sphere is a longitude of 1000 over
// 6371008.7714, L = 1.56961e-4 radians, which on the equator's 6378137
// metre radius is a sin L east, 1001.1189 metres, and a (1 - cos L)
// below the plane, 0.07857 metres: the length 1000, plus 0.11 per cent
// since the equatorial radius is longer than the mean, and the curve of the
// Earth. The vehicle's up leans east by L: (sin L, cos L, 0), looking
//
// along (cos L, -sin L, 0), with the right hand still south, (0, 0, 1)
// and the arrow behind (-cos L, sin L, 0). The first pose looks along the
// course too, east and level, which at the origin is the eastward facing
// (0, 0, 1), (0, 1, 0), (-1, 0, 0), the vehicle having been placed facing
// north and turned onto its course by the leg. The scale is one. Before the
// start and after the end it holds the first and the last pose.
func TestMotionInALocalFrameStartsAtItsOriginAndFliesEastAlongX(
	test *testing.T) {
	track := shortFlight(test)
	var motion thing.Motion
	motion, err := track.Motion(localOf(test, frame.Earth(), deg(0, 0, 0)))
	accepted(test, "motion", err)
	first := motion.At(track.Start())
	nearVec(test, "first origin", first.Origin, maths.Vec{}, placeWithin)
	nearTurn(test, "first facing", first.Orientation, eastLevel, unitWithin)
	length := shortLeg / earthMeanRadius
	last := motion.At(track.End())
	nearVec(test, "last origin", last.Origin, maths.V(
		earthEquatorial*math.Sin(length), -earthEquatorial*(1-math.Cos(length)),
		0), placeWithin)
	nearTurn(test, "last facing", last.Orientation, maths.Orientation{
		X: maths.V(0, 0, 1), Y: maths.V(math.Sin(length), math.Cos(length), 0),
		Z: maths.V(-math.Cos(length), math.Sin(length), 0)}, unitWithin)
	if first.Scale != 1 || last.Scale != 1 {
		test.Errorf("the scales are %v and %v, want 1", first.Scale, last.Scale)
	}
	if motion.At(track.Start()-time.Hour) != first ||
		motion.At(track.End()+time.Hour) != last {
		test.Errorf("the pose is not held before the start and after the end")
	}
}

// TestMotionIntoAFrameWithNothingInCommonIsRefused
//
//	tests: Track.Motion
//	behaviour: a world frame the first state cannot be carried to is an ErrRoute and gives no motion
//	anti-test of: TestMotionInALocalFrameStartsAtItsOriginAndFliesEastAlongX
//	added: 2026-12-15
//
// A hand-written frame that stands unmoved in the surface frame is the
// nearest accepted: the first pose is then the place itself, (a, 0, 0).
func TestMotionIntoAFrameWithNothingInCommonIsRefused(test *testing.T) {
	track := shortFlight(test)
	motion, err := track.Motion(handFrame{name: "apart"})
	refusedWith(test, "a frame apart", err, "apart")
	if motion != nil {
		test.Errorf("a motion came with the refusal: %v", motion)
	}
	near, err := track.Motion(handFrame{name: "near",
		parent: surfaceOf(test, frame.Earth())})
	accepted(test, "a frame standing in the surface frame", err)
	nearVec(test, "first origin", near.At(track.Start()).Origin,
		maths.V(earthEquatorial, 0, 0), placeWithin)
}

// TestMotionHoldsTheLastPoseItCouldCarryWhenALaterStateCannotBeCarried
//
//	tests: Track.Motion
//	behaviour: after a time the world frame refuses, the motion keeps the last pose it could carry
//	added: 2026-12-15
//
// The world refuses to carry in after five seconds. At four seconds the
// vehicle is 400 metres along; at eight, which cannot be carried, the
// pose is still the one for four seconds. A time that can be carried
// again moves it on, here two seconds, back.
func TestMotionHoldsTheLastPoseItCouldCarryWhenALaterStateCannotBeCarried(
	test *testing.T) {
	track := shortFlight(test)
	world := handFrame{name: "world", parent: surfaceOf(test, frame.Earth()),
		until: 5 * time.Second}
	motion, err := track.Motion(world)
	accepted(test, "motion", err)
	atFour := motion.At(4 * time.Second)
	if held := motion.At(8 * time.Second); held != atFour {
		test.Errorf("at 8s the pose is %v, want the last, %v", held, atFour)
	}
	if again := motion.At(2 * time.Second); again == atFour {
		test.Errorf("at 2s, which can be carried, the pose is still %v", again)
	}
}

// TestMotionBeforeTheWorldRefusesMovesWithTheVehicle
//
//	tests: Track.Motion
//	behaviour: before the world refuses poses move with the vehicle, and a first call after has only the first pose
//	anti-test of: TestMotionHoldsTheLastPoseItCouldCarryWhenALaterStateCannotBeCarried
//	added: 2026-12-15
//
// Two seconds at 100 metres a second along the equator is 200 metres of
// the sphere of the mean radius, a longitude of 200 over 6371008.7714,
// which on the equator's 6378137 metre radius is 200 times 1.0011188,
// 200.2238 metres. A motion asked first at a time that cannot be carried
// has only the first pose to hold.
func TestMotionBeforeTheWorldRefusesMovesWithTheVehicle(test *testing.T) {
	track := shortFlight(test)
	world := handFrame{name: "world", parent: surfaceOf(test, frame.Earth()),
		until: 5 * time.Second}
	motion, err := track.Motion(world)
	accepted(test, "motion", err)
	gap := motion.At(4 * time.Second).Origin.Sub(motion.At(2 * time.Second).Origin)
	nearNumber(test, "the poses are apart by", gap.Len(),
		200*earthEquatorial/earthMeanRadius, placeWithin)
	fresh, err := track.Motion(world)
	accepted(test, "a fresh motion", err)
	firstPose, err := track.Motion(world)
	accepted(test, "another", err)
	if held, first := fresh.At(8*time.Second), firstPose.At(track.Start()); held != first {
		test.Errorf("at 8s, with nothing carried, the pose is %v, want %v", held,
			first)
	}
}

// moonBase is a waypoint on the moon of the Earth, which hangs on a
// different body from the waypoints on the Earth.
func moonBase(test *testing.T) waypoints.Waypoint {
	test.Helper()
	moon := frame.Fixed{Called: "moon", MeanRadius: 1737400, Around: frame.Earth()}
	base, err := waypoints.On(moon, "base", deg(0, 23.5, 0))
	accepted(test, "the base", err)
	return base
}

// TestATransferIsRefusedAsUnbuiltNamingTheLegTheWaypointsAndTheBodies
//
//	tests: Route.Track, Transfer.Leg
//	behaviour: a Transfer leg is both ErrUnbuilt and ErrRoute, naming the leg, the waypoints and the two bodies
//	added: 2026-12-15
//
// A transfer from the Earth to the moon. A transfer asked of no plan at
// all is still refused as unbuilt, and does not panic.
func TestATransferIsRefusedAsUnbuiltNamingTheLegTheWaypointsAndTheBodies(
	test *testing.T) {
	route := routeOf([]waypoints.Waypoint{onEarth(test, "pad", 0, 0, 0),
		moonBase(test)}, waypoints.Transfer{})
	track, err := route.Track()
	refusedWith(test, "a transfer", err, "voyage", "leg 0", "transfer", "pad",
		"base", "earth", "moon")
	if !errors.Is(err, waypoints.ErrUnbuilt) {
		test.Errorf("%v is not an ErrUnbuilt", err)
	}
	if track != nil {
		test.Errorf("a track came with the refusal")
	}
	leg, err := waypoints.Transfer{}.Leg(waypoints.Plan{})
	if leg != nil || !errors.Is(err, waypoints.ErrUnbuilt) ||
		!errors.Is(err, waypoints.ErrRoute) {
		test.Errorf("a transfer of no plan gave %v, %v", leg, err)
	}
}

// TestSurfaceBetweenTheEarthAndTheMoonIsRefusedButNotAsUnbuilt
//
//	tests: Route.Track, Surface.Leg
//	behaviour: the same two places given a Surface leg are an ErrRoute naming both bodies, not an ErrUnbuilt
//	anti-test of: TestATransferIsRefusedAsUnbuiltNamingTheLegTheWaypointsAndTheBodies
//	added: 2026-12-15
func TestSurfaceBetweenTheEarthAndTheMoonIsRefusedButNotAsUnbuilt(
	test *testing.T) {
	_, err := routeOf([]waypoints.Waypoint{onEarth(test, "pad", 0, 0, 0),
		moonBase(test)}, waypoints.Surface{Speed: flightSpeed}).Track()
	refusedWith(test, "a surface leg", err, "leg 0", "surface", "earth", "moon")
	if errors.Is(err, waypoints.ErrUnbuilt) {
		test.Errorf("%v is an ErrUnbuilt: only travel between bodies is", err)
	}
}

// TestAnAssistIsRefusedAsUnbuiltNamingTheBodyAsked
//
//	tests: Route.Track, Assist.Leg
//	behaviour: an Assist leg is both ErrUnbuilt and ErrRoute, naming the leg, the waypoints and its body
//	added: 2026-12-15
func TestAnAssistIsRefusedAsUnbuiltNamingTheBodyAsked(test *testing.T) {
	moon := frame.Fixed{Called: "moon", MeanRadius: 1737400, Around: frame.Earth()}
	route := routeOf([]waypoints.Waypoint{onEarth(test, "pad", 0, 0, 0),
		onEarth(test, "drop", 0, 90, 0)}, waypoints.Assist{By: moon})
	track, err := route.Track()
	refusedWith(test, "an assist", err, "voyage", "leg 0", "assist", "pad",
		"drop", "moon")
	if !errors.Is(err, waypoints.ErrUnbuilt) {
		test.Errorf("%v is not an ErrUnbuilt", err)
	}
	if track != nil {
		test.Errorf("a track came with the refusal")
	}
}

// TestAnAssistByNoBodyIsRefusedAsUnbuiltAndSaysSo
//
//	tests: Route.Track, Assist.Leg
//	behaviour: an Assist given no body is refused as unbuilt too, and says it has none
//	anti-test of: TestAnAssistIsRefusedAsUnbuiltNamingTheBodyAsked
//	added: 2026-12-15
func TestAnAssistByNoBodyIsRefusedAsUnbuiltAndSaysSo(test *testing.T) {
	_, err := routeOf([]waypoints.Waypoint{onEarth(test, "pad", 0, 0, 0),
		onEarth(test, "drop", 0, 90, 0)}, waypoints.Assist{}).Track()
	refusedWith(test, "an assist by nothing", err, "assist", "no body")
	leg, direct := waypoints.Assist{}.Leg(waypoints.Plan{})
	if leg != nil || !errors.Is(direct, waypoints.ErrUnbuilt) ||
		!errors.Is(direct, waypoints.ErrRoute) {
		test.Errorf("an assist of no plan gave %v, %v", leg, direct)
	}
	if !errors.Is(err, waypoints.ErrUnbuilt) {
		test.Errorf("%v is not an ErrUnbuilt", err)
	}
}

// TestARouteOfASurfaceLegAndATransferFailsAsAWholeWithTheTransfersReason
//
//	tests: Route.Track
//	behaviour: a route with a Surface leg then a Transfer fails with no track, as ErrUnbuilt, naming leg 1
//	added: 2026-12-15
//
// The first leg is a good one, along the equator on the Earth; the
// second leaves the Earth for the moon.
func TestARouteOfASurfaceLegAndATransferFailsAsAWholeWithTheTransfersReason(
	test *testing.T) {
	route := routeOf([]waypoints.Waypoint{onEarth(test, "pad", 0, 0, 0),
		onEarth(test, "pass", 0, 90, 0), moonBase(test)},
		waypoints.Surface{Speed: flightSpeed}, waypoints.Transfer{})
	track, err := route.Track()
	refusedWith(test, "a mixed route", err, "leg 1", "transfer", "pass", "base")
	if !errors.Is(err, waypoints.ErrUnbuilt) {
		test.Errorf("%v is not an ErrUnbuilt", err)
	}
	if track != nil {
		test.Errorf("a track came with the refusal")
	}
}

// TestARouteOfTwoSurfaceLegsOnTheEarthIsWorkedOutAsAWhole
//
//	tests: Route.Track
//	behaviour: the same route with a Surface leg in place of the Transfer, between places on the Earth, works
//	anti-test of: TestARouteOfASurfaceLegAndATransferFailsAsAWholeWithTheTransfersReason
//	added: 2026-12-15
func TestARouteOfTwoSurfaceLegsOnTheEarthIsWorkedOutAsAWhole(test *testing.T) {
	route := routeOf([]waypoints.Waypoint{onEarth(test, "pad", 0, 0, 0),
		onEarth(test, "pass", 0, 90, 0), onEarth(test, "drop", 0, 180, 0)},
		waypoints.Surface{Speed: flightSpeed}, waypoints.Surface{Speed: flightSpeed})
	track := trackOf(test, route)
	if track.Legs() != 2 {
		test.Errorf("the track has %d legs, want 2", track.Legs())
	}
	nearDuration(test, "the track's length", track.End()-track.Start(), 2*quarterTime)
}

// TestAVehicleAtRestOrClimbingStraightUpHasTheHeadingItFaces
//
//	tests: Track.Heading, Track.HeadingDegrees
//	behaviour: at rest, and climbing straight up, the heading is the way the vehicle faces, west, 270 degrees
//	added: 2026-12-15
//
// A line of no length at a Local frame's origin, facing west and level
// (the right hand north, the arrow behind east), is at rest and faces
// west: three quarters of a turn, 270 degrees. A line straight up 500
// metres in ten seconds, 50 metres a second, has no way over the ground
// either, and faces west still.
func TestAVehicleAtRestOrClimbingStraightUpHasTheHeadingItFaces(
	test *testing.T) {
	local := localOf(test, frame.Earth(), deg(0, 0, 0))
	for _, row := range []struct {
		what string
		to   maths.Vec
	}{{"at rest", maths.Vec{}}, {"straight up", maths.V(0, 500, 0)}} {
		track := lineTrack(test, local, maths.Vec{}, row.to, westLevel)
		nearAngle(test, row.what, track.Heading(5*time.Second), 3*math.Pi/2,
			unitWithin)
		nearNumber(test, row.what+" in degrees",
			track.HeadingDegrees(5*time.Second), 270, unitWithin)
	}
}

// TestAVehicleMovingEastFacingWestHasTheHeadingItMovesOn
//
//	tests: Track.Heading
//	behaviour: a vehicle moving east and facing west has the heading east, 90 degrees, from its motion
//	anti-test of: TestAVehicleAtRestOrClimbingStraightUpHasTheHeadingItFaces
//	added: 2026-12-15
//
// The line goes 1200 metres east in ten seconds, level, 120 metres a
// second, with the facing of the test above: the way it moves is east, a
// quarter turn, whichever way its nose is.
func TestAVehicleMovingEastFacingWestHasTheHeadingItMovesOn(test *testing.T) {
	local := localOf(test, frame.Earth(), deg(0, 0, 0))
	track := lineTrack(test, local, maths.Vec{}, maths.V(1200, 0, 0), westLevel)
	nearAngle(test, "heading", track.Heading(5*time.Second), math.Pi/2,
		unitWithin)
}

// TestAHeadingAHairWestOfNorthReadsNoughtAndNotAWholeTurn
//
//	tests: Track.Heading
//	behaviour: a heading a hair west of north reads nought, not a full turn, as a bearing must
//	added: 2026-12-15
//
// A line 1000 metres north, minus z in a Local frame, drifting 1e-13
// metres west in ten seconds: the velocity is (-1e-14, 0, -100) and
// the angle from north is minus 1e-16 radians, which a turn of
// 6.283185307179586 less 1e-16 cannot tell from a whole turn, since the
// numbers there are 9e-16 apart. A bearing is from nought up to a
// whole turn, and not including it, so it reads nought.
func TestAHeadingAHairWestOfNorthReadsNoughtAndNotAWholeTurn(test *testing.T) {
	local := localOf(test, frame.Earth(), deg(0, 0, 0))
	track := lineTrack(test, local, maths.Vec{}, maths.V(-1e-13, 0, -1000),
		eastLevel)
	if heading := track.Heading(5 * time.Second); heading != 0 {
		test.Errorf("the heading is %v, want nought", heading)
	}
}

// TestAHeadingWestOfNorthByAHundredthReadsJustUnderAWholeTurn
//
//	tests: Track.Heading
//	behaviour: a heading a hundredth of a radian west of north reads a whole turn less a hundredth
//	anti-test of: TestAHeadingAHairWestOfNorthReadsNoughtAndNotAWholeTurn
//	added: 2026-12-15
//
// The same line drifting 10 metres west: the velocity is (-1, 0, -100),
// the angle from north is the arc tangent of minus a hundredth,
// -0.0099996667, and the bearing a whole turn more, 6.2731856469.
func TestAHeadingWestOfNorthByAHundredthReadsJustUnderAWholeTurn(
	test *testing.T) {
	local := localOf(test, frame.Earth(), deg(0, 0, 0))
	track := lineTrack(test, local, maths.Vec{}, maths.V(-10, 0, -1000),
		eastLevel)
	nearAngle(test, "heading", track.Heading(5*time.Second),
		2*math.Pi-0.0099996667, curveRadians)
	if heading := track.Heading(5 * time.Second); !(heading > math.Pi) {
		test.Errorf("the heading is %v, want a little under a whole turn", heading)
	}
}
