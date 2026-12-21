package waypoints

import (
	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/waypoints/frame"
)

// Track works the route out, leg by leg from the first waypoint,
// each leg starting in the state the one before ended in, after any
// hold at the waypoint between. The first leg starts at rest at the
// first waypoint, facing as that waypoint's Heading says when it is
// Headed.
//
// It is an ErrRoute when the route has fewer than two waypoints,
// when the regimes are not one fewer than the waypoints, when a
// waypoint that does not move has no frame or a place not finite,
// when a regime is nil, or when a regime refuses, which is told with
// the leg's number and both waypoints' names, wrapping the regime's
// own error.
//
// A waypoint with a Mover is worked out here, for every regime alike,
// as Meeting says: the leg is worked out aimed at where the mover is,
// at the waypoint's time if it is timed, the mover is looked at where
// that leg ends, and the leg is worked out again, round by round, until
// the two places agree to meetWithin or meetRounds rounds are done. A
// first waypoint with a mover is where the mover is at Starts.
//
// A mover that gives no frame, or a place not finite, or places in
// frames that cannot be carried one to the other, is an ErrRoute
// naming the waypoint.
//
// A hold below nought is also an ErrRoute, and so is a regime that
// gives neither a leg nor an error. The first waypoint's Hold is the
// wait before Starts, which has said when the vehicle leaves: it moves
// nothing. A leg after a hold starts at rest.
//
// The first leg faces level, looking along the Heading when the first
// waypoint is Headed, and north when it is not, with up the local
// vertical of the body its frame hangs on. A frame that hangs on no
// body is read as a Local frame is: x east, y up, north along minus z.
func (plan Route) Track() (*Track, error) {
	if err := plan.check(); err != nil {
		return nil, err
	}
	field := plan.Field
	if field == nil {
		field = Empty{}
	}
	start := plan.Points[0]
	if start.With != nil {
		var err error
		if start, err = start.placed(plan.Starts); err != nil {
			return nil, err
		}
	}
	heading := float64(nought)
	if start.Headed {
		heading = start.Heading
	}
	state := frame.State{Place: start.Place, Facing: levelAt(start.In,
		plan.Starts, start.Place, heading)}
	in := start.In
	track := &Track{field: field}
	leaves := plan.Starts
	for index, regime := range plan.Legs {
		from, to := plan.Points[index], plan.Points[index+1]
		leg, err := Plan{Index: index, Epoch: plan.Epoch,
			From: state, In: in, Leaves: leaves, To: to,
			Envelope: plan.Envelope, Field: field}.worked(regime)
		if err == nil && leg == nil {
			err = errNoLeg
		}
		if err != nil {
			return nil, refusal(legWords, plan.Name, index,
				regime.Name(), from.Name, to.Name, err)
		}
		track.legs = append(track.legs, flown{leg: leg, begins: leaves,
			holds: to.Hold})
		state, in = leg.At(leg.Takes()), leg.In()
		if to.Hold > nought {
			state.Velocity = maths.Vec{}
		}
		leaves += leg.Takes() + to.Hold
	}
	return track, nil
}

// check is nil for a route that can be worked out as far as its shape
// goes: enough waypoints, a regime between each pair, and each waypoint
// with a frame, a place that is finite and a hold not below nought. A
// waypoint with a mover needs no frame or place: the mover gives them.
func (plan Route) check() error {
	if len(plan.Points) < fewestPoints {
		return refusal(fewWords, plan.Name, len(plan.Points),
			fewestPoints)
	}
	if len(plan.Legs) != len(plan.Points)-unity {
		return refusal(legCountWords, plan.Name, len(plan.Legs),
			len(plan.Points))
	}
	for index, point := range plan.Points {
		switch {
		case point.With == nil && point.In == nil:
			return refusal(noFrameWords, plan.Name, index,
				point.Name)
		case point.With == nil && !point.Place.Finite():
			return refusal(placeWords, plan.Name, index, point.Name,
				point.Place)
		case point.Hold < nought:
			return refusal(holdWords, plan.Name, index, point.Name,
				point.Hold)
		}
	}
	for index, regime := range plan.Legs {
		if regime == nil {
			return refusal(noRegimeWords, plan.Name, index)
		}
	}
	return nil
}
