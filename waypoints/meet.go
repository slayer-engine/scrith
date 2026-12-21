package waypoints

import (
	"time"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/waypoints/frame"
)

// placed is a waypoint with a mover, as a waypoint with a place: its In
// and Place are the frame and place the mover is at a time, and the rest
// is as it was, With included. It is an ErrRoute naming the waypoint when
// the mover gives no frame or a place that is not finite.
func (point Waypoint) placed(at time.Duration) (Waypoint, error) {
	in, place, _ := point.With.Where(at)
	switch {
	case in == nil:
		return Waypoint{}, refusal(moverFrameWords, point.Name, at)
	case !place.Finite():
		return Waypoint{}, refusal(moverPlaceWords, point.Name, at,
			place)
	}
	point.In, point.Place = in, place
	return point, nil
}

// apart is how far, in metres, the place a leg was aimed at is from the
// place the mover is found at when the leg ends, at the time given: the
// later place carried to the aim's frame at that time. It is an ErrRoute
// naming the waypoint when it cannot be carried.
func apart(at time.Duration, aimed, found Waypoint) (float64, error) {
	carried, err := frame.Carry(at,
		frame.State{Place: found.Place, Facing: maths.Identity},
		found.In,
		aimed.In)
	if err != nil {
		return nought, refusal(moverCarryWords, aimed.Name, at,
			named(found.In), named(aimed.In), err)
	}
	return carried.Place.Sub(aimed.Place).Len(), nil
}

// worked is the leg a regime works out of a plan. When the plan's
// waypoint moves, it is worked out as Meeting says: aimed at the
// mover's place at the time a timed waypoint is to be reached, or else
// the time the plan leaves; the mover is looked at where that leg ends
// and the leg is worked out again aimed there, at most meetRounds times,
// until the two are within meetWithin.
//
// The last leg is the one given, aimed at the last place looked at.
func (plan Plan) worked(regime Regime) (Leg, error) {
	moving := plan.To
	if moving.With == nil {
		return regime.Leg(plan)
	}
	aim, err := moving.placed(plan.firstLook())
	if err != nil {
		return nil, err
	}
	for round := unity; ; round++ {
		plan.To = aim
		leg, err := regime.Leg(plan)
		if err != nil || leg == nil || round == meetRounds {
			return leg, err
		}
		arrives := plan.Leaves + leg.Takes()
		next, err := moving.placed(arrives)
		if err != nil {
			return nil, err
		}
		gap, err := apart(arrives, aim, next)
		if err != nil {
			return nil, err
		}
		if gap <= meetWithin {
			return leg, nil
		}
		aim = next
	}
}

// firstLook is the time the mover is first looked at: when a timed
// waypoint is to be reached, as that is when the vehicle arrives; else
// when the leg leaves.
func (plan Plan) firstLook() time.Duration {
	if plan.To.Timed {
		return plan.To.When
	}
	return plan.Leaves
}
