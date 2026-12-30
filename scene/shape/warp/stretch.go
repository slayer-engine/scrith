package warp

import (
	"math"

	"github.com/slayer-engine/scrith/maths"
)

// A mouth of a sweep is a disc and not a plane. A flat cut at one end of a line may only reach
// the stretch of line beside that end: a line that turns back passes behind its own ends, and
// what lies there is part of the solid. Such a sweep is the union of up to three stretches.

// stretch is a run of a curve's sub-spans, counted from the start of the curve.
type stretch struct {
	first, end int
}

// subSpanCount is how many sub-spans the whole curve has.
func (curve *Curve) subSpanCount() int {
	return len(curve.segments) * subSpansPerSegment
}

// subSpan returns the i-th sub-span of the whole curve and the segment it belongs to.
func (curve *Curve) subSpan(i int) (*hermiteSeg, *bezierSub) {
	seg := &curve.segments[i/subSpansPerSegment]
	return seg, &seg.subs[i%subSpansPerSegment]
}

// whole is the stretch that is all of the curve.
func (curve *Curve) whole() stretch {
	return stretch{first: 0, end: curve.subSpanCount()}
}

// subSpanAt returns the index of the first sub-span that ends at or beyond arc length s.
func (curve *Curve) subSpanAt(s float64) int {
	last := curve.subSpanCount() - 1
	for i := range last {
		if _, sub := curve.subSpan(i); sub.s1 >= s {
			return i
		}
	}
	return last
}

// planeReaches reports whether the plane through end, facing outward along normal, cuts into
// the sweep anywhere further than reach along the line from that end. radius gives the
// section's circumradius at an arc length, and fromStart says which end the plane is at.
func (curve *Curve) planeReaches(end, normal maths.Vec, fromStart bool, reach float64,
	radius func(s float64) float64) bool {
	for i := range curve.subSpanCount() {
		seg, sub := curve.subSpan(i)
		for step := range overlapSamplesPerSub {
			u := sub.u0 + (sub.u1-sub.u0)*float64(step)/float64(overlapSamplesPerSub-1)
			s := seg.lengthAt(u)
			away := s
			if !fromStart {
				away = curve.totalLength - s
			}
			if away <= reach {
				continue
			}
			// The furthest the section's disc gets beyond the plane.
			tangent := seg.deriv(u).Unit()
			lean := normal.Sub(tangent.Scale(normal.Dot(tangent))).Len()
			if seg.eval(u).Sub(end).Dot(normal)+radius(s)*lean > mouthPlaneTol {
				return true
			}
		}
	}
	return false
}

// nearestBall finds, over part of the curve, the place whose ball is nearest to at, or in
// which at is deepest. The ball's radius is r0 at the start of the curve and grows by slope
// per metre of arc, with |slope| < 1. It returns the signed distance to that ball.
func (curve *Curve) nearestBall(at maths.Vec, part stretch, r0, slope float64) (
	segIdx int, localU, best float64) {
	best = math.Inf(1)
	value := func(seg *hermiteSeg, u float64) float64 {
		return math.Sqrt(distSq(at, seg.eval(u))) - (r0 + slope*seg.lengthAt(u))
	}
	try := func(i int, u, got float64) {
		if got < best {
			segIdx, localU, best = i/subSpansPerSegment, u, got
		}
	}
	for i := part.first; i < part.end; i++ {
		seg, sub := curve.subSpan(i)
		try(i, sub.u0, value(seg, sub.u0))
		try(i, sub.u1, value(seg, sub.u1))
	}
	const samples = 4
	for i := part.first; i < part.end; i++ {
		seg, sub := curve.subSpan(i)
		widest := math.Max(r0+slope*sub.s0, r0+slope*sub.s1)
		if math.Sqrt(boxDistSq(at, sub.box))-widest >= best {
			continue
		}
		// falls is below nought where the distance to the ball falls as u grows.
		falls := func(u float64) bool {
			rel, d1 := seg.eval(u).Sub(at), seg.deriv(u)
			return rel.Dot(d1) < slope*d1.Len()*rel.Len()
		}
		prevU, prevFalls := sub.u0, falls(sub.u0)
		for step := 1; step <= samples; step++ {
			u := sub.u0 + (sub.u1-sub.u0)*float64(step)/samples
			nowFalls := falls(u)
			try(i, u, value(seg, u))
			if prevFalls && !nowFalls {
				lo, hi := maths.Bisect(prevU, u, nearestMaxIter, falls)
				mid := 0.5 * (lo + hi)
				try(i, mid, value(seg, mid))
			}
			prevU, prevFalls = u, nowFalls
		}
	}
	return segIdx, localU, best
}
