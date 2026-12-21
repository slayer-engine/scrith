// Package frame is where a place is said: bodies, the frames that
// hang on them, the carrying of a state from one frame to another,
// and the geodesy of a body's surface. It is the ground package
// waypoints stands on, and knows nothing of routes.
//
// Lengths are metres, angles radians, times seconds or a
// time.Duration from a scene's start, speeds metres a second. Every
// frame is right-handed with y up, as scrith's spaces are.
//
// The geodesy functions take any numbers and give no errors: it is the
// route package that checks a latitude.
package frame

import (
	"errors"
	"fmt"
	"math"
	"time"

	"github.com/slayer-engine/scrith/maths"
)

// ErrFrame is the error of a body, a frame or a place that cannot be
// used: every error this package gives wraps it.
var ErrFrame = errors.New("waypoints/frame: invalid frame")

// Body is a thing in the sky that frames hang on: a planet, a moon,
// a star. Whoever knows where bodies are supplies them, so that an
// ephemeris, a circle or a test's made-up body all serve, and this
// package needs none of its own.
//
// Radius is the body's mean radius and Flattening how much shorter
// its polar radius is than its equatorial one, as a share of the
// equatorial; nought is a sphere. GM is its gravitational parameter
// in metres cubed a second squared, nought when gravity is not
// asked of it. Parent is the body it is placed about, nil for the
// one at the root.
//
// State is where the body's middle is and how it moves at a time,
// in its parent's inertial frame; the root's is nought. Spin is how
// far the body has turned about its pole at that time, eastward, in
// radians, from the turn at which its prime meridian lies on the
// inertial frame's x axis.
//
// Axes is how the body's own inertial axes lie in its parent's inertial
// axes at a time: its Y the body's pole, north, and its X the direction
// its prime meridian points at a Spin of nought. They are three unit
// directions at right angles, and the identity for a body with no
// parent or no tilt.
type Body interface {
	Name() string
	Radius() float64
	Flattening() float64
	GM() float64
	Parent() Body
	State(at time.Duration) (place, velocity maths.Vec, err error)
	Spin(at time.Duration) float64
	Axes(at time.Duration) maths.Orientation
}

// Fixed is the plainest body: one that stands still about its
// parent, or moves at a constant velocity, and turns at a constant
// rate. It serves for a single planet's own routes and for tests.
//
// Rate is its turning in radians a second, eastward, and Phase its
// Spin at a time of nought. At and Moving are its State at a time of
// nought and its constant velocity after. Tilted is its Axes, at every
// time: the zero value is the identity, no tilt.
type Fixed struct {
	Called     string
	MeanRadius float64
	Flat       float64
	Mu         float64
	Rate       float64
	Phase      float64
	Around     Body
	At, Moving maths.Vec
	Tilted     maths.Orientation
}

// Name is the body's name, its Called.
func (body Fixed) Name() string {
	return body.Called
}

// Radius is the body's mean radius in metres, its MeanRadius.
func (body Fixed) Radius() float64 {
	return body.MeanRadius
}

// Flattening is the body's flattening, its Flat.
func (body Fixed) Flattening() float64 {
	return body.Flat
}

// GM is the body's gravitational parameter in metres cubed a second
// squared, its Mu.
func (body Fixed) GM() float64 {
	return body.Mu
}

// Parent is the body it is placed about, its Around, nil for none.
func (body Fixed) Parent() Body {
	return body.Around
}

// State is where the body's middle is at a time, its At moved on at
// its Moving velocity for the seconds since nought, and that
// velocity. It is never an error.
func (body Fixed) State(at time.Duration) (place, velocity maths.Vec,
	err error) {
	return body.At.Add(body.Moving.Scale(at.Seconds())), body.Moving, nil
}

// Spin is how far the body has turned at a time, its Phase and its
// Rate for the seconds since nought, in radians.
func (body Fixed) Spin(at time.Duration) float64 {
	return body.Phase + body.Rate*at.Seconds()
}

// Axes is how the body's inertial axes lie in its parent's: its Tilted,
// or the identity when that is the zero value.
func (body Fixed) Axes(at time.Duration) maths.Orientation {
	if body.Tilted == (maths.Orientation{}) {
		return maths.Identity
	}
	return body.Tilted
}

// Earth is the Earth as a Fixed body at the root: the mean radius,
// flattening, gravitational parameter and angular velocity of the
// Geodetic Reference System 1980, standing still, its prime meridian
// on the x axis at a time of nought. Each number is cited in the
// package's sources file.
func Earth() Fixed {
	return Fixed{Called: earthName, MeanRadius: earthMeanRadius,
		Flat: unity / earthInverseFlattening, Mu: earthGM,
		Rate: earthRate}
}

// Validate is nil for a body that can be used: a name, a Radius
// above nought, a Flattening from nought to less than one, a GM not
// below nought, every number finite, Axes at a time of nought with
// unit, mutually square arrows, and a parent that validates in its turn
// and is not, by any chain of parents, the body itself.
//
// A chain of more than 64 parents is taken as one that loops, since
// the body itself cannot be told from another by comparing bodies
// that may hold anything.
func Validate(body Body) error {
	if body == nil {
		return refusal("there is no body")
	}
	depth := nought
	for next := body; next != nil; next = next.Parent() {
		if depth >= deepest {
			return refusal(loopWords, body.Name(), deepest)
		}
		if why := unfit(next); why != "" {
			if depth > nought {
				return refusal(parentWords, body.Name(), why)
			}
			return refusal("%s", why)
		}
		depth++
	}
	return nil
}

// State is a thing's place, its velocity and the way it is turned,
// in some frame, which whoever holds the state knows. Facing's axes
// are the thing's own right, up and back, as a Subspace's are, so
// that it looks along its minus z.
type State struct {
	Place    maths.Vec
	Velocity maths.Vec
	Facing   maths.Orientation
}

// Frame is a set of axes a state can be said in. A frame has a name
// and a parent, nil at the root, and carries a state said in it into
// its parent's axes at a time, and back.
//
// Out is into the parent and In from it. Each carries the place, the
// velocity and the facing together: a frame that turns or moves in
// its parent adds its own motion to the velocity going out and takes
// it off coming in.
type Frame interface {
	Name() string
	Parent() Frame
	Out(at time.Duration, said State) (State, error)
	In(at time.Duration, said State) (State, error)
}

// Inertial is a body's own frame that does not turn: its origin the
// body's middle, its y axis the body's pole, north, its x and z axes
// fixed among the stars. Its parent is the Inertial frame of the
// body's parent, in which it moves as the body's State says, and it
// is a root when the body has no parent. Its name is the body's and
// "inertial". A body that does not validate is an ErrFrame.
//
// The axes of an inertial frame are parallel to its parent's only when
// the body is not tilted. Out turns a state by the body's Axes as well
// as moving it by the body's State: the place, the velocity and the
// facing are all turned, and In undoes it.
func Inertial(body Body) (Frame, error) {
	if err := Validate(body); err != nil {
		return nil, err
	}
	return inertialFrame(body), nil
}

// Surface is a body's frame that turns with it: the same origin and
// pole as its Inertial frame, its x axis through the place where the
// equator meets the prime meridian, so that a place on the ground
// stands still in it. East longitude 90 degrees is on its minus z
// axis. Its parent is the body's Inertial frame, about whose y axis
// it has turned by the body's Spin.
//
// Going out, a state's velocity gains the ground's own speed there,
// the body's rate about its pole crossed with the place. Its name is
// the body's and "surface".
//
// The rate is found from the body's Spin a second either side of the
// time, as the Body says nothing of it, brought into half a turn each
// way so that a spin kept within a whole turn gives it too.
func Surface(body Body) (Frame, error) {
	if err := Validate(body); err != nil {
		return nil, err
	}
	return surfaceFrame(body), nil
}

// Local is a frame standing on a body at a place: its origin at the
// geodetic place given, its x axis east, its y axis up along the
// geodetic vertical and its z axis south, which is the world of a
// set. Its parent is the body's Surface frame, in which it stands
// still. Its name is the body's, "local", the latitude and longitude in
// degrees to four places and the height in metres to two, with unit.
//
// A latitude beyond a quarter turn either way, or any number not
// finite, is an ErrFrame. At a pole east is taken along the meridian
// of the longitude given plus a quarter turn.
//
// The name reads like earth local 45.0000 60.0000 0.00m. It is for
// people: Carry tells two Local frames apart by the exact numbers of
// their places, so frames a metre apart are two, whatever they read.
func Local(body Body, at Geodetic) (Frame, error) {
	if err := Validate(body); err != nil {
		return nil, err
	}
	for _, part := range []struct {
		what  string
		value float64
	}{{"latitude", at.Latitude}, {"longitude", at.Longitude},
		{"height", at.Height}} {
		if !finite(part.value) {
			return nil, refusal(nonFinite, body.Name(), part.what,
				part.value)
		}
	}
	if math.Abs(at.Latitude) > quarterTurn {
		return nil, refusal(beyondPole, body.Name(), at.Latitude)
	}
	name := fmt.Sprintf(localName, body.Name(), at.Latitude/maths.Degree,
		at.Longitude/maths.Degree, at.Height)
	return local{at: at, name: name, parent: surfaceFrame(body),
		origin: Place(body, at),
		axes:   localAxes(at.Latitude, at.Longitude)}, nil
}

// Carry is a state said in one frame, said in another, at a time:
// carried out to the nearest frame that both descend from and in
// from there. Two frames are the same frame when their names and
// their parents' names all the way up agree.
//
// Frames made by this package are told apart by more: Local frames by
// the exact numbers of the places they stand at, not by their names, so
// that two a metre apart are two. A frame a caller writes is the same
// as another by name and parents' names alone.
//
// It is an ErrFrame when the two share no ancestor, when a frame's
// chain of parents comes back to itself, or when any step refuses.
// Carrying a state from a frame to itself gives the state as it was.
//
// A chain of more than 66 frames, the 64 of a body's parents and the
// Surface and Local above them, is taken as one that comes back.
func Carry(at time.Duration, said State, from, to Frame) (State, error) {
	if from == nil || to == nil {
		return State{}, refusal(noFrame)
	}
	up, err := chain(from)
	if err != nil {
		return State{}, err
	}
	down, err := chain(to)
	if err != nil {
		return State{}, err
	}
	meet, below, ok := meeting(up, down)
	if !ok {
		return State{}, refusal(noCommon, from.Name(), to.Name())
	}
	state := said
	for _, step := range up[:meet] {
		if state, err = step.Out(at, state); err != nil {
			return State{}, refusal(outOfWords, step.Name(), err)
		}
	}
	for place := below - unity; place >= nought; place-- {
		if state, err = down[place].In(at, state); err != nil {
			return State{}, refusal(inToWords, down[place].Name(),
				err)
		}
	}
	return state, nil
}

// Geodetic is a place on or near a body's surface: a latitude north
// of the equator and a longitude east of the prime meridian, in
// radians, and a height above the body's reference surface in
// metres, below nought for a depth. The reference surface is the
// ellipsoid of the body's equatorial radius and flattening.
type Geodetic struct {
	Latitude  float64
	Longitude float64
	Height    float64
}

// Equatorial is a body's equatorial radius, in metres, worked from
// its mean radius and flattening so that the ellipsoid's three
// semi-axes have the mean radius for their mean: the mean radius
// over one less a third of the flattening.
func Equatorial(body Body) float64 {
	return body.Radius() / (unity - body.Flattening()/semiAxes)
}

// Place is a geodetic place as a place in the body's Surface frame,
// on the ellipsoid's own normal: latitude is the angle the vertical
// makes with the equator's plane, not the angle at the middle.
func Place(body Body, at Geodetic) maths.Vec {
	second := eccentricitySquared(body.Flattening())
	sine, cosine := math.Sincos(at.Latitude)
	across := Equatorial(body) / math.Sqrt(unity-second*sine*sine)
	around := (across + at.Height) * cosine
	return maths.V(around*math.Cos(at.Longitude),
		(across*(unity-second)+at.Height)*sine,
		-around*math.Sin(at.Longitude))
}

// Geodesy is a place in the body's Surface frame as a geodetic
// place, the inverse of Place to within a millimetre of height and a
// billionth of a radian for any place from the body's middle out to
// a hundred radii, the poles included. The body's own middle is at
// latitude and longitude nought and a height of minus the equatorial
// radius.
//
// It finds the nearest point of the ellipsoid by bisection, as set
// out at foot. The longitude is given from just above minus a half
// turn up to a half turn, and is nought on the axis. A place with a
// part that is not finite gives no number for each of the three.
func Geodesy(body Body, place maths.Vec) Geodetic {
	if !place.Finite() {
		none := math.NaN()
		return Geodetic{Latitude: none, Longitude: none, Height: none}
	}
	equatorial := Equatorial(body)
	polar := equatorial * (unity - body.Flattening())
	around, up := math.Hypot(place.X, place.Z), math.Abs(place.Y)
	if around == nought && up == nought {
		return Geodetic{Height: -equatorial}
	}
	footAround, footUp := foot(equatorial, polar, around, up)
	latitude := math.Atan2(footUp/(polar*polar),
		footAround/(equatorial*equatorial))
	sine, cosine := math.Sincos(latitude)
	height := (around-footAround)*cosine + (up-footUp)*sine
	if place.Y < nought {
		latitude = -latitude
	}
	return Geodetic{Latitude: latitude,
		Longitude: longitudeOf(place, around), Height: height}
}

// GreatCircle is the shortest way over a body's surface from one
// place to another, on a sphere of the body's mean radius, heights
// left out: its length in metres, and the bearing to set out on, in
// radians clockwise from north, from nought up to a full turn.
//
// Two places that are the same are nought apart on a bearing of
// nought. Two exactly opposite one another are half the sphere's
// girth apart, and the bearing given is north. From a pole every way
// is south or north, and the bearing given is the one that follows
// the meridian of the place aimed at.
//
// Places within a millionth of a millionth of a radian of one another
// are the same, and of opposite ones are opposite. From a pole the
// bearing is south from the north and north from the south, even for
// the opposite pole. Along from a pole sets out along the meridian of
// the longitude it is given, so a leg from a pole is carried by giving
// the pole the longitude of the place aimed at.
func GreatCircle(body Body, from, to Geodetic) (length, bearing float64) {
	radius := body.Radius()
	sinFrom, cosFrom := math.Sincos(from.Latitude)
	sinTo, cosTo := math.Sincos(to.Latitude)
	sinGap, cosGap := math.Sincos(to.Longitude - from.Longitude)
	east := cosTo * sinGap
	north := cosFrom*sinTo - sinFrom*cosTo*cosGap
	toward := sinFrom*sinTo + cosFrom*cosTo*cosGap
	angle := math.Atan2(math.Hypot(east, north), toward)
	switch {
	case angle < coincide:
		return nought, nought
	case atPole(from.Latitude):
		if from.Latitude > nought {
			return radius * angle, halfTurn
		}
		return radius * angle, nought
	case halfTurn-angle < coincide:
		return radius * halfTurn, nought
	}
	return radius * angle, compass(math.Atan2(east, north))
}

// Along is the place reached by setting out from a place on a
// bearing and following the great circle for a length, on a sphere
// of the body's mean radius, with the bearing held there, both in
// radians as GreatCircle gives them. The height is the starting
// place's. The longitude is brought back between minus a half turn
// and a half turn. A length below nought goes backwards.
func Along(body Body, from Geodetic, bearing, length float64) (to Geodetic,
	heading float64) {
	angle := length / body.Radius()
	here, north, east := tangents(from.Latitude, from.Longitude)
	course := north.Scale(math.Cos(bearing)).
		Add(east.Scale(math.Sin(bearing)))
	sine, cosine := math.Sincos(angle)
	there := here.Scale(cosine).Add(course.Scale(sine))
	onward := course.Scale(cosine).Sub(here.Scale(sine))
	latitude := math.Atan2(there.Z, math.Hypot(there.X, there.Y))
	longitude := math.Atan2(there.Y, there.X)
	_, north, east = tangents(latitude, longitude)
	heading = compass(math.Atan2(onward.Dot(east), onward.Dot(north)))
	return Geodetic{Latitude: latitude, Longitude: longitude,
		Height: from.Height}, heading
}

// Rhumb is the way from one place to another on a constant bearing,
// on a sphere of the body's mean radius: its length and that
// bearing. It crosses whichever of the two ways round the body is
// the shorter in longitude. Along a parallel the bearing is due east
// or due west, and to or from a pole it is due north or south.
//
// Where the two ways are equal, at exactly half a turn of longitude,
// it goes east.
func Rhumb(body Body, from, to Geodetic) (length, bearing float64) {
	radius := body.Radius()
	rise := to.Latitude - from.Latitude
	if atPole(from.Latitude) || atPole(to.Latitude) {
		if rise < nought {
			return radius * -rise, halfTurn
		}
		return radius * rise, nought
	}
	across := wrap(to.Longitude - from.Longitude)
	stretch := isometric(to.Latitude) - isometric(from.Latitude)
	scale := shrink(rise, stretch, (from.Latitude+to.Latitude)*half)
	return radius * math.Hypot(rise, scale*across),
		compass(math.Atan2(across, stretch))
}

// AlongRhumb is the place reached by holding a bearing for a length
// from a place, on a sphere of the body's mean radius. A rhumb that
// would pass a pole stops at it. The height is the starting place's.
//
// At a pole, whether it starts there or stops there, the longitude is
// the starting place's.
func AlongRhumb(body Body, from Geodetic, bearing, length float64) Geodetic {
	angle := length / body.Radius()
	rise := angle * math.Cos(bearing)
	latitude := from.Latitude + rise
	if math.Abs(latitude) >= quarterTurn {
		return Geodetic{Latitude: math.Copysign(quarterTurn, latitude),
			Longitude: from.Longitude, Height: from.Height}
	}
	if atPole(from.Latitude) {
		return Geodetic{Latitude: latitude, Longitude: from.Longitude,
			Height: from.Height}
	}
	stretch := isometric(latitude) - isometric(from.Latitude)
	scale := shrink(rise, stretch, (from.Latitude+latitude)*half)
	across := angle * math.Sin(bearing) / scale
	return Geodetic{Latitude: latitude,
		Longitude: wrap(from.Longitude + across), Height: from.Height}
}

// The ways a frame of this package's making hangs on its body.
const (
	HangsInertial = "inertial" // a body's frame that does not turn
	HangsSurface  = "surface"  // a body's frame that turns with it
	HangsLocal    = "local"    // a frame standing on a body at a place
)

// Hangs is the body a frame of this package's making hangs on, and
// how, one of the three ways above. For a Local frame, anchor is the
// place it stands at; for the other two it is the zero place. A frame
// a caller wrote hangs on nothing this package knows, and gives no
// body and false.
func Hangs(of Frame) (body Body, how string, anchor Geodetic, ok bool) {
	switch made := of.(type) {
	case inertial:
		return made.body, HangsInertial, Geodetic{}, true
	case surface:
		return made.body, HangsSurface, Geodetic{}, true
	case local:
		// a local frame always stands in the surface frame of its body
		return made.parent.(surface).body, HangsLocal, made.at, true
	}
	return nil, "", Geodetic{}, false
}
