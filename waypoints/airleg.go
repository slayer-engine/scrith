package waypoints

import (
	"math"
	"time"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/waypoints/frame"
)

// Name is the word air.
func (Air) Name() string { return airName }

// Leg works out a leg through the air, as the type's comment says: the
// bank, the speed and the path with its turn, the climb or descent, and
// the time the whole takes. Its states are said in the body's Surface
// frame.
func (regime Air) Leg(plan Plan) (Leg, error) {
	body, err := sharedBody(plan, airName)
	if err != nil {
		return nil, err
	}
	if !(body.GM() > nought) {
		return nil, plan.refuse(airName, noGMWords, body.Name())
	}
	ground, start, finish, err := plan.carriedEnds(airName, body)
	if err != nil {
		return nil, err
	}
	bank := firstSpeed(regime.Bank, plan.Envelope.Bank, airBank)
	if bank >= airBankLimit {
		return nil, plan.refuse(airName, bankWords, bank)
	}
	here, there := geodetics(body, start, finish)
	length, bearing := frame.GreatCircle(body, here, there)
	way := regime.approach(body, bank, here, there, start.Velocity, length,
		bearing)
	takes, speed, path, err := regime.pace(plan, way, length)
	if err != nil {
		return nil, err
	}
	leg := &airLeg{body: body, ground: ground, radius: body.Radius(),
		path: path, speed: speed, takes: takes, bank: bank,
		from: here.Height}
	if takes > nought {
		leg.rise = there.Height - here.Height
		if math.Abs(leg.rise) < levelWithin {
			leg.rise = nought
		}
		leg.climbRate(regime, plan)
	}
	return leg, nil
}

// approach is what the leg's path is worked out from: the body, the bank,
// where the leg starts and ends, the velocity it starts with in the body's
// Surface frame, the great circle's length and the bearing it sets out on.
// A start moving over the ground at airRest or more, and not on the course
// within onCourse, is turned to the side the waypoint lies on; any other
// sets out on its course.
func (regime Air) approach(body frame.Body, bank float64, here,
	there frame.Geodetic, velocity maths.Vec, length,
	bearing float64) approach {
	east, north, up := axesAt(here.Latitude, here.Longitude)
	way := approach{radius: body.Radius(),
		gravity: body.GM() / (body.Radius() * body.Radius()),
		bank:    bank,
		start:   unitAt(here.Latitude, here.Longitude),
		goal:    unitAt(there.Latitude, there.Longitude)}
	way.forward = course(east, north, bearing)
	over := velocity.Sub(up.Scale(velocity.Dot(up)))
	if length == nought || over.Len() < airRest {
		return way
	}
	heading := math.Atan2(over.Dot(east), over.Dot(north))
	if math.Abs(math.Remainder(bearing-heading, fullTurn)) < onCourse {
		return way
	}
	way.forward = course(east, north, heading)
	way.sense = unity
	if way.goal.Dot(way.forward.Cross(way.start)) < nought {
		way.sense = -unity
	}
	return way
}

// climbRate sets the rate and the seconds of the climb or descent of a leg
// that has a rise: the regime's Climb going up and Descent going down, or
// the envelope's Climb and Dive, or the picked airClimb. When the leg is
// too short for it at that rate the height runs evenly instead.
func (leg *airLeg) climbRate(regime Air, plan Plan) {
	if leg.rise > nought {
		leg.rate = firstSpeed(regime.Climb, plan.Envelope.Climb,
			airClimb)
	} else {
		leg.rate = firstSpeed(regime.Descent, plan.Envelope.Dive,
			airClimb)
	}
	leg.climbs = math.Abs(leg.rise) / leg.rate
	leg.evenly = leg.climbs > leg.takes.Seconds()
}

// pace is how long the leg takes, the speed along its path and the path:
// the speed that flies a timed waypoint's path in its time, found by
// working the path out at a speed and taking the speed that path needs,
// again and again, or else the first above nought of the waypoint's, the
// regime's and the envelope's. A leg of no length takes no time.
func (regime Air) pace(plan Plan, way approach, length float64) (
	takes time.Duration, speed float64, path airPath, err error) {
	if plan.To.Timed {
		if takes, err = plan.timedSpan(airName); err != nil {
			return
		}
		speed, path, err = plan.timedSpeed(way, takes, length)
	} else {
		speed, err = plan.pickedSpeed(airName, regime.Speed)
		if err != nil {
			return
		}
		path, err = plan.pathAt(way, speed, length)
		if err != nil {
			return
		}
		takes, err = plan.takesFor(airName, path.length(), speed)
	}
	if err == nil && length == nought {
		takes, speed = nought, nought
	}
	return takes, speed, path, err
}

// pathAt is the path flown at a speed, or an ErrRoute naming the radius
// of the turn and the distance when no turn of that radius reaches the
// waypoint.
func (plan Plan) pathAt(way approach, speed, length float64) (airPath,
	error) {
	path, radius, ok := way.path(speed)
	if !ok {
		return airPath{}, plan.refuse(airName, circleWords, radius,
			length)
	}
	return path, nil
}

// timedSpeed is the speed that flies the path to a timed waypoint in the
// span, and the path at it. The path depends on the speed, through the
// turn's radius, so it is worked out at a speed, the speed that path needs
// to be flown in the span is taken, and the path worked out at that,
// until two speeds agree to airWithin: at most airRounds times. It starts
// with the speed the great circle's length needs.
func (plan Plan) timedSpeed(way approach, span time.Duration,
	length float64) (float64, airPath, error) {
	speed := length / span.Seconds()
	needed := speed
	for round := 0; round < airRounds; round++ {
		path, radius, ok := way.path(speed)
		if !ok {
			return nought, airPath{}, plan.refuse(airName,
				trialWords,
				span, speed, radius)
		}
		needed = path.length() / span.Seconds()
		if math.Abs(needed-speed) <= airWithin {
			return needed, path, nil
		}
		speed = needed
	}
	return nought, airPath{}, plan.refuse(airName, noSpeedWords, span,
		speed,
		needed)
}
