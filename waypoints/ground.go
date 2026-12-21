package waypoints

import (
	"math"
	"time"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/waypoints/frame"
)

// axesAt is the unit vectors east, north and up at a latitude and
// longitude, in the Surface frame of the body they are on: east is the
// way longitude grows, and at a pole the way of the longitude given; up
// is the ellipsoid's normal, with the latitude geodetic; north is up
// turned toward the pole. They are the axes frame.Local gives a place, with
// the Local frame's south reversed.
func axesAt(latitude, longitude float64) (east, north, up maths.Vec) {
	sinLat, cosLat := math.Sincos(latitude)
	sinLon, cosLon := math.Sincos(longitude)
	return maths.V(-sinLon, nought, -cosLon),
		maths.V(-sinLat*cosLon, cosLat, sinLat*sinLon),
		maths.V(cosLat*cosLon, sinLat, -cosLat*sinLon)
}

// course is the unit direction of a heading, clockwise from north, on
// the ground whose east and north are given.
func course(east, north maths.Vec, heading float64) maths.Vec {
	return north.Scale(math.Cos(heading)).Add(east.Scale(math.Sin(heading)))
}

// facing is the facing of a vehicle looking along forward, a unit
// direction at right angles to up: its right hand is forward crossed with
// up, its up is up, and its z arrow is the way behind it, as a Subspace's.
func facing(forward, up maths.Vec) maths.Orientation {
	return maths.Orientation{X: forward.Cross(up), Y: up, Z: forward.Neg()}
}

// compass is an angle brought into a bearing, from nought up to but not
// including a full turn.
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

// onBody is a state said in a frame carried to the Surface frame of the
// body the frame hangs on, with that body, and true. It is the state as
// it was, no body and false when the frame hangs on no body, or its state
// cannot be carried to the body's surface: the vehicle is then read as in a
// frame of its own.
func onBody(at time.Duration, said frame.State,
	in frame.Frame) (ground frame.State, body frame.Body, ok bool) {
	body, _, _, hangs := frame.Hangs(in)
	if !hangs {
		return said, nil, false
	}
	surface, err := frame.Surface(body)
	if err == nil {
		ground, err = frame.Carry(at, said, in, surface)
	}
	if err != nil {
		return said, nil, false
	}
	return ground, body, true
}

// levelAt is the facing, said in a frame, of a vehicle level at a place of
// it at a time, looking along a heading clockwise from north, its up the
// local vertical. On a body, north and up are those of the ground there
// when the frame hangs on one. A frame that hangs on no body is read as a
// Local frame is: x east, y up, and north along minus z.
func levelAt(in frame.Frame, at time.Duration, place maths.Vec,
	heading float64) maths.Orientation {
	east, north, up := maths.XAxis, maths.ZAxis.Neg(), maths.YAxis
	ground, body, ok := onBody(at,
		frame.State{Place: place, Facing: maths.Identity}, in)
	if !ok {
		return facing(course(east, north, heading), up)
	}
	where := frame.Geodesy(body, ground.Place)
	east, north, up = axesAt(where.Latitude, where.Longitude)
	faced := facing(course(east, north, heading), up)
	turn := ground.Facing
	return maths.Orientation{X: turn.In(faced.X), Y: turn.In(faced.Y),
		Z: turn.In(faced.Z)}
}

// named is the name of the body a frame hangs on, or the frame's own
// name when it hangs on none, or a word for no frame at all.
func named(in frame.Frame) string {
	if in == nil {
		return noFrameName
	}
	if body, _, _, ok := frame.Hangs(in); ok {
		return body.Name()
	}
	return in.Name()
}
