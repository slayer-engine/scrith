package frame

import (
	"math"
	"time"

	"github.com/slayer-engine/scrith/maths"
)

// rateStep is how far either side of a time a body's Spin is read to
// find its rate: a second. It is picked by the waypoints work,
// 2026-12-15. A spin of about one radian is good to about 1e-16, which
// over the two seconds gives the rate to about 1e-16 radians a second,
// against its 7e-5 on Earth: a part in 1e12, and the rate does not
// change in a second by that much.
const rateStep = time.Second

// inertialFrame is the inertial frame of a body that has been validated,
// and of its parents above it, made from the root down.
func inertialFrame(body Body) Frame {
	var parent Frame
	if above := body.Parent(); above != nil {
		parent = inertialFrame(above)
	}
	return inertial{body: body, parent: parent}
}

// surfaceFrame is the surface frame of a body that has been validated.
func surfaceFrame(body Body) Frame {
	return surface{body: body, parent: inertialFrame(body)}
}

// inertial is a body's frame that does not turn. Its parent is the
// inertial frame of the body's parent, or none at the root.
type inertial struct {
	body   Body
	parent Frame
}

// Name is the body's name and the word inertial.
func (frame inertial) Name() string {
	return frame.body.Name() + nameGap + inertialKind
}

// Parent is the inertial frame of the body's parent, nil at the root.
func (frame inertial) Parent() Frame { return frame.parent }

// Out carries a state into the parent's frame: the place, velocity and
// facing are turned by the body's axes, and the place and velocity then
// gain the body's own.
func (frame inertial) Out(at time.Duration, said State) (State, error) {
	if err := carryable(frame, said, "out of"); err != nil {
		return State{}, err
	}
	place, velocity, err := frame.body.State(at)
	if err != nil {
		return State{}, refusal(noState, frame.body.Name(), err)
	}
	axes := frame.body.Axes(at)
	return State{Place: axes.Out(said.Place).Add(place),
		Velocity: axes.Out(said.Velocity).Add(velocity),
		Facing:   axes.Then(said.Facing)}, nil
}

// In carries a state in from the parent's frame: the place and
// velocity lose the body's own, and all three are turned back.
func (frame inertial) In(at time.Duration, said State) (State, error) {
	if err := carryable(frame, said, "in from"); err != nil {
		return State{}, err
	}
	place, velocity, err := frame.body.State(at)
	if err != nil {
		return State{}, refusal(noState, frame.body.Name(), err)
	}
	axes := frame.body.Axes(at)
	return State{Place: axes.In(said.Place.Sub(place)),
		Velocity: axes.In(said.Velocity.Sub(velocity)),
		Facing:   inverse(axes).Then(said.Facing)}, nil
}

// surface is a body's frame that turns with it, about its inertial
// frame's y axis.
type surface struct {
	body   Body
	parent Frame
}

// Name is the body's name and the word surface.
func (frame surface) Name() string {
	return frame.body.Name() + nameGap + surfaceKind
}

// Parent is the body's inertial frame.
func (frame surface) Parent() Frame { return frame.parent }

// Out carries a state into the inertial frame: the place, velocity
// and facing are turned by the body's spin, and the ground's own
// velocity there, the rate crossed with the place, is added.
func (frame surface) Out(at time.Duration, said State) (State, error) {
	if err := carryable(frame, said, "out of"); err != nil {
		return State{}, err
	}
	turn := maths.Rotation(maths.YAxis, frame.body.Spin(at))
	place := turn.Out(said.Place)
	ground := frame.pole(at).Cross(place)
	velocity := turn.Out(said.Velocity).Add(ground)
	return State{Place: place, Velocity: velocity,
		Facing: turn.Then(said.Facing)}, nil
}

// In carries a state in from the inertial frame: the ground's own
// velocity is taken off and the place, velocity and facing are turned
// back by the body's spin.
func (frame surface) In(at time.Duration, said State) (State, error) {
	if err := carryable(frame, said, "in from"); err != nil {
		return State{}, err
	}
	turn := maths.Rotation(maths.YAxis, frame.body.Spin(at))
	ground := frame.pole(at).Cross(said.Place)
	return State{Place: turn.In(said.Place),
		Velocity: turn.In(said.Velocity.Sub(ground)),
		Facing:   inverse(turn).Then(said.Facing)}, nil
}

// pole is the body's rate of turning as a vector along its pole, the y
// axis: the rate found from its spin a second either side of the time,
// the difference brought into half a turn each way so that a spin kept
// within a whole turn does not give a rate of a whole turn a second
// when it wraps.
func (frame surface) pole(at time.Duration) maths.Vec {
	gap := frame.body.Spin(at+rateStep) - frame.body.Spin(at-rateStep)
	rate := math.Remainder(gap, fullTurn) / (two * rateStep.Seconds())
	return maths.V(nought, rate, nought)
}

// local is a frame standing on a body at a place, with its axes east,
// up and south, and its origin, in the body's surface frame.
type local struct {
	at     Geodetic
	name   string
	parent Frame
	origin maths.Vec
	axes   maths.Orientation
}

// Name is the name the frame was made with.
func (frame local) Name() string { return frame.name }

// anchor is the place the frame stands at, as it was given.
func (frame local) anchor() Geodetic { return frame.at }

// Parent is the body's surface frame.
func (frame local) Parent() Frame { return frame.parent }

// Out carries a state into the surface frame: turned by the axes and
// moved to the origin. The frame stands still there, so the velocity
// is turned and not added to.
func (frame local) Out(at time.Duration, said State) (State, error) {
	if err := carryable(frame, said, "out of"); err != nil {
		return State{}, err
	}
	return State{Place: frame.origin.Add(frame.axes.Out(said.Place)),
		Velocity: frame.axes.Out(said.Velocity),
		Facing:   frame.axes.Then(said.Facing)}, nil
}

// In carries a state in from the surface frame, the other way.
func (frame local) In(at time.Duration, said State) (State, error) {
	if err := carryable(frame, said, "in from"); err != nil {
		return State{}, err
	}
	return State{Place: frame.axes.In(said.Place.Sub(frame.origin)),
		Velocity: frame.axes.In(said.Velocity),
		Facing:   inverse(frame.axes).Then(said.Facing)}, nil
}

// inverse is the orientation that undoes another: its arrows are the
// rows of the other's, where each of the three axes goes back to.
func inverse(turn maths.Orientation) maths.Orientation {
	return maths.Orientation{X: turn.In(maths.XAxis),
		Y: turn.In(maths.YAxis), Z: turn.In(maths.ZAxis)}
}

// carryable is nil if a state can be carried out of or in from a
// frame's parent: the frame has a parent, and the state's place,
// velocity and facing are finite numbers. way is the words for the
// direction, out of or in from, for the error.
func carryable(frame Frame, said State, way string) error {
	if frame.Parent() == nil {
		return refusal(noParent, frame.Name(), way)
	}
	for _, part := range []struct {
		what string
		vec  maths.Vec
	}{{"place", said.Place}, {"velocity", said.Velocity},
		{"facing x", said.Facing.X}, {"facing y", said.Facing.Y},
		{"facing z", said.Facing.Z}} {
		if !part.vec.Finite() {
			return refusal(notFinite, frame.Name(), part.what,
				part.vec)
		}
	}
	return nil
}

// chain is a frame and its parents, up to the root, nearest first. A
// chain that is longer than a body's longest chain of parents with the
// frames above them is one that loops, and is an ErrFrame.
func chain(frame Frame) ([]Frame, error) {
	var found []Frame
	for next := frame; next != nil; next = next.Parent() {
		if len(found) >= deepest+layers {
			return nil, refusal(loopWords, frame.Name(),
				deepest+layers)
		}
		found = append(found, next)
	}
	return found, nil
}

// meeting is where two chains of frames, nearest first, first have a
// frame in common: its place in the first chain, and in the second.
// Two frames are in common when they are the same frame all the way up,
// so the chains agree from there on, and the two places are as far from
// the ends of their chains as each other.
func meeting(up, down []Frame) (first, second int, ok bool) {
	for first = range up {
		second = len(down) - (len(up) - first)
		if second >= nought && agree(up[first:], down[second:]) {
			return first, second, true
		}
	}
	return nought, nought, false
}

// agree is whether two chains of frames of the same length are the same
// frames, one by one.
func agree(one, other []Frame) bool {
	for place := range one {
		if !same(one[place], other[place]) {
			return false
		}
	}
	return true
}

// anchored is a frame made by this package that stands at a place that
// is part of what it is, which is told apart by the numbers of the
// place and not by what its name prints.
type anchored interface {
	anchor() Geodetic
}

// same is whether two frames are one: they have the same name, and
// either neither stands at an anchor or both stand at exactly the same
// anchor. A frame a caller writes has no anchor, and is its name.
func same(one, other Frame) bool {
	here, hereAnchored := one.(anchored)
	there, thereAnchored := other.(anchored)
	if hereAnchored != thereAnchored || one.Name() != other.Name() {
		return false
	}
	return !hereAnchored || here.anchor() == there.anchor()
}
