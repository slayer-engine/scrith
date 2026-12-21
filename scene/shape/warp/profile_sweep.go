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
}

// NewProfileSweep validates the curve, profiles, curvature reach, twist, and
// raked end normals, returning a checked ProfileSweep whose Distance is proven
// <= 1-Lipschitz everywhere (Hart 1996, Sphere Tracing).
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

	return &ProfileSweep{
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
	}, nil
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

// evaluateLocal projects point onto the sweep centerline and returns local
// twisted profile coordinates (rx, ry), normalized arc u, rotated frame axes,
// section profile, raw profile SDF, and raked start/end plane signed distances.
func (sweep *ProfileSweep) evaluateLocal(point maths.Vec) (
	rx, ry, u float64, axes maths.Orientation, prof RoundedRect,
	dProf, dStart, dEnd float64) {
	var frame Frame
	if sweep.straight {
		rel := point.Sub(sweep.startFrame.Origin)
		axis := sweep.startFrame.Axes.Z
		s := math.Min(math.Max(rel.Dot(axis), 0), sweep.curve.totalLength)
		u = s / sweep.curve.totalLength
		frame = Frame{
			Origin: sweep.startFrame.Origin.Add(axis.Scale(s)),
			Axes:   sweep.startFrame.Axes,
		}
	} else {
		segIdx, localU, _, _ := sweep.curve.nearestRaw(point)
		param := (float64(segIdx) + localU) / float64(len(sweep.curve.segments))
		arcLen := sweep.curve.segments[segIdx].lengthAt(localU)
		u = clampUnit(arcLen / sweep.curve.totalLength)
		frame = sweep.curve.frameAtParam(param)
	}

	local := frame.Axes.In(point.Sub(frame.Origin))
	angle := sweep.twist * u
	cosA, sinA := math.Cos(angle), math.Sin(angle)
	rx = cosA*local.X + sinA*local.Y
	ry = -sinA*local.X + cosA*local.Y
	axes = maths.Orientation{
		X: frame.Axes.X.Scale(cosA).Add(frame.Axes.Y.Scale(sinA)),
		Y: frame.Axes.Y.Scale(cosA).Sub(frame.Axes.X.Scale(sinA)),
		Z: frame.Axes.Z,
	}

	prof = sweep.profileAt(u)
	dProf = prof.distance(rx, ry) / sweep.lipschitz
	dStart = point.Sub(sweep.startFrame.Origin).Dot(sweep.startNormal)
	dEnd = point.Sub(sweep.endFrame.Origin).Dot(sweep.endNormal)
	return rx, ry, u, axes, prof, dProf, dStart, dEnd
}

// Distance returns a proven <= 1-Lipschitz conservative signed distance in
// local metres.
func (sweep *ProfileSweep) Distance(point maths.Vec) float64 {
	if !point.Finite() {
		return math.Inf(1)
	}
	_, _, _, _, _, dProf, dStart, dEnd := sweep.evaluateLocal(point)
	return max(dProf, dStart, dEnd)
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
	rx, ry, u, axes, prof, dProf, dStart, dEnd := sweep.evaluateLocal(point)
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
	nx, ny := prof.normal(rx, ry)
	worldN := axes.X.Scale(nx).Add(axes.Y.Scale(ny))
	// Incorporate axial taper slope into the geometric wall normal.
	dw := (sweep.endProf.HalfWidth - sweep.startProf.HalfWidth) / sweep.curve.totalLength
	dh := (sweep.endProf.HalfHeight - sweep.startProf.HalfHeight) / sweep.curve.totalLength
	nz := -(math.Abs(nx)*dw + math.Abs(ny)*dh)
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
