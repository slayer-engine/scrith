package waypoints

import (
	"time"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/waypoints/frame"
)

// Pull is nought at every place and time, and never an error.
func (Empty) Pull(at time.Duration, in frame.Frame,
	place maths.Vec) (maths.Vec, error) {
	return maths.Vec{}, nil
}

// Air is no air anywhere: nought and nought and false.
func (Empty) Air(at time.Duration, in frame.Frame,
	place maths.Vec) (density, sound float64, there bool) {
	return nought, nought, false
}

// Pull is the pull of every body of the field at a place, in the axes
// of the frame the place is said in, as the type's comment says. The
// place is carried to each body's Inertial frame for its distance from
// the body's middle, which is the origin there, and each body's pull is
// turned back into the frame asked and added.
func (gravity Gravity) Pull(at time.Duration, in frame.Frame,
	place maths.Vec) (maths.Vec, error) {
	if !place.Finite() {
		return maths.Vec{}, refusal(pullPlaceWords, place)
	}
	var total maths.Vec
	for index, body := range gravity.Of {
		pull, err := pullOf(at, in, place, index, body)
		if err != nil {
			return maths.Vec{}, err
		}
		total = total.Add(pull)
	}
	return total, nil
}

// pullOf is the pull of one body, the index'th of a field's, at a place
// said in a frame, in that frame's axes. Within the body's radius the
// distance is the radius; at the middle, where there is no direction to
// pull in, the pull is nought.
func pullOf(at time.Duration, in frame.Frame, place maths.Vec, index int,
	body frame.Body) (maths.Vec, error) {
	inertial, err := frame.Inertial(body)
	if err != nil {
		return maths.Vec{}, refusal(pullBodyWords, index, err)
	}
	// the facing carried with the place is the identity, so that what
	// comes out is how the frame asked is turned among the body's axes:
	// the turn that takes a direction there back into this frame.
	carried, err := frame.Carry(at,
		frame.State{Place: place, Facing: maths.Identity}, in, inertial)
	if err != nil {
		return maths.Vec{}, refusal(pullCarryWords, place, body.Name(),
			err)
	}
	reach := max(carried.Place.Len(), body.Radius())
	pull := carried.Place.Unit().Neg().Scale(body.GM() / (reach * reach))
	return carried.Facing.In(pull), nil
}

// Air is no air anywhere: Gravity is the pull of bodies and nothing
// more.
func (Gravity) Air(at time.Duration, in frame.Frame,
	place maths.Vec) (density, sound float64, there bool) {
	return nought, nought, false
}
