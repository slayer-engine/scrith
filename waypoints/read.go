package waypoints

import (
	"math"
	"time"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/waypoints/frame"
)

// reading is a vehicle's state at a time, read for the gauges: as it was
// flown, in its leg's frame, and carried to the surface frame of the body
// its leg hangs on, with the geodetic place there and the east, north and
// up of the ground at it. For a leg that hangs on no body, ground is the
// state as flown, and east, north and up are the frame's own: x, minus z
// and y, as a Local frame's are.
type reading struct {
	flown  frame.State
	ground frame.State
	where  frame.Geodetic
	east   maths.Vec
	north  maths.Vec
	up     maths.Vec
	onBody bool
}

// read is the reading of the track at a time.
func (track *Track) read(at time.Duration) reading {
	flown, in := track.At(at)
	ground, body, ok := onBody(at, flown, in)
	if !ok {
		return reading{flown: flown, ground: flown, east: maths.XAxis,
			north: maths.ZAxis.Neg(), up: maths.YAxis}
	}
	where := frame.Geodesy(body, ground.Place)
	east, north, up := axesAt(where.Latitude, where.Longitude)
	return reading{flown: flown, ground: ground, where: where, east: east,
		north: north, up: up, onBody: true}
}

// forward is the way the vehicle faces, in the ground's axes: its minus z.
func (read reading) forward() maths.Vec {
	return read.ground.Facing.Out(maths.ZAxis.Neg())
}

// bearing is the angle, clockwise from north, of a direction over the
// ground, from nought up to a full turn.
func (read reading) bearing(direction maths.Vec) float64 {
	return compass(math.Atan2(direction.Dot(read.east),
		direction.Dot(read.north)))
}

// Speed is how fast the vehicle moves at a time, in the frame its
// leg is said in: over the ground, for a leg on a body's surface.
func (track *Track) Speed(at time.Duration) float64 {
	flown, _ := track.At(at)
	return flown.Velocity.Len()
}

// Height is the vehicle's height above its body's reference surface
// at a time, below nought for a depth. For a leg that hangs on no
// body it is nought.
func (track *Track) Height(at time.Duration) float64 {
	read := track.read(at)
	if !read.onBody {
		return nought
	}
	return read.where.Height
}

// Climb is how fast the height grows at a time, metres a second. For a
// leg that hangs on no body, whose height is nought, it is nought.
func (track *Track) Climb(at time.Duration) float64 {
	read := track.read(at)
	if !read.onBody {
		return nought
	}
	return read.ground.Velocity.Dot(read.up)
}

// Heading is the way the vehicle moves over its body at a time,
// radians clockwise from north, from nought up to a full turn. At
// rest it is the way it faces. For a leg that hangs on no body it is
// nought.
//
// The way it moves is the horizontal part of its velocity in the body's
// surface frame, so a vehicle carried east by the ground's own turning is
// not heading east. A vehicle at rest to within a nanometre a second of
// the ground, or moving straight up or down, has no way over it, and is
// read by the way it faces.
func (track *Track) Heading(at time.Duration) float64 {
	read := track.read(at)
	if !read.onBody {
		return nought
	}
	velocity := read.ground.Velocity
	over := velocity.Sub(read.up.Scale(velocity.Dot(read.up)))
	if over.Len() > restBelow {
		return read.bearing(over)
	}
	return read.bearing(read.forward())
}

// Mach is the vehicle's speed through the air over the speed of
// sound there at a time, and whether there is air. The air is taken
// as standing still on its body.
//
// The speed is the vehicle's in the body's surface frame, which the air
// is at rest in; for a leg that hangs on no body it is the speed in the
// leg's frame. The field is asked in the leg's frame, at the vehicle's
// place there. Without air it is nought and false.
func (track *Track) Mach(at time.Duration) (float64, bool) {
	read := track.read(at)
	_, in := track.At(at)
	_, sound, there := track.field.Air(at, in, read.flown.Place)
	if !there {
		return nought, false
	}
	return read.ground.Velocity.Len() / sound, true
}

// HeadingDegrees is Heading in degrees, as a cockpit reads it.
func (track *Track) HeadingDegrees(at time.Duration) float64 {
	return track.Heading(at) / maths.Degree
}

// PitchDegrees is how far the vehicle's nose is above the local
// level at a time, in degrees, below nought when it points down.
//
// The nose is the way it faces and the level is at right angles to the
// local vertical: the body's, or for a leg on no body, the frame's y.
func (track *Track) PitchDegrees(at time.Duration) float64 {
	read := track.read(at)
	forward := read.forward()
	lift := forward.Dot(read.up)
	level := forward.Sub(read.up.Scale(lift)).Len()
	return math.Atan2(lift, level) / maths.Degree
}

// RollDegrees is how far the vehicle is banked at a time, in
// degrees, above nought with its right side down.
//
// It is the angle its up is turned from the local vertical, about the way
// it faces, so that a vehicle that is pitched but not banked rolls nought.
func (track *Track) RollDegrees(at time.Duration) float64 {
	read := track.read(at)
	right := read.ground.Facing.Out(maths.XAxis)
	top := read.ground.Facing.Out(maths.YAxis)
	return math.Atan2(-right.Dot(read.up), top.Dot(read.up)) / maths.Degree
}
