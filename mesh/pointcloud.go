package mesh

import (
	"fmt"
	"math"
	"slices"

	"github.com/slayer-engine/scrith/maths"
)

// PointCloudOptions supplies optional per-point attributes for NewPointCloud.
type PointCloudOptions struct {
	Normals    []maths.Vec
	Colours    *VertexColour
	Confidence []float32
}

// PointCloud is a bounded, immutable set of 3D observations with optional unit
// normals, explicit vertex colour stream, and per-point confidence.
//
// A point cloud has no triangle adjacency and requires explicit reconstruction
// before triangle-based manufacturing checks or print export.
type PointCloud struct {
	positions  []maths.Vec
	normals    []maths.Vec
	colours    *VertexColour
	confidence []float32
	box        maths.Box
}

// NewPointCloud validates finite positions and optional aligned attributes,
// returning an immutable PointCloud.
func NewPointCloud(positions []maths.Vec, opts PointCloudOptions) (*PointCloud, error) {
	return newPointCloud(mostCorners, positions, opts)
}

// newPointCloud constructs a PointCloud with an explicit vertex cap for testing.
func newPointCloud(most int64, positions []maths.Vec, opts PointCloudOptions) (*PointCloud, error) {
	if err := fits(len(positions), most); err != nil {
		return nil, err
	}
	if len(positions) == 0 {
		return nil, fmt.Errorf("%w: point cloud has no positions", errMesh)
	}
	lowPt, highPt := positions[0], positions[0]
	for i, p := range positions {
		if !finite(p) {
			return nil, fmt.Errorf("%w: point cloud position %d is not finite", errNotPoint, i)
		}
		lowPt = maths.V(min(lowPt.X, p.X), min(lowPt.Y, p.Y), min(lowPt.Z, p.Z))
		highPt = maths.V(max(highPt.X, p.X), max(highPt.Y, p.Y), max(highPt.Z, p.Z))
	}
	var normals []maths.Vec
	if opts.Normals != nil {
		if len(opts.Normals) != len(positions) {
			return nil, fmt.Errorf("%w: %d normals for %d points",
				errNormalCount, len(opts.Normals), len(positions))
		}
		normals = make([]maths.Vec, len(opts.Normals))
		for i, n := range opts.Normals {
			if !somewhere(n) {
				return nil, fmt.Errorf("%w: point cloud normal %d points nowhere",
					errNormalNowhere, i)
			}
			normals[i] = n.Unit()
		}
	}
	if opts.Colours != nil && opts.Colours.Len() != len(positions) {
		return nil, fmt.Errorf("%w: %d vertex colours for %d points",
			errMesh, opts.Colours.Len(), len(positions))
	}
	if opts.Confidence != nil {
		if len(opts.Confidence) != len(positions) {
			return nil, fmt.Errorf("%w: %d confidence values for %d points",
				errMesh, len(opts.Confidence), len(positions))
		}
		for i, v := range opts.Confidence {
			fv := float64(v)
			if math.IsNaN(fv) || math.IsInf(fv, 0) || fv < 0 || fv > 1 {
				return nil, fmt.Errorf("%w: confidence %d out of [0,1]", errMesh, i)
			}
		}
	}
	return &PointCloud{
		positions:  slices.Clone(positions),
		normals:    normals,
		colours:    opts.Colours,
		confidence: slices.Clone(opts.Confidence),
		box:        maths.NewBox(lowPt, highPt),
	}, nil
}

// Len returns the number of points in the cloud.
func (c *PointCloud) Len() int { return len(c.positions) }

// Positions returns a defensive copy of all point coordinates.
func (c *PointCloud) Positions() []maths.Vec { return slices.Clone(c.positions) }

// Normals returns a defensive copy of unitized point normals, or nil.
func (c *PointCloud) Normals() []maths.Vec { return slices.Clone(c.normals) }

// Colours returns the optional immutable per-point colour stream, or nil.
func (c *PointCloud) Colours() *VertexColour { return c.colours }

// Confidence returns a defensive copy of optional per-point confidence values, or nil.
func (c *PointCloud) Confidence() []float32 { return slices.Clone(c.confidence) }

// Bounds returns the axis-aligned bounding box enclosing all points.
func (c *PointCloud) Bounds() maths.Box { return c.box }
