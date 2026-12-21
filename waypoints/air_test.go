package waypoints_test

import (
	"math"
	"testing"
	"time"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/waypoints"
	"github.com/slayer-engine/scrith/waypoints/frame"
)

// The tolerances the air tests hold answers to. Each was picked by the
// waypoints work, 2026-12-15.
const (
	// headWithin is a tenth of a microradian. Picked because frame.Geodesy
	// is good to a billionth of a radian of latitude and longitude, and a
	// heading, pitch or roll read through it picks up a few of those: this
	// is twenty five times the worst of them.
	headWithin = 1e-7

	// rollWithin is a hundred thousandth of a degree, 1.7e-7 radians.
	// Picked on the same ground as headWithin: it is nearly three
	// hundred times the 5.7e-8 degrees of a billionth of a radian, and
	// far below the 3.9 degrees between the steps of the roll's easing.
	rollWithin = 1e-5

	// meetPlace is five centimetres, in metres. Picked because the
	// pursuit tests stop when the aim and the mover are a metre apart, and
	// the hand figures show them within 5 millimetres by then.
	meetPlace = 0.05

	// meetTime is a millisecond. Picked because a vehicle at 150 metres a
	// second covers 15 centimetres in it, three times meetPlace's slack.
	meetTime = time.Millisecond

	// metreAgree is a metre. Defined by Meeting's comment: a mover is met
	// when the place aimed at and the mover's place agree to within it.
	metreAgree = 1.0

	// soundWithin is a thousandth of a metre a second. Picked because the
	// sounds worked by hand below are good to 1e-9, and the height the
	// place is read at, good to a millimetre, moves the sound by less
	// than 1e-8.
	soundWithin = 1e-3

	// textbookSound is a hundredth of a metre a second. Picked to hold the
	// textbook's four figures, 340.3, to the hand figure, 340.2941: they
	// differ by 0.006.
	textbookSound = 0.01

	// densityWithin is a millionth of a kilogram a cubic metre. Picked
	// because the density worked by hand below is good to 1e-12.
	densityWithin = 1e-6

	// textbookDensity is a hundred thousandth of a kilogram a cubic
	// metre. Picked to hold the textbook's four figures, 1.225, to the
	// hand figure, 1.2249992: they differ by 8e-7.
	textbookDensity = 1e-5

	// machWithin is a hundred thousandth. Picked because the Mach number
	// at 24 kilometres is worked by hand to 1e-9 below, and the height
	// read through frame.Geodesy moves it by less than 1e-10.
	machWithin = 1e-5
)

// The inputs the air tests choose, each picked by the waypoints work,
// 2026-12-15, except those said to be defined.
const (
	// turnSpeed is 200 metres a second. Picked as a slow airliner's
	// speed, and for its square, 40000, which makes the radius of a turn
	// at the picked bank easy to work by hand.
	turnSpeed = 200.0

	// underRest and overRest are 0.09 and 0.11 metres a second, a hundredth
	// either side of the tenth of a metre a second, 0.1, below which Air's
	// comment says a start is at rest. Picked as the nearest to it that
	// two decimal places can tell apart.
	underRest = 0.09
	overRest  = 0.11

	// cruiseHeight is 10000 metres. Picked as a height an airliner
	// cruises at, a few kilometres above the ground and well below the
	// air's top.
	cruiseHeight = 10000.0

	// climbHeight is 3000 metres. Picked because at the picked climb of
	// 15 metres a second it takes 200 seconds, a whole number.
	climbHeight = 3000.0

	// pickedClimb is 15 metres a second, the rate of a climb or a descent
	// that Air's comment says is picked, airClimb, when no one gives
	// another. Defined by that comment.
	pickedClimb = 15.0

	// shortClimbLeg and longClimbLeg are 39800 and 40200 metres: 199 and
	// 201 seconds at 200 metres a second, a second either side of the 200
	// seconds a climb of climbHeight takes. Picked as the nearest whole
	// seconds to the climb's own time.
	shortClimbLeg = 39800.0
	longClimbLeg  = 40200.0

	// highSpeed and highHeight are 950 metres a second and 24000 metres:
	// the A-12's cruise, rounded, at which the standard air's speed of
	// sound is near 297.7 metres a second, a Mach number near 3.19.
	highSpeed  = 950.0
	highHeight = 24000.0

	// moonRadius and moonGM are the Moon's mean radius, 1737400 metres,
	// and a gravitational parameter of 4.9e12 cubic metres a second
	// squared, rounded from the Moon's. Picked to have a surface gravity
	// near a sixth of the Earth's: 4.9e12 over 1737400 squared, 1.6233.
	moonRadius = 1737400.0
	moonGM     = 4.9e12

	// meetLimit is the most plans a leg to a mover is worked out in: the
	// definitions' meetRounds, 12. Defined by air.go.
	meetLimit = 12

	// runnerSpeed and slowSpeed are the speeds of the two movers of the
	// meeting tests, 200 and 50 metres a second, against a hunter's 100:
	// the first outruns it and the second is half its speed.
	runnerSpeed = 200.0
	slowSpeed   = 50.0

	// hunterSpeed is 100 metres a second, the speed of the hand-written
	// regime in the meeting tests. Picked so that the times are the
	// distances over a hundred, easy to work.
	hunterSpeed = 100.0

	// crossSpeed is 30 metres a second, the speed of the mover that
	// crosses the pursuit, and chaseSpeed is 150, the speed of the
	// vehicle that meets it. Picked so that the mover is a fifth of the
	// vehicle's speed: the meeting is in a few rounds.
	crossSpeed = 30.0
	chaseSpeed = 150.0
)

// Hand figures for the meetings that cross, each worked in the notes
// of the tests that use them: the time the hunter flies to meet the
// mover, and where the mover is when it sets out so as to be there.
const (
	// groundMeet is the time, in seconds, for a vehicle at 150 metres a
	// second to fly along the equator from a Local frame's origin to a
	// place 3000 metres east in it: the sphere's angle, atan of 3000 over
	// the equatorial radius, 4.70356748178e-4 radians, times the mean
	// radius, 2996.64696833 metres, over 150: 19.9776464555 seconds.
	groundMeet = 19.9776464555

	// groundStart is where the mover begins, in metres south of the
	// crossing, in the pursuit on the ground: crossSpeed times
	// groundMeet, 599.329393666, to the centimetre. Picked so that the
	// mover reaches the crossing as the hunter does.
	groundStart = 599.33

	// airMeet and airStart are the same for the pursuit at 1000 metres:
	// the angle is atan of 3000 over 6379137, 4.70283014587e-4 radians,
	// 2996.17721098 metres, 19.9745147398 seconds, and 599.235442195
	// metres, picked to the millimetre.
	airMeet  = 19.9745147398
	airStart = 599.235

	// groundMiss and airMiss are how far the mover has moved, in metres,
	// when a vehicle sent to the mover's first place arrives there: the
	// mover's speed times that leg's time, 30 times 20.3776937210 and 30
	// times 20.3743663005. The great circle to a place 599.33 metres
	// south of the crossing is 4.79775521873e-4 radians (3056.65 metres)
	// long on the ground, and 4.79697180578e-4 (3056.15) at 1000 metres.
	groundMiss = 611.330811631
	airMiss    = 611.230989015
)

// The cockpit readings of a state on the Earth, in the conventions
// of Track's readings: the heading of its velocity over the ground,
// clockwise from north, in radians; its pitch and roll in degrees,
// the roll above nought with the right side down; its height, and its
// climb. They are worked here from the axes of the ground, so that no
// test asks the code under test for how it reads.
type cockpitReading struct {
	heading float64
	pitch   float64
	roll    float64
	height  float64
	climb   float64
}

// cockpitOf is what a cockpit would read of a state on the Earth.
func cockpitOf(state frame.State) cockpitReading {
	where := frame.Geodesy(frame.Earth(), state.Place)
	east, north, up := eastNorthUp(where.Latitude, where.Longitude)
	forward := state.Facing.Out(maths.ZAxis.Neg())
	right := state.Facing.Out(maths.XAxis)
	top := state.Facing.Out(maths.YAxis)
	lift := forward.Dot(up)
	level := forward.Sub(up.Scale(lift)).Len()
	return cockpitReading{
		heading: math.Atan2(state.Velocity.Dot(east),
			state.Velocity.Dot(north)),
		pitch:  math.Atan2(lift, level) / maths.Degree,
		roll:   math.Atan2(-right.Dot(up), top.Dot(up)) / maths.Degree,
		height: where.Height,
		climb:  state.Velocity.Dot(up),
	}
}

// startNorth is the plan of a leg that begins on the equator at the
// prime meridian, at a height, already flying north over the ground at
// a speed, to a waypoint. North there is the y axis of the Earth's
// surface frame.
func startNorth(test *testing.T, speed, height float64,
	finish waypoints.Waypoint) waypoints.Plan {
	test.Helper()
	plan := planFor(onEarth(test, "start", 0, 0, height), finish,
		waypoints.Envelope{})
	plan.From.Velocity = maths.V(0, speed, 0)
	return plan
}

// atPlace is a place on the Earth, said in its surface frame, from
// a latitude, longitude and height.
func atPlace(latitude, longitude, height float64) maths.Vec {
	return frame.Place(frame.Earth(), deg(latitude, longitude, height))
}

// nearDegrees stops the test unless two angles in degrees are within
// the roll tolerance.
func nearDegrees(test *testing.T, what string, got, want float64) {
	test.Helper()
	nearNumber(test, what, got, want, rollWithin)
}

// TestAnAirLegBegunAtRestFliesTheGreatCircleAtItsSpeedLevelAndEast
//
//	tests: Air.Leg, Route.Track, Track.At, Track.Speed, Track.Height, Track.Climb, Track.Heading, Track.PitchDegrees, Track.RollDegrees
//	behaviour: from rest, or below the rest speed, a leg east on the equator takes 40030 s, east, level
//	added: 2026-12-15
//
// The leg is a quarter of the sphere's great circle, 10007557.176
// metres, so at 250 metres a second it takes 40030.228704 seconds, as
// Surface's does. At half that time it is 45 degrees east, at a height
// of 10000 metres, so out from the middle by 6388137: x and minus z
// are each 6388137 times the root of a half, 4517094.99. The velocity
//
// is 250 times east there, (-0.7071, 0, -0.7071). The heading is 90
// degrees, the pitch and the roll nought, the climb nought.
//
// A start moving north at 0.09 metres a second is below the tenth of
// a metre a second of rest, so the leg has no turn and starts east,
// at (0, 0, -250), as one from rest does.
func TestAnAirLegBegunAtRestFliesTheGreatCircleAtItsSpeedLevelAndEast(
	test *testing.T) {
	finish := onEarth(test, "finish", 0, 90, cruiseHeight)
	track := trackOf(test, routeOf([]waypoints.Waypoint{
		onEarth(test, "start", 0, 0, cruiseHeight), finish},
		waypoints.Air{Speed: flightSpeed}))
	nearDuration(test, "takes", track.End()-track.Start(), quarterTime)
	middle := track.Start() + (track.End()-track.Start())/2
	state, in := track.At(middle)
	if in.Name() != "earth surface" {
		test.Errorf("the leg is said in %q", in.Name())
	}
	reach := earthEquatorial + cruiseHeight
	nearVec(test, "place", state.Place, maths.V(reach*root2, 0, -reach*root2),
		placeWithin)
	nearVec(test, "velocity", state.Velocity,
		maths.V(-flightSpeed*root2, 0, -flightSpeed*root2), speedWithin)
	nearNumber(test, "speed", track.Speed(middle), flightSpeed, speedWithin)
	nearNumber(test, "height", track.Height(middle), cruiseHeight, placeWithin)
	nearNumber(test, "climb", track.Climb(middle), 0, speedWithin)
	nearAngle(test, "heading", track.Heading(middle), math.Pi/2, headWithin)
	nearDegrees(test, "pitch", track.PitchDegrees(middle), 0)
	nearDegrees(test, "roll", track.RollDegrees(middle), 0)
	slow := startNorth(test, underRest, cruiseHeight, finish)
	leg := legOf(test, waypoints.Air{Speed: flightSpeed}, slow)
	nearDuration(test, "takes below rest", leg.Takes(), quarterTime)
	nearVec(test, "start velocity", leg.At(0).Velocity,
		maths.V(0, 0, -flightSpeed), speedWithin)
}

// TestAnAirLegBegunAHairOverRestTurnsOntoItsCourseFirst
//
//	tests: Air.Leg
//	behaviour: the same leg begun north at 0.11 m/s starts north, turns, and takes 31 s longer
//	anti-test of: TestAnAirLegBegunAtRestFliesTheGreatCircleAtItsSpeedLevelAndEast
//	added: 2026-12-15
//
// At 250 metres a second and the picked bank of 25 degrees the radius
// is 62500 over (9.82022488 times 0.466307658), 13648.535 metres,
// 0.0021422879 radians of the sphere. The waypoint is on the equator
// at 90 degrees, which the circle's centre, due east of the start by
// the radius, sees at 90 degrees less the radius's angle. The tangent
// from it leaves the circle at 90.00026 degrees of heading, after a
//
// sweep of 1.5708009 radians: 21439.115 metres of turn and 9993908.610
// of straight, 10015347.725 in all, which at 250 is 40061.390899
// seconds. It arrives on the heading of the great circle at the
// waypoint, 90.1227443364 degrees, and starts north: (0, 250, 0).
func TestAnAirLegBegunAHairOverRestTurnsOntoItsCourseFirst(test *testing.T) {
	finish := onEarth(test, "finish", 0, 90, cruiseHeight)
	plan := startNorth(test, overRest, cruiseHeight, finish)
	leg := legOf(test, waypoints.Air{Speed: flightSpeed}, plan)
	nearDuration(test, "takes", leg.Takes(), seconds(40061.390898525))
	nearVec(test, "start velocity", leg.At(0).Velocity,
		maths.V(0, flightSpeed, 0), speedWithin)
	nearAngle(test, "end heading", cockpitOf(leg.At(leg.Takes())).heading,
		90.1227443364*maths.Degree, headWithin)
}

// flyTheTurn flies the leg of the turn tests, worked out below, to a
// waypoint on the equator a degree east, for a sign of plus one, or a
// degree west, for minus one, from a start flying north at 200 metres
// a second, and holds it to the hand figures. The turn to the west is the
// turn to the east in a mirror, so its longitudes, headings and roll
//
// are those of the east's with their signs changed; its latitudes are
// the same.
func flyTheTurn(test *testing.T, sign float64) {
	test.Helper()
	plan := startNorth(test, turnSpeed, 0,
		onEarth(test, "finish", 0, sign, 0))
	leg := legOf(test, waypoints.Air{Speed: turnSpeed}, plan)
	nearDuration(test, "takes", leg.Takes(), seconds(582.767787628907))
	for _, row := range []struct {
		what        string
		into        float64
		latitude    float64
		longitude   float64
		heading     float64
		roll        float64
		checkFacing bool
	}{{"the start", 0, 0, 0, 0, 0, false},
		{"mid turn", 36.1663349784667, 0.0578668034069414,
			0.0254288969544120, 47.4450609370319, 25, true},
		{"the turn's end", 72.3326699569333, 0.0782702446415517,
			0.0852528068218553, 94.8901801048826, 0, false},
		{"mid straight", 327.550228792920, 0.0391363692592092,
			0.542626616798232, 94.8906487169659, 0, false}} {
		state := leg.At(seconds(row.into))
		nearVec(test, row.what+": place", state.Place,
			atPlace(row.latitude, sign*row.longitude, 0), placeWithin)
		read := cockpitOf(state)
		nearAngle(test, row.what+": heading", read.heading,
			sign*row.heading*maths.Degree, headWithin)
		nearDegrees(test, row.what+": roll", read.roll, sign*row.roll)
		nearDegrees(test, row.what+": pitch", read.pitch, 0)
		nearNumber(test, row.what+": speed", state.Velocity.Len(), turnSpeed,
			speedWithin)
		if row.checkFacing {
			forward := state.Facing.Out(maths.ZAxis.Neg())
			nearVec(test, row.what+": facing", forward,
				state.Velocity.Unit(), unitWithin)
		}
	}
	end := leg.At(leg.Takes())
	nearVec(test, "end place", end.Place, atPlace(0, sign, 0), placeWithin)
	nearAngle(test, "end heading", cockpitOf(end).heading,
		sign*94.8908049241902*maths.Degree, headWithin)
	last := 0.0
	for second := 0; second <= 72; second++ {
		heading := sign * cockpitOf(leg.At(seconds(float64(second)))).heading
		if heading < -headWithin || heading > 94.8901801048826*maths.Degree+
			headWithin || heading < last-headWithin {
			test.Errorf("at %d s the heading is %v (last %v): not running on "+
				"from north to the course", second, heading, last)
		}
		last = heading
	}
}

// TestATurnToAWaypointDueEastOfAFlightNorthIsToTheRightAndEndsOnIt
//
//	tests: Air.Leg
//	behaviour: flying north to a waypoint a degree east, it turns right, banked 25 degrees, and ends on it
//	added: 2026-12-15
//
// The turn's radius is 200 squared over the surface gravity times the
// tangent of 25 degrees: 40000 over (9.82022488 times 0.466307658),
// 8735.0624 metres, 0.00137106425 radians of the sphere. Its centre is
// that far east of the start, on the equator, and the waypoint is 1
// degree less that, 0.0160822 radians, from it, so the right
//
// triangle's angle at the centre has cosine tan 0.001371064 over tan
// 0.0160822, which makes it 1.4854467 radians.
//
// The vehicle goes round from the west of the centre, through the north,
// by pi less that: 1.6561460 radians, 14466.534 metres, which is
// 72.33267 seconds at 200. The turn ends 0.0782702 degrees north and
// 0.0852528 east, on heading 94.8901801 degrees, 102087.024 metres from
// the waypoint, on a great circle that arrives on heading 94.8908049. In
// all it is 116553.5575 metres, 582.7677876 seconds. Half way round the
//
// turn, at 36.16633 seconds, it is 0.0578668 north, 0.0254289 east, on
// heading 47.4450609, banked 25 degrees right side down. Half way along
// the straight it is 0.0391364 north, 0.5426266 east, on heading 94.8906487.
// The heading never leaves the range from north to 94.89 degrees: not
// through west.
func TestATurnToAWaypointDueEastOfAFlightNorthIsToTheRightAndEndsOnIt(
	test *testing.T) {
	flyTheTurn(test, 1)
}

// TestATurnToAWaypointDueWestOfAFlightNorthIsToTheLeftAndEndsOnIt
//
//	tests: Air.Leg
//	behaviour: flying north to a waypoint a degree west, it turns left, banked 25 degrees the other way
//	anti-test of: TestATurnToAWaypointDueEastOfAFlightNorthIsToTheRightAndEndsOnIt
//	added: 2026-12-15
//
// The mirror of the turn to the east: the same radius, sweep, lengths and
// time, 582.7677876 seconds, with the longitudes and headings of the
// east's but for their signs. At the turn's end it is 0.0852528 west on
// heading minus 94.8901801, which is 265.1098199 degrees, and its roll
// is minus 25: left side down.
func TestATurnToAWaypointDueWestOfAFlightNorthIsToTheLeftAndEndsOnIt(
	test *testing.T) {
	flyTheTurn(test, -1)
}

// TestAWaypointDeadBehindIsTurnedToOnTheRight
//
//	tests: Air.Leg
//	behaviour: a waypoint dead behind is turned to on the right, banked 25 degrees, and the leg ends on it
//	added: 2026-12-15
//
// The waypoint is a degree south of the start, on the meridian the
// vehicle is flying up: the course to it is exactly south, 180 degrees
// from the heading, on neither side. The turn is on the right, the
// sweep 3.2983671 radians of the circle, 28811.434 metres, 144.0571686
// seconds, then 111195.080 metres straight: the leg takes 700.0325673
//
// seconds. Thirty seconds in it is in the full bank, 25 degrees,
// right side down.
func TestAWaypointDeadBehindIsTurnedToOnTheRight(test *testing.T) {
	finish := onEarth(test, "finish", -1, 0, 0)
	leg := legOf(test, waypoints.Air{Speed: turnSpeed},
		startNorth(test, turnSpeed, 0, finish))
	nearDuration(test, "takes", leg.Takes(), seconds(700.032567256652))
	nearDegrees(test, "roll 30 seconds in", cockpitOf(leg.At(seconds(30))).roll,
		25)
	nearVec(test, "end place", leg.At(leg.Takes()).Place, finish.Place,
		placeWithin)
}

// TestAWaypointAHairWestOfDeadBehindIsTurnedToOnTheLeft
//
//	tests: Air.Leg
//	behaviour: a waypoint a ten thousandth of a degree west of dead behind is turned to on the left
//	anti-test of: TestAWaypointDeadBehindIsTurnedToOnTheRight
//	added: 2026-12-15
//
// The waypoint is a degree south and 0.0001 degrees west of the start:
// the course to it is 180.0057 degrees, just past south toward west,
// which is 179.9943 degrees to the left of the heading. The turn is to
// the left, 28810.571 metres, 144.0528550 seconds, and the leg takes
// 700.0238894 seconds. Thirty seconds in it is banked 25 degrees the
// other way: minus 25.
func TestAWaypointAHairWestOfDeadBehindIsTurnedToOnTheLeft(test *testing.T) {
	finish := onEarth(test, "finish", -1, -0.0001, 0)
	leg := legOf(test, waypoints.Air{Speed: turnSpeed},
		startNorth(test, turnSpeed, 0, finish))
	nearDuration(test, "takes", leg.Takes(), seconds(700.023889361826))
	nearDegrees(test, "roll 30 seconds in", cockpitOf(leg.At(seconds(30))).roll,
		-25)
	nearVec(test, "end place", leg.At(leg.Takes()).Place, finish.Place,
		placeWithin)
}

// TestAWaypointInsideTheTurningCircleIsReachedTheOtherWayRound
//
//	tests: Air.Leg
//	behaviour: a waypoint inside the circle on its side, 0.15 degrees east, is turned to the long way, left
//	added: 2026-12-15
//
// The circle on the right has a radius of 0.0785562 degrees of the
// sphere and the waypoint, 0.15 degrees east on the equator, is 0.0714438
// degrees from its centre, inside it: it cannot be reached by turning
// right. The circle on the left is centred 0.0785562 degrees west, and
// the waypoint is 0.2285562 from that centre, outside it. The tangent
// from there ends the turn after a sweep of 5.0632480 radians, 44227.774
//
// metres, 221.1388676 seconds, at 0.0737704 south and 0.0515561 west on
// heading 69.8972396, 23866.020 metres from the waypoint: the leg takes
// 340.4689689 seconds. Half way round, at 110.5694338 seconds, it is
// at 0.0450003 north, 0.1429460 west, on heading minus 145.0513968, which
// is the south west, banked minus 25. It arrives on heading 69.8971099.
func TestAWaypointInsideTheTurningCircleIsReachedTheOtherWayRound(
	test *testing.T) {
	finish := onEarth(test, "finish", 0, 0.15, 0)
	leg := legOf(test, waypoints.Air{Speed: turnSpeed},
		startNorth(test, turnSpeed, 0, finish))
	nearDuration(test, "takes", leg.Takes(), seconds(340.468968926481))
	for _, row := range []struct {
		what                         string
		into                         float64
		latitude, longitude, heading float64
		roll                         float64
	}{{"mid turn", 110.5694337916750, 0.0450002589847309,
		-0.142946049213941, -145.051396776706, -25},
		{"the turn's end", 221.138867583350, -0.0737703759689257,
			-0.0515560504010444, 69.8972396367296, 0}} {
		state := leg.At(seconds(row.into))
		nearVec(test, row.what+": place", state.Place,
			atPlace(row.latitude, row.longitude, 0), placeWithin)
		read := cockpitOf(state)
		nearAngle(test, row.what+": heading", read.heading,
			row.heading*maths.Degree, headWithin)
		nearDegrees(test, row.what+": roll", read.roll, row.roll)
	}
	end := leg.At(leg.Takes())
	nearVec(test, "end place", end.Place, finish.Place, placeWithin)
	nearAngle(test, "end heading", cockpitOf(end).heading,
		69.8971098812474*maths.Degree, headWithin)
}

// TestAWaypointJustOutsideTheTurningCircleIsTurnedToTheShortWay
//
//	tests: Air.Leg
//	behaviour: a waypoint 0.16 degrees east, outside the circle, is turned to on the right, not the long way
//	anti-test of: TestAWaypointInsideTheTurningCircleIsReachedTheOtherWayRound
//	added: 2026-12-15
//
// The waypoint is 0.0814438 degrees from the right circle's centre, past
// its 0.0785562 radius, so the turn is on the right. The sweep is 2.8745091
// radians, 25109.009 metres, 125.5450432 seconds, ending at 0.0207325
// north and 0.1543272 east on heading 164.6972548, 2390.094 metres from the
// waypoint: the leg takes 137.4955126 seconds, a good deal shorter than the
//
// other way round. At 62.7725216 seconds it is at 0.0778568 north, 0.0680968
// east, on heading 82.3486134, banked 25. It arrives on heading 164.6972558.
func TestAWaypointJustOutsideTheTurningCircleIsTurnedToTheShortWay(
	test *testing.T) {
	finish := onEarth(test, "finish", 0, 0.16, 0)
	leg := legOf(test, waypoints.Air{Speed: turnSpeed},
		startNorth(test, turnSpeed, 0, finish))
	nearDuration(test, "takes", leg.Takes(), seconds(137.495512605340))
	for _, row := range []struct {
		what                         string
		into                         float64
		latitude, longitude, heading float64
		roll                         float64
	}{{"mid turn", 62.7725215754553, 0.0778567728182835,
		0.0680968082674013, 82.3486134319407, 25},
		{"the turn's end", 125.545043150911, 0.0207325053033216,
			0.154327160791783, 164.697254785577, 0}} {
		state := leg.At(seconds(row.into))
		nearVec(test, row.what+": place", state.Place,
			atPlace(row.latitude, row.longitude, 0), placeWithin)
		read := cockpitOf(state)
		nearAngle(test, row.what+": heading", read.heading,
			row.heading*maths.Degree, headWithin)
		nearDegrees(test, row.what+": roll", read.roll, row.roll)
	}
	end := leg.At(leg.Takes())
	nearVec(test, "end place", end.Place, finish.Place, placeWithin)
	nearAngle(test, "end heading", cockpitOf(end).heading,
		164.697255811937*maths.Degree, headWithin)
}

// TestACircleNearlyAQuarterOfTheGirthWideIsFlownWhereItReaches
//
//	tests: Air.Leg
//	behaviour: at 6500 m/s the circle is 0.92 of a quarter girth, and a waypoint 170 degrees east is reached
//	added: 2026-12-15
//
// The radius at 6500 metres a second is 42250000 over (9.82022488 times
// 0.466307658), 9226409.628 metres, 1.4481866 radians of the sphere, short
// of the quarter of a turn, 1.5707963: a circle can be drawn. The waypoint
// is 170 degrees east on the equator, 87.025 degrees from the circle's
// centre, between the 82.975 and 97.025 degrees that the tangents reach.
//
// The turn sweeps 2.0061582 radians, 12685300.574 metres, and the straight
// is 7215459.977 metres: the leg takes 3061.6554694 seconds.
func TestACircleNearlyAQuarterOfTheGirthWideIsFlownWhereItReaches(
	test *testing.T) {
	finish := onEarth(test, "finish", 0, 170, 0)
	leg := legOf(test, waypoints.Air{Speed: 6500},
		startNorth(test, 6500, 0, finish))
	nearDuration(test, "takes", leg.Takes(), seconds(3061.65546940863))
	nearVec(test, "end place", leg.At(leg.Takes()).Place, finish.Place,
		placeWithin)
}

// TestACircleAQuarterOfTheGirthWideOrMoreIsRefusedNamingRadiusAndDistance
//
//	tests: Air.Leg
//	behaviour: at 7000 m/s the circle is wider than a quarter girth, and at 6500 neither way reaches 45N 90E
//	anti-test of: TestACircleNearlyAQuarterOfTheGirthWideIsFlownWhereItReaches
//	added: 2026-12-15
//
// At 7000 metres a second the radius is 10700451.4 metres, 1.6795537
// radians: more than a quarter turn, 1.5707963, so no circle of the
// sphere has it. The waypoint is 18903163.55 metres away, 170 degrees
// of the sphere. At 6500 a waypoint 45 degrees north and 90 east is 90
// degrees from the start, 10007557.2 metres, and the right circle is
//
// 45.4 degrees from it, inside; the left circle is 134.6 degrees from
// it, past the 97.0 degrees the tangents reach: neither way reaches it.
func TestACircleAQuarterOfTheGirthWideOrMoreIsRefusedNamingRadiusAndDistance(
	test *testing.T) {
	for _, row := range []struct {
		what     string
		speed    float64
		finish   waypoints.Waypoint
		mentions []string
	}{{"a circle wider than the quarter", 7000,
		onEarth(test, "finish", 0, 170, 0),
		[]string{"finish", "radius", "10700451", "18903164"}},
		{"a waypoint neither way reaches", 6500,
			onEarth(test, "finish", 45, 90, 0),
			[]string{"finish", "radius", "9226410", "10007557"}}} {
		leg, err := waypoints.Air{Speed: row.speed}.Leg(startNorth(test,
			row.speed, 0, row.finish))
		refusedWith(test, row.what, err, row.mentions...)
		if leg != nil {
			test.Errorf("%s: a leg came with the refusal: %v", row.what, leg)
		}
	}
}

// TestTheRollEasesInAndOutOverTwoSecondsOfALongTurn
//
//	tests: Air.Leg
//	behaviour: in a long turn the roll is 3.9 degrees at 0.5 s, 12.5 at 1, 25 from 2 s to 2 s before the end
//	added: 2026-12-15
//
// A smooth step is x squared times three less two x, for x from nought
// to one: 0.15625 at a quarter, 0.5 at a half, one at the end. Over two
// seconds, with a bank of 25 degrees, the roll is 3.90625 at 0.5 seconds
// (x a quarter), 12.5 at 1 second (a half) and 25 at 2 seconds. The
// turn of the first test lasts 72.33267 seconds: the roll is 25 from 2
//
// seconds to 70.33267, falls to 12.5 at 71.33267, and 3.90625 at
// 71.83267, and is nought at 72.33267, and after.
func TestTheRollEasesInAndOutOverTwoSecondsOfALongTurn(test *testing.T) {
	leg := legOf(test, waypoints.Air{Speed: turnSpeed},
		startNorth(test, turnSpeed, 0, onEarth(test, "finish", 0, 1, 0)))
	for _, row := range []struct {
		into float64
		roll float64
	}{{0, 0}, {0.5, 3.90625}, {1, 12.5}, {2, 25}, {36.1663349784667, 25},
		{70.3326699569333, 25}, {71.3326699569333, 12.5},
		{71.8326699569333, 3.90625}, {72.3326699569333, 0},
		{82.3326699569333, 0}} {
		nearDegrees(test, "roll", cockpitOf(leg.At(seconds(row.into))).roll,
			row.roll)
	}
}

// TestTheRollEasesOverHalfAShortTurnAndPeaksAtItsMiddle
//
//	tests: Air.Leg
//	behaviour: in a turn shorter than four seconds the roll eases over half of it and peaks at its middle
//	anti-test of: TestTheRollEasesInAndOutOverTwoSecondsOfALongTurn
//	added: 2026-12-15
//
// The waypoint is a degree north and 0.02 degrees east: the course to it
// is 1.1456 degrees, a small turn, 174.798 metres of arc, 0.8739884
// seconds, shorter than two of airRoll, four seconds. The roll eases over
// half of it, 0.4369942 seconds. At a quarter of the turn, 0.2184971
// seconds, x is a half: 12.5 degrees. At a half, 0.4369942, x is one: 25.
//
// At 0.3 of it, 0.2621965 seconds, x is 0.6, which is 0.648 of the bank,
// 16.2 degrees. At three quarters it is 12.5 again, and at the end,
// 0.8739884, nought. The whole leg is 111217.326 metres, 556.0866296 seconds.
func TestTheRollEasesOverHalfAShortTurnAndPeaksAtItsMiddle(test *testing.T) {
	finish := onEarth(test, "finish", 1, 0.02, 0)
	leg := legOf(test, waypoints.Air{Speed: turnSpeed},
		startNorth(test, turnSpeed, 0, finish))
	nearDuration(test, "takes", leg.Takes(), seconds(556.086629605914))
	for _, row := range []struct {
		into float64
		roll float64
	}{{0, 0}, {0.218497096653538, 12.5}, {0.262196515984245, 16.2},
		{0.436994193307076, 25}, {0.655491289960613, 12.5},
		{0.873988386614151, 0}, {2, 0}} {
		nearDegrees(test, "roll", cockpitOf(leg.At(seconds(row.into))).roll,
			row.roll)
	}
}

// TestAClimbIsFlownAtThePickedRateThenLevelAndPitchIsTheFlightPathsAngle
//
//	tests: Air.Leg
//	behaviour: a climb of 3000 m at the picked 15 m/s takes 200 s, pitched 4.29 degrees, then flies level
//	added: 2026-12-15
//
// The leg is 10 degrees east on the equator, 1111950.797 metres, 5559.754
// seconds at 200. At 15 metres a second the height is gained in 200
// seconds. At 100 seconds it is 1500 metres up, 20000 metres east
// along the sphere, climbing at 15, its velocity 200 east and 15 up, of
// length the root of 40225, 200.5617112, and the nose along it, at
// atan of 15 over 200, 4.2891533 degrees. At 199 seconds it is 2985 up.
//
// At 201 seconds it is at 3000, level, with the climb and the pitch
// nought, and the speed 200. The heading is east throughout.
func TestAClimbIsFlownAtThePickedRateThenLevelAndPitchIsTheFlightPathsAngle(
	test *testing.T) {
	leg := legOf(test, waypoints.Air{Speed: turnSpeed},
		planFor(onEarth(test, "start", 0, 0, 0),
			onEarth(test, "finish", 0, 10, climbHeight), waypoints.Envelope{}))
	nearDuration(test, "takes", leg.Takes(), seconds(5559.753986718437))
	state := leg.At(seconds(100))
	nearVec(test, "place at 100 s", state.Place, frame.Place(frame.Earth(),
		frame.Geodetic{Longitude: 20000 / earthMeanRadius, Height: 1500}),
		placeWithin)
	read := cockpitOf(state)
	nearNumber(test, "height", read.height, 1500, placeWithin)
	nearNumber(test, "climb", read.climb, pickedClimb, speedWithin)
	nearDegrees(test, "pitch", read.pitch, 4.289153328819)
	nearDegrees(test, "roll", read.roll, 0)
	nearAngle(test, "heading", read.heading, math.Pi/2, headWithin)
	nearNumber(test, "speed", state.Velocity.Len(), 200.561711201316,
		speedWithin)
	nearVec(test, "facing", state.Facing.Out(maths.ZAxis.Neg()),
		state.Velocity.Unit(), unitWithin)
	nearNumber(test, "height at 199 s", cockpitOf(leg.At(seconds(199))).height,
		2985, placeWithin)
	level := cockpitOf(leg.At(seconds(201)))
	nearNumber(test, "height at 201 s", level.height, climbHeight, placeWithin)
	nearNumber(test, "climb at 201 s", level.climb, 0, speedWithin)
	nearDegrees(test, "pitch at 201 s", level.pitch, 0)
	nearNumber(test, "speed at 201 s", leg.At(seconds(201)).Velocity.Len(), 200,
		speedWithin)
	nearNumber(test, "height at the end",
		cockpitOf(leg.At(leg.Takes())).height, climbHeight, placeWithin)
}

// TestADescentIsFlownAtTheRegimesRateThenLevelWithTheNoseDown
//
//	tests: Air.Leg
//	behaviour: a descent of 3000 m at 25 m/s takes 120 s, pitched minus 7.13 degrees, then flies level
//	anti-test of: TestAClimbIsFlownAtThePickedRateThenLevelAndPitchIsTheFlightPathsAngle
//	added: 2026-12-15
//
// The regime's Descent is 25 metres a second, so 3000 metres go in 120
// seconds. At 60 seconds it is 1500 up, the climb is minus 25, the
// velocity 200 east and 25 down, of length the root of 40625,
// 201.5564437, and the pitch is minus atan of 25 over 200, minus
// 7.1250163 degrees. At 121 seconds it is on the ground, level.
func TestADescentIsFlownAtTheRegimesRateThenLevelWithTheNoseDown(
	test *testing.T) {
	leg := legOf(test, waypoints.Air{Speed: turnSpeed, Descent: 25},
		planFor(onEarth(test, "start", 0, 0, climbHeight),
			onEarth(test, "finish", 0, 10, 0), waypoints.Envelope{}))
	state := leg.At(seconds(60))
	read := cockpitOf(state)
	nearNumber(test, "height", read.height, 1500, placeWithin)
	nearNumber(test, "climb", read.climb, -25, speedWithin)
	nearDegrees(test, "pitch", read.pitch, -7.125016348902)
	nearNumber(test, "speed", state.Velocity.Len(), 201.556443707464,
		speedWithin)
	level := cockpitOf(leg.At(seconds(121)))
	nearNumber(test, "height at 121 s", level.height, 0, placeWithin)
	nearNumber(test, "climb at 121 s", level.climb, 0, speedWithin)
	nearDegrees(test, "pitch at 121 s", level.pitch, 0)
}

// TestALegTooShortForItsClimbRunsTheHeightEvenlyOverTheWholeLeg
//
//	tests: Air.Leg
//	behaviour: a 3000 m climb in 199 s, 1 s short of the 200 it needs, is spread evenly at 15.08 m/s
//	added: 2026-12-15
//
// The leg is 39800 metres, 199 seconds at 200. At the picked 15 metres a
// second the climb needs 200, so it is flown evenly: 3000 over 199 is
// 15.0753769 metres a second, the whole way. Half way, at 99.5
// seconds, it is 1500 up; the pitch is atan of 15.0753769 over 200,
// 4.3106258 degrees, and so it is at the start; the speed is the root of
// 200 squared plus 15.0753769 squared, 200.5673627. At the end it is at 3000.
func TestALegTooShortForItsClimbRunsTheHeightEvenlyOverTheWholeLeg(
	test *testing.T) {
	finish, err := waypoints.On(frame.Earth(), "finish", frame.Geodetic{
		Longitude: shortClimbLeg / earthMeanRadius, Height: climbHeight})
	accepted(test, "the finish", err)
	leg := legOf(test, waypoints.Air{Speed: turnSpeed},
		planFor(onEarth(test, "start", 0, 0, 0), finish, waypoints.Envelope{}))
	nearDuration(test, "takes", leg.Takes(), 199*time.Second)
	for _, into := range []float64{0, 99.5} {
		state := leg.At(seconds(into))
		read := cockpitOf(state)
		nearNumber(test, "climb", read.climb, 15.0753768844221, speedWithin)
		nearDegrees(test, "pitch", read.pitch, 4.31062582482053)
		nearNumber(test, "speed", state.Velocity.Len(), 200.567362719380,
			speedWithin)
		nearNumber(test, "height", read.height, 1500*into/99.5, placeWithin)
	}
	nearNumber(test, "height at the end",
		cockpitOf(leg.At(leg.Takes())).height, climbHeight, placeWithin)
}

// TestALegJustLongEnoughForItsClimbFliesItAtTheRateAndThenLevel
//
//	tests: Air.Leg
//	behaviour: the same climb in 201 s is flown at 15 m/s for 200 s, then level for the last second
//	anti-test of: TestALegTooShortForItsClimbRunsTheHeightEvenlyOverTheWholeLeg
//	added: 2026-12-15
//
// The leg is 40200 metres, 201 seconds at 200. The climb needs 200, so
// it is flown at 15: at 100 seconds it is 1500 up, climbing at 15, with the
// pitch of 4.2891533 degrees, not the 4.3106258 of the leg too short. At
// 200.5 seconds it has been 3000 up since the 200th second, and is level.
func TestALegJustLongEnoughForItsClimbFliesItAtTheRateAndThenLevel(
	test *testing.T) {
	finish, err := waypoints.On(frame.Earth(), "finish", frame.Geodetic{
		Longitude: longClimbLeg / earthMeanRadius, Height: climbHeight})
	accepted(test, "the finish", err)
	leg := legOf(test, waypoints.Air{Speed: turnSpeed},
		planFor(onEarth(test, "start", 0, 0, 0), finish, waypoints.Envelope{}))
	nearDuration(test, "takes", leg.Takes(), 201*time.Second)
	read := cockpitOf(leg.At(seconds(100)))
	nearNumber(test, "height", read.height, 1500, placeWithin)
	nearNumber(test, "climb", read.climb, pickedClimb, speedWithin)
	nearDegrees(test, "pitch", read.pitch, 4.289153328819)
	level := cockpitOf(leg.At(seconds(200.5)))
	nearNumber(test, "height at 200.5 s", level.height, climbHeight, placeWithin)
	nearNumber(test, "climb at 200.5 s", level.climb, 0, speedWithin)
	nearDegrees(test, "pitch at 200.5 s", level.pitch, 0)
}

// TestATimedWaypointSetsTheSpeedThatArrivesAtItsTimeAlongAStraightPath
//
//	tests: Air.Leg
//	behaviour: a leg timed 40000 s along a quarter of the equator is flown at 250.19 m/s, whatever else is said
//	added: 2026-12-15
//
// A quarter girth, 10007557.176 metres, in 40000 seconds is 250.1889294
// metres a second, though the waypoint's own speed is 10, the regime's
// 20 and the envelope's 30. The leg leaves at 100 seconds and the
// waypoint is timed at 40100. Half way is at 45 degrees east.
func TestATimedWaypointSetsTheSpeedThatArrivesAtItsTimeAlongAStraightPath(
	test *testing.T) {
	plan := planFor(onEarth(test, "start", 0, 0, 0),
		onEarth(test, "finish", 0, 90, 0), waypoints.Envelope{Speed: 30})
	plan.Leaves = 100 * time.Second
	plan.To.Timed, plan.To.When, plan.To.Speed = true, 40100*time.Second, 10
	leg := legOf(test, waypoints.Air{Speed: 20}, plan)
	if leg.Takes() != 40000*time.Second {
		test.Errorf("the leg takes %v, want 40000s", leg.Takes())
	}
	nearNumber(test, "speed", leg.At(0).Velocity.Len(), quarterGirth/40000,
		speedWithin)
	nearVec(test, "half way", leg.At(leg.Takes()/2).Place,
		maths.V(onDiagonal, 0, -onDiagonal), placeWithin)
}

// TestATimedWaypointNotAfterTheAirLegLeavesIsRefused
//
//	tests: Air.Leg
//	behaviour: a timed waypoint at the time the leg leaves, or before, is refused; a nanosecond after is not
//	anti-test of: TestATimedWaypointSetsTheSpeedThatArrivesAtItsTimeAlongAStraightPath
//	added: 2026-12-15
//
// A nanosecond after the leaving time, from rest, the leg takes one
// nanosecond.
func TestATimedWaypointNotAfterTheAirLegLeavesIsRefused(test *testing.T) {
	plan := planFor(onEarth(test, "start", 0, 0, 0),
		onEarth(test, "finish", 0, 90, 0), waypoints.Envelope{Speed: 30})
	plan.Leaves = 100 * time.Second
	plan.To.Timed = true
	for _, when := range []time.Duration{100 * time.Second,
		99 * time.Second, 0, -time.Second} {
		plan.To.When = when
		leg, err := waypoints.Air{Speed: 20}.Leg(plan)
		refusedWith(test, "a waypoint timed at "+when.String(), err, "finish")
		if leg != nil {
			test.Errorf("a leg came with the refusal: %v", leg)
		}
	}
	plan.To.When = plan.Leaves + time.Nanosecond
	leg := legOf(test, waypoints.Air{Speed: 20}, plan)
	if leg.Takes() != time.Nanosecond {
		test.Errorf("the leg takes %v, want 1ns", leg.Takes())
	}
}

// TestATimedWaypointSetsTheSpeedOverTheWholePathTheTurnIncluded
//
//	tests: Air.Leg
//	behaviour: timed at 345 s, a leg begun north to a waypoint east is flown at 409.54 m/s, turn included
//	added: 2026-12-15
//
// Flying north to a waypoint a degree east, the path is a turn and a
// straight, and the turn's radius is the speed squared over 9.82022488
// times tan 25 degrees: the speed is the one for which the path over it
// is the time. For 345 seconds that is 409.5419101 metres a second (a
// radius of 36627.116 metres: a turn of 76339.037 metres, 186.4010371
// seconds, ending on heading 119.4181811, and 64952.922 metres of
//
// straight, arriving on 119.4194551); for 600 seconds it is 193.6593793
// (8189.985 metres: 13516.615 metres, 69.7958206 seconds, heading
// 94.5600368, and 102679.012 metres, arriving on 94.5606266). Found by
// working the path out at a speed and taking the speed it needs, again
// and again; it is not the straight great circle's 111194.9 metres
// over 345 seconds, 322.3, which leaves the turn out.
func TestATimedWaypointSetsTheSpeedOverTheWholePathTheTurnIncluded(
	test *testing.T) {
	finish := onEarth(test, "finish", 0, 1, 0)
	for _, row := range []struct {
		span     time.Duration
		speed    float64
		turnEnds float64
		heading  float64
		arrives  float64
	}{{345 * time.Second, 409.541910147454, 186.401037107903,
		119.418181069150, 119.419455085172},
		{600 * time.Second, 193.659379302351, 69.7958206313786,
			94.5600368144500, 94.5606266031826}} {
		plan := startNorth(test, turnSpeed, 0, finish)
		plan.To.Timed, plan.To.When = true, row.span
		leg := legOf(test, waypoints.Air{}, plan)
		if leg.Takes() != row.span {
			test.Errorf("the leg takes %v, want %v", leg.Takes(), row.span)
		}
		nearNumber(test, "speed", leg.At(0).Velocity.Len(), row.speed,
			speedWithin)
		nearAngle(test, "heading at the turn's end",
			cockpitOf(leg.At(seconds(row.turnEnds))).heading,
			row.heading*maths.Degree, headWithin)
		end := leg.At(leg.Takes())
		nearVec(test, "end place", end.Place, finish.Place, placeWithin)
		nearAngle(test, "end heading", cockpitOf(end).heading,
			row.arrives*maths.Degree, headWithin)
	}
}

// TestATimedWaypointSoonerThanAnySpeedCanFlyTheTurnIsRefused
//
//	tests: Air.Leg
//	behaviour: timed at 330 s, sooner than the 336.58 s the quickest turn and straight allow, it is refused
//	anti-test of: TestATimedWaypointSetsTheSpeedOverTheWholePathTheTurnIncluded
//	added: 2026-12-15
//
// The time a path takes at a speed v is the straight length over v plus
// the turn's, which grows with v: the least over all speeds, worked by
// stepping the speed, is 336.58 seconds near 460 metres a second. 345
// seconds, the other test's, can be met; 330 cannot.
//
// At 336.58 itself the speed the path needs creeps toward the one that
// meets it, round by round, taking some 2800 rounds to agree: more
// than the 1000 the regime tries, so it is refused too, and says so.
func TestATimedWaypointSoonerThanAnySpeedCanFlyTheTurnIsRefused(
	test *testing.T) {
	for _, row := range []struct {
		span time.Duration
		word string
	}{{330 * time.Second, "5m30s"},
		{seconds(336.58), "5m36.58s"}} {
		plan := startNorth(test, turnSpeed, 0, onEarth(test, "finish", 0, 1, 0))
		plan.To.Timed, plan.To.When = true, row.span
		leg, err := waypoints.Air{}.Leg(plan)
		refusedWith(test, "a time no speed meets", err, "finish", row.word)
		if leg != nil {
			test.Errorf("a leg came with the refusal: %v", leg)
		}
	}
}

// TestTheLegsSpeedIsTheWaypointsThenTheRegimesThenTheEnvelopesForAir
//
//	tests: Air.Leg
//	behaviour: the air leg's speed is the first above nought of the waypoint's, the regime's and the envelope's
//	added: 2026-12-15
//
// The same rows as Surface's: 100, 150 and 200 metres a second tell the
// three apart. A quarter girth, 10007557.176 metres, takes 100075.57
// seconds at 100, 66717.05 at 150 and 50037.79 at 200. A speed that is
// not above nought, nought or below it, is passed over to the next. The
// leg is begun at rest and so is straight.
func TestTheLegsSpeedIsTheWaypointsThenTheRegimesThenTheEnvelopesForAir(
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
		leg := legOf(test, waypoints.Air{Speed: row.regime}, plan)
		nearDuration(test, row.what, leg.Takes(), seconds(quarterGirth/row.want))
		nearNumber(test, row.what, leg.At(0).Velocity.Len(), row.want,
			speedWithin)
	}
}

// TestAnAirLegWithNoSpeedAboveNoughtAnywhereOrTooSlowToTimeIsRefused
//
//	tests: Air.Leg
//	behaviour: an air leg with no speed above nought anywhere, or one too slow for a duration, is refused
//	anti-test of: TestTheLegsSpeedIsTheWaypointsThenTheRegimesThenTheEnvelopesForAir
//	added: 2026-12-15
//
// The nearest accepted is the slowest row of the test above, a metre a
// second. A speed of a billionth of a metre a second needs 1e16
// seconds, more than the 9.2e9 a duration holds, 292 years.
func TestAnAirLegWithNoSpeedAboveNoughtAnywhereOrTooSlowToTimeIsRefused(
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
		leg, err := waypoints.Air{Speed: row.regime}.Leg(plan)
		refusedWith(test, row.what, err, "finish")
		if leg != nil {
			test.Errorf("%s: a leg came with the refusal: %v", row.what, leg)
		}
	}
}

// maxRoll is the greatest and the least roll, in degrees, of a leg over
// its first 150 seconds, read every half second.
func maxRoll(leg waypoints.Leg) (most, least float64) {
	for half := 0; half <= 300; half++ {
		roll := cockpitOf(leg.At(seconds(float64(half) / 2))).roll
		most, least = max(most, roll), min(least, roll)
	}
	return most, least
}

// TestTheBankIsTheRegimesThenTheEnvelopesThenThePicked
//
//	tests: Air.Leg
//	behaviour: the banked roll is the first above nought of the regime's, the envelope's and 25 degrees
//	added: 2026-12-15
//
// The roll of a turn reaches its bank and no more, so the greatest roll
// over the turn is the bank in degrees. The regime's 30 degrees beat
// the envelope's 20; a nought, a bank below nought, or one that is no
// number, is passed over to the envelope's 20 or, when that is nought
// too, to the picked 25. The turn is to the right, so the roll never goes
// below nought.
func TestTheBankIsTheRegimesThenTheEnvelopesThenThePicked(test *testing.T) {
	nan := math.NaN()
	for _, row := range []struct {
		what     string
		regime   float64
		envelope float64
		want     float64
	}{{"the regime's", 30 * maths.Degree, 20 * maths.Degree, 30},
		{"the regime's nought", 0, 20 * maths.Degree, 20},
		{"the regime's below nought", -1, 20 * maths.Degree, 20},
		{"the regime's no number", nan, 20 * maths.Degree, 20},
		{"the envelope's nought", 0, 0, 25}} {
		plan := startNorth(test, turnSpeed, 0, onEarth(test, "finish", 0, 1, 0))
		plan.Envelope.Bank = row.envelope
		leg := legOf(test, waypoints.Air{Speed: turnSpeed, Bank: row.regime},
			plan)
		most, least := maxRoll(leg)
		nearDegrees(test, row.what+": greatest roll", most, row.want)
		nearDegrees(test, row.what+": least roll", least, 0)
	}
}

// TestABankOfAQuarterTurnOrMoreIsRefusedAndOneJustUnderIsNot
//
//	tests: Air.Leg
//	behaviour: a bank of a quarter turn, or beyond, from the regime or the envelope, is refused naming it
//	anti-test of: TestTheBankIsTheRegimesThenTheEnvelopesThenThePicked
//	added: 2026-12-15
//
// A bank of a quarter turn has no tangent, and one beyond it has a
// tangent below nought, and so a radius below nought. The banks refused
// are 1.5707963 (a quarter turn), 2 (as one might write 25 for degrees)
// and the envelope's 1.6; a bank 0.01 radians under the quarter turn,
// 1.5607963, is flown, with a radius of about 40 metres.
func TestABankOfAQuarterTurnOrMoreIsRefusedAndOneJustUnderIsNot(
	test *testing.T) {
	finish := onEarth(test, "finish", 0, 1, 0)
	for _, row := range []struct {
		what     string
		regime   float64
		envelope float64
	}{{"a quarter turn", math.Pi / 2, 0}, {"two radians", 2, 0},
		{"the envelope's 1.6", 0, 1.6}} {
		plan := startNorth(test, turnSpeed, 0, finish)
		plan.Envelope.Bank = row.envelope
		leg, err := waypoints.Air{Speed: turnSpeed, Bank: row.regime}.Leg(plan)
		refusedWith(test, row.what, err, "finish", "bank")
		if leg != nil {
			test.Errorf("%s: a leg came with the refusal: %v", row.what, leg)
		}
	}
	leg, err := waypoints.Air{Speed: turnSpeed, Bank: math.Pi/2 - 0.01}.Leg(
		startNorth(test, turnSpeed, 0, finish))
	accepted(test, "a bank just under a quarter turn", err)
	if leg == nil || leg.Takes() <= 0 {
		test.Errorf("a bank just under a quarter turn gave %v", leg)
	}
}

// heightAt is the height of a leg's vehicle a time into the leg.
func heightAt(leg waypoints.Leg, into time.Duration) float64 {
	return cockpitOf(leg.At(into)).height
}

// TestTheRatesAreTheRegimesThenTheEnvelopesThenThePickedUpAndDown
//
//	tests: Air.Leg
//	behaviour: climbs and descents run at the regime's rate, the envelope's, or 15 m/s, the first above nought
//	added: 2026-12-15
//
// Forty seconds into a climb from the ground to 3000 metres the height
// is 40 times the rate: 1200 at the regime's 30, 800 at the envelope's 20
// when the regime's is nought, below nought or no number, and 600 at
// the picked 15 when neither is. Forty seconds into a descent from 3000
// it is 3000 less 40 times the rate: 2000 at the regime's Descent of
// 25, 2520 at the envelope's Dive of 12, 2400 at the picked 15.
func TestTheRatesAreTheRegimesThenTheEnvelopesThenThePickedUpAndDown(
	test *testing.T) {
	nan := math.NaN()
	for _, row := range []struct {
		what     string
		from, to float64
		regime   waypoints.Air
		envelope waypoints.Envelope
		want     float64
	}{{"the regime's climb", 0, climbHeight,
		waypoints.Air{Climb: 30}, waypoints.Envelope{Climb: 20}, 1200},
		{"the envelope's climb", 0, climbHeight, waypoints.Air{},
			waypoints.Envelope{Climb: 20}, 800},
		{"the regime's climb below nought", 0, climbHeight,
			waypoints.Air{Climb: -3}, waypoints.Envelope{Climb: 20}, 800},
		{"the regime's climb no number", 0, climbHeight,
			waypoints.Air{Climb: nan}, waypoints.Envelope{}, 600},
		{"the picked climb", 0, climbHeight, waypoints.Air{},
			waypoints.Envelope{}, 600},
		{"the regime's descent", climbHeight, 0, waypoints.Air{Descent: 25},
			waypoints.Envelope{Dive: 12}, 2000},
		{"the envelope's dive", climbHeight, 0, waypoints.Air{},
			waypoints.Envelope{Dive: 12}, 2520},
		{"the picked descent", climbHeight, 0, waypoints.Air{},
			waypoints.Envelope{}, 2400}} {
		plan := planFor(onEarth(test, "start", 0, 0, row.from),
			onEarth(test, "finish", 0, 10, row.to), row.envelope)
		row.regime.Speed = turnSpeed
		leg := legOf(test, row.regime, plan)
		nearNumber(test, row.what, heightAt(leg, 40*time.Second), row.want,
			placeWithin)
	}
}

// TestAClimbIgnoresTheDescentRatesAndADescentIgnoresTheClimbRates
//
//	tests: Air.Leg
//	behaviour: a climb is not flown at the Descent or Dive rate, nor a descent at the Climb rate
//	anti-test of: TestTheRatesAreTheRegimesThenTheEnvelopesThenThePickedUpAndDown
//	added: 2026-12-15
//
// A climb of 3000 metres with Descent and Dive of 99 is flown at the
// picked 15: 600 metres at 40 seconds, not 3960 (which is over the
// 3000). A descent with Climb 99 in the regime and the envelope is flown
// at 15: 2400 at 40 seconds.
func TestAClimbIgnoresTheDescentRatesAndADescentIgnoresTheClimbRates(
	test *testing.T) {
	for _, row := range []struct {
		what     string
		from, to float64
		regime   waypoints.Air
		envelope waypoints.Envelope
		want     float64
	}{{"a climb", 0, climbHeight, waypoints.Air{Descent: 99, Speed: turnSpeed},
		waypoints.Envelope{Dive: 99}, 600},
		{"a descent", climbHeight, 0, waypoints.Air{Climb: 99, Speed: turnSpeed},
			waypoints.Envelope{Climb: 99}, 2400}} {
		plan := planFor(onEarth(test, "start", 0, 0, row.from),
			onEarth(test, "finish", 0, 10, row.to), row.envelope)
		leg := legOf(test, row.regime, plan)
		nearNumber(test, row.what, heightAt(leg, 40*time.Second), row.want,
			placeWithin)
	}
}

// TestTheTurnsRadiusUsesTheBodysGMOverItsMeanRadiusSquaredForItsGravity
//
//	tests: Air.Leg
//	behaviour: on a Moon of GM 4.9e12 and radius 1737.4 km a 200 m/s turn has the radius 52843 m
//	added: 2026-12-15
//
// The surface gravity is 4.9e12 over 1737400 squared, 1.62329124 metres
// a second squared, and the radius is 40000 over (1.62329124 times
// 0.466307658), 52843.430 metres, 0.0304152353 radians of the sphere.
//
// A leg begun north to a waypoint 10 degrees east is a turn of 94152.957
// metres, 470.7647867 seconds, ending at 1.7039265 north, 2.1081149
// east, and 244788.203 metres of straight: 338941.160 metres, 1694.7058023
// seconds. On the Earth's gravity the radius would be 8735 metres.
func TestTheTurnsRadiusUsesTheBodysGMOverItsMeanRadiusSquaredForItsGravity(
	test *testing.T) {
	moon := frame.Fixed{Called: "moon", MeanRadius: moonRadius, Mu: moonGM}
	start, err := waypoints.On(moon, "start", frame.Geodetic{})
	accepted(test, "a place on the moon", err)
	finish, err := waypoints.On(moon, "finish", deg(0, 10, 0))
	accepted(test, "another place on the moon", err)
	plan := planFor(start, finish, waypoints.Envelope{})
	plan.From.Velocity = maths.V(0, turnSpeed, 0)
	leg := legOf(test, waypoints.Air{Speed: turnSpeed}, plan)
	nearDuration(test, "takes", leg.Takes(), seconds(1694.70580229386))
	nearVec(test, "the turn's end", leg.At(seconds(470.764786653226)).Place,
		frame.Place(moon, deg(1.703926473886698, 2.108114896376748, 0)),
		placeWithin)
	nearVec(test, "end place", leg.At(leg.Takes()).Place, finish.Place,
		placeWithin)
}

// TestABodyWithNoGMIsRefusedWhateverTheLeg
//
//	tests: Air.Leg
//	behaviour: an air leg on a body whose GM is nought is refused naming the body, even from rest
//	anti-test of: TestTheTurnsRadiusUsesTheBodysGMOverItsMeanRadiusSquaredForItsGravity
//	added: 2026-12-15
//
// The Earth with its gravitational parameter taken to nought is a body
// that validates, and has no surface gravity to bank against. The nearest
// accepted is the Earth itself, in every test above.
func TestABodyWithNoGMIsRefusedWhateverTheLeg(test *testing.T) {
	bare := frame.Earth()
	bare.Mu = 0
	start, err := waypoints.On(bare, "start", frame.Geodetic{})
	accepted(test, "a place on the bare body", err)
	finish, err := waypoints.On(bare, "finish", deg(0, 90, 0))
	accepted(test, "another place on the bare body", err)
	leg, err := waypoints.Air{Speed: flightSpeed}.Leg(
		planFor(start, finish, waypoints.Envelope{}))
	refusedWith(test, "a body with no GM", err, "finish", "earth", "GM")
	if leg != nil {
		test.Errorf("a leg came with the refusal: %v", leg)
	}
}

// TestMachAtTwentyFourKilometresIsTheSpeedOverTheStandardAirsSoundThere
//
//	tests: Air.Leg, Route.Track, Track.Mach, Sky.Air
//	behaviour: at 950 m/s and 24 km in the standard air a track reads Mach 3.19 and says there is air
//	added: 2026-12-15
//
// The standard atmosphere at 24000 metres geometric: the geopotential
// height is 6356766 times 24000 over (6356766 plus 24000), 23909.7287
// metres, in the layer that starts at 20000 and warms by 1 kelvin in a
// kilometre from 216.65: 216.65 plus 3.9097287, 220.5597287 kelvin. The
// speed of sound is the root of 1.4 times the specific gas constant,
// 8.31432 over 0.0289644, 287.05307, times that: 297.7201484 metres a
//
// second. 950 over that is 3.19091605. The tolerance is the hand figure's
// own, to a hundred thousandth.
func TestMachAtTwentyFourKilometresIsTheSpeedOverTheStandardAirsSoundThere(
	test *testing.T) {
	route := routeOf([]waypoints.Waypoint{
		onEarth(test, "start", 0, 0, highHeight),
		onEarth(test, "finish", 0, 90, highHeight)},
		waypoints.Air{Speed: highSpeed})
	route.Field = waypoints.Sky{Around: frame.Earth()}
	track := trackOf(test, route)
	mach, there := track.Mach(track.End() / 2)
	nearNumber(test, "mach", mach, 3.190916050032, machWithin)
	if !there {
		test.Errorf("there is no air at 24 kilometres")
	}
}

// TestThereIsNoMachWithAnEmptyOrNoFieldAtTheSameSpeedAndHeight
//
//	tests: Air.Leg, Route.Track, Track.Mach
//	behaviour: the same flight with the empty field, or none, reads Mach nought and no air
//	anti-test of: TestMachAtTwentyFourKilometresIsTheSpeedOverTheStandardAirsSoundThere
//	added: 2026-12-15
func TestThereIsNoMachWithAnEmptyOrNoFieldAtTheSameSpeedAndHeight(
	test *testing.T) {
	route := routeOf([]waypoints.Waypoint{
		onEarth(test, "start", 0, 0, highHeight),
		onEarth(test, "finish", 0, 90, highHeight)},
		waypoints.Air{Speed: highSpeed})
	for _, field := range []waypoints.Field{nil, waypoints.Empty{}} {
		route.Field = field
		track := trackOf(test, route)
		if mach, there := track.Mach(track.End() / 2); mach != 0 || there {
			test.Errorf("with the field %v mach is %v, air %v", field, mach, there)
		}
	}
}

// TestSkyGivesTheStandardAirsDensityAndSoundAtAHeightOfTheEarth
//
//	tests: Sky.Air
//	behaviour: at sea level the density is 1.225 and the sound 340.3, with air to 85 km and just below the sea
//	added: 2026-12-15
//
// At sea level the standard has 101325 pascals at 288.15 kelvin: the
// density is 101325 times 0.0289644 over (8.31432 times 288.15),
// 1.22499916 kilograms a cubic metre, which is the textbook's 1.225
// to its four figures; the sound is the root of 1.4 times 287.05307
// times 288.15, 340.2941078 metres a second, the textbook's 340.3. At
// 24000 metres it is 297.7201484; at 85000, in the last layer, it is the
//
// root of 1.4 times 287.05307 times (214.65 less 0.002 times the
// geopotential 83878.4132 less 71000), 188.89317 kelvin: 275.5200757.
// A place 5 millimetres below the sea is taken as at it.
func TestSkyGivesTheStandardAirsDensityAndSoundAtAHeightOfTheEarth(
	test *testing.T) {
	earth := frame.Earth()
	ground := surfaceOf(test, earth)
	sky := waypoints.Sky{Around: earth}
	for _, row := range []struct {
		what    string
		height  float64
		density float64
		sound   float64
	}{{"sea level", 0, 1.22499915588771, 340.294107786935},
		{"5 millimetres below the sea", -0.005, 1.22499915588771,
			340.294107786935},
		{"24 kilometres", highHeight, 0, 297.720148416456},
		{"85 kilometres", 85000, 0, 275.520075701369}} {
		density, sound, there := sky.Air(0, ground,
			frame.Place(earth, frame.Geodetic{Height: row.height}))
		if !there {
			test.Errorf("%s: there is no air", row.what)
		}
		nearNumber(test, row.what+": sound", sound, row.sound, soundWithin)
		if row.density != 0 {
			nearNumber(test, row.what+": density", density, row.density,
				densityWithin)
		}
	}
	density, sound, _ := sky.Air(0, ground, frame.Place(earth, frame.Geodetic{}))
	nearNumber(test, "textbook density", density, 1.225, textbookDensity)
	nearNumber(test, "textbook sound", sound, 340.3, textbookSound)
}

// TestSkyHasNoAirHighAboveTheSeaOrBelowItOrOnAnotherBodyOrWithNoWayToCarryThePlace
//
//	tests: Sky.Air
//	behaviour: no air at 100 km, a metre below the sea, on a body not named earth, or for a place not carried
//	anti-test of: TestSkyGivesTheStandardAirsDensityAndSoundAtAHeightOfTheEarth
//	added: 2026-12-15
//
// The standard stops at 86 kilometres, so 100 kilometres has none, where
// 85 has. It begins at the sea, so a metre below has none, where 5
// millimetres below does. A body with the Earth's numbers called mars has
// none. A body that does not validate, no body, a place in a frame that
// shares nothing with the body's, and a place that is no number: none.
func TestSkyHasNoAirHighAboveTheSeaOrBelowItOrOnAnotherBodyOrWithNoWayToCarryThePlace(
	test *testing.T) {
	earth := frame.Earth()
	ground := surfaceOf(test, earth)
	mars := earth
	mars.Called = "mars"
	onEarthPlace := frame.Place(earth, frame.Geodetic{})
	for _, row := range []struct {
		what  string
		sky   waypoints.Sky
		in    frame.Frame
		place maths.Vec
	}{{"100 kilometres up", waypoints.Sky{Around: earth}, ground,
		frame.Place(earth, frame.Geodetic{Height: 100000})},
		{"a metre below the sea", waypoints.Sky{Around: earth}, ground,
			frame.Place(earth, frame.Geodetic{Height: -1})},
		{"a body called mars", waypoints.Sky{Around: mars}, ground,
			onEarthPlace},
		{"no body", waypoints.Sky{}, ground, onEarthPlace},
		{"a body that does not validate",
			waypoints.Sky{Around: frame.Fixed{Called: "earth"}}, ground,
			onEarthPlace},
		{"a frame sharing nothing", waypoints.Sky{Around: earth},
			handFrame{name: "adrift"}, onEarthPlace},
		{"a place that is no number", waypoints.Sky{Around: earth}, ground,
			maths.V(math.NaN(), 0, 0)}} {
		density, sound, there := row.sky.Air(0, row.in, row.place)
		if there || density != 0 || sound != 0 {
			test.Errorf("%s: density %v, sound %v, air %v", row.what, density,
				sound, there)
		}
	}
}

// TestSkyPullsAsGravityDoesAtTheBodyAloneInAnyFrame
//
//	tests: Sky.Pull, Gravity.Pull
//	behaviour: Sky's pull at the equator is GM over the square of the equatorial radius, and Gravity's anywhere
//	added: 2026-12-15
//
// At (6378137, 0, 0) in the surface frame the distance is the
// equatorial radius and the pull is 3986005e8 over 6378137 squared,
// 4.0680631591e13, which is 9.79828691 metres a second squared, straight
// toward the middle, minus x. In the inertial frame at four hours, at a
// place picked to be off every axis, it is what Gravity of the same
// body gives.
func TestSkyPullsAsGravityDoesAtTheBodyAloneInAnyFrame(test *testing.T) {
	earth := frame.Earth()
	sky := waypoints.Sky{Around: earth}
	pull, err := sky.Pull(0, surfaceOf(test, earth),
		maths.V(earthEquatorial, 0, 0))
	accepted(test, "the pull at the equator", err)
	nearVec(test, "pull at the equator", pull, maths.V(-9.79828690984355, 0, 0),
		pullWithin)
	inertial := inertialOf(test, earth)
	place := maths.V(5e6, 4e6, 3e6)
	got, err := sky.Pull(sixthOfADay, inertial, place)
	accepted(test, "the pull in the inertial frame", err)
	want, err := waypoints.Gravity{Of: []frame.Body{earth}}.Pull(sixthOfADay,
		inertial, place)
	accepted(test, "gravity's pull in the inertial frame", err)
	nearVec(test, "pull in the inertial frame", got, want, unitWithin)
}

// TestSkyOfABodyWithNoGMPullsNothingAndOfNoBodyRefuses
//
//	tests: Sky.Pull
//	behaviour: Sky around a body whose GM is nought pulls nothing at the equator, and around none it refuses
//	anti-test of: TestSkyPullsAsGravityDoesAtTheBodyAloneInAnyFrame
//	added: 2026-12-15
//
// With no gravitational parameter the pull is nought, where the Earth's
// is 9.79828691 at the same place. With no body there is none to pull,
// and it is an ErrRoute, as Gravity's is.
func TestSkyOfABodyWithNoGMPullsNothingAndOfNoBodyRefuses(test *testing.T) {
	bare := frame.Earth()
	bare.Mu = 0
	pull, err := waypoints.Sky{Around: bare}.Pull(0, surfaceOf(test, bare),
		maths.V(earthEquatorial, 0, 0))
	accepted(test, "the pull of a body with no GM", err)
	nearVec(test, "pull", pull, maths.Vec{}, pullWithin)
	_, err = waypoints.Sky{}.Pull(0, surfaceOf(test, bare),
		maths.V(earthEquatorial, 0, 0))
	refusedWith(test, "no body", err)
}

// TestTwoAirLegsWithATurnBetweenThemJoinInPlaceHeadingAndSpeed
//
//	tests: Air.Leg, Route.Track, Track.At, Track.Leg, Track.Heading, Track.RollDegrees, Track.Speed
//	behaviour: a route east then north at 250 m/s is continuous at the join, and the second leg turns left
//	added: 2026-12-15
//
// The first leg is a degree of the equator, 111194.927 metres, 444.7797066
// seconds at 250 metres a second, flown east: heading 90 degrees at its
// end, at the second waypoint, 1 degree east. The second leg starts
// there with the first's place, heading and speed, and the waypoint is
// due north, 90 degrees to the left: it turns left, and in the full
// bank, 30 seconds in, its roll is minus 25. A microsecond either side
//
// of the join the vehicle has moved a quarter of a millimetre, less than
// the tolerance on place, and the heading and speed agree.
func TestTwoAirLegsWithATurnBetweenThemJoinInPlaceHeadingAndSpeed(
	test *testing.T) {
	finish := onEarth(test, "c", 1, 1, 0)
	track := trackOf(test, routeOf([]waypoints.Waypoint{
		onEarth(test, "a", 0, 0, 0), onEarth(test, "b", 0, 1, 0), finish},
		waypoints.Air{Speed: flightSpeed}, waypoints.Air{Speed: flightSpeed}))
	join := seconds(earthMeanRadius * maths.Degree / flightSpeed)
	before, after := join-time.Microsecond, join+time.Microsecond
	if index, _ := track.Leg(before); index != 0 {
		test.Errorf("just before the join it is in leg %d", index)
	}
	if index, _ := track.Leg(after); index != 1 {
		test.Errorf("just after the join it is in leg %d", index)
	}
	for _, at := range []time.Duration{before, after} {
		state, _ := track.At(at)
		nearVec(test, "place", state.Place, atPlace(0, 1, 0), placeWithin)
		nearAngle(test, "heading", track.Heading(at), math.Pi/2, headWithin)
		nearNumber(test, "speed", track.Speed(at), flightSpeed, speedWithin)
		nearDegrees(test, "roll", track.RollDegrees(at), 0)
	}
	nearDegrees(test, "roll 30 seconds on", track.RollDegrees(join+seconds(30)),
		-25)
	end, _ := track.At(track.End())
	nearVec(test, "end place", end.Place, finish.Place, placeWithin)
}

// TestAHoldBetweenTwoAirLegsRestsTheVehicleAndTheNextStartsOnItsCourse
//
//	tests: Air.Leg, Route.Track, Track.At, Track.Heading, Track.RollDegrees, Track.Speed
//	behaviour: with a hold at the join the vehicle rests, then sets out north, straight, on the course
//	anti-test of: TestTwoAirLegsWithATurnBetweenThemJoinInPlaceHeadingAndSpeed
//	added: 2026-12-15
//
// The vehicle waits 10 seconds at the second waypoint: at rest, speed
// nought, in place. The second leg starts at rest, so it has no turn and
// starts on its course, north, 0 degrees, not the first's 90: the heading
// is not carried over, and the roll is nought all through. The leg is a
// degree of meridian, 444.7797066 seconds, so the track ends at twice that
// and the hold, 899.5594131 seconds.
func TestAHoldBetweenTwoAirLegsRestsTheVehicleAndTheNextStartsOnItsCourse(
	test *testing.T) {
	waiting := onEarth(test, "b", 0, 1, 0)
	waiting.Hold = 10 * time.Second
	track := trackOf(test, routeOf([]waypoints.Waypoint{
		onEarth(test, "a", 0, 0, 0), waiting, onEarth(test, "c", 1, 1, 0)},
		waypoints.Air{Speed: flightSpeed}, waypoints.Air{Speed: flightSpeed}))
	join := seconds(earthMeanRadius * maths.Degree / flightSpeed)
	state, _ := track.At(join + 5*time.Second)
	nearVec(test, "place in the hold", state.Place, atPlace(0, 1, 0),
		placeWithin)
	nearNumber(test, "speed in the hold", track.Speed(join+5*time.Second), 0,
		speedWithin)
	setOut := join + 10*time.Second
	nearAngle(test, "heading setting out", track.Heading(setOut), 0, headWithin)
	nearNumber(test, "speed setting out", track.Speed(setOut), flightSpeed,
		speedWithin)
	for second := 0; second <= 400; second += 5 {
		nearDegrees(test, "roll", track.RollDegrees(setOut+seconds(float64(
			second))), 0)
	}
	nearDuration(test, "the track's end", track.End(), 2*join+10*time.Second)
}

// TestAirIsARegimeNamedAirWhateverItIsSetTo
//
//	tests: Air.Name
//	behaviour: Air is a Regime and its name is air, with any speed, bank or rates set
//	added: 2026-12-15
func TestAirIsARegimeNamedAirWhateverItIsSetTo(test *testing.T) {
	for _, regime := range []waypoints.Regime{waypoints.Air{},
		waypoints.Air{Speed: 250, Bank: 0.5, Climb: 10, Descent: 20}} {
		if regime.Name() != "air" {
			test.Errorf("the regime %v is named %q", regime, regime.Name())
		}
	}
}

// TestAirIsNotNamedAsSurfaceIs
//
//	tests: Air.Name, Surface.Name
//	behaviour: Air's name is not Surface's: a route's errors can tell the two regimes apart
//	anti-test of: TestAirIsARegimeNamedAirWhateverItIsSetTo
//	added: 2026-12-15
func TestAirIsNotNamedAsSurfaceIs(test *testing.T) {
	if (waypoints.Air{}).Name() == (waypoints.Surface{}).Name() {
		test.Errorf("Air and Surface are both named %q", waypoints.Air{}.Name())
	}
}

// TestAnAirLegJoinsPlacesSaidInFramesOfOneBody
//
//	tests: Air.Leg
//	behaviour: a leg from a Local frame to a place in the Earth's inertial frame is the leg between the places
//	added: 2026-12-15
//
// As the surface leg's: the Local frame is at 0 north, 0 east, and the
// finish is the place at 90 east, (0, 0, -a), said in the inertial
// frame: at a leaving time of nought the Earth has not turned, so the
// same place; at four hours it has turned 1.05006456 radians, and the
// inertial place above 90 east then is (-a sin t, 0, -a cos t). Both legs
// are the quarter turn, 40030.2287 seconds, said in the surface frame.
func TestAnAirLegJoinsPlacesSaidInFramesOfOneBody(test *testing.T) {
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
		leg := legOf(test, waypoints.Air{Speed: flightSpeed}, plan)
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

// TestAnAirLegRefusesPlacesThatDoNotHangOnOneBodyOrCannotBeCarried
//
//	tests: Air.Leg
//	behaviour: a leg is refused between two bodies, from or to a frame on no body, or from a place not finite
//	anti-test of: TestAnAirLegJoinsPlacesSaidInFramesOfOneBody
//	added: 2026-12-15
//
// A hand-written frame stands in the Earth's surface frame yet hangs on
// no body. The nearest accepted is a Local frame and an inertial frame of
// the one body, in the test above. A start that is no number, said in a
// Local frame, cannot be carried out of it.
func TestAnAirLegRefusesPlacesThatDoNotHangOnOneBodyOrCannotBeCarried(
	test *testing.T) {
	earth := frame.Earth()
	moon := frame.Fixed{Called: "moon", MeanRadius: moonRadius, Mu: moonGM,
		Around: earth}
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
		leg, err := waypoints.Air{Speed: flightSpeed}.Leg(plan)
		refusedWith(test, row.what, err, "finish", row.word)
		if leg != nil {
			test.Errorf("%s: a leg came with the refusal: %v", row.what, leg)
		}
	}
}

// TestAnAirLegOfNoLengthTakesNoTime
//
//	tests: Air.Leg
//	behaviour: a leg from a place to itself takes no time and holds there, at no speed
//	added: 2026-12-15
func TestAnAirLegOfNoLengthTakesNoTime(test *testing.T) {
	here := onEarth(test, "here", 30, 60, 100)
	leg := legOf(test, waypoints.Air{Speed: flightSpeed},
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

// TestAnAirLegOfAMetreTakesAsLongAsAMetreAtItsSpeed
//
//	tests: Air.Leg
//	behaviour: a leg of one metre at two metres a second takes half a second, and moves at that speed
//	anti-test of: TestAnAirLegOfNoLengthTakesNoTime
//	added: 2026-12-15
//
// A longitude of one over the mean radius is a metre on the sphere.
func TestAnAirLegOfAMetreTakesAsLongAsAMetreAtItsSpeed(test *testing.T) {
	away, err := waypoints.On(frame.Earth(), "away",
		frame.Geodetic{Longitude: 1 / earthMeanRadius})
	accepted(test, "a metre away", err)
	leg := legOf(test, waypoints.Air{Speed: 2},
		planFor(onEarth(test, "here", 0, 0, 0), away, waypoints.Envelope{}))
	nearDuration(test, "takes", leg.Takes(), 500*time.Millisecond)
	nearNumber(test, "speed", leg.At(0).Velocity.Len(), 2, speedWithin)
}

// TestAnAirLegFromAPoleSetsOutAlongTheMeridianOfTheWaypoint
//
//	tests: Air.Leg
//	behaviour: a leg from the north pole to 90 east sets out due south down that meridian, 45 north half way
//	added: 2026-12-15
//
// A pole has no longitude, and the leg takes that of the place aimed at,
// 90 east. A quarter girth at 250 metres a second, 40030.2287 seconds.
// The first heading is south, so the velocity is 250 times minus the
// north there, which at the pole on longitude 90 degrees is (0, 0, 1):
// (0, 0, -250). Up is y, the right hand is x and the arrow behind is
// z. Half way it is at 45 north, 90 east, on the meridian.
func TestAnAirLegFromAPoleSetsOutAlongTheMeridianOfTheWaypoint(
	test *testing.T) {
	pole, err := waypoints.On(frame.Earth(), "pole",
		frame.Geodetic{Latitude: math.Pi / 2})
	accepted(test, "the pole", err)
	leg := legOf(test, waypoints.Air{Speed: flightSpeed},
		planFor(pole, onEarth(test, "finish", 0, 90, 0), waypoints.Envelope{}))
	nearDuration(test, "takes", leg.Takes(), quarterTime)
	start := leg.At(0)
	nearVec(test, "start velocity", start.Velocity, maths.V(0, 0, -flightSpeed),
		speedWithin)
	nearTurn(test, "start facing", start.Facing, maths.Orientation{
		X: maths.XAxis, Y: maths.YAxis, Z: maths.ZAxis}, unitWithin)
	middle := leg.At(leg.Takes() / 2)
	nearVec(test, "middle", middle.Place, atPlace(45, 90, 0), placeWithin)
	nearAngle(test, "middle longitude",
		frame.Geodesy(frame.Earth(), middle.Place).Longitude, math.Pi/2,
		nearLongitude)
}

// TestAnAirLegFromOneDegreeOffAPoleKeepsItsOwnLongitude
//
//	tests: Air.Leg
//	behaviour: a leg from 89 north, 0 east to 90 east on the equator sets out east and passes 89 east
//	anti-test of: TestAnAirLegFromAPoleSetsOutAlongTheMeridianOfTheWaypoint
//	added: 2026-12-15
//
// As the surface leg's: the midpoint of the great circle has longitude
// atan of By over cos 89 plus Bx, with By = 1 and Bx = 0: atan2(1,
// 0.0174524), 89.00015 degrees, and latitude 44.9913. Its first heading,
// from tan = sin 90 cos 0 over (cos 89 sin 0 less sin 89 cos 0 cos 90),
// is 1 over 0, due east: not a leg down the 90 east meridian.
func TestAnAirLegFromOneDegreeOffAPoleKeepsItsOwnLongitude(test *testing.T) {
	leg := legOf(test, waypoints.Air{Speed: flightSpeed},
		planFor(onEarth(test, "start", 89, 0, 0),
			onEarth(test, "finish", 0, 90, 0), waypoints.Envelope{}))
	nearAngle(test, "first heading", cockpitOf(leg.At(0)).heading, math.Pi/2,
		headWithin)
	middle := frame.Geodesy(frame.Earth(), leg.At(leg.Takes()/2).Place)
	nearAngle(test, "middle longitude", middle.Longitude, 89*maths.Degree,
		nearLongitude)
	nearAngle(test, "middle latitude", middle.Latitude, 44.9913*maths.Degree,
		nearLongitude)
}

// plainFrame is a frame on no body: a root that hangs on nothing, in
// which the meeting tests lay their straight lines.
var plainFrame = handFrame{name: "plain"}

// drift is a hand-written mover that holds a straight course at a
// constant velocity in a frame, from a place at a time of nought: a
// ship that keeps its heading and speed.
type drift struct {
	in       frame.Frame
	from     maths.Vec
	velocity maths.Vec
}

// Where is the frame, the place the mover has got to, and its velocity.
func (mover drift) Where(at time.Duration) (frame.Frame, maths.Vec,
	maths.Vec) {
	return mover.in, mover.from.Add(mover.velocity.Scale(at.Seconds())),
		mover.velocity
}

// shifting is a hand-written mover that stands still: early, said in one
// frame, and from a time on said in another. Its two places are
// the same place when the frames are those of the test that uses it.
type shifting struct {
	early, late           frame.Frame
	earlyPlace, latePlace maths.Vec
	from                  time.Duration
}

// Where is the early frame and place before the time given, the late
// ones from it, at rest.
func (mover shifting) Where(at time.Duration) (frame.Frame, maths.Vec,
	maths.Vec) {
	if at < mover.from {
		return mover.early, mover.earlyPlace, maths.Vec{}
	}
	return mover.late, mover.latePlace, maths.Vec{}
}

// chase is a hand-written regime: a straight line in the frame of the plan
// from the plan's start to the waypoint, at a speed, or in the time
// asked when the waypoint is timed. It notes each plan it is handed.
type chase struct {
	speed float64
	log   *[]waypoints.Plan
}

// Name is the word chase.
func (chase) Name() string { return "chase" }

// Leg is the straight line, after noting the plan.
func (regime chase) Leg(plan waypoints.Plan) (waypoints.Leg, error) {
	if regime.log != nil {
		*regime.log = append(*regime.log, plan)
	}
	away := plan.To.Place.Sub(plan.From.Place)
	taking := seconds(away.Len() / regime.speed)
	if plan.To.Timed {
		taking = plan.To.When - plan.Leaves
	}
	velocity := maths.Vec{}
	if taking > 0 {
		velocity = away.Scale(1 / taking.Seconds())
	}
	return lineLeg{plan: plan, taking: taking, facing: plan.From.Facing,
		velocity: velocity}, nil
}

// meetRoute is a route in the plain frame from its origin to a Meeting
// with a mover, flown by a chase at the hunter's speed, which notes the
// plans it is handed.
func meetRoute(mover waypoints.Mover, plans *[]waypoints.Plan) waypoints.Route {
	return routeOf([]waypoints.Waypoint{{Name: "hunter", In: plainFrame},
		waypoints.Meeting("tanker", mover)},
		chase{speed: hunterSpeed, log: plans})
}

// TestAMeetingWithAMoverThatStandsStillIsTheSameAsAPlainWaypointThere
//
//	tests: Meeting, Route.Track
//	behaviour: a Meeting with a mover standing still is the plain waypoint at its place, worked out in one plan
//	added: 2026-12-15
//
// Meeting gives the name and the mover and asks nothing else of the
// waypoint. A mover that stands at (1000, 0, 0) is where the plain waypoint
// is: a hunter at 100 metres a second takes ten seconds to it either
// way, arrives at the same state, and is handed one plan, whose waypoint
// has the name, the place and the frame of the mover's, and still the
// mover.
func TestAMeetingWithAMoverThatStandsStillIsTheSameAsAPlainWaypointThere(
	test *testing.T) {
	still := drift{in: plainFrame, from: maths.V(1000, 0, 0)}
	meeting := waypoints.Meeting("tanker", still)
	if meeting.Name != "tanker" || meeting.With != waypoints.Mover(still) ||
		meeting.Timed || meeting.Headed || meeting.Speed != 0 ||
		meeting.Hold != 0 {
		test.Errorf("Meeting gave %+v", meeting)
	}
	var plans []waypoints.Plan
	got := trackOf(test, meetRoute(still, &plans))
	plain := trackOf(test, routeOf([]waypoints.Waypoint{
		{Name: "hunter", In: plainFrame},
		{Name: "tanker", In: plainFrame, Place: maths.V(1000, 0, 0)}},
		chase{speed: hunterSpeed}))
	if got.End() != plain.End() || got.End() != 10*time.Second {
		test.Errorf("the tracks end at %v and %v, want 10s", got.End(),
			plain.End())
	}
	gotState, _ := got.At(got.End())
	plainState, _ := plain.At(plain.End())
	nearState(test, "the end", gotState, plainState.Place, plainState.Velocity,
		plainState.Facing)
	if len(plans) != 1 {
		test.Fatalf("the regime was handed %d plans, want 1", len(plans))
	}
	to := plans[0].To
	if to.Name != "tanker" || to.Place != maths.V(1000, 0, 0) ||
		to.In != frame.Frame(plainFrame) || to.With != waypoints.Mover(still) {
		test.Errorf("the plan's waypoint is %+v", to)
	}
}

// TestAMeetingWithAMoverThatMovesIsAimedBeyondWhereItWasAndMetThere
//
//	tests: Meeting, Route.Track
//	behaviour: a mover going away at 50 m/s from 1000 m is met at 1998 m after 19.98 s, not at 1000 m
//	anti-test of: TestAMeetingWithAMoverThatStandsStillIsTheSameAsAPlainWaypointThere
//	added: 2026-12-15
//
// With the hunter at 100 and the mover at 50, from 1000 metres out, the
// time to the aim is the aim over 100 and the aim is 1000 plus 50 times
// the time: 10 seconds to the first, 1000; 1500, which is 15 seconds; and
// so on, the aims being 1000, 1500, 1750, 1875, 1937.5, 1968.75,
// 1984.375, 1992.1875, 1996.09375, 1998.046875, and the next 1999.0234375,
//
// in 20 seconds, a metre less than a thousandth under. The leg aimed at
// 1998.046875 takes 19.98046875 seconds; the plain waypoint's takes ten.
func TestAMeetingWithAMoverThatMovesIsAimedBeyondWhereItWasAndMetThere(
	test *testing.T) {
	slow := drift{in: plainFrame, from: maths.V(1000, 0, 0),
		velocity: maths.V(slowSpeed, 0, 0)}
	var plans []waypoints.Plan
	track := trackOf(test, meetRoute(slow, &plans))
	nearDuration(test, "the end", track.End(), seconds(19.98046875))
	end, _ := track.At(track.End())
	nearVec(test, "the end place", end.Place, maths.V(1998.046875, 0, 0),
		meetPlace)
	if track.End() <= 10*time.Second || end.Place.X <= 1000 {
		test.Errorf("the track is the plain waypoint's: %v, %v", track.End(),
			end.Place)
	}
}

// TestAMoverRunningAwayFasterIsFlownToTheLastPlaceLookedAtAfterTheRounds
//
//	tests: Meeting, Route.Track
//	behaviour: a mover going away at 200 m/s from a hunter at 100 gets 12 plans, the last aimed at 4095000 m
//	added: 2026-12-15
//
// The aims are 1000 plus 200 times the time the leg to the last took,
// which is the aim over 100: each is twice the last plus 1000, so the
// aims go 1000, 3000, 7000, ... , 2000 times 2 to the k less 1000: the
// twelfth plan, k = 11, is aimed at 4095000, and the leg takes 40950
// seconds. The mover is then at 8191000 metres: it was never met.
func TestAMoverRunningAwayFasterIsFlownToTheLastPlaceLookedAtAfterTheRounds(
	test *testing.T) {
	runner := drift{in: plainFrame, from: maths.V(1000, 0, 0),
		velocity: maths.V(runnerSpeed, 0, 0)}
	var plans []waypoints.Plan
	track := trackOf(test, meetRoute(runner, &plans))
	if len(plans) != meetLimit {
		test.Fatalf("the regime was handed %d plans, want %d", len(plans),
			meetLimit)
	}
	nearNumber(test, "the last aim", plans[meetLimit-1].To.Place.X, 4095000,
		meetPlace)
	nearDuration(test, "the end", track.End(), seconds(40950))
	end, _ := track.At(track.End())
	nearNumber(test, "the end place", end.Place.X, 4095000, meetPlace)
}

// TestAMoverSlowerThanTheHunterIsMetInTenPlansWithinAMetre
//
//	tests: Meeting, Route.Track
//	behaviour: a mover at 50 m/s against a hunter at 100 is met in 10 plans, within a metre of where it is
//	anti-test of: TestAMoverRunningAwayFasterIsFlownToTheLastPlaceLookedAtAfterTheRounds
//	added: 2026-12-15
//
// The aims are those of the test above for a mover at 50: they move
// by 500, 250, 125, 62.5, 31.25, 15.625, 7.8125, 3.90625, 1.953125 and
// 0.9765625 metres, the first ten of which are over a metre, and the
// tenth plan's is the first under: ten plans, fewer than twelve. The leg
// ends at 1998.046875 with the mover at 1999.0234375, 0.9766 metres on.
func TestAMoverSlowerThanTheHunterIsMetInTenPlansWithinAMetre(
	test *testing.T) {
	slow := drift{in: plainFrame, from: maths.V(1000, 0, 0),
		velocity: maths.V(slowSpeed, 0, 0)}
	var plans []waypoints.Plan
	track := trackOf(test, meetRoute(slow, &plans))
	if len(plans) != 10 {
		test.Errorf("the regime was handed %d plans, want 10", len(plans))
	}
	end, _ := track.At(track.End())
	_, there, _ := slow.Where(track.End())
	if gap := there.Sub(end.Place).Len(); !(gap > 0 && gap <= metreAgree) {
		test.Errorf("the mover is %v metres from the end, want under a metre",
			gap)
	}
}

// TestATrackIsAMoverWhoseWhereIsItsAtInItsLegsFrame
//
//	tests: Track.Where, Track.At
//	behaviour: Where is At's frame, place and velocity: a track serves where a Mover is asked for
//	added: 2026-12-15
//
// A line 1200 metres east and 500 up in ten seconds has the velocity (120,
// 50, 0) at every time within it, in the Local frame it is flown in.
func TestATrackIsAMoverWhoseWhereIsItsAtInItsLegsFrame(test *testing.T) {
	local := localOf(test, frame.Earth(), deg(0, 0, 0))
	track := lineTrack(test, local, maths.Vec{}, maths.V(1200, 500, 0),
		climbingEast)
	var mover waypoints.Mover = track
	for _, at := range []time.Duration{0, 5 * time.Second, 10 * time.Second} {
		in, place, velocity := mover.Where(at)
		state, from := track.At(at)
		if in.Name() != from.Name() || place != state.Place ||
			velocity != state.Velocity {
			test.Errorf("at %v Where gives %v %v %v, At gives %v %v", at, in,
				place, velocity, from, state)
		}
	}
	_, _, velocity := mover.Where(5 * time.Second)
	nearVec(test, "the velocity", velocity, maths.V(120, 50, 0), speedWithin)
}

// TestATrackHoldsAndIsAtRestBeforeItsStartAndAfterItsEndAsAtDoes
//
//	tests: Track.Where, Track.At
//	behaviour: Where before the start and after the end is the first and last place, at rest, as At gives
//	anti-test of: TestATrackIsAMoverWhoseWhereIsItsAtInItsLegsFrame
//	added: 2026-12-15
//
// Before the start the vehicle is at the line's first place, (0, 0, 0),
// and after the end at its last, (1200, 500, 0), with no velocity
// either time, though the line is flown at (120, 50, 0).
func TestATrackHoldsAndIsAtRestBeforeItsStartAndAfterItsEndAsAtDoes(
	test *testing.T) {
	local := localOf(test, frame.Earth(), deg(0, 0, 0))
	track := lineTrack(test, local, maths.Vec{}, maths.V(1200, 500, 0),
		climbingEast)
	for _, row := range []struct {
		at    time.Duration
		place maths.Vec
	}{{-time.Hour, maths.Vec{}}, {time.Hour, maths.V(1200, 500, 0)}} {
		in, place, velocity := track.Where(row.at)
		nearVec(test, "place", place, row.place, placeWithin)
		nearVec(test, "velocity", velocity, maths.Vec{}, speedWithin)
		if in.Name() != local.Name() {
			test.Errorf("at %v the frame is %q", row.at, in.Name())
		}
	}
}

// TestAMoverSaidInAnotherFrameLaterIsComparedInOneFrameAndMet
//
//	tests: Meeting, Route.Track, Surface.Leg
//	behaviour: a mover first said in a Local frame and later in the surface frame, standing still, is met there
//	added: 2026-12-15
//
// The same ground place, 3000 metres east of the Local frame's origin on
// the equator, is (3000, 0, 0) in it and (6378137, 0, -3000) in the
// surface frame. The leg to it is the one of the pursuit's first test,
// 4.70356748e-4 radians along the equator, 19.9776465 seconds at 150,
// and ends 3000 metres east. The second look, at the end of the leg, is in
// the surface frame: the aim and the mover agree, and it is one round.
func TestAMoverSaidInAnotherFrameLaterIsComparedInOneFrameAndMet(
	test *testing.T) {
	earth := frame.Earth()
	local := localOf(test, earth, deg(0, 0, 0))
	still := shifting{early: local, late: surfaceOf(test, earth),
		earlyPlace: maths.V(3000, 0, 0),
		latePlace:  maths.V(frame.Place(earth, frame.Geodetic{}).X, 0, -3000),
		from:       10 * time.Second}
	track := trackOf(test, routeOf([]waypoints.Waypoint{
		{Name: "hunter", In: local}, waypoints.Meeting("tanker", still)},
		waypoints.Surface{Speed: chaseSpeed}))
	nearDurationWithin(test, "the end", track.End(), seconds(groundMeet))
	end, err := track.In(track.End(), local)
	accepted(test, "the end in the Local frame", err)
	nearVec(test, "the end place", end.Place, maths.V(3000, 0, 0), meetPlace)
}

// nearDurationWithin stops the test unless two durations are within the
// meeting tolerance.
func nearDurationWithin(test *testing.T, what string, got, want time.Duration) {
	test.Helper()
	if gap := got - want; gap > meetTime || gap < -meetTime {
		test.Errorf("%s: got %v, want %v (within %v)", what, got, want,
			meetTime)
	}
}

// TestAMoverWithNoFrameOrNoPlaceOrFramesApartIsRefusedNamingTheWaypoint
//
//	tests: Meeting, Route.Track
//	behaviour: a mover with no frame, a place not finite or frames with nothing in common is refused
//	anti-test of: TestAMoverSaidInAnotherFrameLaterIsComparedInOneFrameAndMet
//	added: 2026-12-15
//
// The nearest accepted is the mover of the test above, whose two frames
// share the Earth. Here the first look gives no frame, or a place that is
// no number; a later look is in a frame that shares nothing with the
// first, or none; the waypoint has no mover at all; and a route that starts on a
// mover that gives no frame.
func TestAMoverWithNoFrameOrNoPlaceOrFramesApartIsRefusedNamingTheWaypoint(
	test *testing.T) {
	plain := waypoints.Waypoint{Name: "away", In: plainFrame,
		Place: maths.V(0, 0, 100)}
	hunter := waypoints.Waypoint{Name: "hunter", In: plainFrame}
	adrift := shifting{early: plainFrame, late: handFrame{name: "adrift"},
		earlyPlace: maths.V(1000, 0, 0), from: time.Second}
	vanishing := shifting{early: plainFrame, earlyPlace: maths.V(1000, 0, 0),
		from: time.Second}
	for _, row := range []struct {
		what   string
		points []waypoints.Waypoint
		word   string
	}{{"no frame", []waypoints.Waypoint{hunter,
		waypoints.Meeting("tanker", drift{})}, "tanker"},
		{"a place that is no number", []waypoints.Waypoint{hunter,
			waypoints.Meeting("tanker", drift{in: plainFrame,
				from: maths.V(math.NaN(), 0, 0)})}, "tanker"},
		{"a later frame with nothing in common", []waypoints.Waypoint{hunter,
			waypoints.Meeting("tanker", adrift)}, "tanker"},
		{"a later look with no frame", []waypoints.Waypoint{hunter,
			waypoints.Meeting("tanker", vanishing)}, "tanker"},
		{"no mover", []waypoints.Waypoint{hunter,
			waypoints.Meeting("tanker", nil)}, "tanker"},
		{"a first waypoint on a mover with no frame", []waypoints.Waypoint{
			waypoints.Meeting("carrier", drift{}), plain}, "carrier"}} {
		track, err := routeOf(row.points, chase{speed: hunterSpeed}).Track()
		refusedWith(test, row.what, err, row.word)
		if track != nil {
			test.Errorf("%s: a track came with the refusal", row.what)
		}
	}
}

// TestATimedMeetingIsAimedAtWhereTheMoverIsAtItsTimeInOnePlan
//
//	tests: Meeting, Route.Track
//	behaviour: a Meeting timed at 30 s is aimed at the mover's place then, 2500 m, in one plan
//	added: 2026-12-15
//
// What is asked of a Meeting is added to the waypoint: it is timed at
// 30 seconds. The mover at 50 metres a second from 1000 is at 2500 then,
// whatever the hunter's speed, and the leg takes the thirty seconds: the
// aim does not move, so it is met in one plan.
func TestATimedMeetingIsAimedAtWhereTheMoverIsAtItsTimeInOnePlan(
	test *testing.T) {
	slow := drift{in: plainFrame, from: maths.V(1000, 0, 0),
		velocity: maths.V(slowSpeed, 0, 0)}
	var plans []waypoints.Plan
	route := meetRoute(slow, &plans)
	route.Points[1].Timed, route.Points[1].When = true, 30*time.Second
	track := trackOf(test, route)
	if len(plans) != 1 {
		test.Fatalf("the regime was handed %d plans, want 1", len(plans))
	}
	nearNumber(test, "the aim", plans[0].To.Place.X, 2500, meetPlace)
	nearDuration(test, "the end", track.End(), 30*time.Second)
	end, _ := track.At(track.End())
	nearNumber(test, "the end place", end.Place.X, 2500, meetPlace)
}

// TestTheSameMeetingNotTimedIsAimedWhereTheHuntersOwnSpeedMeetsIt
//
//	tests: Meeting, Route.Track
//	behaviour: the same meeting with no time asked is aimed at 1998 m, in ten plans, not at 2500 m
//	anti-test of: TestATimedMeetingIsAimedAtWhereTheMoverIsAtItsTimeInOnePlan
//	added: 2026-12-15
func TestTheSameMeetingNotTimedIsAimedWhereTheHuntersOwnSpeedMeetsIt(
	test *testing.T) {
	slow := drift{in: plainFrame, from: maths.V(1000, 0, 0),
		velocity: maths.V(slowSpeed, 0, 0)}
	var plans []waypoints.Plan
	trackOf(test, meetRoute(slow, &plans))
	if len(plans) != 10 {
		test.Fatalf("the regime was handed %d plans, want 10", len(plans))
	}
	nearNumber(test, "the aim", plans[len(plans)-1].To.Place.X, 1998.046875,
		meetPlace)
}

// pursuit works out a hunter's route from the origin of a Local frame, at
// a height in it, to a Meeting with a mover, flown by the regime, and
// gives the hunter's track, the mover's and the frame. The mover is a
// straight track in the frame, 3000 metres east of the origin and
// begins metres south of the line the hunter flies, moving north at 30
// metres a second, for 40 seconds.
func pursuit(test *testing.T, regime waypoints.Regime, height,
	begins float64) (hunter, mover *waypoints.Track, local frame.Frame) {
	test.Helper()
	local = localOf(test, frame.Earth(), deg(0, 0, 0))
	mover = trackOf(test, routeOf([]waypoints.Waypoint{
		{Name: "mover", In: local, Place: maths.V(3000, height, begins)},
		{Name: "gone", In: local, Place: maths.V(3000, height,
			begins-crossSpeed*40)}}, lineRegime{taking: 40 * time.Second}))
	hunter = trackOf(test, routeOf([]waypoints.Waypoint{
		{Name: "hunter", In: local, Place: maths.V(0, height, 0)},
		waypoints.Meeting("mover", mover)}, regime))
	return hunter, mover, local
}

// meetsAt stops the test unless a hunter and a mover are within a metre
// of one another when the hunter's track ends, and the hunter ends where
// and when the hand figures say, in the Local frame.
func meetsAt(test *testing.T, hunter, mover *waypoints.Track,
	local frame.Frame, height, takes float64) {
	test.Helper()
	nearDurationWithin(test, "the meeting's time", hunter.End(), seconds(takes))
	end, err := hunter.In(hunter.End(), local)
	accepted(test, "the end in the Local frame", err)
	nearVec(test, "the meeting's place", end.Place, maths.V(3000, height, 0),
		meetPlace)
	_, there, _ := mover.Where(hunter.End())
	if gap := there.Sub(end.Place).Len(); gap > metreAgree {
		test.Errorf("the mover is %v metres from the hunter at the end", gap)
	}
}

// missesBy stops the test unless a hunter, flown to the place a mover
// began at, ends as far from the mover, in the Local frame, as the hand
// figure says.
func missesBy(test *testing.T, regime waypoints.Regime, height, begins,
	miss float64) {
	test.Helper()
	local := localOf(test, frame.Earth(), deg(0, 0, 0))
	mover := trackOf(test, routeOf([]waypoints.Waypoint{
		{Name: "mover", In: local, Place: maths.V(3000, height, begins)},
		{Name: "gone", In: local, Place: maths.V(3000, height,
			begins-crossSpeed*40)}}, lineRegime{taking: 40 * time.Second}))
	hunter := trackOf(test, routeOf([]waypoints.Waypoint{
		{Name: "hunter", In: local, Place: maths.V(0, height, 0)},
		{Name: "first place", In: local, Place: maths.V(3000, height, begins)}},
		regime))
	end, err := hunter.In(hunter.End(), local)
	accepted(test, "the end in the Local frame", err)
	_, there, _ := mover.Where(hunter.End())
	nearNumber(test, "the miss", there.Sub(end.Place).Len(), miss, meetPlace)
}

// TestAFasterVehicleOnASurfaceLegMeetsAMoverFlyingAStraightTrack
//
//	tests: Meeting, Route.Track, Surface.Leg, Track.Where
//	behaviour: a vehicle at 150 m/s on a surface leg meets a mover crossing at 30 m/s 3000 m east, at 19.98 s
//	added: 2026-12-15
//
// In a Local frame small enough to be flat, 3000 metres east on the
// equator: the hunter flies the equator, at 150 metres a second on the
// sphere, 4.70356748e-4 radians of longitude to it (atan of 3000 over the
// equatorial radius), 2996.646968 metres, 19.9776465 seconds. The mover
// is picked to begin 599.33 metres south of that place, 30 times that
// time, moving north at 30, so as to arrive there with the hunter: the
//
// triangle is the hunter's leg, the mover's, and the gap at the start,
// with a right angle where they meet. The meeting is at (3000, 0, 0).
func TestAFasterVehicleOnASurfaceLegMeetsAMoverFlyingAStraightTrack(
	test *testing.T) {
	hunter, mover, local := pursuit(test, waypoints.Surface{Speed: chaseSpeed},
		0, groundStart)
	meetsAt(test, hunter, mover, local, 0, groundMeet)
}

// TestAVehicleSentToWhereAMoverBeganOnASurfaceLegMissesIt
//
//	tests: Meeting, Route.Track, Surface.Leg, Track.Where
//	behaviour: a surface leg to the mover's first place ends 611 m from the mover, which has moved on
//	anti-test of: TestAFasterVehicleOnASurfaceLegMeetsAMoverFlyingAStraightTrack
//	added: 2026-12-15
//
// The plain waypoint at the mover's first place, 599.33 metres south of
// the crossing, is 4.79775522e-4 radians from the start along the great
// circle, 3056.65 metres, which takes 20.3776937 seconds at 150: the
// mover has gone 611.33 metres north by then.
func TestAVehicleSentToWhereAMoverBeganOnASurfaceLegMissesIt(
	test *testing.T) {
	missesBy(test, waypoints.Surface{Speed: chaseSpeed}, 0, groundStart,
		groundMiss)
}

// TestAFasterVehicleOnAnAirLegMeetsAMoverFlyingAStraightTrack
//
//	tests: Meeting, Route.Track, Air.Leg, Track.Where
//	behaviour: a vehicle at 150 m/s and 1000 m up on an air leg meets a mover crossing at 30 m/s, at 19.97 s
//	added: 2026-12-15
//
// The same triangle at 1000 metres: the angle is atan of 3000 over
// 6379137, 4.70283015e-4 radians, 2996.177211 metres on the sphere,
// 19.9745147 seconds at 150; the mover begins 599.235 metres south, 30
// times that, to arrive with the hunter at (3000, 1000, 0). The place is
// 0.7054 metres above the plane, which the leg climbs at the picked rate
// in the first twentieth of a second.
func TestAFasterVehicleOnAnAirLegMeetsAMoverFlyingAStraightTrack(
	test *testing.T) {
	hunter, mover, local := pursuit(test, waypoints.Air{Speed: chaseSpeed},
		1000, airStart)
	meetsAt(test, hunter, mover, local, 1000, airMeet)
}

// TestAVehicleSentToWhereAMoverBeganOnAnAirLegMissesIt
//
//	tests: Meeting, Route.Track, Air.Leg, Track.Where
//	behaviour: an air leg to the mover's first place ends 611 m from the mover, which has moved on
//	anti-test of: TestAFasterVehicleOnAnAirLegMeetsAMoverFlyingAStraightTrack
//	added: 2026-12-15
//
// The great circle to the mover's first place, 599.235 metres south of
// the crossing, is 4.79697181e-4 radians from the start, 3056.15 metres,
// 20.3743663 seconds at 150: the mover has gone 611.23 metres north.
func TestAVehicleSentToWhereAMoverBeganOnAnAirLegMissesIt(test *testing.T) {
	missesBy(test, waypoints.Air{Speed: chaseSpeed}, 1000, airStart, airMiss)
}

// TestARouteThatStartsOnAMoverStartsWhereItIsAtStartsAndAtRest
//
//	tests: Meeting, Route.Track
//	behaviour: a route starting on a mover at 10 s is handed its start at the mover's place then, at rest
//	added: 2026-12-15
//
// The mover is at 1000 plus 50 times 10, 1500, then, so the first leg
// starts at (1500, 0, 0) with no velocity: a leg of 5000 metres at 100
// takes 50 seconds, so the track starts at 10 and ends at 60.
func TestARouteThatStartsOnAMoverStartsWhereItIsAtStartsAndAtRest(
	test *testing.T) {
	slow := drift{in: plainFrame, from: maths.V(1000, 0, 0),
		velocity: maths.V(slowSpeed, 0, 0)}
	var plans []waypoints.Plan
	route := routeOf([]waypoints.Waypoint{waypoints.Meeting("carrier", slow),
		{Name: "away", In: plainFrame, Place: maths.V(1500, 0, 5000)}},
		chase{speed: hunterSpeed, log: &plans})
	route.Starts = 10 * time.Second
	track := trackOf(test, route)
	if len(plans) != 1 {
		test.Fatalf("the regime was handed %d plans, want 1", len(plans))
	}
	nearVec(test, "the start", plans[0].From.Place, maths.V(1500, 0, 0),
		meetPlace)
	nearVec(test, "the start velocity", plans[0].From.Velocity, maths.Vec{},
		speedWithin)
	if track.Start() != 10*time.Second || track.End() != 60*time.Second {
		test.Errorf("the track runs from %v to %v, want 10s to 1m0s",
			track.Start(), track.End())
	}
}

// TestAVehicleHoldingAtAMeetingStaysWhereItMetWhileTheMoverMovesOn
//
//	tests: Meeting, Route.Track, Track.Leg, Track.At
//	behaviour: held 10 s at a meeting it stays at 1998 m while the mover goes on, and then flies on from there
//	anti-test of: TestARouteThatStartsOnAMoverStartsWhereItIsAtStartsAndAtRest
//	added: 2026-12-15
//
// It meets the mover at 1998.046875, after 19.98046875 seconds, as in the
// tests above, and waits 10 seconds. At 25 seconds it is still there, held,
// at rest, and the mover is at 1000 plus 50 times 25, 2250. The next leg
// starts there, at 29.98046875, for the place 5000 metres from the origin.
func TestAVehicleHoldingAtAMeetingStaysWhereItMetWhileTheMoverMovesOn(
	test *testing.T) {
	slow := drift{in: plainFrame, from: maths.V(1000, 0, 0),
		velocity: maths.V(slowSpeed, 0, 0)}
	meeting := waypoints.Meeting("tanker", slow)
	meeting.Hold = 10 * time.Second
	var plans []waypoints.Plan
	track := trackOf(test, routeOf([]waypoints.Waypoint{
		{Name: "hunter", In: plainFrame}, meeting,
		{Name: "away", In: plainFrame, Place: maths.V(5000, 0, 0)}},
		chase{speed: hunterSpeed, log: &plans},
		chase{speed: hunterSpeed, log: &plans}))
	at := 25 * time.Second
	if index, part := track.Leg(at); index != 0 || part != waypoints.Holding {
		test.Errorf("at 25s it is in leg %d, %s", index, part)
	}
	state, _ := track.At(at)
	nearNumber(test, "the place held", state.Place.X, 1998.046875, meetPlace)
	nearVec(test, "the velocity held", state.Velocity, maths.Vec{}, speedWithin)
	_, there, _ := slow.Where(at)
	nearNumber(test, "the mover", there.X, 2250, meetPlace)
	if len(plans) != 11 {
		test.Fatalf("the regime was handed %d plans, want 10 and 1", len(plans))
	}
	nearNumber(test, "the next leg's start", plans[10].From.Place.X,
		1998.046875, meetPlace)
	nearDuration(test, "the next leg's time", plans[10].Leaves,
		seconds(29.98046875))
}

// TestARiseUnderAMillimetreIsNoRiseAndTheLegFliesLevel
//
//	tests: Air.Leg
//	behaviour: a waypoint half a millimetre higher is flown level, with no climb at the start
//	added: 2026-12-15
//
// A height is read to a millimetre, so half of one is rounding: the leg
// east a degree along the equator, 444.78 seconds at 250 metres a second,
// is level, its climb nought at the start where a climb of 15 metres a
// second would show, and its height the start's, nought, all the way.
func TestARiseUnderAMillimetreIsNoRiseAndTheLegFliesLevel(test *testing.T) {
	leg := legOf(test, waypoints.Air{Speed: flightSpeed},
		planFor(onEarth(test, "start", 0, 0, 0),
			onEarth(test, "finish", 0, 1, 0.0005), waypoints.Envelope{}))
	start := cockpitOf(leg.At(0))
	nearNumber(test, "climb at the start", start.climb, 0, speedWithin)
	nearNumber(test, "height at the end",
		cockpitOf(leg.At(leg.Takes())).height, 0, placeWithin)
}

// TestARiseOfTwoMillimetresIsClimbedAtTheRateFromTheStart
//
//	tests: Air.Leg
//	behaviour: a waypoint two millimetres higher is climbed at 15 m/s at the start, and level a second on
//	anti-test of: TestARiseUnderAMillimetreIsNoRiseAndTheLegFliesLevel
//	added: 2026-12-15
//
// Two millimetres at 15 metres a second take 0.000133 seconds: the climb
// is 15 at the start, and by a second the vehicle is at 0.002, level.
func TestARiseOfTwoMillimetresIsClimbedAtTheRateFromTheStart(test *testing.T) {
	leg := legOf(test, waypoints.Air{Speed: flightSpeed},
		planFor(onEarth(test, "start", 0, 0, 0),
			onEarth(test, "finish", 0, 1, 0.002), waypoints.Envelope{}))
	nearNumber(test, "climb at the start", cockpitOf(leg.At(0)).climb,
		pickedClimb, speedWithin)
	later := cockpitOf(leg.At(time.Second))
	nearNumber(test, "height a second on", later.height, 0.002, 0.0005)
	nearNumber(test, "climb a second on", later.climb, 0, speedWithin)
}

// The headings, in radians, off the course the on-course tests start at,
// and how near the velocity's north part must be to what is worked out.
// Each was picked by the waypoints work, 2026-12-15.
const (
	// offUnder and offOver are 5e-10 and 2e-9 radians, either side of the
	// billionth of a radian, 1e-9, within which Air's comment says a
	// heading is on the course. Picked as under half and over twice it.
	offUnder = 5e-10
	offOver  = 2e-9

	// velocityWithin is a billionth of a metre a second. Picked because
	// the velocity's parts are good to about 1e-13 and the parts to be
	// told apart, 250 times offUnder and offOver, are 1.25e-7 and 5e-7.
	velocityWithin = 1e-9
)

// startEastOff is the plan of a leg from the equator at the prime
// meridian to the equator at 90 east, begun already flying east at 250
// metres a second but for a heading turned north by an angle.
func startEastOff(test *testing.T, off float64) waypoints.Plan {
	test.Helper()
	plan := planFor(onEarth(test, "start", 0, 0, 0),
		onEarth(test, "finish", 0, 90, 0), waypoints.Envelope{})
	plan.From.Velocity = maths.V(0, flightSpeed*math.Sin(off),
		-flightSpeed*math.Cos(off))
	return plan
}

// TestAStartMovingOnItsCourseToWithinABillionthOfARadianHasNoTurn
//
//	tests: Air.Leg
//	behaviour: a start flying east, 5e-10 radians off the course east, sets out straight on the course
//	added: 2026-12-15
//
// The start is flying east to within half a billionth of a radian, which
// is on the course, so it has no turn: it sets out due east, with no
// north in its velocity, (0, 0, -250), and the leg is the quarter of the
// equator, 40030.2287 seconds. Were it turned onto the course, the
// north part would be 250 times 5e-10, 1.25e-7.
func TestAStartMovingOnItsCourseToWithinABillionthOfARadianHasNoTurn(
	test *testing.T) {
	leg := legOf(test, waypoints.Air{Speed: flightSpeed},
		startEastOff(test, offUnder))
	nearDuration(test, "takes", leg.Takes(), quarterTime)
	nearNumber(test, "north part of the start velocity",
		leg.At(0).Velocity.Y, 0, velocityWithin)
}

// TestAStartMovingTwoBillionthsOfARadianOffItsCourseTurnsOntoIt
//
//	tests: Air.Leg
//	behaviour: a start flying east, 2e-9 radians off the course, sets out on its own heading and turns
//	anti-test of: TestAStartMovingOnItsCourseToWithinABillionthOfARadianHasNoTurn
//	added: 2026-12-15
//
// Over the billionth, the start keeps its own heading, and turns onto the
// course: its velocity has a north part of 250 times 2e-9, 5e-7 metres a
// second, which the leg on the course has not.
func TestAStartMovingTwoBillionthsOfARadianOffItsCourseTurnsOntoIt(
	test *testing.T) {
	leg := legOf(test, waypoints.Air{Speed: flightSpeed},
		startEastOff(test, offOver))
	nearNumber(test, "north part of the start velocity",
		leg.At(0).Velocity.Y, flightSpeed*offOver, velocityWithin)
}

// TestARegimeAskedDirectlyIsHandedTheWaypointAsItsCallerPlacedIt
//
//	tests: Surface.Leg, Air.Leg, Meeting
//	behaviour: a regime asked directly flies to the place the plan gives, mover or none, in one working
//	added: 2026-12-15
//
// A plan whose waypoint has a mover but is also placed, at 90 east on
// the equator, is flown to that place, the quarter turn, 40030.2287
// seconds at 250: the regime does not look at the mover, as Route.Track
// does for it. The mover here is one that goes about, which would move
// the aim were it looked at.
func TestARegimeAskedDirectlyIsHandedTheWaypointAsItsCallerPlacedIt(
	test *testing.T) {
	finish := onEarth(test, "finish", 0, 90, 0)
	finish.With = drift{in: finish.In, from: finish.Place,
		velocity: maths.V(0, 1000, 0)}
	for _, regime := range []waypoints.Regime{
		waypoints.Surface{Speed: flightSpeed},
		waypoints.Air{Speed: flightSpeed}} {
		leg := legOf(test, regime,
			planFor(onEarth(test, "start", 0, 0, 0), finish,
				waypoints.Envelope{}))
		nearDuration(test, regime.Name(), leg.Takes(), quarterTime)
	}
}

// TestARegimeAskedDirectlyAboutAMeetingNotWorkedOutIsRefused
//
//	tests: Surface.Leg, Air.Leg, Meeting
//	behaviour: a regime asked directly about a Meeting no one has placed has no frame for it and refuses
//	anti-test of: TestARegimeAskedDirectlyIsHandedTheWaypointAsItsCallerPlacedIt
//	added: 2026-12-15
//
// Meeting gives a waypoint with a name and a mover and no frame, and
// it is Route.Track that places it. The nearest accepted is the same
// waypoint once placed, in the test above.
func TestARegimeAskedDirectlyAboutAMeetingNotWorkedOutIsRefused(
	test *testing.T) {
	meeting := waypoints.Meeting("finish", drift{in: plainFrame})
	for _, regime := range []waypoints.Regime{
		waypoints.Surface{Speed: flightSpeed},
		waypoints.Air{Speed: flightSpeed}} {
		plan := planFor(onEarth(test, "start", 0, 0, 0), meeting,
			waypoints.Envelope{})
		leg, err := regime.Leg(plan)
		refusedWith(test, regime.Name(), err, "finish", regime.Name())
		if leg != nil {
			test.Errorf("%s: a leg came with the refusal", regime.Name())
		}
	}
}
