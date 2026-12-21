package frame

import (
	"fmt"
	"math"

	"github.com/slayer-engine/scrith/maths"
)

// What the frames and the geodesy count in, each defined.
const (
	nought = 0   // defined: no amount
	unity  = 1   // defined: one
	two    = 2   // defined: twice one
	half   = 0.5 // defined: one over two

	// semiAxes is the number of semi-axes an ellipsoid of revolution
	// has, the equatorial twice and the polar once. Defined.
	semiAxes = 3

	// halfTurn is half a turn in radians. Defined: pi.
	halfTurn = math.Pi

	// quarterTurn is a quarter of a turn in radians. Defined.
	quarterTurn = halfTurn / two

	// fullTurn is a whole turn in radians. Defined.
	fullTurn = halfTurn * two
)

// The Earth's numbers, those of the Geodetic Reference System 1980
// (Moritz, Journal of Geodesy 74, 2000, pages 128 to 133). The angular
// velocity and the gravitational parameter are defining constants of the
// system, true by definition. The inverse flattening and the mean radius
// are derived by it from its defining constants. Each is cited in
// sources.yaml.
const (
	// earthName is what the Earth's Fixed body is called.
	earthName = "earth"

	// earthMeanRadius is R1, the mean of the three semi-axes of the
	// ellipsoid, in metres. Derived by the reference system. It is the
	// value elements/air/earth.yaml gives for the planet's radius.
	earthMeanRadius = 6371008.7714

	// earthInverseFlattening is one over the flattening. Derived by the
	// reference system from its defining constants.
	earthInverseFlattening = 298.257222101

	// earthGM is the gravitational parameter, in metres cubed a second
	// squared, atmosphere included. Defined by the reference system.
	earthGM = 3986005e8

	// earthRate is the angular velocity, in radians a second. Defined
	// by the reference system.
	earthRate = 7292115e-11
)

// deepest is the most bodies a chain of parents may hold, the body
// itself counted. A longer one is taken as one that loops, since two
// bodies cannot be told to be the same by comparing them. It is picked
// by the waypoints work, 2026-12-15: a moon, a planet, a sun, a galaxy
// are four, and sixty four leaves for any chain anyone will write a
// factor of sixteen.
const deepest = 64

// layers is how many frames a Surface and a Local put above the
// Inertial frames of a chain of bodies. Defined: the two of them.
const layers = 2

// coincide is how near, in radians of the great circle, two places
// are to be taken as the same, or as opposite, and how near a pole's
// cosine is nought for a place to be taken as at the pole: a millionth
// of a millionth of a radian, six micrometres on the Earth. It is
// picked by the waypoints work, 2026-12-15, as a thousand times the
// 1e-15 by which one place reached two ways differs.
const coincide = 1e-12

// squareWithin is how far from one the length of an axes' arrow, and
// how far from nought the dot of two, may be for the axes to be square:
// a thousandth of a millionth. It is picked by the waypoints work,
// 2026-12-15. Axes made from a sine and a cosine are square to about
// 1e-16, so 1e-9 is ten million times that, and a person who writes
// arrows by hand to nine places is not refused.
const squareWithin = 1e-9

// shortRise is the least a rhumb's rise in latitude may be, in
// radians, to be divided into the change of the isometric latitude to
// find the scale of longitude: below it the cosine of the middle
// latitude is used. It is picked by the waypoints work, 2026-12-15.
// The two agree to about the rise squared, 1e-10 at the rise here,
// while the division loses about 1e-16 over the rise, 1e-11 there.
const shortRise = 1e-5

// localName is the format of a Local frame's name: the body's name,
// then the latitude and longitude in degrees to four places and the
// height in metres to two, with its unit.
const localName = "%s local %.4f %.4f %.2fm"

// The kinds of frame, as they are written in a frame's name.
const (
	inertialKind = "inertial" // the word for a body's inertial frame
	surfaceKind  = "surface"  // the word for a body's surface frame
	nameGap      = " "        // what stands between the words of a name
)

// unfit is the reason a body cannot be used, or nothing if it can.
func unfit(body Body) string {
	name := body.Name()
	radius, flattening, gm := body.Radius(), body.Flattening(), body.GM()
	switch {
	case name == "":
		return "a body has no name"
	case !(radius > nought) || math.IsInf(radius, unity):
		return fmt.Sprintf("body %q has a radius of %g, which is not "+
			"a finite number above nought", name, radius)
	case !(flattening >= nought && flattening < unity):
		return fmt.Sprintf("body %q has a flattening of %g, which is "+
			"not from nought to less than one", name, flattening)
	case !(gm >= nought) || math.IsInf(gm, unity):
		return fmt.Sprintf("body %q has a gm of %g, which is not a "+
			"finite number from nought up", name, gm)
	}
	if axes := body.Axes(nought); !square(axes) {
		return fmt.Sprintf("body %q has axes that are not unit and "+
			"square at a time of nought: %v", name, axes)
	}
	return ""
}

// square is whether an orientation's arrows are each one long and at
// right angles to one another, to within squareWithin. The zero
// orientation is the identity, and square.
func square(axes maths.Orientation) bool {
	if axes == (maths.Orientation{}) {
		return true
	}
	lengths := []float64{axes.X.Len(), axes.Y.Len(), axes.Z.Len()}
	for _, length := range lengths {
		if !(math.Abs(length-unity) <= squareWithin) {
			return false
		}
	}
	for _, across := range []float64{axes.X.Dot(axes.Y), axes.X.Dot(axes.Z),
		axes.Y.Dot(axes.Z)} {
		if !(math.Abs(across) <= squareWithin) {
			return false
		}
	}
	return true
}

// eccentricitySquared is the square of an ellipsoid's eccentricity, the
// share by which the square of its polar radius falls short of the
// square of its equatorial: the flattening twice less itself squared.
func eccentricitySquared(flattening float64) float64 {
	return flattening * (two - flattening)
}

// foot is the point on the meridian ellipse of semi-axes a and b
// nearest to a place, or one of the nearest, from the place's distance
// from the axis, around, and its height above the equator's plane, up,
// neither below nought. It is the foot of a normal through the place.
// Inside the middle's evolute, which reaches 43 kilometres out on Earth,
// there are several, and Place of the answer is the place still.
//
// The foot is at a squared times around over s plus a squared less b
// squared, and b squared times up over s, for the one s that puts it on
// the ellipse. That is where offEllipse is nought. It falls the whole
// way as s grows from b times up, where it is not below nought, to the
// root of the sum of the squares of a times around and b times up,
// where it is not above, so the root is bracketed and unique.
//
// Bisection finds it and cannot fail to: each halving keeps the root
// inside, and the loop stops when no number lies between the two ends.
// That is Eberly's way to the distance from a point to an ellipse, in
// the notation here. Bowring's way and Fukushima's were not taken, as
// neither is shown to converge a hundred radii out or deep inside.
//
// A place on the equator's plane is its own case, as the second term
// is nought there: outside the evolute's width on that plane the foot
// is the equator's point; inside it the feet are a northern and a
// southern pair, and the northern is given.
func foot(a, b, around, up float64) (x, y float64) {
	gap := a*a - b*b
	if up == nought {
		if a*around > gap {
			return a, nought
		}
		x = a * a * around / gap
		return x, b * math.Sqrt(unity-x*x/(a*a))
	}
	low, high := b*up, math.Hypot(a*around, b*up)
	for {
		middle := low + (high-low)*half
		if !(middle > low && middle < high) {
			break
		}
		if offEllipse(a, b, around, up, gap, middle) > nought {
			low = middle
		} else {
			high = middle
		}
	}
	return a * a * around / (high + gap), b * b * up / high
}

// offEllipse is how far over one the sum of the squares of the foot's
// coordinates over the semi-axes is, for the foot that goes with s: the
// function foot finds the root of. gap is a squared less b squared.
func offEllipse(a, b, around, up, gap, s float64) float64 {
	first, second := a*around/(s+gap), b*up/s
	return first*first + second*second - unity
}

// longitudeOf is the longitude of a place, east of the prime meridian,
// from just above minus a half turn up to a half turn, and nought on the
// axis, where around, the distance from it, is nought.
func longitudeOf(place maths.Vec, around float64) float64 {
	if around == nought {
		return nought
	}
	longitude := math.Atan2(-place.Z, place.X)
	if longitude <= -halfTurn {
		return halfTurn
	}
	return longitude
}

// localAxes is where a local frame's x, y and z go in its body's
// Surface frame at a latitude and longitude: east, up and south. East is
// the way longitude grows, and at a pole is that of the longitude given.
// Up is the ellipsoid's normal, and south is east crossed with up, so
// that the three are right-handed.
func localAxes(latitude, longitude float64) maths.Orientation {
	sinLat, cosLat := math.Sincos(latitude)
	sinLon, cosLon := math.Sincos(longitude)
	return maths.Orientation{
		X: maths.V(-sinLon, nought, -cosLon),
		Y: maths.V(cosLat*cosLon, sinLat, -cosLat*sinLon),
		Z: maths.V(sinLat*cosLon, -cosLat, -sinLat*sinLon),
	}
}

// tangents is the unit vector from a sphere's middle to a latitude and
// longitude on it, and the unit vectors there pointing north and east,
// in a frame of the sphere's own, x through latitude and longitude
// nought, y through east 90 degrees and z through the north pole.
func tangents(latitude, longitude float64) (here, north, east maths.Vec) {
	sinLat, cosLat := math.Sincos(latitude)
	sinLon, cosLon := math.Sincos(longitude)
	return maths.V(cosLat*cosLon, cosLat*sinLon, sinLat),
		maths.V(-sinLat*cosLon, -sinLat*sinLon, cosLat),
		maths.V(-sinLon, cosLon, nought)
}

// atPole is whether a latitude is a quarter turn north or south, to
// within coincide.
func atPole(latitude float64) bool {
	return math.Cos(latitude) < coincide
}

// compass is an angle brought into a bearing, from nought up to but
// not including a full turn.
func compass(angle float64) float64 {
	turned := math.Mod(angle, fullTurn)
	if turned < nought {
		turned += fullTurn
	}
	if turned >= fullTurn {
		return nought
	}
	return turned
}

// wrap is an angle brought between minus a half turn, not included,
// and a half turn.
func wrap(angle float64) float64 {
	turned := math.Remainder(angle, fullTurn)
	if turned <= -halfTurn {
		return turned + fullTurn
	}
	return turned
}

// isometric is the isometric latitude, the distance north of the
// equator on a Mercator map of a sphere of radius one: the inverse
// hyperbolic tangent of the sine of the latitude.
func isometric(latitude float64) float64 {
	return math.Atanh(math.Sin(latitude))
}

// shrink is how much a rise of longitude is shortened along a rhumb:
// the rise in latitude over the rise in isometric latitude, which for a
// very short rise is the cosine of the middle latitude.
func shrink(rise, stretch, middle float64) float64 {
	if math.Abs(rise) < shortRise {
		return math.Cos(middle)
	}
	return rise / stretch
}

// The words of the refusals, each said by refusal after the sentinel,
// with what it says: the body or frame, and the value that is wrong.
const (
	// loopWords says a chain of parents is too long or loops.
	loopWords = "%q has more than %d parents, or its parents loop"

	// parentWords says a body's parent is no use, and why.
	parentWords = "a parent of body %q: %s"

	// nonFinite says a part of a local frame's place is not finite.
	nonFinite = "local frame on %q: the %s %g is not finite"

	// beyondPole says a local frame's latitude is past a pole.
	beyondPole = "local frame on %q: the latitude %g is beyond a " +
		"quarter turn"

	// noFrame says a carrying was asked between no frame and a frame.
	noFrame = "there is no frame to carry a state between"

	// noCommon says two frames have no ancestor in common.
	noCommon = "frames %q and %q have no frame in common"

	// noState says a body could not say where it is, and why.
	noState = "body %q cannot say where it is: %w"

	// noParent says a root frame has nothing to carry a state to.
	noParent = "frame %q has no parent to carry a state %s"

	// notFinite says a state has a part that is not finite.
	notFinite = "a state said in %q has a %s that is not finite: %v"

	// outOfWords says a step out of a frame refused, and why.
	outOfWords = "carrying out of %q: %w"

	// inToWords says a step in to a frame refused, and why.
	inToWords = "carrying in to %q: %w"
)

// refusal is an ErrFrame that says what is wrong: the words, with the
// values put in as Errorf puts them, after the sentinel. A %w among the
// words wraps the cause as well.
func refusal(words string, values ...any) error {
	return fmt.Errorf("%w: "+words, append([]any{ErrFrame}, values...)...)
}

// finite is whether a number is neither no number nor infinite.
func finite(number float64) bool {
	return !math.IsNaN(number) && !math.IsInf(number, nought)
}
