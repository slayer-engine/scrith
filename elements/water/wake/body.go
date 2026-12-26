// This file is a body as the water meets it: its faces, and how much of it
// is under the water's mean level.

package wake

import (
	"errors"
	"math"

	"github.com/slayer-engine/scrith/maths"
)

// corners is how many corners a face has.
const corners = 3

// Face is one flat piece of a body's skin: its three corners in the
// body's frame, in metres. Which way round they go says nothing.
type Face [corners]maths.Vec

// Body is a thing as the water meets it: the faces of its skin, posed as
// they stand in the water, and the box of the part under the mean level.
// It is read-only once made.
type Body struct {
	faces []Face
	// wet is the box of what is under the mean level, empty for a body
	// that touches no water.
	wet maths.Box
	// churns is the water that something on the body turns white (Churning).
	churns []Churn
}

// NewBody is the body of the faces given, in the body's frame. A skin need
// not be closed and may be made of many pieces: what it shuts in is found
// level by level (shut). It refuses a corner that is not a finite place.
func NewBody(faces []Face) (*Body, error) {
	body := &Body{faces: faces, wet: maths.EmptyBounds()}
	for _, face := range faces {
		for _, corner := range face {
			if !corner.Finite() {
				return nil, errors.New("wake: a face has a corner that is " +
					"not a finite place")
			}
		}
		face.under(0, body.wetted)
	}
	return body, nil
}

// Wet is whether any of the body is under the mean level.
func (body *Body) Wet() bool { return body.wet.Min.Y < body.wet.Max.Y }

// Wetted is the box of what is under the mean level, in the body's frame.
// It is empty, its lesser corner beyond its greater, for a dry body.
func (body *Body) Wetted() maths.Box { return body.wet }

// Skims is whether a body that goes so fast, in metres a second, is borne by
// how hard it meets the water and hardly any more by the water it takes the
// place of: from a Froude number of one, by its length on the water, where a
// long wave runs as fast in water as deep as that. Six metres of hull skim from
// fifteen knots and thirty from thirty-three. A dry body skims on nothing.
func (body *Body) Skims(speed float64) bool {
	long := body.wet.Max.X - body.wet.Min.X
	return body.Wet() && speed*speed > gravity*long
}

// wetted widens the box of what is under water by one place.
func (body *Body) wetted(place maths.Vec) {
	low, high := &body.wet.Min, &body.wet.Max
	low.X, high.X = math.Min(low.X, place.X), math.Max(high.X, place.X)
	low.Y, high.Y = math.Min(low.Y, place.Y), math.Max(high.Y, place.Y)
	low.Z, high.Z = math.Min(low.Z, place.Z), math.Max(high.Z, place.Z)
}

// under gives take the corners of the part of the face under a level: its
// own corners there, and where its edges cross the level.
func (face Face) under(level float64, take func(maths.Vec)) {
	for index, one := range face {
		other := face[(index+1)%corners]
		if one.Y < level {
			take(one)
		}
		if (one.Y < level) != (other.Y < level) {
			take(crossing(one, other, level))
		}
	}
}

// crossing is where the line from one place to another crosses a level
// that lies between them.
func crossing(one, other maths.Vec, level float64) maths.Vec {
	share := (level - one.Y) / (other.Y - one.Y)
	place := one.Add(other.Sub(one).Scale(share))
	place.Y = level
	return place
}

// ends is how many ends a line has.
const ends = 2

// cut is the line a level cuts across the face, and whether it does. A
// face that lies in the level is not cut by it.
func (face Face) cut(level float64) (line [ends]maths.Vec, crossed bool) {
	count := 0
	for index, one := range face {
		other := face[(index+1)%corners]
		if (one.Y < level) != (other.Y < level) {
			line[count] = crossing(one, other, level)
			count++
		}
	}
	return line, count == ends
}

// span is the least and greatest height of the face.
func (face Face) span() (low, high float64) {
	return math.Min(face[0].Y, math.Min(face[1].Y, face[2].Y)),
		math.Max(face[0].Y, math.Max(face[1].Y, face[2].Y))
}
