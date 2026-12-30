package warp

import (
	"errors"
	"fmt"
	"math"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/scene/shape"
)

// Picked geometric limits for variable-profile sweeps and raked trims.
const (
	// maxRakeCos is cos(60 deg) = 0.5: raked mouth normals must stay within
	// 60 degrees of the endpoint tangent so the trim slab stays well-conditioned.
	maxRakeCos = 0.5
)

// ProfileSweep construction refusals.
var (
	ErrInvalidProfile = errors.New("warp: invalid sweep profile dimensions")
	ErrInvalidRake    = errors.New("warp: raked trim normal exceeds 60 degrees from endpoint tangent")
)

// RoundedRect describes a symmetric rounded-rectangle cross-section in the
// transported curve frame (X = half-width, Y = half-height). When CornerRadius
// equals HalfWidth == HalfHeight it reduces to an exact circle.
type RoundedRect struct {
	HalfWidth    float64
	HalfHeight   float64
	CornerRadius float64
}

// maxRadius returns the circumradius of the rounded rectangle in metres.
func (rect RoundedRect) maxRadius() float64 {
	cx := rect.HalfWidth - rect.CornerRadius
	cy := rect.HalfHeight - rect.CornerRadius
	return math.Hypot(cx, cy) + rect.CornerRadius
}

// valid checks that dimensions are finite, positive, and have a feasible corner.
func (rect RoundedRect) valid() bool {
	if !finiteNumber(rect.HalfWidth) || !finiteNumber(rect.HalfHeight) ||
		!finiteNumber(rect.CornerRadius) {
		return false
	}
	return rect.HalfWidth > 0 && rect.HalfHeight > 0 &&
		rect.CornerRadius >= 0 &&
		rect.CornerRadius <= math.Min(rect.HalfWidth, rect.HalfHeight)
}

// distance returns the exact 2D Euclidean signed distance to the rounded rect
// centered at the origin (Quilez 2D rounded box SDF, 1-Lipschitz everywhere).
func (rect RoundedRect) distance(x, y float64) float64 {
	bx := rect.HalfWidth - rect.CornerRadius
	by := rect.HalfHeight - rect.CornerRadius
	qx := math.Abs(x) - bx
	qy := math.Abs(y) - by
	outside := math.Hypot(math.Max(qx, 0), math.Max(qy, 0))
	inside := math.Min(math.Max(qx, qy), 0)
	return outside + inside - rect.CornerRadius
}

// normal returns the exact 2D outward unit normal of the rounded rectangle.
func (rect RoundedRect) normal(x, y float64) (nx, ny float64) {
	bx := rect.HalfWidth - rect.CornerRadius
	by := rect.HalfHeight - rect.CornerRadius
	sx, sy := 1.0, 1.0
	if x < 0 {
		sx = -1
	}
	if y < 0 {
		sy = -1
	}
	qx := math.Abs(x) - bx
	qy := math.Abs(y) - by
	if qx > 0 || qy > 0 {
		ox, oy := math.Max(qx, 0), math.Max(qy, 0)
		l := math.Hypot(ox, oy)
		return sx * ox / l, sy * oy / l
	}
	if qx >= qy {
		return sx, 0
	}
	return 0, sy
}

// ProfileSweepSpec declares a checked variable-section sweep along Curve with
// linear profile interpolation from StartProfile to EndProfile, optional
// declarative Twist (radians along normalized arc length), optional raked end
// trim normals, and a proven Lipschitz-scaled conservative distance bound.
// If EndProfile is zero-valued it defaults to StartProfile.
type ProfileSweepSpec struct {
	Curve        *Curve
	StartProfile RoundedRect
	EndProfile   RoundedRect
	Twist        float64
	StartRake    maths.Vec // optional unit outward trim normal at start (default -T(0))
	EndRake      maths.Vec // optional unit outward trim normal at end (default +T(L))
	OuterFeature Feature
	StartFeature Feature
	EndFeature   Feature

	// junction is the one place the curve may meet itself. Only NewVolute
	// sets it; the zero value allows no overlap.
	junction arcJunction
}

// ProfileSweep is a checked variable-section solid with tapered rounded-rect
// (or circular) profiles, optional twist, and optional raked end trims.
//
// An end is cut flat by its mouth disc: the plane there never reaches a part of the line that
// turns back behind it. Most sections on a bent line are measured across the nearest place on
// it, and far from the wall that distance can jump between two strands.
//
// A round section that tapers on a bent line is made of balls that touch its wall from inside.
// It is as thick as asked all along, and its distance is 1-Lipschitz. On a tight bend the
// circle at its thin cut sits over a little, towards the inside: by 0.04 mm where 50 mm goes to
// 10 over 100, round a bend of 170.
type ProfileSweep struct {
	curve        *Curve
	straight     bool
	startProf    RoundedRect
	endProf      RoundedRect
	twist        float64
	lipschitz    float64
	maxRadius    float64
	startFrame   Frame
	endFrame     Frame
	startNormal  maths.Vec // outward unit trim normal at start
	endNormal    maths.Vec // outward unit trim normal at end
	bounds       maths.Box
	outerFeature Feature
	startFeature Feature
	endFeature   Feature

	balls      *coneBalls // set when the section is round and tapers on a bent line
	rakeSlack  float64    // how much further than its radius a raked mouth reaches
	startLocal bool       // the start cut reaches only the first stretch
	endLocal   bool       // the end cut reaches only the last stretch
	stretches  []stretch
}

// NewProfileSweep validates the curve, profiles, curvature reach, twist, and
// raked end normals, returning a checked ProfileSweep. A line may turn back behind its own
// ends. Distance is 1-Lipschitz on a straight line and for a tapered round section.
func NewProfileSweep(spec ProfileSweepSpec) (*ProfileSweep, error) {
	if spec.Curve == nil {
		return nil, ErrNilCurve
	}
	if !finiteNumber(spec.Twist) {
		return nil, fmt.Errorf("%w: twist must be finite", ErrInvalidProfile)
	}
	startProf := spec.StartProfile
	endProf := spec.EndProfile
	if endProf == (RoundedRect{}) {
		endProf = startProf
	}
	if !startProf.valid() || !endProf.valid() {
		return nil, fmt.Errorf("%w: profiles must have positive half-width/height and corner in [0, min(w,h)]",
			ErrInvalidProfile)
	}

	maxR := math.Max(startProf.maxRadius(), endProf.maxRadius())
	if ratio := spec.Curve.MaxCurvature() * maxR; ratio >= maxCurvatureRatio {
		return nil, fmt.Errorf("%w: kappa*Rmax = %.4f reaches limit %.2f (increase bend radius above %.4gm)",
			ErrCurvaturePinch, ratio, maxCurvatureRatio, maxR/maxCurvatureRatio)
	}
	if err := checkSelfOverlap(spec.Curve, maxR, spec.junction); err != nil {
		return nil, err
	}

	startFrame := spec.Curve.frameAtParam(0)
	endFrame := spec.Curve.frameAtParam(1)
	startNorm, err := resolveRakeNormal(spec.StartRake, startFrame.Axes.Z.Neg(),
		"start")
	if err != nil {
		return nil, err
	}
	endNorm, err := resolveRakeNormal(spec.EndRake, endFrame.Axes.Z, "end")
	if err != nil {
		return nil, err
	}

	// Exact conservative Lipschitz constant for tapered + twisted + curved
	// profile evaluation:
	//   |grad f| <= sqrt(1 + ((hypot(|dw/ds|, |dh/ds|) + |omega|*Rmax) / (1 - kappa*Rmax))^2)
	length := spec.Curve.Length()
	dw := math.Abs(endProf.HalfWidth-startProf.HalfWidth) / length
	dh := math.Abs(endProf.HalfHeight-startProf.HalfHeight) / length
	dCorner := math.Abs(endProf.CornerRadius-startProf.CornerRadius) / length
	taperSlope := math.Hypot(dw, dh) + dCorner
	twistSlope := math.Abs(spec.Twist) / length * maxR
	invMetric := 1 / (1 - spec.Curve.MaxCurvature()*maxR)
	lipschitz := math.Hypot(1, (taperSlope+twistSlope)*invMetric)

	straight := spec.Curve.isStraight()
	var bounds maths.Box
	if straight && spec.StartRake == (maths.Vec{}) && spec.EndRake == (maths.Vec{}) {
		bounds = joinBoxes(
			diskBounds(startFrame.Origin, startFrame.Axes.Z, startProf.maxRadius()),
			diskBounds(endFrame.Origin, endFrame.Axes.Z, endProf.maxRadius()),
		)
	} else {
		// Include raked plane axial extension <= maxR * tan(60 deg) < 2*maxR.
		rakePad := maxR
		if spec.StartRake != (maths.Vec{}) || spec.EndRake != (maths.Vec{}) {
			rakePad = maxR * 2
		}
		bounds = padBox(spec.Curve.Bounds(), rakePad)
	}

	sweep := &ProfileSweep{
		curve:        spec.Curve,
		straight:     straight,
		startProf:    startProf,
		endProf:      endProf,
		twist:        spec.Twist,
		lipschitz:    lipschitz,
		maxRadius:    maxR,
		startFrame:   startFrame,
		endFrame:     endFrame,
		startNormal:  startNorm,
		endNormal:    endNorm,
		bounds:       bounds,
		outerFeature: defaultFeature(spec.OuterFeature, FeatureOuter),
		startFeature: defaultFeature(spec.StartFeature, FeatureStartCap),
		endFeature:   defaultFeature(spec.EndFeature, FeatureEndCap),
	}
	unraked := spec.StartRake == (maths.Vec{}) && spec.EndRake == (maths.Vec{})
	if !straight && unraked && startProf.isRound() && endProf.isRound() && startProf != endProf {
		sweep.balls = ballsInCone(startProf.HalfWidth, endProf.HalfWidth, length)
		sweep.lipschitz = 1
	}
	sweep.cutIntoStretches()
	return sweep, nil
}

// isRound reports whether the section is a circle.
func (rect RoundedRect) isRound() bool {
	return rect.HalfWidth == rect.CornerRadius && rect.HalfHeight == rect.CornerRadius
}

// cutIntoStretches finds which of the two flat cuts would reach a far part of the line, and
// parts the line so that such a cut reaches only the stretch beside its own end.
func (sweep *ProfileSweep) cutIntoStretches() {
	curve := sweep.curve
	sweep.rakeSlack = 1 / min(sweep.startNormal.Dot(sweep.startFrame.Axes.Z.Neg()),
		sweep.endNormal.Dot(sweep.endFrame.Axes.Z))
	whole := curve.whole()
	sweep.stretches = []stretch{whole}
	if sweep.straight {
		return
	}
	length := curve.Length()
	reach := sweep.maxRadius * sweep.rakeSlack * (1 + trimMarginFraction)
	radius := func(s float64) float64 { return sweep.profileAt(s / length).maxRadius() }
	sweep.startLocal = curve.planeReaches(sweep.startFrame.Origin, sweep.startNormal,
		true, reach, radius)
	sweep.endLocal = curve.planeReaches(sweep.endFrame.Origin, sweep.endNormal,
		false, reach, radius)
	if !sweep.startLocal && !sweep.endLocal {
		return
	}
	var parts []stretch
	middle := whole
	if sweep.startLocal {
		middle.first = curve.subSpanAt(min(reach, length/2)) + 1
		parts = append(parts, stretch{first: 0, end: middle.first})
	}
	var last []stretch
	if sweep.endLocal {
		middle.end = curve.subSpanAt(max(length-reach, length/2))
		last = []stretch{{first: middle.end, end: whole.end}}
	}
	if middle.first < middle.end {
		parts = append(parts, middle)
	}
	sweep.stretches = append(parts, last...)
}

// resolveRakeNormal validates an optional outward trim normal against the
// default outward endpoint tangent (must lie within 60 degrees).
func resolveRakeNormal(custom, defaultOut maths.Vec, endName string) (maths.Vec, error) {
	if custom == (maths.Vec{}) {
		return defaultOut, nil
	}
	if !custom.Finite() || custom.Len() <= minTangentLen {
		return maths.Vec{}, fmt.Errorf("%w: %s rake normal must be finite and nonzero",
			ErrInvalidRake, endName)
	}
	unit := custom.Unit()
	if unit.Dot(defaultOut) < maxRakeCos {
		return maths.Vec{}, fmt.Errorf("%w at %s mouth (dot=%.3f < %.2f)",
			ErrInvalidRake, endName, unit.Dot(defaultOut), maxRakeCos)
	}
	return unit, nil
}

// Lipschitz returns the proven gradient upper bound used to normalize Distance.
func (sweep *ProfileSweep) Lipschitz() float64 { return sweep.lipschitz }

// Bounds returns a conservative bounding box enclosing the profile sweep.
func (sweep *ProfileSweep) Bounds() maths.Box { return sweep.bounds }

// profileAt linearly interpolates the rounded-rectangle section at u in [0, 1].
func (sweep *ProfileSweep) profileAt(u float64) RoundedRect {
	return RoundedRect{
		HalfWidth:    sweep.startProf.HalfWidth + (sweep.endProf.HalfWidth-sweep.startProf.HalfWidth)*u,
		HalfHeight:   sweep.startProf.HalfHeight + (sweep.endProf.HalfHeight-sweep.startProf.HalfHeight)*u,
		CornerRadius: sweep.startProf.CornerRadius + (sweep.endProf.CornerRadius-sweep.startProf.CornerRadius)*u,
	}
}

// station is what a sweep says of a point against one stretch of its line.
type station struct {
	rx, ry, u float64
	axes      maths.Orientation
	prof      RoundedRect
	dProf     float64   // signed distance to the wall, divided by the Lipschitz bound
	radial    maths.Vec // for a ball sweep, the unit direction from the ball's centre
}

// station finds the place on part of the line that is nearest to point, and measures the
// section there. alone says that part is the whole line, so nothing has to close its ends.
func (sweep *ProfileSweep) station(point maths.Vec, part stretch, alone bool) station {
	if sweep.balls != nil {
		return sweep.ballStation(point, part)
	}
	var frame Frame
	var u float64
	switch {
	case sweep.straight:
		rel := point.Sub(sweep.startFrame.Origin)
		axis := sweep.startFrame.Axes.Z
		s := math.Min(math.Max(rel.Dot(axis), 0), sweep.curve.totalLength)
		u = s / sweep.curve.totalLength
		frame = Frame{
			Origin: sweep.startFrame.Origin.Add(axis.Scale(s)),
			Axes:   sweep.startFrame.Axes,
		}
	default:
		segIdx, localU, _, _ := sweep.curve.nearestAmong(point, part)
		param := (float64(segIdx) + localU) / float64(len(sweep.curve.segments))
		arcLen := sweep.curve.segments[segIdx].lengthAt(localU)
		u = clampUnit(arcLen / sweep.curve.totalLength)
		frame = sweep.curve.frameAtParam(param)
	}
	st := sweep.across(point, frame, u)
	st.dProf = st.prof.distance(st.rx, st.ry) / sweep.lipschitz
	if !alone {
		// The section is measured across the line, so where a stretch stops it would run
		// on for ever. A ball round the section closes it.
		round := st.prof.maxRadius() * sweep.rakeSlack
		st.dProf = math.Max(st.dProf, (point.Sub(frame.Origin).Len()-round)/sweep.lipschitz)
	}
	return st
}

// ballStation is station for a rod made of balls. Its u is where the nearest ball touches the
// wall, so it runs from nought at the first cut to one at the last.
func (sweep *ProfileSweep) ballStation(point maths.Vec, part stretch) station {
	curve, balls := sweep.curve, sweep.balls
	segIdx, localU, distance := curve.nearestBall(point, part, balls.first, balls.growth)
	frame := curve.frameAtParam((float64(segIdx) + localU) / float64(len(curve.segments)))
	s := curve.segments[segIdx].lengthAt(localU)

	// The thick end is the start or the end of the line. onward is which way along the line
	// goes out of it, and it only counts for the part of the line that has it.
	thick, thickAt, onward, has := sweep.startFrame, 0.0, -1.0, part.first == 0
	if balls.taper > 0 {
		thick, thickAt, onward = sweep.endFrame, curve.totalLength, 1
		has = part.end == curve.subSpanCount()
	}
	if has {
		out := thick.Axes.Z.Scale(onward)
		if past, away := balls.pastThickEnd(point, thick.Origin, out); away < distance {
			distance, s = away, thickAt+onward*past
			frame = Frame{Origin: thick.Origin.Add(out.Scale(past)), Axes: thick.Axes}
		}
	}
	st := sweep.across(point, frame, clampUnit(balls.touches(s)/curve.totalLength))
	st.dProf, st.radial = distance, point.Sub(frame.Origin).Unit()
	return st
}

// across puts point into the section at frame, turned by as much of the twist as there is at
// u. It leaves the distance to the wall to the caller.
func (sweep *ProfileSweep) across(point maths.Vec, frame Frame, u float64) station {
	local := frame.Axes.In(point.Sub(frame.Origin))
	angle := sweep.twist * u
	cosA, sinA := math.Cos(angle), math.Sin(angle)
	return station{
		rx: cosA*local.X + sinA*local.Y,
		ry: -sinA*local.X + cosA*local.Y,
		u:  u,
		axes: maths.Orientation{
			X: frame.Axes.X.Scale(cosA).Add(frame.Axes.Y.Scale(sinA)),
			Y: frame.Axes.Y.Scale(cosA).Sub(frame.Axes.X.Scale(sinA)),
			Z: frame.Axes.Z,
		},
		prof: sweep.profileAt(u),
	}
}

// evaluate returns the station that decides point, with the distances beyond the flat
// cuts at the start and the end. A cut that does not reach that stretch is -Inf.
func (sweep *ProfileSweep) evaluate(point maths.Vec) (best station, dStart, dEnd float64) {
	worst := math.Inf(1)
	for i, part := range sweep.stretches {
		st := sweep.station(point, part, len(sweep.stretches) == 1)
		start, end := math.Inf(-1), math.Inf(-1)
		if !sweep.startLocal || i == 0 {
			start = point.Sub(sweep.startFrame.Origin).Dot(sweep.startNormal)
		}
		if !sweep.endLocal || i == len(sweep.stretches)-1 {
			end = point.Sub(sweep.endFrame.Origin).Dot(sweep.endNormal)
		}
		if d := max(st.dProf, start, end); d < worst {
			worst, best, dStart, dEnd = d, st, start, end
		}
	}
	return best, dStart, dEnd
}

// Distance returns a conservative signed distance in local metres.
func (sweep *ProfileSweep) Distance(point maths.Vec) float64 {
	if !point.Finite() {
		return math.Inf(1)
	}
	st, dStart, dEnd := sweep.evaluate(point)
	return max(st.dProf, dStart, dEnd)
}

// Normal returns the outward unit surface normal at point.
func (sweep *ProfileSweep) Normal(point maths.Vec) maths.Vec {
	return sweep.Surface(point).Normal
}

// GeometricNormal returns the geometric outward unit normal at point.
func (sweep *ProfileSweep) GeometricNormal(point maths.Vec) maths.Vec {
	return sweep.Surface(point).Normal
}

// Surface resolves outward normal, UV coordinates in [0, 1], and owning feature.
func (sweep *ProfileSweep) Surface(point maths.Vec) SurfaceSample {
	if !point.Finite() {
		return SurfaceSample{}
	}
	st, dStart, dEnd := sweep.evaluate(point)
	rx, ry, u, axes, prof, dProf := st.rx, st.ry, st.u, st.axes, st.prof, st.dProf
	if dStart > dProf+surfaceTieTol && dStart >= dEnd-surfaceTieTol {
		return SurfaceSample{
			Normal:  sweep.startNormal,
			U:       clampUnit(math.Hypot(rx, ry) / sweep.maxRadius),
			V:       wrapUnit(math.Atan2(ry, rx)),
			HasUV:   true,
			Feature: sweep.startFeature,
		}
	}
	if dEnd > dProf+surfaceTieTol {
		return SurfaceSample{
			Normal:  sweep.endNormal,
			U:       clampUnit(math.Hypot(rx, ry) / sweep.maxRadius),
			V:       wrapUnit(math.Atan2(ry, rx)),
			HasUV:   true,
			Feature: sweep.endFeature,
		}
	}
	if sweep.balls != nil {
		return SurfaceSample{Normal: st.radial, U: u, V: wrapUnit(math.Atan2(ry, rx)), HasUV: true,
			Feature: sweep.outerFeature}
	}
	nx, ny := prof.normal(rx, ry)
	worldN := axes.X.Scale(nx).Add(axes.Y.Scale(ny))
	// The wall leans as its sides move out. In a round corner both sides count, less the growth
	// of its radius, which is in both. And a twist carries the wall round.
	length := sweep.curve.totalLength
	dw := (sweep.endProf.HalfWidth - sweep.startProf.HalfWidth) / length
	dh := (sweep.endProf.HalfHeight - sweep.startProf.HalfHeight) / length
	dr := (sweep.endProf.CornerRadius - sweep.startProf.CornerRadius) / length
	wide, high := math.Abs(nx), math.Abs(ny)
	round := sweep.twist / length * (nx*ry - ny*rx)
	nz := -(wide*dw + high*dh - (wide+high-1)*dr - round)
	worldN = worldN.Add(axes.Z.Scale(nz)).Unit()
	return SurfaceSample{
		Normal:  worldN,
		U:       u,
		V:       wrapUnit(math.Atan2(ry, rx)),
		HasUV:   true,
		Feature: sweep.outerFeature,
	}
}

var (
	_ shape.Shape             = (*ProfileSweep)(nil)
	_ shape.GeometricNormaler = (*ProfileSweep)(nil)
	_ Solid                   = (*ProfileSweep)(nil)
)
