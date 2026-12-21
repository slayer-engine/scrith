package waypoints

import (
	"sort"
	"time"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/waypoints/frame"
)

// Start is when the track begins and End when it ends, the last
// waypoint's hold included.
func (track *Track) Start() time.Duration { return track.legs[nought].begins }

// End is when the track ends.
func (track *Track) End() time.Duration {
	last := track.legs[len(track.legs)-unity]
	return last.begins + last.leg.Takes() + last.holds
}

// Legs is how many legs the track has.
func (track *Track) Legs() int { return len(track.legs) }

// Leg is which leg a time falls in, counted from nought, and which
// part of the track that is. Before the start it is the first leg,
// and after the end the last. A hold belongs to the leg that reached
// the waypoint.
//
// A leg is flying from the time it begins up to the time it arrives, and
// holding from then until the next begins. The instant the track ends is
// the last part of the last leg, holding if it holds and flying if not.
// The instant a leg arrives with no hold is the next leg's first.
func (track *Track) Leg(at time.Duration) (index int, part string) {
	last := len(track.legs) - unity
	if at < track.Start() {
		return nought, Before
	}
	if at > track.End() {
		return last, After
	}
	index = sort.Search(len(track.legs), func(next int) bool {
		return track.legs[next].begins > at
	}) - unity
	one := track.legs[index]
	switch {
	case at < one.begins+one.leg.Takes():
		return index, Flying
	case one.holds > nought:
		return index, Holding
	}
	return index, Flying
}

// At is the vehicle's state at a time and the frame it is said in,
// which is its leg's. Before the start it is the first state and
// after the end the last; in a hold it is the leg's last state with
// no velocity.
//
// Before the start and after the end the vehicle is at rest too: it
// waits at the first state, and stays at the last, with no velocity.
func (track *Track) At(at time.Duration) (frame.State, frame.Frame) {
	index, part := track.Leg(at)
	one := track.legs[index]
	state := one.leg.At(at - one.begins)
	if part != Flying {
		state.Velocity = maths.Vec{}
	}
	return state, one.leg.In()
}

// In is the vehicle's state at a time, said in the frame asked:
// At's state carried there by frame.Carry. It is an ErrRoute when
// the carrying is refused.
func (track *Track) In(at time.Duration,
	asked frame.Frame) (frame.State, error) {
	state, from := track.At(at)
	carried, err := frame.Carry(at, state, from, asked)
	if err != nil {
		return frame.State{}, refusal(carryWords, at, from.Name(),
			named(asked), err)
	}
	return carried, nil
}
