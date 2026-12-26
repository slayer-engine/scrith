// This file is a body on the sea as something that floats: the waves carry
// it, and inside it the sea has no surface.

package arid

import (
	"math"

	"github.com/slayer-engine/scrith/maths"
)

// floats is how many places over a body's waterplane the sea is asked its
// height at to find how it carries the body. Picked: twenty along and twenty
// across, so a wave a tenth of the body long still averages out.
const floats = 400

// narrowest is how far to each side a body's waterplane is taken to spread
// at the least, in metres, along it and across. A strut five centimetres
// thick then leans a fifth as much as the ripple beside it, and a boat a
// metre broad as much as the wave she lies on, to a hundredth.
const narrowest = 0.03

// Ridden is a passage with its body as this sea carries it: lifted, trimmed
// and heeled with the plane that lies nearest to the water over the whole of
// its waterplane. Waves much shorter than the body come and go under it and
// hardly move it. It goes up and down with those much longer.
//
// The pose the passage has already is how the body sits on flat water, and
// the sea moves it from there. What its own waves do to it is part of that:
// ask the sea it is not laid on yet. A body with no berth, or one that floats
// by nothing at the mean level, as one that has dived, is left as it was.
//
// One that goes too fast to lie on every wave is so much off the water, and
// leans so much otherwise (Bound). A swing of nought lies on it.
func (sea *Sea) Ridden(passage Passage, off Swing) Passage {
	return ridden(sea.height, passage, off)
}

// ridden is Sea.Ridden on water that stands so high at each place, east and
// south.
func ridden(height func(east, south float64) float64, passage Passage,
	off Swing) Passage {
	lies, middle, afloat := liesUnder(height, passage)
	if !afloat {
		return passage
	}
	stands := lies.plus(off)
	lifted := middle.Add(maths.V(0, stands.High, 0))
	up := maths.V(-stands.Trim, 1, -stands.Heel).Unit()
	turn := maths.Rotation(maths.Up.Cross(up), math.Acos(math.Min(1, up.Y)))
	passage.Pose = passage.Pose.Within(maths.Subspace{
		Origin: lifted.Sub(turn.Out(middle)), Orientation: turn})
	return passage
}

// liesUnder is how water that stands so high at each place lies under a
// passage's body, the middle of what floats of it, on the mean level in its own
// level frame, and whether any does.
func liesUnder(height func(east, south float64) float64,
	passage Passage) (lies Swing, middle maths.Vec, afloat bool) {
	if passage.Berth == nil {
		return Swing{}, maths.Vec{}, false
	}
	places := passage.Berth.Waterplane(passage.Pose, floats)
	if len(places) == 0 {
		return Swing{}, maths.Vec{}, false
	}
	frame := passage.Level()
	for index, place := range places {
		on := frame.Out(place)
		places[index] = maths.V(place.X, height(on.X, on.Z), place.Z)
	}
	middle, ahead, starboard := planeOver(places)
	return Swing{High: middle.Y, Trim: ahead, Heel: starboard},
		maths.V(middle.X, 0, middle.Z), true
}

// planeOver is the plane that lies nearest to some places, by the squares of
// the heights between: the places' middle, which it goes through, and how
// much it rises for each metre along x and along z.
func planeOver(places []maths.Vec) (middle maths.Vec, x, z float64) {
	share := 1 / float64(len(places))
	for _, place := range places {
		middle = middle.Add(place.Scale(share))
	}
	xx, zz, xz, xy, zy := narrowest*narrowest, narrowest*narrowest, 0.0, 0.0,
		0.0
	for _, place := range places {
		from := place.Sub(middle)
		xx += share * from.X * from.X
		zz += share * from.Z * from.Z
		xz += share * from.X * from.Z
		xy += share * from.X * from.Y
		zy += share * from.Z * from.Y
	}
	apart := xx*zz - xz*xz
	return middle, (xy*zz - zy*xz) / apart, (zy*xx - xy*xz) / apart
}

// Moved is where a point of the body is now, on the sea, given where on the
// sea it was when the body was as another passage has it: there, going that
// way, and standing so.
func (passage Passage) Moved(from Passage, point maths.Vec) maths.Vec {
	own := from.Pose.In(from.Level().In(point))
	return passage.Level().Out(passage.Pose.Out(own))
}

// Holds is whether a point of the sea's space is inside the body as it
// stands now.
func (passage Passage) Holds(point maths.Vec) bool {
	return passage.Berth != nil &&
		passage.Berth.Holds(passage.Pose.In(passage.In(point)))
}

// berthed is whether a point is inside one of the bodies on the sea, where
// no water stands.
func (sea *Sea) berthed(point maths.Vec) bool {
	for _, passage := range sea.passages {
		if passage.Holds(point) {
			return true
		}
	}
	return false
}

// mayBeBerthed is whether the line between two points may pass through one
// of the bodies on the sea: whether the box round the line, in the frame of
// the body as it stands, meets the box round its berth.
func (sea *Sea) mayBeBerthed(one, other maths.Vec) bool {
	for _, passage := range sea.passages {
		if passage.Berth == nil {
			continue
		}
		held := passage.Berth.Bounds()
		from := passage.Pose.In(passage.In(one))
		to := passage.Pose.In(passage.In(other))
		if meet(from.X, to.X, held.Min.X, held.Max.X) &&
			meet(from.Z, to.Z, held.Min.Z, held.Max.Z) {
			return true
		}
	}
	return false
}

// meet is whether the stretch between two numbers, either way round, meets
// the one from low to high.
func meet(one, other, low, high float64) bool {
	return math.Min(one, other) <= high && math.Max(one, other) >= low
}
