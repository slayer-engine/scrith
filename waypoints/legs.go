package waypoints

import (
	"math"
	"time"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/waypoints/frame"
)

// refuse is an ErrRoute about this leg of a route, in the words given,
// which begin with the regime's name, the leg's number and its waypoint's
// name, then say what the values are that are passed after the words.
func (plan Plan) refuse(regime, words string, values ...any) error {
	leading := []any{regime, plan.Index, plan.To.Name}
	return refusal(words, append(leading, values...)...)
}

// sharedBody is the body both the plan's start and its waypoint hang
// on, or an ErrRoute saying they do not, in the regime's name.
func sharedBody(plan Plan, regime string) (frame.Body, error) {
	from, _, _, fromHangs := frame.Hangs(plan.In)
	to, _, _, toHangs := frame.Hangs(plan.To.In)
	if !fromHangs || !toHangs || from.Name() != to.Name() {
		return nil, plan.refuse(regime, noBodyWords, named(plan.In),
			named(plan.To.In))
	}
	return from, nil
}

// carriedEnds is the Surface frame of a body, and the plan's start and
// its waypoint's place each carried to it at the time the leg leaves, or
// an ErrRoute in the regime's name when that cannot be done.
func (plan Plan) carriedEnds(regime string, body frame.Body) (
	ground frame.Frame, start, finish frame.State, err error) {
	ground, err = frame.Surface(body)
	if err == nil {
		start, err = frame.Carry(plan.Leaves, plan.From, plan.In,
			ground)
	}
	if err == nil {
		arrival := frame.State{Place: plan.To.Place,
			Facing: maths.Identity}
		finish, err = frame.Carry(plan.Leaves, arrival, plan.To.In,
			ground)
	}
	if err != nil {
		err = plan.refuse(regime, endsCarryWords, body.Name(), err)
	}
	return ground, start, finish, err
}

// geodetics are the places of two states in a body's Surface frame as
// geodetic places. A start at a pole takes the longitude of the finish,
// as a pole has none.
func geodetics(body frame.Body, start, finish frame.State) (here,
	there frame.Geodetic) {
	here = frame.Geodesy(body, start.Place)
	there = frame.Geodesy(body, finish.Place)
	if math.Cos(here.Latitude) < poleWithin {
		here.Longitude = there.Longitude
	}
	return here, there
}

// timedSpan is how long the leg has to reach a waypoint timed at When,
// or an ErrRoute in the regime's name when When is not after the time the
// leg leaves.
func (plan Plan) timedSpan(regime string) (time.Duration, error) {
	span := plan.To.When - plan.Leaves
	if span <= nought {
		return nought, plan.refuse(regime, lateWords, plan.To.When,
			plan.Leaves)
	}
	return span, nil
}

// pickedSpeed is the speed of an untimed leg: the first above nought of
// the waypoint's, the regime's, which is passed, and the envelope's, or
// an ErrRoute in the regime's name when none is.
func (plan Plan) pickedSpeed(regime string, own float64) (float64, error) {
	speed := firstSpeed(plan.To.Speed, own, plan.Envelope.Speed)
	if speed == nought {
		return nought, plan.refuse(regime, speedWords, plan.To.Speed,
			own,
			plan.Envelope.Speed)
	}
	return speed, nil
}

// takesFor is how long a length of path takes at a speed above nought,
// or an ErrRoute in the regime's name when that is longer than a
// time.Duration holds.
func (plan Plan) takesFor(regime string, length, speed float64) (time.Duration,
	error) {
	seconds := length / speed
	if seconds >= longestSeconds {
		return nought, plan.refuse(regime, slowWords, length, speed,
			seconds)
	}
	return time.Duration(seconds * float64(time.Second)), nil
}
