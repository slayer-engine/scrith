package waypoints

import (
	"time"

	"github.com/slayer-engine/scrith/waypoints/frame"
)

// Name is the word surface.
func (regime Surface) Name() string { return surfaceName }

// Leg works out a leg along the surface, as the type's comment says: the
// course between the two places, on a great circle or a rhumb line, its
// length, the speed and so the time, and the height's rise. Its states are
// said in the body's Surface frame.
func (regime Surface) Leg(plan Plan) (Leg, error) {
	body, err := sharedBody(plan, surfaceName)
	if err != nil {
		return nil, err
	}
	ground, start, finish, err := plan.carriedEnds(surfaceName, body)
	if err != nil {
		return nil, err
	}
	here, there := geodetics(body, start, finish)
	length, bearing := frame.GreatCircle(body, here, there)
	if regime.Rhumb {
		length, bearing = frame.Rhumb(body, here, there)
	}
	takes, speed, err := regime.pace(plan, length)
	if err != nil {
		return nil, err
	}
	leg := &surfaceLeg{body: body, ground: ground, from: here,
		bearing: bearing, length: length, rhumb: regime.Rhumb,
		takes: takes, speed: speed}
	if takes > nought {
		leg.rise = there.Height - here.Height
		leg.climb = leg.rise / takes.Seconds()
	}
	return leg, nil
}

// pace is how long a leg of a length takes and the speed along the
// course it is flown at: the speed that arrives at a timed waypoint on
// time, or else the first above nought of the waypoint's, the regime's
// and the envelope's. A leg of no length takes no time and moves at no
// speed.
func (regime Surface) pace(plan Plan, length float64) (takes time.Duration,
	speed float64, err error) {
	if plan.To.Timed {
		if takes, err = plan.timedSpan(surfaceName); err != nil {
			return
		}
		speed = length / takes.Seconds()
	} else {
		speed, err = plan.pickedSpeed(surfaceName, regime.Speed)
		if err != nil {
			return
		}
		takes, err = plan.takesFor(surfaceName, length, speed)
		if err != nil {
			return
		}
	}
	if length == nought {
		return nought, nought, nil
	}
	return takes, speed, nil
}

// firstSpeed is the first of the speeds given that is above nought and
// finite, or nought if none is.
func firstSpeed(speeds ...float64) float64 {
	for _, speed := range speeds {
		if speed > nought && finite(speed) {
			return speed
		}
	}
	return nought
}

// surfaceLeg is a leg along a body's surface: where it starts, the
// course set out on, its length, how long it takes, and the speed along
// the course and the rate of climb.
type surfaceLeg struct {
	body    frame.Body
	ground  frame.Frame
	from    frame.Geodetic
	bearing float64
	length  float64
	rhumb   bool
	takes   time.Duration
	speed   float64
	rise    float64
	climb   float64
}

// Takes is how long the leg lasts.
func (leg *surfaceLeg) Takes() time.Duration { return leg.takes }

// In is the body's Surface frame.
func (leg *surfaceLeg) In() frame.Frame { return leg.ground }

// At is the vehicle's state a time into the leg, held at the ends: at
// the share of the length that share of the time has gone, at the height
// the same share of the way between the two, facing along the course
// there, level, and moving along it at the leg's speed, and up at the
// rate of climb.
func (leg *surfaceLeg) At(into time.Duration) frame.State {
	share := float64(unity)
	if leg.takes > nought {
		share = float64(into) / float64(leg.takes)
		share = min(max(share, nought), unity)
	}
	here, heading := leg.along(share * leg.length)
	here.Height = leg.from.Height + share*leg.rise
	east, north, up := axesAt(here.Latitude, here.Longitude)
	forward := course(east, north, heading)
	return frame.State{Place: frame.Place(leg.body, here),
		Velocity: forward.Scale(leg.speed).Add(up.Scale(leg.climb)),
		Facing:   facing(forward, up)}
}

// along is the place a distance along the course from where the leg
// starts, and the heading there.
func (leg *surfaceLeg) along(distance float64) (frame.Geodetic, float64) {
	if leg.rhumb {
		bearing := leg.bearing
		at := frame.AlongRhumb(leg.body, leg.from, bearing, distance)
		return at, bearing
	}
	return frame.Along(leg.body, leg.from, leg.bearing, distance)
}
