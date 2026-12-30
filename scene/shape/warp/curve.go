package warp

import (
	"errors"
	"fmt"
	"math"

	"github.com/slayer-engine/scrith/maths"
)

// Picked numerical thresholds for curve construction and nearest-point
// search. These are implementation thresholds, not physical measurements.
const (
	// minTangentLen rejects knots or curve stations with near-zero speed.
	minTangentLen = 1e-6
	// minSeedCross rejects an initial up vector nearly collinear with T(0).
	minSeedCross = 1e-4
	// subSpansPerSegment partitions each cubic Hermite segment into exact
	// de Casteljau sub-spans for conservative AABB pruning.
	subSpansPerSegment = 8
	// frameStepsPerSubSpan sets the double-reflection transport table density.
	frameStepsPerSubSpan = 8
	// nearestTol is the parameter convergence target for Curve.Nearest.
	nearestTol = 1e-13
	// nearestMaxIter bounds safeguarded Newton-bisection iterations.
	nearestMaxIter = 24
	// maxNewtonStep caps a single Newton update inside a sub-span bracket.
	maxNewtonStep = 0.25
	// straightLineTol is the picked transverse tolerance relative to curve
	// length for recognizing an exact straight centerline segment.
	straightLineTol = 1e-12
)

// Eight-point Gauss-Legendre nodes and weights on [0, 1] for deterministic
// arc-length integration.
var (
	gaussNodes = [8]float64{
		0.019855071751231884, 0.10166676129318663,
		0.2372337950418355, 0.4082826787521751,
		0.5917173212478249, 0.7627662049581645,
		0.8983332387068134, 0.9801449282487681,
	}
	gaussWeights = [8]float64{
		0.05061426814518813, 0.11119051722668723,
		0.15685332293894364, 0.181341891689181,
		0.181341891689181, 0.15685332293894364,
		0.11119051722668723, 0.05061426814518813,
	}
)

// Curve construction refusals.
var (
	ErrTooFewKnots    = errors.New("warp: curve needs at least two knots")
	ErrInvalidKnot    = errors.New("warp: knot has nonfinite vector")
	ErrDegenerateTurn = errors.New("warp: curve has degenerate tangent")
	ErrInvalidUp      = errors.New("warp: invalid initial up direction")
	ErrOutOfDomain    = errors.New("warp: curve query outside domain")
)

// Knot is one control station of a piecewise cubic Hermite centerline.
// Point is in local metres; Tangent is dp/du over the unit segment interval.
type Knot struct {
	Point   maths.Vec
	Tangent maths.Vec
}

// Frame is an orthonormal right-handed frame transported along a curve.
// Axes.Z is the unit forward tangent, Axes.X is the profile x-axis and
// Axes.Y is the profile y-axis (Axes.Z cross Axes.X).
type Frame struct {
	Origin maths.Vec
	Axes   maths.Orientation
}

// NearestPoint describes the closest point on a Curve to a query point.
type NearestPoint struct {
	Point     maths.Vec
	Tangent   maths.Vec
	Parameter float64
	ArcLength float64
	Distance  float64
}

// bezierSub holds one exact de Casteljau cubic sub-span and its convex-hull
// bounding box, which conservatively encloses every point on the sub-span.
type bezierSub struct {
	c0, c1, c2, c3 maths.Vec
	box            maths.Box
	u0, u1         float64
	s0, s1         float64
}

// hermiteSeg holds one cubic Hermite segment, its overall convex-hull box,
// and its subdivided sub-spans.
type hermiteSeg struct {
	p0, p1, m0, m1 maths.Vec
	box            maths.Box
	subs           [subSpansPerSegment]bezierSub
	s0, s1         float64
}

// frameSample is one precomputed double-reflection transport sample.
type frameSample struct {
	param  float64
	length float64
	origin maths.Vec
	axes   maths.Orientation
}

// Curve is a checked piecewise cubic Hermite centerline with deterministic
// arc-length parameterization and Wang double-reflection frames.
type Curve struct {
	segments     []hermiteSeg
	frames       []frameSample
	bounds       maths.Box
	totalLength  float64
	maxCurvature float64
	frameError   float64
}

// NewCurve constructs and validates a piecewise cubic Hermite curve.
// Normalized parameter t runs in [0, 1] across all segments; arc length s
// runs in [0, Length()]. The initial frame projects up orthogonal to T(0).
func NewCurve(knots []Knot, up maths.Vec) (*Curve, error) {
	if len(knots) < 2 {
		return nil, ErrTooFewKnots
	}
	if !up.Finite() || up.Len() <= minTangentLen {
		return nil, fmt.Errorf("%w: up must be finite and nonzero",
			ErrInvalidUp)
	}
	for i, knot := range knots {
		if !knot.Point.Finite() || !knot.Tangent.Finite() {
			return nil, fmt.Errorf("%w at knot %d", ErrInvalidKnot, i)
		}
		if knot.Tangent.Len() <= minTangentLen {
			return nil, fmt.Errorf("%w at knot %d", ErrDegenerateTurn, i)
		}
	}

	segCount := len(knots) - 1
	segs := make([]hermiteSeg, segCount)
	totalLen := 0.0
	maxKappa := 0.0
	var overall maths.Box

	for i := range segCount {
		a, b := knots[i], knots[i+1]
		seg := hermiteSeg{
			p0: a.Point, p1: b.Point, m0: a.Tangent, m1: b.Tangent,
			s0: totalLen,
		}
		b0, b1, b2, b3 := hermiteToBezier(a.Point, a.Tangent, b.Point,
			b.Tangent)
		seg.box = hullBox(b0, b1, b2, b3)
		if i == 0 {
			overall = seg.box
		} else {
			overall = joinBoxes(overall, seg.box)
		}

		subStart := totalLen
		for k := range subSpansPerSegment {
			u0 := float64(k) / float64(subSpansPerSegment)
			u1 := float64(k+1) / float64(subSpansPerSegment)
			sc0, sc1, sc2, sc3 := subBezier(b0, b1, b2, b3, u0, u1)
			subLen, subKappa, err := integrateSubSpan(seg, u0, u1)
			if err != nil {
				return nil, fmt.Errorf("%w on segment %d", err, i)
			}
			if subKappa > maxKappa {
				maxKappa = subKappa
			}
			seg.subs[k] = bezierSub{
				c0: sc0, c1: sc1, c2: sc2, c3: sc3,
				box: hullBox(sc0, sc1, sc2, sc3),
				u0:  u0, u1: u1,
				s0: subStart, s1: subStart + subLen,
			}
			subStart += subLen
		}
		seg.s1 = subStart
		totalLen = subStart
		segs[i] = seg
	}

	frames, frameErr, err := buildFrameTable(segs, totalLen, up)
	if err != nil {
		return nil, err
	}
	return &Curve{
		segments:     segs,
		frames:       frames,
		bounds:       overall,
		totalLength:  totalLen,
		maxCurvature: maxKappa,
		frameError:   frameErr,
	}, nil
}

// Length returns the total centerline arc length in local metres.
func (curve *Curve) Length() float64 { return curve.totalLength }

// Segments returns the number of cubic Hermite segments.
func (curve *Curve) Segments() int { return len(curve.segments) }

// Bounds returns a conservative axis-aligned box enclosing the curve.
func (curve *Curve) Bounds() maths.Box { return curve.bounds }

// MaxCurvature returns the sampled upper bound on centerline curvature in
// inverse metres across the checked curve stations.
func (curve *Curve) MaxCurvature() float64 { return curve.maxCurvature }

// FrameError returns the maximum per-step tangent turn in radians across the
// precomputed double-reflection frame table.
func (curve *Curve) FrameError() float64 { return curve.frameError }

// isStraight reports whether total centerline angular turn stays within
// straightLineTol radians, proving the curve is a monotonic straight segment.
func (curve *Curve) isStraight() bool {
	return curve.maxCurvature*curve.totalLength <= straightLineTol
}

// AtParameter evaluates the transported frame at normalized parameter t in
// [0, 1], where segment index is floor(t * Segments()).
func (curve *Curve) AtParameter(t float64) (Frame, error) {
	if !finiteNumber(t) || t < 0 || t > 1 {
		return Frame{}, fmt.Errorf("%w: parameter %g outside [0, 1]",
			ErrOutOfDomain, t)
	}
	return curve.frameAtParam(t), nil
}

// AtLength evaluates the transported frame at arc length s in [0, Length()].
func (curve *Curve) AtLength(s float64) (Frame, error) {
	if !finiteNumber(s) || s < 0 || s > curve.totalLength {
		return Frame{}, fmt.Errorf("%w: arc length %g outside [0, %g]",
			ErrOutOfDomain, s, curve.totalLength)
	}
	return curve.frameAtParam(curve.paramAtLength(s)), nil
}

// Nearest finds the globally closest point on the centerline to at using
// conservative Bezier convex-hull pruning and safeguarded root refinement.
func (curve *Curve) Nearest(at maths.Vec) NearestPoint {
	segIdx, localU, bestPt, bestSq := curve.nearestRaw(at)
	seg := curve.segments[segIdx]
	tan := seg.deriv(localU).Unit()
	param := (float64(segIdx) + localU) / float64(len(curve.segments))
	arcLen := seg.lengthAt(localU)
	return NearestPoint{
		Point:     bestPt,
		Tangent:   tan,
		Parameter: param,
		ArcLength: arcLen,
		Distance:  math.Sqrt(bestSq),
	}
}

// nearestRaw is the allocation-free hot path returning segment index, local
// parameter u in [0, 1], closest point and squared distance.
func (curve *Curve) nearestRaw(at maths.Vec) (int, float64, maths.Vec,
	float64) {
	return curve.nearestAmong(at, curve.whole())
}

// nearestAmong is nearestRaw over one stretch of the curve.
func (curve *Curve) nearestAmong(at maths.Vec, part stretch) (int, float64,
	maths.Vec, float64) {
	firstSeg, firstSub := curve.subSpan(part.first)
	bestSeg := part.first / subSpansPerSegment
	bestU := firstSub.u0
	bestPt := firstSeg.eval(bestU)
	bestSq := distSq(at, bestPt)

	// Seed upper bound from every sub-span endpoint so distant segments prune
	// immediately before refinement.
	for i := part.first; i < part.end; i++ {
		_, sub := curve.subSpan(i)
		if d2 := distSq(at, sub.c3); d2 < bestSq {
			bestSq = d2
			bestSeg = i / subSpansPerSegment
			bestU = sub.u1
			bestPt = sub.c3
		}
	}

	for i := range curve.segments {
		seg := &curve.segments[i]
		if boxDistSq(at, seg.box) > bestSq {
			continue
		}
		for k := range seg.subs {
			if n := i*subSpansPerSegment + k; n < part.first || n >= part.end {
				continue
			}
			sub := &seg.subs[k]
			if boxDistSq(at, sub.box) > bestSq {
				continue
			}
			u, pt, d2 := refineSubSpan(seg, sub.u0, sub.u1, at)
			if d2 < bestSq {
				bestSq = d2
				bestSeg = i
				bestU = u
				bestPt = pt
			}
		}
	}
	return bestSeg, bestU, bestPt, bestSq
}

// refineSubSpan searches [u0, u1] on seg for the minimum distance to at.
// Checking four sub-intervals catches multiple stationary points cleanly.
func refineSubSpan(seg *hermiteSeg, u0, u1 float64,
	at maths.Vec) (float64, maths.Vec, float64) {
	const samples = 4
	bestU := u0
	bestPt := seg.eval(u0)
	bestSq := distSq(at, bestPt)

	prevU := u0
	prevG := seg.eval(u0).Sub(at).Dot(seg.deriv(u0))

	for step := 1; step <= samples; step++ {
		curU := u0 + (u1-u0)*float64(step)/float64(samples)
		curPt := seg.eval(curU)
		if d2 := distSq(at, curPt); d2 < bestSq {
			bestSq = d2
			bestU = curU
			bestPt = curPt
		}
		curG := curPt.Sub(at).Dot(seg.deriv(curU))
		if (prevG <= 0 && curG >= 0) || (prevG >= 0 && curG <= 0) {
			u := solveStationary(seg, prevU, curU, prevG, at)
			pt := seg.eval(u)
			if d2 := distSq(at, pt); d2 < bestSq {
				bestSq = d2
				bestU = u
				bestPt = pt
			}
		}
		prevU = curU
		prevG = curG
	}
	return bestU, bestPt, bestSq
}

// solveStationary finds a root of g(u) = (c(u) - at) . c'(u) in [lo, hi]
// using safeguarded Newton-Raphson falling back to bisection.
func solveStationary(seg *hermiteSeg, lo, hi, gLo float64,
	at maths.Vec) float64 {
	u := 0.5 * (lo + hi)
	for range nearestMaxIter {
		if hi-lo <= nearestTol {
			break
		}
		pt := seg.eval(u)
		d1 := seg.deriv(u)
		diff := pt.Sub(at)
		g := diff.Dot(d1)
		if g == 0 {
			return u
		}
		if (gLo < 0 && g < 0) || (gLo > 0 && g > 0) {
			lo = u
			gLo = g
		} else {
			hi = u
		}
		d2 := seg.secondDeriv(u)
		dg := d1.Dot(d1) + diff.Dot(d2)
		next := 0.5 * (lo + hi)
		if dg != 0 {
			cand := u - g/dg
			span := hi - lo
			if cand > lo && cand < hi &&
				math.Abs(cand-u) <= maxNewtonStep*span+nearestTol {
				next = cand
			}
		}
		u = next
	}
	return u
}

// eval evaluates cubic Hermite position at u in [0, 1].
func (seg *hermiteSeg) eval(u float64) maths.Vec {
	u2 := u * u
	u3 := u2 * u
	h00 := 2*u3 - 3*u2 + 1
	h10 := u3 - 2*u2 + u
	h01 := -2*u3 + 3*u2
	h11 := u3 - u2
	return seg.p0.Scale(h00).Add(seg.m0.Scale(h10)).
		Add(seg.p1.Scale(h01)).Add(seg.m1.Scale(h11))
}

// deriv evaluates dp/du at u in [0, 1].
func (seg *hermiteSeg) deriv(u float64) maths.Vec {
	u2 := u * u
	dh00 := 6*u2 - 6*u
	dh10 := 3*u2 - 4*u + 1
	dh01 := -6*u2 + 6*u
	dh11 := 3*u2 - 2*u
	return seg.p0.Scale(dh00).Add(seg.m0.Scale(dh10)).
		Add(seg.p1.Scale(dh01)).Add(seg.m1.Scale(dh11))
}

// secondDeriv evaluates d2p/du2 at u in [0, 1].
func (seg *hermiteSeg) secondDeriv(u float64) maths.Vec {
	d2h00 := 12*u - 6
	d2h10 := 6*u - 4
	d2h01 := -12*u + 6
	d2h11 := 6*u - 2
	return seg.p0.Scale(d2h00).Add(seg.m0.Scale(d2h10)).
		Add(seg.p1.Scale(d2h01)).Add(seg.m1.Scale(d2h11))
}

// lengthAt returns the arc length from the start of the curve to local u.
func (seg *hermiteSeg) lengthAt(u float64) float64 {
	if u <= 0 {
		return seg.s0
	}
	if u >= 1 {
		return seg.s1
	}
	idx := min(int(u*float64(subSpansPerSegment)), subSpansPerSegment-1)
	sub := seg.subs[idx]
	span := u - sub.u0
	if span <= 0 {
		return sub.s0
	}
	total := 0.0
	for j, node := range gaussNodes {
		total += gaussWeights[j] * seg.deriv(sub.u0+span*node).Len()
	}
	return sub.s0 + total*span
}

// frameAtParam interpolates the exact position, exact tangent, and
// double-reflected normal/binormal frame at global parameter t in [0, 1].
func (curve *Curve) frameAtParam(t float64) Frame {
	count := len(curve.frames) - 1
	scaled := t * float64(count)
	idx := min(max(int(scaled), 0), count-1)
	base := curve.frames[idx]
	if t == base.param {
		return Frame{Origin: base.origin, Axes: base.axes}
	}
	if t == curve.frames[idx+1].param {
		next := curve.frames[idx+1]
		return Frame{Origin: next.origin, Axes: next.axes}
	}
	segCount := len(curve.segments)
	segFloat := t * float64(segCount)
	segIdx := min(max(int(segFloat), 0), segCount-1)
	localU := segFloat - float64(segIdx)
	seg := &curve.segments[segIdx]
	origin := seg.eval(localU)
	tangent := seg.deriv(localU).Unit()
	axes := doubleReflect(base.origin, base.axes, origin, tangent)
	return Frame{Origin: origin, Axes: axes}
}

// paramAtLength maps arc length s in [0, Length()] to normalized parameter
// t in [0, 1] via binary search over segments and safeguarded bisection.
func (curve *Curve) paramAtLength(s float64) float64 {
	if s <= 0 {
		return 0
	}
	if s >= curve.totalLength {
		return 1
	}
	segIdx := 0
	for i := range curve.segments {
		if s <= curve.segments[i].s1 || i == len(curve.segments)-1 {
			segIdx = i
			break
		}
	}
	seg := &curve.segments[segIdx]
	lo, hi := 0.0, 1.0
	for k := range seg.subs {
		if s <= seg.subs[k].s1 || k == subSpansPerSegment-1 {
			lo, hi = seg.subs[k].u0, seg.subs[k].u1
			break
		}
	}
	lo, hi = maths.Bisect(lo, hi, 48, func(mid float64) bool {
		return seg.lengthAt(mid) < s
	})
	localU := 0.5 * (lo + hi)
	return (float64(segIdx) + localU) / float64(len(curve.segments))
}

// buildFrameTable computes the deterministic Wang double-reflection frames
// across all curve segments and returns the max per-step tangent angle.
func buildFrameTable(segs []hermiteSeg, totalLen float64,
	up maths.Vec) ([]frameSample, float64, error) {
	startOrigin := segs[0].p0
	startTan := segs[0].deriv(0).Unit()
	upUnit := up.Unit()
	xAxis := upUnit.Cross(startTan)
	if xAxis.Len() <= minSeedCross {
		return nil, 0, fmt.Errorf("%w: up is nearly collinear with start tangent",
			ErrInvalidUp)
	}
	xAxis = xAxis.Unit()
	yAxis := startTan.Cross(xAxis).Unit()
	startAxes := maths.Orientation{X: xAxis, Y: yAxis, Z: startTan}

	stepsPerSeg := subSpansPerSegment * frameStepsPerSubSpan
	totalSteps := len(segs) * stepsPerSeg
	table := make([]frameSample, totalSteps+1)
	table[0] = frameSample{
		param: 0, length: 0, origin: startOrigin, axes: startAxes,
	}

	maxTurn := 0.0
	prevOrigin := startOrigin
	prevAxes := startAxes
	idx := 1
	for i := range segs {
		seg := &segs[i]
		for step := 1; step <= stepsPerSeg; step++ {
			u := float64(step) / float64(stepsPerSeg)
			origin := seg.eval(u)
			tan := seg.deriv(u).Unit()
			axes := doubleReflect(prevOrigin, prevAxes, origin, tan)
			dot := math.Min(math.Max(prevAxes.Z.Dot(tan), -1), 1)
			if turn := math.Acos(dot); turn > maxTurn {
				maxTurn = turn
			}
			param := (float64(i) + u) / float64(len(segs))
			arcLen := seg.lengthAt(u)
			if idx == totalSteps {
				arcLen = totalLen
				param = 1
			}
			table[idx] = frameSample{
				param: param, length: arcLen, origin: origin, axes: axes,
			}
			prevOrigin = origin
			prevAxes = axes
			idx++
		}
	}
	return table, maxTurn, nil
}

// doubleReflect transports axes from p0 to p1 with new unit tangent t1 via
// the Wang, Juttler, Zheng and Liu (2008) double-reflection step.
func doubleReflect(p0 maths.Vec, axes maths.Orientation,
	p1, t1 maths.Vec) maths.Orientation {
	const minReflectSq = 1e-30
	v1 := p1.Sub(p0)
	c1 := v1.Dot(v1)
	// The two reflections form one rotation. Near a stored sample the
	// chord can vanish while rounding leaves a usable-looking second
	// normal. A lone reflection would reverse a transverse axis.
	rNext := axes.X
	if c1 > minReflectSq {
		rL := axes.X.Sub(v1.Scale((2 * v1.Dot(axes.X)) / c1))
		tL := axes.Z.Sub(v1.Scale((2 * v1.Dot(axes.Z)) / c1))
		v2 := t1.Sub(tL)
		if c2 := v2.Dot(v2); c2 > minReflectSq {
			rNext = rL.Sub(v2.Scale((2 * v2.Dot(rL)) / c2))
		}
	}
	// Re-orthogonalize against exact t1 to prevent floating-point drift.
	xAxis := rNext.Sub(t1.Scale(rNext.Dot(t1))).Unit()
	yAxis := t1.Cross(xAxis).Unit()
	return maths.Orientation{X: xAxis, Y: yAxis, Z: t1}
}

// integrateSubSpan computes deterministic arc length and peak curvature over
// [u0, u1], refusing any station or interior speed minimum below minTangentLen.
func integrateSubSpan(seg hermiteSeg, u0, u1 float64) (float64, float64,
	error) {
	span := u1 - u0
	length := 0.0
	maxKappa := 0.0
	var stations [len(gaussNodes) + 2]float64
	stations[0] = u0
	for j, node := range gaussNodes {
		stations[j+1] = u0 + span*node
	}
	stations[len(stations)-1] = u1

	var prevU, prevSlope float64
	for idx, u := range stations {
		d1 := seg.deriv(u)
		speed := d1.Len()
		if !finiteNumber(speed) || speed <= minTangentLen {
			return 0, 0, ErrDegenerateTurn
		}
		if idx > 0 && idx <= len(gaussNodes) {
			length += gaussWeights[idx-1] * speed
		}
		d2 := seg.secondDeriv(u)
		if kappa := d1.Cross(d2).Len() / (speed * speed * speed); kappa >
			maxKappa {
			maxKappa = kappa
		}
		slope := d1.Dot(d2)
		if idx > 0 && prevSlope < 0 && slope > 0 {
			lo, hi := maths.Bisect(prevU, u, 40, func(mid float64) bool {
				return seg.deriv(mid).Dot(seg.secondDeriv(mid)) < 0
			})
			mid := 0.5 * (lo + hi)
			md1 := seg.deriv(mid)
			mspeed := md1.Len()
			if !finiteNumber(mspeed) || mspeed <= minTangentLen {
				return 0, 0, ErrDegenerateTurn
			}
			md2 := seg.secondDeriv(mid)
			if k := md1.Cross(md2).Len() / (mspeed * mspeed * mspeed); k >
				maxKappa {
				maxKappa = k
			}
		}
		prevU = u
		prevSlope = slope
	}
	return length * span, maxKappa, nil
}

// hermiteToBezier converts cubic Hermite endpoints and tangents to exact
// cubic Bezier control points on [0, 1].
func hermiteToBezier(p0, m0, p1, m1 maths.Vec) (maths.Vec, maths.Vec,
	maths.Vec, maths.Vec) {
	const third = 1.0 / 3.0
	return p0, p0.Add(m0.Scale(third)), p1.Sub(m1.Scale(third)), p1
}

// subBezier extracts the exact cubic Bezier control points for [u0, u1] via
// two de Casteljau splits.
func subBezier(b0, b1, b2, b3 maths.Vec, u0, u1 float64) (maths.Vec,
	maths.Vec, maths.Vec, maths.Vec) {
	_, _, _, _, r0, r1, r2, r3 := splitBezier(b0, b1, b2, b3, u0)
	rel := (u1 - u0) / (1 - u0)
	l0, l1, l2, l3, _, _, _, _ := splitBezier(r0, r1, r2, r3, rel)
	return l0, l1, l2, l3
}

// splitBezier splits a cubic Bezier at t into left and right control points.
func splitBezier(b0, b1, b2, b3 maths.Vec, t float64) (l0, l1, l2, l3, r0,
	r1, r2, r3 maths.Vec) {
	q0 := lerpVec(b0, b1, t)
	q1 := lerpVec(b1, b2, t)
	q2 := lerpVec(b2, b3, t)
	s0 := lerpVec(q0, q1, t)
	s1 := lerpVec(q1, q2, t)
	mid := lerpVec(s0, s1, t)
	return b0, q0, s0, mid, mid, s1, q2, b3
}

// lerpVec linearly interpolates from a to b at t.
func lerpVec(a, b maths.Vec, t float64) maths.Vec {
	return a.Scale(1 - t).Add(b.Scale(t))
}

// hullBox returns the axis-aligned box enclosing four control points.
func hullBox(a, b, c, d maths.Vec) maths.Box {
	minV := maths.V(
		min(a.X, b.X, c.X, d.X),
		min(a.Y, b.Y, c.Y, d.Y),
		min(a.Z, b.Z, c.Z, d.Z),
	)
	maxV := maths.V(
		max(a.X, b.X, c.X, d.X),
		max(a.Y, b.Y, c.Y, d.Y),
		max(a.Z, b.Z, c.Z, d.Z),
	)
	return maths.Box{Min: minV, Max: maxV}
}

// joinBoxes returns the smallest axis-aligned box enclosing a and b.
func joinBoxes(a, b maths.Box) maths.Box {
	return maths.Box{
		Min: maths.V(
			math.Min(a.Min.X, b.Min.X),
			math.Min(a.Min.Y, b.Min.Y),
			math.Min(a.Min.Z, b.Min.Z),
		),
		Max: maths.V(
			math.Max(a.Max.X, b.Max.X),
			math.Max(a.Max.Y, b.Max.Y),
			math.Max(a.Max.Z, b.Max.Z),
		),
	}
}

// distSq returns the squared Euclidean distance between a and b.
func distSq(a, b maths.Vec) float64 {
	d := a.Sub(b)
	return d.Dot(d)
}

// boxDistSq returns the squared Euclidean distance from point to box (zero
// when point lies inside or on box).
func boxDistSq(point maths.Vec, box maths.Box) float64 {
	dx := axisExcess(point.X, box.Min.X, box.Max.X)
	dy := axisExcess(point.Y, box.Min.Y, box.Max.Y)
	dz := axisExcess(point.Z, box.Min.Z, box.Max.Z)
	return dx*dx + dy*dy + dz*dz
}

// axisExcess returns the distance outside [lo, hi] along one coordinate.
func axisExcess(value, lo, hi float64) float64 {
	if value < lo {
		return lo - value
	}
	if value > hi {
		return value - hi
	}
	return 0
}
