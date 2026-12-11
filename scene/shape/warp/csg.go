package warp

import (
	"math"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/scene/shape"
)

// Union is the hard boolean union of two Solids: min(da, db). It preserves a
// conservative 1-Lipschitz distance bound when both operands satisfy it.
// Operand A wins deterministic ties within surfaceTieTol.
type Union struct {
	a, b   Solid
	bounds maths.Box
}

// NewUnion constructs the hard boolean union of two non-nil Solids.
func NewUnion(a, b Solid) (*Union, error) {
	if a == nil || b == nil {
		return nil, ErrNilSolid
	}
	return &Union{
		a:      a,
		b:      b,
		bounds: joinBoxes(a.Bounds(), b.Bounds()),
	}, nil
}

// Bounds returns the union of both operands' conservative bounding boxes.
func (solid *Union) Bounds() maths.Box { return solid.bounds }

// Distance returns min(a.Distance, b.Distance).
func (solid *Union) Distance(point maths.Vec) float64 {
	return math.Min(solid.a.Distance(point), solid.b.Distance(point))
}

// Normal returns the outward unit normal of the active operand at point.
func (solid *Union) Normal(point maths.Vec) maths.Vec {
	return solid.Surface(point).Normal
}

// GeometricNormal returns the geometric outward unit normal at point.
func (solid *Union) GeometricNormal(point maths.Vec) maths.Vec {
	return solid.Surface(point).Normal
}

// Surface resolves metadata from the closer operand; operand A wins ties.
func (solid *Union) Surface(point maths.Vec) SurfaceSample {
	da := solid.a.Distance(point)
	db := solid.b.Distance(point)
	if db < da-surfaceTieTol {
		return solid.b.Surface(point)
	}
	return solid.a.Surface(point)
}

// Difference is the hard boolean subtraction base \ cutter: max(dbase, -dcut).
// When the cutter face is active, its geometric normal is reversed and its
// feature is attributed to cutFeature (or the cutter's feature if empty).
type Difference struct {
	base       Solid
	cutter     Solid
	cutFeature Feature
	bounds     maths.Box
}

// NewDifference constructs the hard subtraction of cutter from base. If
// cutFeature is non-empty, cut faces receive cutFeature; otherwise they
// inherit the cutter's own feature label.
func NewDifference(base, cutter Solid,
	cutFeature Feature) (*Difference, error) {
	if base == nil || cutter == nil {
		return nil, ErrNilSolid
	}
	return &Difference{
		base:       base,
		cutter:     cutter,
		cutFeature: cutFeature,
		bounds:     base.Bounds(),
	}, nil
}

// Bounds returns base's conservative bounding box.
func (solid *Difference) Bounds() maths.Box { return solid.bounds }

// Distance returns max(base.Distance, -cutter.Distance).
func (solid *Difference) Distance(point maths.Vec) float64 {
	return math.Max(solid.base.Distance(point), -solid.cutter.Distance(point))
}

// Normal returns the outward unit normal at point, reversing the cutter's
// normal on exposed cut faces.
func (solid *Difference) Normal(point maths.Vec) maths.Vec {
	return solid.Surface(point).Normal
}

// GeometricNormal returns the geometric outward unit normal at point.
func (solid *Difference) GeometricNormal(point maths.Vec) maths.Vec {
	return solid.Surface(point).Normal
}

// Surface resolves metadata on base or on the reversed cutter face. Base
// wins deterministic ties within surfaceTieTol.
func (solid *Difference) Surface(point maths.Vec) SurfaceSample {
	dBase := solid.base.Distance(point)
	dCut := -solid.cutter.Distance(point)
	if dCut > dBase+surfaceTieTol {
		sample := solid.cutter.Surface(point)
		sample.Normal = sample.Normal.Neg()
		if solid.cutFeature != "" {
			sample.Feature = solid.cutFeature
		}
		return sample
	}
	return solid.base.Surface(point)
}

// Intersection is the hard boolean intersection of two Solids: max(da, db).
// Operand A wins deterministic ties within surfaceTieTol.
type Intersection struct {
	a, b   Solid
	bounds maths.Box
}

// NewIntersection constructs the hard intersection of two non-nil Solids.
func NewIntersection(a, b Solid) (*Intersection, error) {
	if a == nil || b == nil {
		return nil, ErrNilSolid
	}
	return &Intersection{
		a:      a,
		b:      b,
		bounds: intersectBoxes(a.Bounds(), b.Bounds()),
	}, nil
}

// Bounds returns the intersection of both operands' bounding boxes, or the
// zero box at the origin when they are disjoint.
func (solid *Intersection) Bounds() maths.Box { return solid.bounds }

// Distance returns max(a.Distance, b.Distance).
func (solid *Intersection) Distance(point maths.Vec) float64 {
	return math.Max(solid.a.Distance(point), solid.b.Distance(point))
}

// Normal returns the outward unit normal of the limiting operand at point.
func (solid *Intersection) Normal(point maths.Vec) maths.Vec {
	return solid.Surface(point).Normal
}

// GeometricNormal returns the geometric outward unit normal at point.
func (solid *Intersection) GeometricNormal(point maths.Vec) maths.Vec {
	return solid.Surface(point).Normal
}

// Surface resolves metadata from the limiting operand; operand A wins ties.
func (solid *Intersection) Surface(point maths.Vec) SurfaceSample {
	da := solid.a.Distance(point)
	db := solid.b.Distance(point)
	if db > da+surfaceTieTol {
		return solid.b.Surface(point)
	}
	return solid.a.Surface(point)
}

// intersectBoxes returns the overlap of a and b, or an empty zero box when
// they do not overlap on every axis.
func intersectBoxes(a, b maths.Box) maths.Box {
	minV := maths.V(
		math.Max(a.Min.X, b.Min.X),
		math.Max(a.Min.Y, b.Min.Y),
		math.Max(a.Min.Z, b.Min.Z),
	)
	maxV := maths.V(
		math.Min(a.Max.X, b.Max.X),
		math.Min(a.Max.Y, b.Max.Y),
		math.Min(a.Max.Z, b.Max.Z),
	)
	if minV.X > maxV.X || minV.Y > maxV.Y || minV.Z > maxV.Z {
		return maths.Box{}
	}
	return maths.Box{Min: minV, Max: maxV}
}

var (
	_ shape.Shape             = (*Union)(nil)
	_ shape.GeometricNormaler = (*Union)(nil)
	_ Solid                   = (*Union)(nil)
	_ shape.Shape             = (*Difference)(nil)
	_ shape.GeometricNormaler = (*Difference)(nil)
	_ Solid                   = (*Difference)(nil)
	_ shape.Shape             = (*Intersection)(nil)
	_ shape.GeometricNormaler = (*Intersection)(nil)
	_ Solid                   = (*Intersection)(nil)
)
