package warp

import (
	"errors"
	"fmt"
	"math"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/scene/shape"
)

// Picked geometric validity thresholds for checked circular sweeps.
const (
	// maxCurvatureRatio caps maxCurvature * outerRadius strictly below one
	// so the inner bend never pinches into a focal-point fold.
	maxCurvatureRatio = 0.95
	// trimMarginFraction extends the localized mouth-trim cylinder beyond
	// outerRadius so the outer hemisphere is trimmed flat without a lip.
	trimMarginFraction = 0.25
	// overlapSamplesPerSub counts points checked on each sub-span pair when
	// verifying global non-self-overlap.
	overlapSamplesPerSub = 5
	// surfaceTieTol breaks ties between nearly equidistant faces
	// deterministically (outer > inner > start > end).
	surfaceTieTol = 1e-12
	// mouthPlaneTol allows floating-point rounding on an oblique or straight
	// curve's exact endpoint plane without tripping mouth interference.
	mouthPlaneTol = 1e-9
)

// Sweep construction refusals.
var (
	ErrNilCurve          = errors.New("warp: sweep requires a curve")
	ErrInvalidRadius     = errors.New("warp: invalid sweep radius")
	ErrInvalidEnds       = errors.New("warp: invalid sweep end style")
	ErrCurvaturePinch    = errors.New("warp: bend radius pinches sweep wall")
	ErrSelfOverlap       = errors.New("warp: sweep overlaps itself")
	ErrMouthInterference = errors.New("warp: curve re-enters end trim zone")
)

// EndStyle declares the explicit topology at the start and end of a Sweep.
type EndStyle int

const (
	// OpenEnds trims both mouths flat and exposes the inner bore through
	// open annular rims. Requires a positive InnerRadius.
	OpenEnds EndStyle = iota
	// ClosedEnds terminates a solid rod with flat caps or closes a hollow
	// shell with flat end caps of uniform thickness OuterRadius - InnerRadius.
	ClosedEnds
)

// SweepSpec declares a checked constant-section circular sweep along Curve.
// OuterRadius and InnerRadius are in local metres. When InnerRadius is zero
// the sweep is a solid rod and requires ClosedEnds.
type SweepSpec struct {
	Curve        *Curve
	OuterRadius  float64
	InnerRadius  float64
	Ends         EndStyle
	OuterFeature Feature
	InnerFeature Feature
	StartFeature Feature
	EndFeature   Feature
}

// trimCylinder is an exact local finite right circular cylinder along an
// endpoint frame's Z axis over [zMin, zMax] with radius r. Its signed
// distance is exact Euclidean distance (1-Lipschitz everywhere).
type trimCylinder struct {
	origin maths.Vec
	axes   maths.Orientation
	zMin   float64
	zMax   float64
	radius float64
}

// distance returns exact signed Euclidean distance to the finite cylinder.
func (cyl trimCylinder) distance(point maths.Vec) float64 {
	rel := point.Sub(cyl.origin)
	local := cyl.axes.In(rel)
	radial := math.Hypot(local.X, local.Y) - cyl.radius
	midZ := 0.5 * (cyl.zMin + cyl.zMax)
	halfZ := 0.5 * (cyl.zMax - cyl.zMin)
	axial := math.Abs(local.Z-midZ) - halfZ
	outside := math.Hypot(math.Max(radial, 0), math.Max(axial, 0))
	inside := math.Min(math.Max(radial, axial), 0)
	return outside + inside
}

// box returns a conservative axis-aligned bounding box of the trim cylinder.
func (cyl trimCylinder) box() maths.Box {
	a := cyl.origin.Add(cyl.axes.Z.Scale(cyl.zMin))
	b := cyl.origin.Add(cyl.axes.Z.Scale(cyl.zMax))
	return maths.SegmentBox(a, b, cyl.radius)
}

// Sweep is a checked circular solid or hollow duct built as a proven
// 1-Lipschitz hard boolean of the centerline offset and localized end trims.
type Sweep struct {
	curve        *Curve
	straight     bool
	outerRadius  float64
	innerRadius  float64
	ends         EndStyle
	bounds       maths.Box
	startFrame   Frame
	endFrame     Frame
	startTrim    trimCylinder
	endTrim      trimCylinder
	startCapTrim trimCylinder
	endCapTrim   trimCylinder
	outerFeature Feature
	innerFeature Feature
	startFeature Feature
	endFeature   Feature
}

// NewSweep validates geometry, curvature reach, global non-overlap and mouth
// clearance, returning a checked Sweep whose Distance is proven 1-Lipschitz.
func NewSweep(spec SweepSpec) (*Sweep, error) {
	if spec.Curve == nil {
		return nil, ErrNilCurve
	}
	if !finiteNumber(spec.OuterRadius) || !(spec.OuterRadius > 0) {
		return nil, fmt.Errorf("%w: outer radius must be finite and positive",
			ErrInvalidRadius)
	}
	if !finiteNumber(spec.InnerRadius) || spec.InnerRadius < 0 ||
		spec.InnerRadius >= spec.OuterRadius {
		return nil, fmt.Errorf("%w: inner radius must be in [0, outerRadius)",
			ErrInvalidRadius)
	}
	if spec.Ends != OpenEnds && spec.Ends != ClosedEnds {
		return nil, fmt.Errorf("%w: %d", ErrInvalidEnds, spec.Ends)
	}
	if spec.Ends == OpenEnds && spec.InnerRadius == 0 {
		return nil, fmt.Errorf("%w: open ends require positive inner radius",
			ErrInvalidEnds)
	}

	wall := spec.OuterRadius - spec.InnerRadius
	if spec.Ends == ClosedEnds && spec.InnerRadius > 0 &&
		spec.Curve.Length() <= 2*wall {
		return nil, fmt.Errorf("%w: curve length %g too short for closed wall %g",
			ErrInvalidEnds, spec.Curve.Length(), wall)
	}

	if ratio := spec.Curve.MaxCurvature() * spec.OuterRadius; ratio >=
		maxCurvatureRatio {
		return nil, fmt.Errorf("%w: kappa*R = %.4f reaches limit %.2f (increase bend radius above %.4gm or reduce outer radius)",
			ErrCurvaturePinch, ratio, maxCurvatureRatio, spec.OuterRadius/maxCurvatureRatio)
	}
	if err := checkSelfOverlap(spec.Curve, spec.OuterRadius,
		arcJunction{}); err != nil {
		return nil, err
	}

	startFrame := spec.Curve.frameAtParam(0)
	endFrame := spec.Curve.frameAtParam(1)
	pad := spec.OuterRadius * trimMarginFraction
	trimR := spec.OuterRadius + pad
	trimReach := spec.OuterRadius + pad

	startTrim := trimCylinder{
		origin: startFrame.Origin,
		axes:   startFrame.Axes,
		zMin:   -trimReach,
		zMax:   0,
		radius: trimR,
	}
	endTrim := trimCylinder{
		origin: endFrame.Origin,
		axes:   endFrame.Axes,
		zMin:   0,
		zMax:   trimReach,
		radius: trimR,
	}
	if err := checkMouthClearance(spec.Curve, spec.OuterRadius, startFrame,
		endFrame, startTrim, endTrim); err != nil {
		return nil, err
	}

	var startCapTrim, endCapTrim trimCylinder
	if spec.Ends == ClosedEnds && spec.InnerRadius > 0 {
		startCapTrim = trimCylinder{
			origin: startFrame.Origin,
			axes:   startFrame.Axes,
			zMin:   -trimReach,
			zMax:   wall,
			radius: trimR,
		}
		endCapTrim = trimCylinder{
			origin: endFrame.Origin,
			axes:   endFrame.Axes,
			zMin:   -wall,
			zMax:   trimReach,
			radius: trimR,
		}
	}

	outerFeat := spec.OuterFeature
	if outerFeat == "" {
		outerFeat = FeatureOuter
	}
	innerFeat := spec.InnerFeature
	if innerFeat == "" {
		innerFeat = FeatureInner
	}
	startFeat := spec.StartFeature
	if startFeat == "" {
		if spec.Ends == OpenEnds {
			startFeat = FeatureStartRim
		} else {
			startFeat = FeatureStartCap
		}
	}
	endFeat := spec.EndFeature
	if endFeat == "" {
		if spec.Ends == OpenEnds {
			endFeat = FeatureEndRim
		} else {
			endFeat = FeatureEndCap
		}
	}

	straight := spec.Curve.isStraight()
	bounds := sweepBounds(spec.Curve, startFrame, endFrame, spec.OuterRadius,
		straight)

	return &Sweep{
		curve:        spec.Curve,
		straight:     straight,
		outerRadius:  spec.OuterRadius,
		innerRadius:  spec.InnerRadius,
		ends:         spec.Ends,
		bounds:       bounds,
		startFrame:   startFrame,
		endFrame:     endFrame,
		startTrim:    startTrim,
		endTrim:      endTrim,
		startCapTrim: startCapTrim,
		endCapTrim:   endCapTrim,
		outerFeature: outerFeat,
		innerFeature: innerFeat,
		startFeature: startFeat,
		endFeature:   endFeat,
	}, nil
}

// Curve returns the sweep's underlying centerline curve.
func (sweep *Sweep) Curve() *Curve { return sweep.curve }

// OuterRadius returns the sweep's outer radius in local metres.
func (sweep *Sweep) OuterRadius() float64 { return sweep.outerRadius }

// InnerRadius returns the sweep's inner radius in local metres (0 if solid).
func (sweep *Sweep) InnerRadius() float64 { return sweep.innerRadius }

// WallThickness returns OuterRadius - InnerRadius in local metres.
func (sweep *Sweep) WallThickness() float64 {
	return sweep.outerRadius - sweep.innerRadius
}

// Ends returns the sweep's declared end topology.
func (sweep *Sweep) Ends() EndStyle { return sweep.ends }

// Bounds returns a conservative axis-aligned box enclosing the sweep.
func (sweep *Sweep) Bounds() maths.Box { return sweep.bounds }

// Distance returns a proven 1-Lipschitz conservative signed distance in
// local metres, negative inside the solid wall and positive outside or in
// the hollow bore.
func (sweep *Sweep) Distance(point maths.Vec) float64 {
	if !point.Finite() {
		return math.Inf(1)
	}
	var dCurve float64
	if sweep.straight {
		rel := point.Sub(sweep.startFrame.Origin)
		axis := sweep.startFrame.Axes.Z
		proj := math.Min(math.Max(rel.Dot(axis), 0), sweep.curve.totalLength)
		dCurve = rel.Sub(axis.Scale(proj)).Len()
	} else {
		_, _, _, bestSq := sweep.curve.nearestRaw(point)
		dCurve = math.Sqrt(bestSq)
	}
	return sweep.combineDistance(point, dCurve)
}

// combineDistance evaluates the exact hard-boolean combination from point
// and its nearest-centerline distance dCurve.
func (sweep *Sweep) combineDistance(point maths.Vec, dCurve float64) float64 {
	dOuter := dCurve - sweep.outerRadius
	dStart := -sweep.startTrim.distance(point)
	dEnd := -sweep.endTrim.distance(point)
	d := max(dOuter, dStart, dEnd)

	if sweep.innerRadius > 0 {
		dBore := dCurve - sweep.innerRadius
		if sweep.ends == ClosedEnds {
			dBore = max(dBore,
				-sweep.startCapTrim.distance(point),
				-sweep.endCapTrim.distance(point))
		}
		d = max(d, -dBore)
	}
	return d
}

// Normal returns the exact outward unit surface normal at point.
func (sweep *Sweep) Normal(point maths.Vec) maths.Vec {
	return sweep.Surface(point).Normal
}

// GeometricNormal returns the exact geometric outward unit normal at point.
func (sweep *Sweep) GeometricNormal(point maths.Vec) maths.Vec {
	return sweep.Surface(point).Normal
}

// Surface resolves outward geometric normal, parameter coordinates in
// [0, 1] x [0, 1] and owning feature off the scalar distance hot path.
// On outer and inner walls, U is normalized arc length s/L and V is wrapped
// azimuth in [0, 1) around the transported frame. On end rims and caps, U
// is normalized radius r/OuterRadius and V is azimuth in the end frame.
func (sweep *Sweep) Surface(point maths.Vec) SurfaceSample {
	if !point.Finite() {
		return SurfaceSample{}
	}
	segIdx, localU, nearPt, bestSq := sweep.curve.nearestRaw(point)
	dCurve := math.Sqrt(bestSq)
	dOuter := dCurve - sweep.outerRadius
	dStart := -sweep.startTrim.distance(point)
	dEnd := -sweep.endTrim.distance(point)

	bestVal := dOuter
	active := 0 // 0: outer, 1: inner, 2: start, 3: end

	var dInner float64
	if sweep.innerRadius > 0 {
		dBore := dCurve - sweep.innerRadius
		if sweep.ends == ClosedEnds {
			dBore = max(dBore,
				-sweep.startCapTrim.distance(point),
				-sweep.endCapTrim.distance(point))
		}
		dInner = -dBore
		if dInner > bestVal+surfaceTieTol {
			bestVal = dInner
			active = 1
		}
	}
	if dStart > bestVal+surfaceTieTol {
		bestVal = dStart
		active = 2
	}
	if dEnd > bestVal+surfaceTieTol {
		active = 3
	}

	switch active {
	case 0:
		return sweep.wallSample(point, segIdx, localU, nearPt, false,
			sweep.outerFeature)
	case 1:
		return sweep.innerSample(point, segIdx, localU, nearPt)
	case 2:
		return sweep.endSample(point, sweep.startFrame,
			sweep.startFrame.Axes.Z.Neg(), sweep.startFeature)
	default:
		return sweep.endSample(point, sweep.endFrame,
			sweep.endFrame.Axes.Z, sweep.endFeature)
	}
}

// wallSample computes outward normal and (s/L, azimuth) coordinates on a
// curved wall. invert flips the normal inward for the bore wall.
func (sweep *Sweep) wallSample(point maths.Vec, segIdx int, localU float64,
	nearPt maths.Vec, invert bool, feature Feature) SurfaceSample {
	param := (float64(segIdx) + localU) / float64(len(sweep.curve.segments))
	arcLen := sweep.curve.segments[segIdx].lengthAt(localU)
	frame := sweep.curve.frameAtParam(param)
	offset := point.Sub(nearPt)
	normal := offset.Unit()
	if normal == (maths.Vec{}) {
		normal = frame.Axes.X
	}
	if invert {
		normal = normal.Neg()
	}
	local := frame.Axes.In(offset)
	v := wrapUnit(math.Atan2(local.Y, local.X))
	u := arcLen / sweep.curve.Length()
	return SurfaceSample{
		Normal:  normal,
		U:       math.Min(math.Max(u, 0), 1),
		V:       v,
		HasUV:   true,
		Feature: feature,
	}
}

// innerSample resolves the active face of the inner void (bore wall or, for
// ClosedEnds, an interior cap face), reversing the bore normal outward into
// the void.
func (sweep *Sweep) innerSample(point maths.Vec, segIdx int, localU float64,
	nearPt maths.Vec) SurfaceSample {
	if sweep.ends == ClosedEnds {
		dCyl := point.Sub(nearPt).Len() - sweep.innerRadius
		dCap0 := -sweep.startCapTrim.distance(point)
		dCap1 := -sweep.endCapTrim.distance(point)
		if dCap0 > dCyl+surfaceTieTol && dCap0 >= dCap1-surfaceTieTol {
			return sweep.capInteriorSample(point, sweep.startFrame,
				sweep.startFrame.Axes.Z)
		}
		if dCap1 > dCyl+surfaceTieTol {
			return sweep.capInteriorSample(point, sweep.endFrame,
				sweep.endFrame.Axes.Z.Neg())
		}
	}
	return sweep.wallSample(point, segIdx, localU, nearPt, true,
		sweep.innerFeature)
}

// capInteriorSample builds metadata on the interior side of a closed end cap.
func (sweep *Sweep) capInteriorSample(point maths.Vec, frame Frame,
	normal maths.Vec) SurfaceSample {
	local := frame.Axes.In(point.Sub(frame.Origin))
	r := math.Hypot(local.X, local.Y)
	return SurfaceSample{
		Normal:  normal,
		U:       math.Min(r/sweep.outerRadius, 1),
		V:       wrapUnit(math.Atan2(local.Y, local.X)),
		HasUV:   true,
		Feature: sweep.innerFeature,
	}
}

// endSample resolves metadata on an exterior start or end rim/cap face.
func (sweep *Sweep) endSample(point maths.Vec, frame Frame,
	normal maths.Vec, feature Feature) SurfaceSample {
	local := frame.Axes.In(point.Sub(frame.Origin))
	r := math.Hypot(local.X, local.Y)
	return SurfaceSample{
		Normal:  normal,
		U:       math.Min(r/sweep.outerRadius, 1),
		V:       wrapUnit(math.Atan2(local.Y, local.X)),
		HasUV:   true,
		Feature: feature,
	}
}

// arcJunction names the one place where a curve may meet itself, such as the
// cutwater of a volute. A span ending within startArc of the curve start may
// come close to a span beginning at or beyond endFrom. The zero value allows
// nothing, because no span ends at arc length zero or earlier.
type arcJunction struct {
	startArc float64
	endFrom  float64
}

// allows reports whether the span pair (early, late) is the junction.
func (junction arcJunction) allows(early, late *bezierSub) bool {
	return early.s1 <= junction.startArc && late.s0 >= junction.endFrom
}

// checkSelfOverlap rejects curves whose non-adjacent spans pass within
// 2 * outerRadius of each other, except span pairs that junction allows.
func checkSelfOverlap(curve *Curve, outerRadius float64,
	junction arcJunction) error {
	minSep := 2 * outerRadius
	minSepSq := minSep * minSep
	// Adjacent arc length within which curvature reach already prevents fold.
	localArc := math.Pi * outerRadius

	type flatSub struct {
		seg *hermiteSeg
		sub *bezierSub
	}
	all := make([]flatSub, 0, len(curve.segments)*subSpansPerSegment)
	for i := range curve.segments {
		seg := &curve.segments[i]
		for k := range seg.subs {
			all = append(all, flatSub{seg: seg, sub: &seg.subs[k]})
		}
	}

	for i := 0; i < len(all); i++ {
		for j := i + 1; j < len(all); j++ {
			arcGap := all[j].sub.s0 - all[i].sub.s1
			if arcGap < localArc || junction.allows(all[i].sub, all[j].sub) {
				continue
			}
			if boxGapSq(all[i].sub.box, all[j].sub.box) >= minSepSq {
				continue
			}
			if subSpansCloserThan(all[i].seg, all[i].sub, all[j].seg,
				all[j].sub, minSepSq) {
				return fmt.Errorf("%w: non-adjacent curve spans within %g m",
					ErrSelfOverlap, minSep)
			}
		}
	}
	return nil
}

// subSpansCloserThan checks sampled pairs across two sub-spans against a
// squared minimum separation threshold.
func subSpansCloserThan(segA *hermiteSeg, subA *bezierSub,
	segB *hermiteSeg, subB *bezierSub, minSepSq float64) bool {
	for a := range overlapSamplesPerSub {
		ua := subA.u0 + (subA.u1-subA.u0)*float64(a)/
			float64(overlapSamplesPerSub-1)
		pa := segA.eval(ua)
		for b := range overlapSamplesPerSub {
			ub := subB.u0 + (subB.u1-subB.u0)*float64(b)/
				float64(overlapSamplesPerSub-1)
			pb := segB.eval(ub)
			if distSq(pa, pb) < minSepSq {
				return true
			}
		}
	}
	return false
}

// sweepBounds computes the tight exact AABB of a straight flat-trimmed sweep
// (e_k = R * sqrt(1 - u_k^2) with zero axial overhang) or the conservative
// convex-hull-plus-R box of a curved sweep.
func sweepBounds(curve *Curve, startFrame, endFrame Frame, outerRadius float64,
	straight bool) maths.Box {
	if straight {
		return cylinderBounds(startFrame.Origin, endFrame.Origin,
			startFrame.Axes.Z, outerRadius)
	}
	rawBox := curve.Bounds()
	margin := maths.V(outerRadius, outerRadius, outerRadius)
	return maths.Box{
		Min: rawBox.Min.Sub(margin),
		Max: rawBox.Max.Add(margin),
	}
}

// cylinderBounds returns the exact tight axis-aligned box of a right circular
// cylinder with flat end disks at a and b orthogonal to unit axis.
func cylinderBounds(a, b, axis maths.Vec, radius float64) maths.Box {
	ext := maths.V(
		radius*math.Sqrt(math.Max(0, 1-axis.X*axis.X)),
		radius*math.Sqrt(math.Max(0, 1-axis.Y*axis.Y)),
		radius*math.Sqrt(math.Max(0, 1-axis.Z*axis.Z)),
	)
	minPt := maths.V(math.Min(a.X, b.X), math.Min(a.Y, b.Y), math.Min(a.Z, b.Z))
	maxPt := maths.V(math.Max(a.X, b.X), math.Max(a.Y, b.Y), math.Max(a.Z, b.Z))
	return maths.Box{
		Min: minPt.Sub(ext),
		Max: maxPt.Add(ext),
	}
}

// checkMouthClearance verifies that neither localized mouth-trim cylinder
// intrudes on an interior part of the curve that turned back toward a mouth.
// While a curve with kappa*R < 1 departs a mouth monotonically (T(s).T(0) > 0
// and localZ >= 0), its swept ball intersects the mouth plane strictly inside
// the mouth disk (2*R*x <= 2*R_bend*x = x^2 + z^2 for 0 <= theta <= pi/2), so
// only turn-backs can produce genuine mouth interference.
func checkMouthClearance(curve *Curve, outerRadius float64,
	startFrame, endFrame Frame, startTrim, endTrim trimCylinder) error {
	startBox := startTrim.box()
	endBox := endTrim.box()
	rSq := outerRadius * outerRadius

	turnedStart := false
	for i := range curve.segments {
		seg := &curve.segments[i]
		for k := range seg.subs {
			sub := &seg.subs[k]
			if !turnedStart && subTurnsTowardStart(seg, sub, startFrame) {
				turnedStart = true
			}
			if turnedStart && boxGapSq(sub.box, startBox) < rSq &&
				subHitsTrim(seg, sub, startTrim, outerRadius) {
				return fmt.Errorf("%w at start mouth (s=%.4gm): curve turns back into start trim zone; shorten bend or split sweep",
					ErrMouthInterference, sub.s0)
			}
		}
	}

	turnedEnd := false
	for i := len(curve.segments) - 1; i >= 0; i-- {
		seg := &curve.segments[i]
		for k := len(seg.subs) - 1; k >= 0; k-- {
			sub := &seg.subs[k]
			if !turnedEnd && subTurnsTowardEnd(seg, sub, endFrame) {
				turnedEnd = true
			}
			if turnedEnd && boxGapSq(sub.box, endBox) < rSq &&
				subHitsTrim(seg, sub, endTrim, outerRadius) {
				return fmt.Errorf("%w at end mouth (s=%.4gm): curve turns back into end trim zone; shorten bend or split sweep",
					ErrMouthInterference, sub.s1)
			}
		}
	}
	return nil
}

// subTurnsTowardStart reports whether any sample on sub reverses against the
// start tangent or crosses behind the start mouth plane.
func subTurnsTowardStart(seg *hermiteSeg, sub *bezierSub, start Frame) bool {
	for s := range overlapSamplesPerSub {
		u := sub.u0 + (sub.u1-sub.u0)*float64(s)/
			float64(overlapSamplesPerSub-1)
		if seg.deriv(u).Dot(start.Axes.Z) <= 0 ||
			seg.eval(u).Sub(start.Origin).Dot(start.Axes.Z) < -mouthPlaneTol {
			return true
		}
	}
	return false
}

// subTurnsTowardEnd reports whether any sample on sub reverses against the end
// tangent or crosses past the end mouth plane.
func subTurnsTowardEnd(seg *hermiteSeg, sub *bezierSub, end Frame) bool {
	for s := range overlapSamplesPerSub {
		u := sub.u0 + (sub.u1-sub.u0)*float64(s)/
			float64(overlapSamplesPerSub-1)
		if seg.deriv(u).Dot(end.Axes.Z) <= 0 ||
			seg.eval(u).Sub(end.Origin).Dot(end.Axes.Z) > mouthPlaneTol {
			return true
		}
	}
	return false
}

// subHitsTrim tests whether any sample on sub comes within outerRadius of
// the localized end-trim cylinder.
func subHitsTrim(seg *hermiteSeg, sub *bezierSub, trim trimCylinder,
	outerRadius float64) bool {
	for s := range overlapSamplesPerSub {
		u := sub.u0 + (sub.u1-sub.u0)*float64(s)/
			float64(overlapSamplesPerSub-1)
		if trim.distance(seg.eval(u)) < outerRadius {
			return true
		}
	}
	return false
}

// boxGapSq returns the squared minimum Euclidean distance between two boxes.
func boxGapSq(a, b maths.Box) float64 {
	dx := intervalGap(a.Min.X, a.Max.X, b.Min.X, b.Max.X)
	dy := intervalGap(a.Min.Y, a.Max.Y, b.Min.Y, b.Max.Y)
	dz := intervalGap(a.Min.Z, a.Max.Z, b.Min.Z, b.Max.Z)
	return dx*dx + dy*dy + dz*dz
}

// intervalGap returns the distance between two 1D intervals (0 if touching).
func intervalGap(aMin, aMax, bMin, bMax float64) float64 {
	if aMax < bMin {
		return bMin - aMax
	}
	if bMax < aMin {
		return aMin - bMax
	}
	return 0
}

var (
	_ shape.Shape             = (*Sweep)(nil)
	_ shape.GeometricNormaler = (*Sweep)(nil)
	_ Solid                   = (*Sweep)(nil)
)
