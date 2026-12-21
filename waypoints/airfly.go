package waypoints

import (
	"math"
	"time"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/waypoints/frame"
)

// airLeg is a leg through the air worked out: the body and its Surface
// frame, the body's mean radius, the horizontal path, the speed along it
// and how long it takes, the bank, and the height: where it starts, the
// rise to the end, the rate it is climbed at and the seconds that take,
// or whether it runs evenly over the whole leg.
type airLeg struct {
	body   frame.Body
	ground frame.Frame
	radius float64
	path   airPath
	speed  float64
	takes  time.Duration
	bank   float64
	from   float64
	rise   float64
	rate   float64
	climbs float64
	evenly bool
}

// Takes is how long the leg lasts.
func (leg *airLeg) Takes() time.Duration { return leg.takes }

// In is the body's Surface frame.
func (leg *airLeg) In() frame.Frame { return leg.ground }

// At is the vehicle's state a time into the leg, held at the ends: the
// place the same share of the path along it as the time is of the leg,
// at the height the climb has reached, its velocity its speed along the
// path with the climb added, and facing along that velocity, banked as the
// turn banks it.
func (leg *airLeg) At(into time.Duration) frame.State {
	seconds := min(max(into.Seconds(), nought), leg.takes.Seconds())
	distance := float64(nought)
	if leg.takes > nought {
		distance = leg.path.length() * seconds / leg.takes.Seconds()
	}
	place, forward, roll := leg.along(distance)
	height, climb := leg.rising(seconds)
	where := frame.Geodetic{Latitude: math.Atan2(place.Y,
		math.Hypot(place.X, place.Z)),
		Longitude: math.Atan2(-place.Z, place.X),
		Height:    height}
	return frame.State{Place: frame.Place(leg.body, where),
		Velocity: forward.Scale(leg.speed).Add(place.Scale(climb)),
		Facing: tilted(forward, place, math.Atan2(climb, leg.speed),
			roll)}
}

// along is the place, as a unit vector, a distance along the path, the
// unit direction of travel there, and the roll there. In the turn it is on
// the circle, banked; after, it is on the great circle from where the turn
// ended, which turns the end and its direction by the angle gone.
func (leg *airLeg) along(distance float64) (place, forward maths.Vec,
	roll float64) {
	path := leg.path
	if distance < path.arc {
		sweep := distance / (leg.radius * math.Sin(path.circle.radius))
		place, forward = path.circle.at(sweep)
		return place, forward, leg.banked(distance / leg.speed)
	}
	sin, cos := math.Sincos((distance - path.arc) / leg.radius)
	place = path.ends.Scale(cos).Add(path.onward.Scale(sin))
	forward = path.onward.Scale(cos).Sub(path.ends.Scale(sin))
	return place, forward, nought
}

// banked is the roll, in radians, a time into the turn: the bank, to the
// side the turn goes, eased in over airRoll and out over the same at the
// end, or over half the turn each way when it is shorter than two of
// them, by the smooth step of smooth.
func (leg *airLeg) banked(seconds float64) float64 {
	turn := leg.path.arc / leg.speed
	ease := min(airRoll.Seconds(), turn*half)
	share := float64(unity)
	switch {
	case seconds < ease:
		share = seconds / ease
	case seconds > turn-ease:
		share = (turn - seconds) / ease
	}
	return leg.path.circle.sense * leg.bank * smooth(share)
}

// smooth is the smooth step of a share from nought to one: its square
// times three less two of it, which is nought at nought, one at one, and
// flat at both.
func smooth(share float64) float64 {
	return share * share * (smoothThree - smoothTwo*share)
}

// rising is the height a time into the leg and the rate the height is
// changing at. It is the start's with no rise; a rise run evenly over the
// leg when the rate could not do it in time; otherwise the rate's, until
// the rise is made, and level after.
func (leg *airLeg) rising(seconds float64) (height, climb float64) {
	switch {
	case leg.rise == nought:
		return leg.from, nought
	case leg.evenly:
		climb = leg.rise / leg.takes.Seconds()
		return leg.from + climb*seconds, climb
	case seconds < leg.climbs:
		climb = math.Copysign(leg.rate, leg.rise)
		return leg.from + climb*seconds, climb
	}
	return leg.from + leg.rise, nought
}

// tilted is the facing of a vehicle on the ground whose up is a unit
// direction and whose way is a unit direction at right angles to it, its
// nose raised by a pitch and its right side lowered by a roll, both in
// radians. Its z arrow is the way behind the nose, as a Subspace's is.
func tilted(forward, up maths.Vec, pitch, roll float64) maths.Orientation {
	sinPitch, cosPitch := math.Sincos(pitch)
	nose := forward.Scale(cosPitch).Add(up.Scale(sinPitch))
	right := forward.Cross(up)
	top := right.Cross(nose)
	sinRoll, cosRoll := math.Sincos(roll)
	return maths.Orientation{
		X: right.Scale(cosRoll).Sub(top.Scale(sinRoll)),
		Y: top.Scale(cosRoll).Add(right.Scale(sinRoll)),
		Z: nose.Neg()}
}
