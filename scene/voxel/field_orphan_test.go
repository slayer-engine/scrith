// test-schema: github.com/slayer-engine/scrith/doc/test-schema.md#v1

package voxel

import (
	"math"
	"testing"

	"github.com/slayer-engine/scrith/maths"
)

// TestAPaintedSurfaceWithSharpEdgesIsMade
//
//	tests: Grid.FieldSurfacePainted, Grid.FieldSurfaceWith
//	behaviour: a box refined to a tolerance with no crease angle makes a surface with finite normals
//	added: 2026-12-28
//
//	ft:id=voxel.field.sharp_edges_refine
//	ft:role=correctness
//	ft:inputs=inline
//	ft:constraints=deterministic
//	ft:objective=none
func TestAPaintedSurfaceWithSharpEdgesIsMade(t *testing.T) {
	t.Parallel()
	grid, err := New(maths.V(4, 4, 4), 1)
	if err != nil {
		t.Fatal(err)
	}
	bounds := grid.Bounds()
	middle := bounds.Min.Add(bounds.Max).Scale(0.5)
	box := func(at maths.Vec) (float64, Voxel) {
		p := at.Sub(middle)
		return max(math.Abs(p.X), math.Abs(p.Y), math.Abs(p.Z)) - 1.5, 1
	}
	// A smoother that leans on a point's neighbours meets the same corners.
	lean := func(v SmoothingVertex) maths.Vec { return v.Point.Add(v.NeighbourMean).Scale(0.5) }
	for name, finish := range map[string]FieldFinish{
		"shaded":   {Tolerance: 0.01, Smoothing: 0.5},
		"unshaded": {Tolerance: 0.01},
		"smoothed": {Tolerance: 0.01, Smooth: lean},
	} {
		made, err := grid.FieldSurfacePainted(box, finish)
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		positions, normals := made.Surface().Positions(), made.Surface().Normals()
		for _, triangle := range made.Surface().Triangles() {
			for _, corner := range triangle {
				if l := normals[corner].Len(); math.Abs(l-1) > 1e-9 {
					t.Fatalf("%s: corner at %v has a normal of length %g", name,
						positions[corner], l)
				}
			}
		}
		if _, err := grid.FieldSurfaceWith(box, finish); err != nil {
			t.Fatalf("%s, split by paint: %v", name, err)
		}
	}
}
