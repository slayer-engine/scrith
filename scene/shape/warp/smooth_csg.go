package warp

import (
	"errors"
	"fmt"
	"math"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/scene/shape"
)

// ErrInvalidBlendRadius is returned when a smooth boolean receives a nonfinite
// or nonpositive blend radius.
var ErrInvalidBlendRadius = errors.New("warp: blend radius must be finite and positive")

// smoothMin evaluates Quilez's quadratic polynomial smooth minimum
// (smin(a, b, k) = min(a, b) - h^2*k/4, h = max(k - |a-b|, 0)/k) and returns
// the exact smooth distance alongside operand B's analytical gradient weight in
// [0, 1]. Because the gradient weights (1-w, w) are convex in [0, 1], smin
// preserves the 1-Lipschitz bound whenever both operands are 1-Lipschitz
// (Hart 1996, Sphere Tracing).
func smoothMin(a, b, k float64) (d, weightB float64) {
	h := math.Max(k-math.Abs(a-b), 0) / k
	d = math.Min(a, b) - 0.25*h*h*k
	if a <= b {
		return d, 0.5 * h
	}
	return d, 1 - 0.5*h
}

// smoothMax evaluates the dual quadratic polynomial smooth maximum
// smax(a, b, k) = -smin(-a, -b, k), preserving the 1-Lipschitz bound.
func smoothMax(a, b, k float64) (d, weightB float64) {
	neg, wB := smoothMin(-a, -b, k)
	return -neg, wB
}

// blendNormals computes the normalized convex combination of nA and nB,
// falling back to the dominant operand's normal if opposing normals cancel.
func blendNormals(nA, nB maths.Vec, weightB float64) maths.Vec {
	blended := nA.Scale(1 - weightB).Add(nB.Scale(weightB))
	if unit := blended.Unit(); unit != (maths.Vec{}) {
		return unit
	}
	if weightB > 0.5 {
		return nB
	}
	return nA
}

// padBox expands box conservatively on every axis by margin.
func padBox(box maths.Box, margin float64) maths.Box {
	delta := maths.V(margin, margin, margin)
	return maths.Box{
		Min: box.Min.Sub(delta),
		Max: box.Max.Add(delta),
	}
}

// SmoothUnion is the quadratic polynomial smooth union of two Solids with
// blend radius k. It preserves a proven 1-Lipschitz bound when both operands
// satisfy it and expands its conservative bounding box by k/4.
type SmoothUnion struct {
	a, b   Solid
	radius float64
	bounds maths.Box
}

// NewSmoothUnion constructs a checked smooth boolean union with blend radius
// in local metres.
func NewSmoothUnion(a, b Solid, radius float64) (*SmoothUnion, error) {
	if a == nil || b == nil {
		return nil, ErrNilSolid
	}
	if !finiteNumber(radius) || !(radius > 0) {
		return nil, fmt.Errorf("%w: got %g m", ErrInvalidBlendRadius, radius)
	}
	// smin(da, db, k) <= 0 implies min(da, db) <= k/4, so padding the union
	// box by k/4 is strictly conservative everywhere.
	return &SmoothUnion{
		a:      a,
		b:      b,
		radius: radius,
		bounds: padBox(joinBoxes(a.Bounds(), b.Bounds()), 0.25*radius),
	}, nil
}

// Radius returns the smooth blend radius in local metres.
func (solid *SmoothUnion) Radius() float64 { return solid.radius }

// Bounds returns the conservatively expanded bounding box of the smooth union.
func (solid *SmoothUnion) Bounds() maths.Box { return solid.bounds }

// Distance returns the 1-Lipschitz quadratic smooth minimum of a and b.
func (solid *SmoothUnion) Distance(point maths.Vec) float64 {
	d, _ := smoothMin(solid.a.Distance(point), solid.b.Distance(point),
		solid.radius)
	return d
}

// Normal returns the blended outward unit normal at point.
func (solid *SmoothUnion) Normal(point maths.Vec) maths.Vec {
	return solid.Surface(point).Normal
}

// GeometricNormal returns the geometric outward unit normal at point.
func (solid *SmoothUnion) GeometricNormal(point maths.Vec) maths.Vec {
	return solid.Surface(point).Normal
}

// Surface blends geometric normals across the blend zone and assigns feature
// and UV ownership to the closer operand (operand A wins deterministic ties).
func (solid *SmoothUnion) Surface(point maths.Vec) SurfaceSample {
	da := solid.a.Distance(point)
	db := solid.b.Distance(point)
	_, wB := smoothMin(da, db, solid.radius)
	if wB == 0 {
		return solid.a.Surface(point)
	}
	if wB == 1 {
		return solid.b.Surface(point)
	}
	sa := solid.a.Surface(point)
	sb := solid.b.Surface(point)
	out := sa
	if db < da-surfaceTieTol {
		out = sb
	}
	out.Normal = blendNormals(sa.Normal, sb.Normal, wB)
	return out
}

// SmoothDifference is the quadratic polynomial smooth subtraction of cutter
// from base with blend radius k. Cut faces reverse the cutter normal and
// receive cutFeature (or the cutter's feature when empty).
type SmoothDifference struct {
	base       Solid
	cutter     Solid
	radius     float64
	cutFeature Feature
	bounds     maths.Box
}

// NewSmoothDifference constructs a checked smooth subtraction with blend
// radius in local metres.
func NewSmoothDifference(base, cutter Solid, radius float64,
	cutFeature Feature) (*SmoothDifference, error) {
	if base == nil || cutter == nil {
		return nil, ErrNilSolid
	}
	if !finiteNumber(radius) || !(radius > 0) {
		return nil, fmt.Errorf("%w: got %g m", ErrInvalidBlendRadius, radius)
	}
	return &SmoothDifference{
		base:       base,
		cutter:     cutter,
		radius:     radius,
		cutFeature: cutFeature,
		bounds:     base.Bounds(),
	}, nil
}

// Radius returns the smooth blend radius in local metres.
func (solid *SmoothDifference) Radius() float64 { return solid.radius }

// Bounds returns base's conservative bounding box (smax >= dBase everywhere).
func (solid *SmoothDifference) Bounds() maths.Box { return solid.bounds }

// Distance returns smax(base.Distance, -cutter.Distance, radius).
func (solid *SmoothDifference) Distance(point maths.Vec) float64 {
	d, _ := smoothMax(solid.base.Distance(point), -solid.cutter.Distance(point),
		solid.radius)
	return d
}

// Normal returns the blended outward unit normal at point.
func (solid *SmoothDifference) Normal(point maths.Vec) maths.Vec {
	return solid.Surface(point).Normal
}

// GeometricNormal returns the geometric outward unit normal at point.
func (solid *SmoothDifference) GeometricNormal(point maths.Vec) maths.Vec {
	return solid.Surface(point).Normal
}

// Surface blends base and reversed cutter normals across the fillet band and
// assigns feature attribution to base or cutFeature (base wins ties).
func (solid *SmoothDifference) Surface(point maths.Vec) SurfaceSample {
	dBase := solid.base.Distance(point)
	dCut := -solid.cutter.Distance(point)
	_, wCut := smoothMax(dBase, dCut, solid.radius)
	if wCut == 0 {
		return solid.base.Surface(point)
	}
	cutSample := solid.cutter.Surface(point)
	cutSample.Normal = cutSample.Normal.Neg()
	if solid.cutFeature != "" {
		cutSample.Feature = solid.cutFeature
	}
	if wCut == 1 {
		return cutSample
	}
	baseSample := solid.base.Surface(point)
	out := baseSample
	if dCut > dBase+surfaceTieTol {
		out = cutSample
	}
	out.Normal = blendNormals(baseSample.Normal, cutSample.Normal, wCut)
	return out
}

// SmoothIntersection is the quadratic polynomial smooth intersection of two
// Solids with blend radius k.
type SmoothIntersection struct {
	a, b   Solid
	radius float64
	bounds maths.Box
}

// NewSmoothIntersection constructs a checked smooth intersection with blend
// radius in local metres.
func NewSmoothIntersection(a, b Solid,
	radius float64) (*SmoothIntersection, error) {
	if a == nil || b == nil {
		return nil, ErrNilSolid
	}
	if !finiteNumber(radius) || !(radius > 0) {
		return nil, fmt.Errorf("%w: got %g m", ErrInvalidBlendRadius, radius)
	}
	return &SmoothIntersection{
		a:      a,
		b:      b,
		radius: radius,
		bounds: intersectBoxes(a.Bounds(), b.Bounds()),
	}, nil
}

// Radius returns the smooth blend radius in local metres.
func (solid *SmoothIntersection) Radius() float64 { return solid.radius }

// Bounds returns the intersection of both operands' conservative bounds.
func (solid *SmoothIntersection) Bounds() maths.Box { return solid.bounds }

// Distance returns smax(a.Distance, b.Distance, radius).
func (solid *SmoothIntersection) Distance(point maths.Vec) float64 {
	d, _ := smoothMax(solid.a.Distance(point), solid.b.Distance(point),
		solid.radius)
	return d
}

// Normal returns the blended outward unit normal at point.
func (solid *SmoothIntersection) Normal(point maths.Vec) maths.Vec {
	return solid.Surface(point).Normal
}

// GeometricNormal returns the geometric outward unit normal at point.
func (solid *SmoothIntersection) GeometricNormal(point maths.Vec) maths.Vec {
	return solid.Surface(point).Normal
}

// Surface blends geometric normals across the intersection fillet and assigns
// feature attribution to the limiting operand (operand A wins ties).
func (solid *SmoothIntersection) Surface(point maths.Vec) SurfaceSample {
	da := solid.a.Distance(point)
	db := solid.b.Distance(point)
	_, wB := smoothMax(da, db, solid.radius)
	if wB == 0 {
		return solid.a.Surface(point)
	}
	if wB == 1 {
		return solid.b.Surface(point)
	}
	sa := solid.a.Surface(point)
	sb := solid.b.Surface(point)
	out := sa
	if db > da+surfaceTieTol {
		out = sb
	}
	out.Normal = blendNormals(sa.Normal, sb.Normal, wB)
	return out
}

var (
	_ shape.Shape             = (*SmoothUnion)(nil)
	_ shape.GeometricNormaler = (*SmoothUnion)(nil)
	_ Solid                   = (*SmoothUnion)(nil)
	_ shape.Shape             = (*SmoothDifference)(nil)
	_ shape.GeometricNormaler = (*SmoothDifference)(nil)
	_ Solid                   = (*SmoothDifference)(nil)
	_ shape.Shape             = (*SmoothIntersection)(nil)
	_ shape.GeometricNormaler = (*SmoothIntersection)(nil)
	_ Solid                   = (*SmoothIntersection)(nil)
)
