package waypoints

import (
	"errors"
	"fmt"
	"math"
	"time"
)

// What the routes and the surface legs count in, each defined.
const (
	nought = 0 // defined: no amount
	unity  = 1 // defined: one

	// two is twice one. Defined.
	two = 2

	// halfTurn is half a turn in radians. Defined: pi.
	halfTurn = math.Pi

	// quarterTurn is a quarter of a turn in radians. Defined.
	quarterTurn = halfTurn / two

	// fullTurn is a whole turn in radians. Defined.
	fullTurn = halfTurn * two

	// fewestPoints is the fewest waypoints a route may have: a start and
	// an end. Defined.
	fewestPoints = two

	// longestSeconds is the most seconds a time.Duration holds, about
	// 292 years: the largest int64 of nanoseconds over a second's
	// nanoseconds. Defined.
	longestSeconds = float64(math.MaxInt64) / float64(time.Second)
)

// restBelow is the speed, in metres a second, below which a vehicle is
// taken as at rest, so that its heading is read from the way it faces and
// not from a velocity that is only rounding. A nanometre a second. It is
// picked by the waypoints work, 2026-12-15: a state carried between
// frames comes back with a velocity good to about 1e-13 metres a second
// when it was at rest, and no vehicle moves as slowly as this.
const restBelow = 1e-9

// poleWithin is how near a pole, as the cosine of the latitude, a place
// must be for it to have no longitude of its own. It is picked by the
// waypoints work, 2026-12-15, as the value package frame takes for a
// place to be at a pole, a millionth of a millionth of a radian, six
// micrometres on the Earth.
const poleWithin = 1e-12

// The regimes' names, as Name gives them.
const (
	// surfaceName is the name of the Surface regime.
	surfaceName = "surface"

	// transferName is the name of the Transfer regime.
	transferName = "transfer"

	// assistName is the name of the Assist regime.
	assistName = "assist"
)

// The names given to what has none, in the words of an error.
const (
	// noFrameName is said of a frame that is not there.
	noFrameName = "no frame"

	// noBodyName is said of a body that is not there.
	noBodyName = "no body"
)

// errNoLeg is the cause given when a regime gives neither a leg nor an
// error.
var errNoLeg = errors.New("the regime gave neither a leg nor an error")

// The words of the refusals, each said by refusal after the sentinel,
// with what it says: the waypoint, leg or body, and the value that is
// wrong.
const (
	// badBodyWords says a waypoint's body is no use, and why.
	badBodyWords = "waypoint %q: its body is no use: %w"

	// nonFiniteWords says a part of a waypoint's place is not finite.
	nonFiniteWords = "waypoint %q: the %s %g is not finite"

	// beyondPoleWords says a waypoint's latitude is past a pole.
	beyondPoleWords = "waypoint %q: the latitude %g is beyond a " +
		"quarter turn"

	// fewWords says a route has too few waypoints.
	fewWords = "route %q has %d waypoints, and needs at least %d"

	// legCountWords says a route's regimes are not one fewer than its
	// waypoints.
	legCountWords = "route %q has %d regimes for %d waypoints, and needs " +
		"one fewer regimes than waypoints"

	// noFrameWords says a waypoint has no frame.
	noFrameWords = "route %q: waypoint %d (%q) has no frame"

	// placeWords says a waypoint's place is not finite.
	placeWords = "route %q: waypoint %d (%q) has the place %v, which is " +
		"not finite"

	// holdWords says a waypoint's hold is below nought.
	holdWords = "route %q: waypoint %d (%q) holds for %v, which is below " +
		"nought"

	// noRegimeWords says a leg has no regime.
	noRegimeWords = "route %q: leg %d has no regime"

	// legWords says a regime refused a leg, and why.
	legWords = "route %q: leg %d (%s) from %q to %q: %w"

	// carryWords says a state could not be carried between frames.
	carryWords = "the state at %v cannot be carried from %q to %q: %w"

	// pullBodyWords says a body of a gravity field is no use, and why.
	pullBodyWords = "gravity: body %d is no use: %w"

	// pullPlaceWords says a place asked of a gravity field is not finite.
	pullPlaceWords = "gravity: the place %v is not finite"

	// pullCarryWords says a place could not be carried to a body's frame.
	pullCarryWords = "gravity: the place %v cannot be carried to the " +
		"inertial frame of body %q: %w"

	// noBodyWords says a leg's two ends do not hang on one body.
	noBodyWords = "%s leg %d to waypoint %q: its start in %q and " +
		"the waypoint in %q do not hang on one body"

	// endsCarryWords says a leg's ends could not be carried to
	// the surface frame.
	endsCarryWords = "%s leg %d to waypoint %q: its ends " +
		"cannot be carried to the surface frame of %q: %w"

	// lateWords says a timed waypoint is not after the leg leaves.
	lateWords = "%s leg %d to waypoint %q: its time %v is not after " +
		"%v, when the leg leaves"

	// speedWords says no speed above nought is given for a leg.
	speedWords = "%s leg %d to waypoint %q has no speed above " +
		"nought: the waypoint's is %g, the regime's %g and the " +
		"envelope's %g"

	// slowWords says a leg would take longer than a duration holds.
	slowWords = "%s leg %d to waypoint %q: %g metres at %g metres a " +
		"second takes %g seconds, longer than a duration holds"

	// unbuiltWords says a regime has no body yet, and what was asked of it.
	unbuiltWords = "%w: %s %s"
)

// refusal is an ErrRoute that says what is wrong: the words, with the
// values put in as Errorf puts them, after the sentinel. A %w among the
// words wraps the cause as well.
func refusal(words string, values ...any) error {
	return fmt.Errorf("%w: "+words, append([]any{ErrRoute}, values...)...)
}

// finite is whether a number is neither no number nor infinite.
func finite(number float64) bool {
	return !math.IsNaN(number) && !math.IsInf(number, nought)
}
