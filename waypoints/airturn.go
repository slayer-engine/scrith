package waypoints

import (
	"math"

	"github.com/slayer-engine/scrith/maths"
)

// angleBetween is the angle in radians between two unit vectors, found
// from the length of their cross product and their dot product so that
// it is good for angles near nought and near a half turn.
func angleBetween(one, other maths.Vec) float64 {
	return math.Atan2(one.Cross(other).Len(), one.Dot(other))
}

// unitAt is the unit vector from a body's middle to a place at a latitude
// and longitude, in the axes of its Surface frame: the up of axesAt.
func unitAt(latitude, longitude float64) maths.Vec {
	_, _, up := axesAt(latitude, longitude)
	return up
}

// circling is a level turn on the sphere: a circle of an angular radius
// about a centre, gone round to the right for a sense of plus one and to
// the left for minus one. Toward is the unit direction at the centre to
// the place the turn starts from, and round is the centre crossed with
// it, so that a place a sweep round is the centre's, the way toward the
// start and the way round, as at gives it.
type circling struct {
	sense  float64
	radius float64
	centre maths.Vec
	toward maths.Vec
	round  maths.Vec
}

// newCircling is the circle of an angular radius, in radians of the
// sphere, abeam of a start flying along a direction, on the right for a
// sense of plus one and on the left for minus one. The start and the
// direction are unit vectors at right angles.
func newCircling(start, forward maths.Vec, sense, radius float64) circling {
	side := forward.Cross(start).Scale(sense)
	sin, cos := math.Sincos(radius)
	centre := start.Scale(cos).Add(side.Scale(sin))
	toward := start.Scale(sin).Sub(side.Scale(cos))
	return circling{sense: sense, radius: radius, centre: centre,
		toward: toward, round: centre.Cross(toward)}
}

// at is the place, as a unit vector, a sweep round the circle from the
// start, in radians about the centre, and the unit direction of travel
// there. The place is the centre scaled by the cosine of the radius,
// plus the sine of the radius times the way toward the start turned by
// the sweep, which goes round the way the sense says.
func (circle circling) at(sweep float64) (place, forward maths.Vec) {
	sinSweep, cosSweep := math.Sincos(sweep)
	sinRadius, cosRadius := math.Sincos(circle.radius)
	turned := circle.toward.Scale(cosSweep).Sub(
		circle.round.Scale(circle.sense * sinSweep))
	place = circle.centre.Scale(cosRadius).Add(turned.Scale(sinRadius))
	forward = circle.toward.Scale(-sinSweep).Sub(
		circle.round.Scale(circle.sense * cosSweep))
	return place, forward
}

// reach is the sweep round the circle, from the start, at the end of which
// the waypoint, a unit vector, lies straight ahead along the great circle:
// the tangent from the circle to the waypoint. It is false when there is
// none: a waypoint inside the circle, or within the circle's radius of the
// centre's antipode, or a circle of a quarter turn of radius or more.
//
// The centre, the point of tangency and the waypoint make a spherical
// triangle with a right angle at the point of tangency. With the radius
// r and the centre's distance d to the waypoint, the cosine of the
// tangent's length is cos d over cos r, which reaches only when its size
// is at most one, and the angle at the centre has cosine tan r over tan d.
//
// The sweep is the angle at the centre from the start to the point of
// tangency, which is that angle either side of the way to the waypoint,
// the side the turn goes round to first.
func (circle circling) reach(goal maths.Vec) (sweep float64, ok bool) {
	cosRadius := math.Cos(circle.radius)
	cosAway := circle.centre.Dot(goal)
	if !(cosRadius > nought) || !(math.Abs(cosAway) <= cosRadius) {
		return nought, false
	}
	sinAway := circle.centre.Cross(goal).Len()
	cosAngle := math.Sin(circle.radius) * cosAway / (cosRadius * sinAway)
	angle := math.Acos(min(max(cosAngle, -unity), unity))
	along := goal.Sub(circle.centre.Scale(cosAway)).Scale(unity / sinAway)
	across := circle.centre.Cross(along)
	start := math.Atan2(circle.toward.Dot(across), circle.toward.Dot(along))
	return compass(circle.sense*start - angle), true
}

// airPath is the horizontal path of an air leg: a turn, which is none for
// a circle of no sense, and the great circle from where it ends. Arc is
// the turn's length and Straight the great circle's, in metres. Ends is
// where the turn ends, as a unit vector, and Onward the unit direction of
// travel there.
type airPath struct {
	circle   circling
	arc      float64
	straight float64
	ends     maths.Vec
	onward   maths.Vec
}

// length is the whole path in metres.
func (path airPath) length() float64 { return path.arc + path.straight }

// approach is what the path of an air leg is worked out from: the body's
// mean radius and surface gravity, the bank, the start as a unit vector
// and the unit direction it is flying, the waypoint as a unit vector, and
// the sense the waypoint lies on: plus one to the right, minus one to the
// left, and nought when there is no turn to make.
type approach struct {
	radius  float64
	gravity float64
	bank    float64
	start   maths.Vec
	forward maths.Vec
	goal    maths.Vec
	sense   float64
}

// path is the path flown at a speed, and the radius of the turn in metres
// that the speed and the bank make, which is nought when there is no turn.
// The turn goes round the circle on the waypoint's side if that reaches
// it, and the other way round if not; it is false when neither does.
func (way approach) path(speed float64) (path airPath, radius float64,
	ok bool) {
	if way.sense == nought {
		path.ends, path.onward = way.start, way.forward
		path.straight = way.radius * angleBetween(way.start, way.goal)
		return path, nought, true
	}
	radius = speed * speed / (way.gravity * math.Tan(way.bank))
	angular := radius / way.radius
	for _, sense := range []float64{way.sense, -way.sense} {
		circle := newCircling(way.start, way.forward, sense, angular)
		sweep, reached := circle.reach(way.goal)
		if !reached {
			continue
		}
		path.circle = circle
		path.arc = sweep * way.radius * math.Sin(angular)
		path.ends, path.onward = circle.at(sweep)
		path.straight = way.radius * angleBetween(path.ends, way.goal)
		return path, radius, true
	}
	return airPath{}, radius, false
}
