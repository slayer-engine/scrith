// Package waypoints is planned routes: a list of places to pass, a
// way of travelling each leg between them, and the track that comes
// of working the plan out, which says where a vehicle is, how it
// moves and how it is turned at any time.
//
// It is for anything that travels: ships, submarines, aircraft,
// spacecraft, rockets thrown from one place to another, trucks and
// cars, gliders at hypersonic speed, and, by the same interfaces,
// travel from one body to another. How a leg is travelled is a
// Regime, and every kind of travel is one.
//
// Lengths are metres, angles radians, speeds metres a second, and
// time a time.Duration from a scene's start, as in package frame,
// on which this stands.
package waypoints

import (
	"errors"
	"fmt"
	"math"
	"time"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/waypoints/frame"
)

// ErrRoute is the error of a route that cannot be worked out: every
// error this package gives wraps it.
var ErrRoute = errors.New("waypoints: invalid route")

// ErrUnbuilt is the error of a regime that is part of the design and
// has no body yet. It wraps ErrRoute. Travel between bodies is such
// a regime today, and is here so that nothing is built that could
// not live beside it.
var ErrUnbuilt = fmt.Errorf("%w: regime not built", ErrRoute)

// Epoch is the moment a route's time of nought stands for, for legs
// that need to know where the sky's bodies are: a launch window, a
// transfer, a pass by a planet. A route with no epoch is in scene
// time alone, and a regime that needs one says so.
type Epoch struct {
	At time.Time
}

// Waypoint is a place a route passes, said in a frame, with what is
// asked of the vehicle there. Name tells it apart in errors and
// findings.
//
// Timed says the vehicle is to be there at When. Speed, when above
// nought, is the speed to be making on arrival. Headed says it is to
// arrive on Heading, clockwise from north. Hold is how long it waits
// there before the next leg. What is not asked is worked out by the
// legs either side.
//
// With, when not nil, makes the waypoint a moving one: In and Place
// are not read, and the waypoint is wherever the mover is, as
// Meeting says.
type Waypoint struct {
	Name    string
	In      frame.Frame
	Place   maths.Vec
	Timed   bool
	When    time.Duration
	Speed   float64
	Headed  bool
	Heading float64
	Hold    time.Duration
	With    Mover
}

// On is a waypoint on or near a body's surface at a geodetic place,
// said in the body's Surface frame. A body that does not validate,
// or a latitude beyond a quarter turn either way, or any number not
// finite, is an ErrRoute naming the waypoint.
func On(body frame.Body, name string, at frame.Geodetic) (Waypoint, error) {
	ground, err := frame.Surface(body)
	if err != nil {
		return Waypoint{}, refusal(badBodyWords, name, err)
	}
	for _, part := range []struct {
		what  string
		value float64
	}{{"latitude", at.Latitude}, {"longitude", at.Longitude},
		{"height", at.Height}} {
		if !finite(part.value) {
			return Waypoint{}, refusal(nonFiniteWords, name,
				part.what, part.value)
		}
	}
	if math.Abs(at.Latitude) > quarterTurn {
		return Waypoint{}, refusal(beyondPoleWords, name, at.Latitude)
	}
	return Waypoint{Name: name, In: ground,
		Place: frame.Place(body, at)}, nil
}

// Envelope is what a vehicle can do, as the numbers a regime shapes
// a leg by. A regime reads the ones that mean something to it. A
// number of nought is no limit.
//
// Speed is the greatest speed. Turn is the greatest rate of turn in
// radians a second and Bank the greatest bank. Climb and Dive are
// the greatest rates up and down. Depth is the deepest it may go
// below a body's reference surface. Load is the greatest load in
// multiples of standard gravity.
type Envelope struct {
	Speed float64
	Turn  float64
	Bank  float64
	Climb float64
	Dive  float64
	Depth float64
	Load  float64
}

// Field is what a leg is travelled in: the pull on the vehicle and
// the air about it. A regime that needs either is handed a field and
// never makes its own, so that one body, several, or a model from
// elsewhere all serve.
//
// Pull is the acceleration at a place said in a frame at a time, in
// that frame's axes, in metres a second squared. Air is the air's
// density in kilograms a cubic metre and the speed of sound in it
// there; there is false where there is no air to speak of.
type Field interface {
	Pull(at time.Duration, in frame.Frame,
		place maths.Vec) (maths.Vec, error)
	Air(at time.Duration, in frame.Frame,
		place maths.Vec) (density, sound float64, there bool)
}

// Empty is the field of nothing: no pull and no air anywhere.
type Empty struct{}

// Gravity is the field of the pull of bodies taken as points: at a
// place, the sum over the bodies of each one's GM over the square of
// the distance to its middle, toward it, with the place and each
// body's middle carried to one frame at the time asked. It has no
// air. A place within a body's radius of its middle is pulled as if
// on its surface, straight down.
//
// This is the pull a path between bodies, or past one, is worked
// under. It is an ErrRoute from Pull when a body does not validate
// or a place cannot be carried to a body's frame.
//
// At a body's middle itself there is no down, and its pull is nought.
type Gravity struct {
	Of []frame.Body
}

// Plan is what a regime is handed to work one leg out: which leg of
// the route it is, counted from nought, the route's epoch, nil when
// it has none, the state the vehicle starts the leg in and the frame
// that is said in, the time it leaves, the waypoint to reach, and
// the vehicle's envelope and field.
//
// The waypoint is always a place in a frame. A moving one has been
// worked out by Route.Track, as Meeting says: its In and Place are
// where the mover will be on arrival, and its With is left set for
// a regime that wants the mover's velocity there.
type Plan struct {
	Index    int
	Epoch    *Epoch
	From     frame.State
	In       frame.Frame
	Leaves   time.Duration
	To       Waypoint
	Envelope Envelope
	Field    Field
}

// Leg is one leg of a route, worked out. Takes is how long it lasts.
// In is the frame its states are said in. At is the vehicle's state
// a time into the leg, held at its first state before nought and at
// its last after Takes.
type Leg interface {
	Takes() time.Duration
	In() frame.Frame
	At(into time.Duration) frame.State
}

// Regime is a way of travelling a leg: on the sea, under it, along a
// road, through the air, thrown, gliding, in orbit, between bodies.
// It is the interface this package turns on.
//
// Leg works one leg out from a plan. A regime gives the best leg it
// can whenever one can be made at all: when what is asked is more
// than the envelope allows, it flies what was asked and leaves the
// saying so to the route's assessment. Its errors, which wrap
// ErrRoute, are for a plan that makes no sense, places no leg of its
// kind can join, and a regime not built, which is ErrUnbuilt.
//
// Name is the regime's kind, a lower case word, for errors and
// findings.
type Regime interface {
	Name() string
	Leg(plan Plan) (Leg, error)
}

// Surface is travel along a body's surface, as a ship's: from where
// the leg starts to its waypoint on the great circle between them,
// or on a rhumb line when Rhumb is set, at one speed, the height
// running evenly from the start's to the waypoint's.
//
// The speed is the one that brings the vehicle to a timed waypoint
// at its time; otherwise the waypoint's Speed, or this regime's, or
// the envelope's, the first that is above nought. The vehicle faces
// along its course, level, with the local vertical up, and its
// velocity is its speed along the course, in the body's Surface
// frame, in which the leg is said.
//
// It is an ErrRoute when the start and the waypoint do not hang on
// one body, when no speed is given anywhere, or when a timed
// waypoint's time is not after the leg leaves. A leg of no length
// takes no time.
//
// The start and the waypoint are each carried to the body's Surface
// frame at the time the leg leaves. A leg that sets out from a pole
// takes the longitude of the waypoint, as a pole has none. A leg
// that would take longer than a time.Duration holds is an ErrRoute.
//
// The velocity gains the rate the height changes at, along the
// vertical, so that a climbing leg's speed is a little above its
// speed along the course.
//
// Where the waypoint is a Meeting, Route.Track hands the leg the
// place the mover will be at on arrival, as Meeting says, and this
// regime flies there with nothing of its own to do for it.
type Surface struct {
	Rhumb bool
	Speed float64
}

// Transfer is travel from one body's neighbourhood to another's. It
// is part of the design and not built: its Leg is ErrUnbuilt, saying
// which two bodies were asked.
type Transfer struct{}

// Assist is a pass by a body that turns a path, as the middle of a
// transfer. It is part of the design and not built: its Leg is
// ErrUnbuilt, saying which body was asked.
type Assist struct {
	By frame.Body
}

// Route is a plan: waypoints, and for each pair of neighbours the
// regime the leg between them is travelled by, so one fewer regimes
// than waypoints. Starts is the time the vehicle leaves the first
// waypoint. Envelope and Field are the vehicle's and the world's for
// every leg; a nil Field is Empty.
type Route struct {
	Name     string
	Epoch    *Epoch
	Starts   time.Duration
	Points   []Waypoint
	Legs     []Regime
	Envelope Envelope
	Field    Field
}

// Track is a route worked out. It is made by a Route's Track and is
// not changed after. It holds the field the route was worked in, so
// that asking it for Mach takes none.
type Track struct {
	legs  []flown
	field Field
}

// flown is one leg of a track: the leg, when it begins, and how long
// the vehicle holds at its end before the next begins.
type flown struct {
	leg    Leg
	begins time.Duration
	holds  time.Duration
}

// The parts of a track a time may fall in.
const (
	Before  = "before"  // earlier than the track's start
	Flying  = "flying"  // within a leg
	Holding = "holding" // waiting at a waypoint between legs
	After   = "after"   // later than the track's end
)
