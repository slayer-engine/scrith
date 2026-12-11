// Package warp builds checked local-space parametric and implicit geometry
// on a single representation. It supplies shape.Shape queries for tracing,
// off-hot-path surface metadata, and a voxel.SurfaceField adapter.
package warp

import (
	"errors"
	"math"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/scene/shape"
	"github.com/slayer-engine/scrith/scene/voxel"
)

// Feature identifies which logical surface of a warp solid was hit or
// sampled. Consumers map features to scene materials or voxel paint.
type Feature string

// Built-in feature names assigned by Sweep when the caller leaves a feature
// field empty.
const (
	FeatureOuter    Feature = "outer"
	FeatureInner    Feature = "inner"
	FeatureStartRim Feature = "start-rim"
	FeatureEndRim   Feature = "end-rim"
	FeatureStartCap Feature = "start-cap"
	FeatureEndCap   Feature = "end-cap"
)

// SurfaceSample holds geometric metadata resolved off the scalar distance
// hot path: outward unit normal, optional parameter coordinates in [0, 1],
// and the owning feature.
type SurfaceSample struct {
	Normal  maths.Vec
	U       float64
	V       float64
	HasUV   bool
	Feature Feature
}

// Solid is a checked local-space warp solid. Bounds and Distance stay free
// of surface metadata so ray marching pays only scalar work; Surface
// resolves normals, coordinates and feature identity at a hit or lookup.
type Solid interface {
	shape.Shape
	shape.GeometricNormaler
	// Surface resolves outward geometric normal, optional parameter
	// coordinates and owning feature at point.
	Surface(point maths.Vec) SurfaceSample
}

// PaintFunc maps a warp feature to a voxel palette entry. Returning
// voxel.Empty falls back to the interior paint supplied to SurfaceField.
type PaintFunc func(Feature) voxel.Voxel

// ErrNilSolid is returned when a combinator or adapter receives a nil Solid.
var ErrNilSolid = errors.New("warp: solid is nil")

// ErrEmptyPaint is returned when SurfaceField receives voxel.Empty for its
// interior fallback paint.
var ErrEmptyPaint = errors.New("warp: interior paint must be nonzero")

// ShapeSolid adapts an existing shape.Shape to Solid with one feature label.
// Its distance contract is the underlying shape's own conservative distance.
type ShapeSolid struct {
	inner   shape.Shape
	feature Feature
}

// FromShape wraps a non-nil shape.Shape as a Solid with the given feature.
func FromShape(inner shape.Shape, feature Feature) (*ShapeSolid, error) {
	if inner == nil {
		return nil, ErrNilSolid
	}
	return &ShapeSolid{inner: inner, feature: feature}, nil
}

// Bounds returns the wrapped shape's bounding box.
func (solid *ShapeSolid) Bounds() maths.Box { return solid.inner.Bounds() }

// Distance returns the wrapped shape's conservative signed distance.
func (solid *ShapeSolid) Distance(point maths.Vec) float64 {
	return solid.inner.Distance(point)
}

// Normal returns the wrapped shape's outward unit normal at point.
func (solid *ShapeSolid) Normal(point maths.Vec) maths.Vec {
	return shape.Normal(solid.inner, point)
}

// GeometricNormal returns the wrapped shape's geometric unit normal.
func (solid *ShapeSolid) GeometricNormal(point maths.Vec) maths.Vec {
	return shape.GeometricNormal(solid.inner, point)
}

// Surface resolves the wrapped shape's geometric normal and feature label.
// Wrapped shapes have no warp parameter coordinates, so HasUV is false.
func (solid *ShapeSolid) Surface(point maths.Vec) SurfaceSample {
	return SurfaceSample{
		Normal:  shape.GeometricNormal(solid.inner, point),
		Feature: solid.feature,
	}
}

// SurfaceField adapts a warp Solid for voxel.Grid.FieldSurfaceWith. Feature
// ownership stays separate from interior paint: outside samples return
// voxel.Empty, and inside samples resolve paint from Surface with interior
// as the guaranteed nonzero fallback.
func SurfaceField(solid Solid, paint PaintFunc,
	interior voxel.Voxel) (voxel.SurfaceField, error) {
	if solid == nil {
		return nil, ErrNilSolid
	}
	if interior == voxel.Empty {
		return nil, ErrEmptyPaint
	}
	return func(point maths.Vec) (float64, voxel.Voxel) {
		dist := solid.Distance(point)
		if math.IsNaN(dist) || math.IsInf(dist, 0) {
			return dist, voxel.Empty
		}
		if dist >= 0 {
			return dist, voxel.Empty
		}
		if paint != nil {
			if chosen := paint(solid.Surface(point).Feature); chosen !=
				voxel.Empty {
				return dist, chosen
			}
		}
		return dist, interior
	}, nil
}

// finiteNumber reports whether value is neither NaN nor infinite.
func finiteNumber(value float64) bool {
	return !math.IsNaN(value) && !math.IsInf(value, 0)
}

// wrapUnit wraps angle in radians into [0, 1).
func wrapUnit(angle float64) float64 {
	const fullTurn = 2 * math.Pi
	fraction := math.Mod(angle/fullTurn, 1)
	if fraction < 0 {
		fraction += 1
	}
	if fraction >= 1 {
		fraction = 0
	}
	return fraction
}

var _ Solid = (*ShapeSolid)(nil)
