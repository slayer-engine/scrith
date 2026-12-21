package waypoints

import (
	"time"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/waypoints/frame"
)

// The picked numbers of flight when neither a regime nor an envelope
// gives them. Each was picked by the waypoints work, 2026-12-15, as
// what an aircraft flown gently does, and none is measured.
const (
	// airBank is the bank of a turn, in radians: twenty-five degrees.
	airBank = 0.4363323129985824
	// airRoll is how long an aircraft takes to roll into a bank and
	// out of it.
	airRoll = 2 * time.Second
	// airClimb is the rate of a climb or a descent, in metres a
	// second.
	airClimb = 15.0
)

// Mover is a place that moves: a body, another vehicle's track, a
// ship to be met. At a time it says the frame its place is said in,
// the place, and how the place is moving there. A waypoint with a
// mover is wherever the mover is.
//
// A Track is a Mover, so one vehicle's route may end on another's:
// a wingman joining, a drone leaving its carrier, a tanker met.
type Mover interface {
	Where(at time.Duration) (in frame.Frame, place, velocity maths.Vec)
}

// Meeting is a waypoint that is wherever a mover is, by name. What is
// asked there is added to the waypoint it gives, as for any other.
//
// A regime that travels to such a waypoint aims at where the mover
// will be when the vehicle arrives, found by working the leg out,
// looking at where the mover is at the time that leg would end, and
// working it out again, at most meetRounds times or until the two
// agree to within a metre. A leg that never agrees is flown to the
// last place looked at: the one the last working-out aimed for.
//
// Route.Track does that working-out, round by round, so that every
// regime, Surface, Air and one a caller writes, aims alike and is
// handed a plan whose waypoint is where the mover will be. A
// regime asked directly is handed what its caller gives.
func Meeting(name string, with Mover) Waypoint {
	return Waypoint{Name: name, With: with}
}

// meetRounds is the most times a leg to a moving waypoint is worked
// out. Picked by the waypoints work, 2026-12-15: a target slower
// than the vehicle is met within a metre in a handful.
const meetRounds = 12

// meetWithin is how near, in metres, the place a leg was aimed at
// must be to the mover's place when the leg ends, for the two to
// agree. Picked by the waypoints work, 2026-12-15, as the metre that
// Meeting's comment promises: about the length of a vehicle.
const meetWithin = 1.0

// Where is the track as a Mover: the vehicle's place and velocity at
// a time, in its leg's frame, as At gives them.
func (track *Track) Where(at time.Duration) (in frame.Frame,
	place, velocity maths.Vec) {
	state, in := track.At(at)
	return in, state.Place, state.Velocity
}

// Air is travel through the air as an aircraft flies it. A leg has
// up to three parts. First a turn, when the vehicle starts the leg
// moving on a course that is not the course to its waypoint: a
// level circle, banked, until the waypoint lies straight ahead.
// Then the great circle from where the turn ends to the waypoint.
// And, laid over both, a climb or a descent to the waypoint's height.
//
// Speed is this regime's speed, Bank its bank in radians, and Climb
// and Descent its rates up and down in metres a second. A number
// that is not above nought, or is not finite, is not given.
//
// The speed is one speed for the leg, chosen as Surface chooses it:
// the speed that meets a timed waypoint's time over the whole path,
// turn included; otherwise the waypoint's, this regime's, or the
// envelope's. That speed is found by working the path out at a
// speed, taking the speed that path needs, and doing it again, up
// to airRounds times, until two speeds agree to a nanometre a second.
//
// The turn's radius is the speed squared over the body's surface
// gravity times the tangent of the bank. The surface gravity is the
// body's GM over its mean radius squared. The bank is this regime's
// Bank, or the envelope's, or the picked airBank, and a bank of a
// quarter turn or more is an ErrRoute.
//
// A leg begun at rest has no turn and starts on its course. A start
// is at rest when its speed over the ground is below airRest, a tenth
// of a metre a second, and on its course when its heading is within
// onCourse of the course to the waypoint.
//
// The turn is worked on the sphere of the body's mean radius, as the
// great circle is. Its circle has the turn's radius, and its centre
// lies a radius to the side of the start, abeam, on the side the
// waypoint lies: the right, when the waypoint is dead behind. The
// vehicle goes round the circle that way, the short way round.
//
// The turn ends where the course along the great circle from the
// vehicle to the waypoint is the vehicle's heading: the tangent from
// the circle to the waypoint. It is found from the right spherical
// triangle that the circle's centre, the tangent's foot and the
// waypoint make: the angle at the centre has the cosine of the
// tangent of the radius over the tangent of the centre's distance.
//
// A waypoint inside the circle cannot be reached by turning toward
// it: the turn is flown the other way round, if that reaches it.
// Where neither way does, which needs a circle wider than an eighth
// of the body's girth, the leg is an ErrRoute naming the radius and
// the distance from the start to the waypoint.
//
// The height changes at this regime's Climb going up and Descent
// going down, or the envelope's Climb and Dive, or the picked
// airClimb, from the leg's start until the waypoint's height is
// reached. When the leg is too short for that at the rate, the
// height runs evenly over the whole leg instead, and the leg is
// flown: the route's assessment says the rate was passed.
//
// A rise below a millimetre, which is how well a height is read, is
// none: the leg flies level.
//
// The vehicle's velocity is its speed along its path with its climb
// added. It faces along its velocity, so its pitch is its flight
// path's, and it is rolled by its bank in the turn, right side down
// for a turn to the right. The roll eases in and out with a smooth
// step over airRoll, or over half the turn when the turn is shorter
// than two of them. The leg is said in the body's Surface frame.
//
// The start and the waypoint are each carried to the body's Surface
// frame at the time the leg leaves. A leg that sets out from a pole
// takes the longitude of the waypoint, as a pole has none. A leg of
// no length takes no time. A leg that would take longer than a
// time.Duration holds is an ErrRoute.
//
// It is an ErrRoute when the start and the waypoint do not hang on
// one body, when the body has no GM, when no speed is given anywhere,
// or when a timed waypoint's time is not after the leg leaves. It is
// one too when no speed flies a timed leg's path in its time, and
// when neither way round reaches the waypoint, as set out above.
type Air struct {
	Speed   float64
	Bank    float64
	Climb   float64
	Descent float64
}

// Sky is the field of one body with its air: the body's pull as
// Gravity gives it, and the standard atmosphere over its reference
// surface: the air's density and the speed of sound at the height
// of the place asked, from scrith's own standard air. Above where
// that air is given, and for a body that is not the Earth by name,
// there is no air.
//
// The Earth by name is the body that frame.Earth names. There is
// none, either, below the sea, where the standard begins, except
// that a place within a centimetre below it is taken as at it, as
// frame.Geodesy is good to a millimetre; and none for a place that
// cannot be carried to the body's Surface frame.
//
// The speed of sound is the square root of the ratio of specific
// heats for air times the pressure over the density. That ratio is
// 1.4, seven fifths: for an ideal diatomic gas, which has five
// degrees of freedom, it is defined as the degrees plus two over
// the degrees, and air is very nearly one.
type Sky struct {
	Around frame.Body
}
