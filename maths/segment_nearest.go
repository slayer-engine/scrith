package maths

import "math"

// NearestOnSegment is the distance from p to the segment from a to b, and
// where along it the nearest point lies, in [0, 1]: nought at a and one at
// b. A segment of zero length measures to a, with t zero.
func NearestOnSegment(p, a, b Vec) (distance, t float64) {
	along := b.Sub(a)
	toPoint := p.Sub(a)
	if long := along.Dot(along); long > 0 {
		t = math.Min(math.Max(toPoint.Dot(along)/long, 0), 1)
	}
	return toPoint.Sub(along.Scale(t)).Len(), t
}
