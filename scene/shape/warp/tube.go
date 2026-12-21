package warp

import (
	"fmt"
	"math"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/scene/shape"
)

// TubeSpec declares a checked straight circular or linearly tapered tube
// (solid rod, tapered spoke, hollow wheel barrel, or exhaust tip) with exact
// tight bounds, O(1) Euclidean distance, and analytic shape.Hitter ray hits.
// If EndRadius is zero it defaults to StartRadius. If InnerStartRadius > 0
// and InnerEndRadius is zero, InnerEndRadius defaults to InnerStartRadius.
type TubeSpec struct {
	Start            maths.Vec
	End              maths.Vec
	Up               maths.Vec
	StartRadius      float64
	EndRadius        float64
	InnerStartRadius float64
	InnerEndRadius   float64
	Ends             EndStyle
	OuterFeature     Feature
	InnerFeature     Feature
	StartFeature     Feature
	EndFeature       Feature
}

// Tube is a checked straight solid or hollow frustum implementing both Solid
// and shape.Hitter with exact tight end-disk bounds.
type Tube struct {
	start        maths.Vec
	end          maths.Vec
	axes         maths.Orientation
	length       float64
	outerR0      float64
	outerR1      float64
	innerR0      float64
	innerR1      float64
	wallCap      float64
	ends         EndStyle
	bounds       maths.Box
	outerFeature Feature
	innerFeature Feature
	startFeature Feature
	endFeature   Feature
}

// NewTube validates endpoints, radii, taper, and end topology, returning a
// checked Tube with exact Euclidean distance and analytic first-hit queries.
func NewTube(spec TubeSpec) (*Tube, error) {
	if !spec.Start.Finite() || !spec.End.Finite() {
		return nil, fmt.Errorf("%w: tube endpoints must be finite", ErrInvalidKnot)
	}
	if !spec.Up.Finite() || spec.Up.Len() <= minTangentLen {
		return nil, fmt.Errorf("%w: tube up must be finite and nonzero", ErrInvalidUp)
	}
	delta := spec.End.Sub(spec.Start)
	length := delta.Len()
	if !(length > minTangentLen) {
		return nil, fmt.Errorf("%w: tube length %.6gm must exceed %g",
			ErrDegenerateTurn, length, minTangentLen)
	}
	axis := delta.Scale(1 / length)
	axes, err := orthonormalFromAxis(axis, spec.Up)
	if err != nil {
		return nil, err
	}

	r0 := spec.StartRadius
	r1 := spec.EndRadius
	if r1 == 0 {
		r1 = r0
	}
	if !finiteNumber(r0) || !(r0 > 0) || !finiteNumber(r1) || !(r1 > 0) {
		return nil, fmt.Errorf("%w: outer radii (%g, %g) must be finite and positive",
			ErrInvalidRadius, r0, r1)
	}

	ir0 := spec.InnerStartRadius
	ir1 := spec.InnerEndRadius
	if ir0 > 0 && ir1 == 0 {
		ir1 = ir0
	}
	if !finiteNumber(ir0) || ir0 < 0 || ir0 >= r0 ||
		!finiteNumber(ir1) || ir1 < 0 || ir1 >= r1 {
		return nil, fmt.Errorf("%w: inner radii (%g, %g) must stay in [0, outer)",
			ErrInvalidRadius, ir0, ir1)
	}
	if (ir0 == 0) != (ir1 == 0) {
		return nil, fmt.Errorf("%w: hollow bore must be positive at both ends",
			ErrInvalidRadius)
	}
	if spec.Ends != OpenEnds && spec.Ends != ClosedEnds {
		return nil, fmt.Errorf("%w: %d", ErrInvalidEnds, spec.Ends)
	}
	if spec.Ends == OpenEnds && ir0 == 0 {
		return nil, fmt.Errorf("%w: open ends require positive inner radius",
			ErrInvalidEnds)
	}

	wallCap := 0.0
	if spec.Ends == ClosedEnds && ir0 > 0 {
		wallCap = math.Min(r0-ir0, r1-ir1)
		if length <= 2*wallCap {
			return nil, fmt.Errorf("%w: tube length %.4gm too short for closed wall %.4gm",
				ErrInvalidEnds, length, wallCap)
		}
	}

	outerFeat := defaultFeature(spec.OuterFeature, FeatureOuter)
	innerFeat := defaultFeature(spec.InnerFeature, FeatureInner)
	startDefault := FeatureStartCap
	endDefault := FeatureEndCap
	if spec.Ends == OpenEnds {
		startDefault = FeatureStartRim
		endDefault = FeatureEndRim
	}
	startFeat := defaultFeature(spec.StartFeature, startDefault)
	endFeat := defaultFeature(spec.EndFeature, endDefault)

	bounds := joinBoxes(
		diskBounds(spec.Start, axis, r0),
		diskBounds(spec.End, axis, r1),
	)

	return &Tube{
		start:        spec.Start,
		end:          spec.End,
		axes:         axes,
		length:       length,
		outerR0:      r0,
		outerR1:      r1,
		innerR0:      ir0,
		innerR1:      ir1,
		wallCap:      wallCap,
		ends:         spec.Ends,
		bounds:       bounds,
		outerFeature: outerFeat,
		innerFeature: innerFeat,
		startFeature: startFeat,
		endFeature:   endFeat,
	}, nil
}

// orthonormalFromAxis builds a right-handed Orientation with Z = axis and Y
// aligned with up projected orthogonal to axis.
func orthonormalFromAxis(axis, up maths.Vec) (maths.Orientation, error) {
	xAxis := up.Cross(axis)
	if xAxis.Len() <= minSeedCross*up.Len() {
		return maths.Orientation{}, fmt.Errorf("%w: up is nearly parallel to tube axis",
			ErrInvalidUp)
	}
	xAxis = xAxis.Unit()
	yAxis := axis.Cross(xAxis).Unit()
	return maths.Orientation{X: xAxis, Y: yAxis, Z: axis}, nil
}

// defaultFeature returns chosen when non-empty, else fallback.
func defaultFeature(chosen, fallback Feature) Feature {
	if chosen != "" {
		return chosen
	}
	return fallback
}

// diskBounds returns the exact tight axis-aligned box of a circular disk of
// radius r centered at origin orthogonal to unit axis.
func diskBounds(origin, axis maths.Vec, radius float64) maths.Box {
	ext := maths.V(
		radius*math.Sqrt(math.Max(0, 1-axis.X*axis.X)),
		radius*math.Sqrt(math.Max(0, 1-axis.Y*axis.Y)),
		radius*math.Sqrt(math.Max(0, 1-axis.Z*axis.Z)),
	)
	return maths.Box{
		Min: origin.Sub(ext),
		Max: origin.Add(ext),
	}
}

// Length returns the tube axis length in local metres.
func (tube *Tube) Length() float64 { return tube.length }

// Bounds returns the exact tight bounding box of the tube with zero axial bloat.
func (tube *Tube) Bounds() maths.Box { return tube.bounds }

// Distance returns the exact 1-Lipschitz Euclidean signed distance in local metres.
func (tube *Tube) Distance(point maths.Vec) float64 {
	if !point.Finite() {
		return math.Inf(1)
	}
	local := tube.axes.In(point.Sub(tube.start))
	r := math.Hypot(local.X, local.Y)
	d, _ := tube.rzDistance(r, local.Z)
	return d
}

// Normal returns the exact outward unit surface normal at point.
func (tube *Tube) Normal(point maths.Vec) maths.Vec {
	return tube.Surface(point).Normal
}

// GeometricNormal returns the exact geometric outward unit normal at point.
func (tube *Tube) GeometricNormal(point maths.Vec) maths.Vec {
	return tube.Surface(point).Normal
}

// Surface resolves exact outward geometric normal, parameter coordinates in
// [0, 1] x [0, 1], and owning feature at point.
func (tube *Tube) Surface(point maths.Vec) SurfaceSample {
	if !point.Finite() {
		return SurfaceSample{}
	}
	local := tube.axes.In(point.Sub(tube.start))
	r := math.Hypot(local.X, local.Y)
	_, face := tube.rzDistance(r, local.Z)
	v := wrapUnit(math.Atan2(local.Y, local.X))
	radDir := tube.axes.X
	if r > 0 {
		radDir = tube.axes.X.Scale(local.X / r).Add(tube.axes.Y.Scale(local.Y / r))
	}
	switch face {
	case tubeFaceOuter:
		return SurfaceSample{
			Normal:  tube.slantNormal(radDir, tube.outerR0, tube.outerR1, false),
			U:       clampUnit(local.Z / tube.length),
			V:       v,
			HasUV:   true,
			Feature: tube.outerFeature,
		}
	case tubeFaceInner:
		return SurfaceSample{
			Normal:  tube.slantNormal(radDir, tube.innerR0, tube.innerR1, true),
			U:       clampUnit(local.Z / tube.length),
			V:       v,
			HasUV:   true,
			Feature: tube.innerFeature,
		}
	case tubeFaceStart:
		return SurfaceSample{
			Normal:  tube.axes.Z.Neg(),
			U:       math.Min(r/tube.outerR0, 1),
			V:       v,
			HasUV:   true,
			Feature: tube.startFeature,
		}
	case tubeFaceEnd:
		return SurfaceSample{
			Normal:  tube.axes.Z,
			U:       math.Min(r/tube.outerR1, 1),
			V:       v,
			HasUV:   true,
			Feature: tube.endFeature,
		}
	case tubeFaceInnerStart:
		return SurfaceSample{
			Normal:  tube.axes.Z,
			U:       math.Min(r/tube.outerR0, 1),
			V:       v,
			HasUV:   true,
			Feature: tube.innerFeature,
		}
	default:
		return SurfaceSample{
			Normal:  tube.axes.Z.Neg(),
			U:       math.Min(r/tube.outerR1, 1),
			V:       v,
			HasUV:   true,
			Feature: tube.innerFeature,
		}
	}
}

const (
	tubeFaceOuter = iota
	tubeFaceInner
	tubeFaceStart
	tubeFaceEnd
	tubeFaceInnerStart
	tubeFaceInnerEnd
)

// slantNormal returns the exact unit outward (or inward if invert) normal of
// a conical wall spanning r0 at z=0 to r1 at z=length.
func (tube *Tube) slantNormal(radDir maths.Vec, r0, r1 float64,
	invert bool) maths.Vec {
	n := radDir.Scale(tube.length).Add(tube.axes.Z.Scale(r0 - r1)).Unit()
	if invert {
		return n.Neg()
	}
	return n
}

// rzDistance computes exact Euclidean signed distance and active face ID in
// the tube's axisymmetric (r, z) meridian plane.
func (tube *Tube) rzDistance(r, z float64) (float64, int) {
	if tube.innerR0 > 0 && tube.ends == OpenEnds {
		return tube.openHollowRZ(r, z)
	}
	dOuter, faceOuter := frustumRZ(r, z, 0, tube.length, tube.outerR0,
		tube.outerR1, tubeFaceOuter, tubeFaceStart, tubeFaceEnd)
	if tube.innerR0 == 0 {
		return dOuter, faceOuter
	}
	// Closed hollow tube: inner cavity spans [wallCap, length-wallCap].
	z0, z1 := tube.wallCap, tube.length-tube.wallCap
	ir0 := tube.innerRAt(z0)
	ir1 := tube.innerRAt(z1)
	dCav, faceCav := frustumRZ(r, z, z0, z1, ir0, ir1,
		tubeFaceInner, tubeFaceInnerStart, tubeFaceInnerEnd)
	if -dCav > dOuter+surfaceTieTol {
		return -dCav, faceCav
	}
	return dOuter, faceOuter
}

// openHollowRZ computes the exact Euclidean signed distance to the convex
// annular trapezoid (innerR0,0)-(outerR0,0)-(outerR1,L)-(innerR1,L) in (r,z).
func (tube *Tube) openHollowRZ(r, z float64) (float64, int) {
	dOuter := segDist2D(r, z, tube.outerR0, 0, tube.outerR1, tube.length)
	dInner := segDist2D(r, z, tube.innerR0, 0, tube.innerR1, tube.length)
	dStart := segDist2D(r, z, tube.innerR0, 0, tube.outerR0, 0)
	dEnd := segDist2D(r, z, tube.innerR1, tube.length, tube.outerR1, tube.length)

	best := dOuter
	face := tubeFaceOuter
	if dInner < best-surfaceTieTol {
		best = dInner
		face = tubeFaceInner
	}
	if dStart < best-surfaceTieTol {
		best = dStart
		face = tubeFaceStart
	}
	if dEnd < best-surfaceTieTol {
		best = dEnd
		face = tubeFaceEnd
	}

	u := z / tube.length
	rOut := tube.outerR0 + (tube.outerR1-tube.outerR0)*u
	rIn := tube.innerR0 + (tube.innerR1-tube.innerR0)*u
	if z >= 0 && z <= tube.length && r <= rOut && r >= rIn {
		return -best, face
	}
	return best, face
}

// frustumRZ returns exact Euclidean signed distance to a solid capped frustum
// over [z0, z1] with radii r0..r1 in the (r, z) meridian plane.
func frustumRZ(r, z, z0, z1, r0, r1 float64,
	sideFace, startFace, endFace int) (float64, int) {
	dSide := segDist2D(r, z, r0, z0, r1, z1)
	dStart := segDist2D(r, z, 0, z0, r0, z0)
	dEnd := segDist2D(r, z, 0, z1, r1, z1)

	best := dSide
	face := sideFace
	if dStart < best-surfaceTieTol {
		best = dStart
		face = startFace
	}
	if dEnd < best-surfaceTieTol {
		best = dEnd
		face = endFace
	}
	u := (z - z0) / (z1 - z0)
	rAt := r0 + (r1-r0)*u
	if z >= z0 && z <= z1 && r <= rAt {
		return -best, face
	}
	return best, face
}

// segDist2D returns Euclidean distance from (r, z) to the 2D segment (r0,z0)-(r1,z1).
func segDist2D(r, z, r0, z0, r1, z1 float64) float64 {
	dr, dz := r1-r0, z1-z0
	lenSq := dr*dr + dz*dz
	t := ((r-r0)*dr + (z-z0)*dz) / lenSq
	t = clampUnit(t)
	return math.Hypot(r-(r0+t*dr), z-(z0+t*dz))
}

// innerRAt interpolates the inner bore radius linearly at axial coordinate z.
func (tube *Tube) innerRAt(z float64) float64 {
	return tube.innerR0 + (tube.innerR1-tube.innerR0)*(z/tube.length)
}

// Hit solves exact analytic ray intersections against the tube's outer wall,
// optional inner bore, and end rims/caps, returning the first crossing in
// (near, far) measured in lengths of ray.Dir.
func (tube *Tube) Hit(ray maths.Ray, near, far float64) (float64, bool) {
	if !ray.At.Finite() || !ray.Dir.Finite() || !(far > near) {
		return 0, false
	}
	o := tube.axes.In(ray.At.Sub(tube.start))
	d := tube.axes.In(ray.Dir)
	if d.Dot(d) == 0 {
		return 0, false
	}

	best := far
	hit := false
	consider := func(t float64) {
		if t > near && t < best {
			best = t
			hit = true
		}
	}

	// Outer lateral frustum surface.
	intersectFrustumWall(o, d, 0, tube.length, tube.outerR0, tube.outerR1, consider)

	// Start and end exterior disks or open annular rims.
	startIn, endIn := 0.0, 0.0
	if tube.ends == OpenEnds {
		startIn, endIn = tube.innerR0, tube.innerR1
	}
	intersectAnnulus(o, d, 0, startIn, tube.outerR0, consider)
	intersectAnnulus(o, d, tube.length, endIn, tube.outerR1, consider)

	// Optional inner bore and closed interior cap disks.
	if tube.innerR0 > 0 {
		z0, z1 := 0.0, tube.length
		ir0, ir1 := tube.innerR0, tube.innerR1
		if tube.ends == ClosedEnds {
			z0, z1 = tube.wallCap, tube.length-tube.wallCap
			ir0, ir1 = tube.innerRAt(z0), tube.innerRAt(z1)
			intersectAnnulus(o, d, z0, 0, ir0, consider)
			intersectAnnulus(o, d, z1, 0, ir1, consider)
		}
		intersectFrustumWall(o, d, z0, z1, ir0, ir1, consider)
	}
	if !hit {
		return 0, false
	}
	return best, true
}

// intersectFrustumWall solves x(t)^2 + y(t)^2 = r(z(t))^2 for z in [z0, z1].
func intersectFrustumWall(o, d maths.Vec, z0, z1, r0, r1 float64,
	consider func(float64)) {
	slope := (r1 - r0) / (z1 - z0)
	baseR := r0 + slope*(o.Z-z0)
	dr := slope * d.Z

	a := d.X*d.X + d.Y*d.Y - dr*dr
	b := 2 * (o.X*d.X + o.Y*d.Y - baseR*dr)
	c := o.X*o.X + o.Y*o.Y - baseR*baseR

	check := func(t float64) {
		z := o.Z + t*d.Z
		if z >= z0 && z <= z1 {
			consider(t)
		}
	}

	if math.Abs(a) <= 1e-15*d.Dot(d) {
		if math.Abs(b) > 1e-15 {
			check(-c / b)
		}
		return
	}
	disc := b*b - 4*a*c
	if disc < 0 {
		return
	}
	root := math.Sqrt(disc)
	check((-b - root) / (2 * a))
	check((-b + root) / (2 * a))
}

// intersectAnnulus solves z(t) = zPlane with r in [rIn, rOut].
func intersectAnnulus(o, d maths.Vec, zPlane, rIn, rOut float64,
	consider func(float64)) {
	if math.Abs(d.Z) <= 1e-18 {
		return
	}
	t := (zPlane - o.Z) / d.Z
	x := o.X + t*d.X
	y := o.Y + t*d.Y
	rSq := x*x + y*y
	if rSq >= rIn*rIn && rSq <= rOut*rOut {
		consider(t)
	}
}

// clampUnit clamps value into [0, 1].
func clampUnit(value float64) float64 {
	return math.Min(math.Max(value, 0), 1)
}

var (
	_ shape.Shape             = (*Tube)(nil)
	_ shape.GeometricNormaler = (*Tube)(nil)
	_ shape.Hitter            = (*Tube)(nil)
	_ Solid                   = (*Tube)(nil)
)
