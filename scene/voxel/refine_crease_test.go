package voxel

import (
	"math"
	"testing"

	"github.com/slayer-engine/scrith/maths"
)

// TestRefinementDropsUnsafeCollinearEdgeSplits
//
//	tests: fittedSurface.dropUnsafeSplits, wellFormedTriangle
//	behaviour: edge splits that collapse or invert a child triangle are cancelled cleanly across shared edges
//	added: 2026-12-12
func TestRefinementDropsUnsafeCollinearEdgeSplits(t *testing.T) {
	skin := &fittedSurface{
		points: []maths.Vec{
			maths.V(0, 0, 0),
			maths.V(2, 0, 0),
			maths.V(0, 2, 0),
			maths.V(0, 0, 0),     // index 3: coincides with vertex 0 (zero-length child edge)
			maths.V(0, 1, 0),     // index 4: collinear with edge (0,2)
			maths.V(0.5, 0.5, 0), // index 5: healthy interior-offset point
		},
		faces: []voxelTriangle{
			{corners: [3]int{0, 1, 2}, paint: 1},
		},
	}
	if wellFormedTriangle(skin.points, [3]int{0, 0, 0}) {
		t.Fatal("zero-area duplicate-corner triangle reported well-formed")
	}
	if wellFormedTriangle(skin.points, [3]int{0, 4, 2}) {
		t.Fatal("collinear triangle reported well-formed")
	}

	// Splitting edge (0,1) onto vertex 4 makes child (0,4,2) collinear;
	// splitting edge (1,2) onto vertex 3 makes child (3,2,0) zero-length.
	splits := map[surfaceEdge]int{
		edgeOf(0, 1): 4,
		edgeOf(1, 2): 3,
		edgeOf(2, 0): -1,
	}
	skin.dropUnsafeSplits(splits)
	if splits[edgeOf(0, 1)] != -1 || splits[edgeOf(1, 2)] != -1 {
		t.Fatalf("unsafe splits were not cancelled: %v", splits)
	}
}

// TestRefinementKeepsWellFormedEdgeSplits
//
//	tests: fittedSurface.dropUnsafeSplits, wellFormedTriangle
//	behaviour: edge splits whose child triangles stay well-formed and oriented are preserved intact
//	anti-test of: TestRefinementDropsUnsafeCollinearEdgeSplits
//	added: 2026-12-12
func TestRefinementKeepsWellFormedEdgeSplits(t *testing.T) {
	skin := &fittedSurface{
		points: []maths.Vec{
			maths.V(0, 0, 0),
			maths.V(2, 0, 0),
			maths.V(0, 2, 0),
			maths.V(1, 0.1, 0),
		},
		faces: []voxelTriangle{
			{corners: [3]int{0, 1, 2}, paint: 1},
		},
	}
	if !wellFormedTriangle(skin.points, [3]int{0, 1, 2}) {
		t.Fatal("unit right triangle reported degenerate")
	}
	splits := map[surfaceEdge]int{
		edgeOf(0, 1): 3,
		edgeOf(1, 2): -1,
		edgeOf(2, 0): -1,
	}
	skin.dropUnsafeSplits(splits)
	if splits[edgeOf(0, 1)] != 3 {
		t.Fatalf("healthy split was cancelled: got %d, want 3", splits[edgeOf(0, 1)])
	}
}

// TestSharpCreaseFieldRefinesWithoutDegenerateMeshFailure
//
//	tests: Grid.FieldSurfaceWith
//	behaviour: refining a multi-paint field with sharp ridges succeeds without producing collinear triangles
//	added: 2026-12-12
func TestSharpCreaseFieldRefinesWithoutDegenerateMeshFailure(t *testing.T) {
	g, err := New(maths.V(12, 12, 12), 0.1)
	if err != nil {
		t.Fatal(err)
	}
	// Sharp box with a narrow groove and a paint split right along the ridge.
	field := func(p maths.Vec) (float64, Voxel) {
		dx := math.Abs(p.X) - 0.35
		dy := math.Abs(p.Y) - 0.35
		dz := math.Abs(p.Z) - 0.35
		d := max(dx, dy, dz)
		groove := math.Hypot(p.Y-0.35, p.Z) - 0.04
		d = max(d, -groove)
		paint := Voxel(1)
		if p.X > 0 {
			paint = 2
		}
		return d, paint
	}
	skins, err := g.FieldSurfaceWith(field, FieldFinish{
		Tolerance:   0.01,
		Smoothing:   0.75,
		CreaseAngle: 35 * maths.Degree,
	})
	if err != nil {
		t.Fatalf("refining sharp crease field failed: %v", err)
	}
	if len(skins) != 2 {
		t.Fatalf("got %d paint meshes, want 2", len(skins))
	}
}

// TestInvalidCreaseAngleIsRefused
//
//	tests: Grid.FieldSurfaceWith
//	behaviour: negative, NaN, or greater-than-pi crease angles are refused before contouring
//	anti-test of: TestSharpCreaseFieldRefinesWithoutDegenerateMeshFailure
//	added: 2026-12-12
func TestInvalidCreaseAngleIsRefused(t *testing.T) {
	g := sweepGrid(t)
	ball := func(p maths.Vec) (float64, Voxel) { return p.Len() - sweepRadius, 1 }
	for _, angle := range []float64{-0.1, math.Pi + 0.01, math.NaN()} {
		if _, err := g.FieldSurfaceWith(ball, FieldFinish{
			Smoothing:   0.5,
			CreaseAngle: angle,
		}); err == nil {
			t.Errorf("invalid crease angle %v was accepted", angle)
		}
	}
}

// TestCreaseSmoothingPreservesSharpCornerNormals
//
//	tests: fittedSurface.normals, fittedSurface.creaseNeighbours
//	behaviour: crease-gated smoothing keeps sharp neighbour normals unblended across a steep angle
//	added: 2026-12-12
func TestCreaseSmoothingPreservesSharpCornerNormals(t *testing.T) {
	// Two triangles meeting at a 90-degree dihedral angle along edge (0,1).
	// Vertex 2 (on the XY plane) has normal (0,0,1); vertex 3 (on the XZ plane)
	// has normal (0,-1,0). With a 10-degree crease angle, their mutual dot is 0
	// (< cos 10 deg), and even vertex 2's neighbours (0,1) sit at 45 degrees so
	// vertex 2 has zero qualifying neighbours (weights[2] == 0) and stays pure +Z.
	skin := &fittedSurface{
		amount:    1,
		useCrease: true,
		creaseCos: math.Cos(10 * maths.Degree),
		points: []maths.Vec{
			maths.V(0, 0, 0),
			maths.V(1, 0, 0),
			maths.V(0, 1, 0),
			maths.V(0, 0, 1),
		},
		faces: []voxelTriangle{
			{corners: [3]int{0, 1, 2}, paint: 1},
			{corners: [3]int{0, 3, 1}, paint: 1},
		},
	}
	got := skin.normals(skin.valence())
	if got[2].Dot(maths.ZAxis) < 0.9999 {
		t.Fatalf("crease smoothing smeared vertex 2 normal to %v", got[2])
	}
}

// TestUnconstrainedSmoothingBlendsAcrossSharpCorner
//
//	tests: fittedSurface.normals
//	behaviour: smoothing with CreaseAngle zero blends normals across the same 90-degree corner
//	anti-test of: TestCreaseSmoothingPreservesSharpCornerNormals
//	added: 2026-12-12
func TestUnconstrainedSmoothingBlendsAcrossSharpCorner(t *testing.T) {
	skin := &fittedSurface{
		amount: 1,
		points: []maths.Vec{
			maths.V(0, 0, 0),
			maths.V(1, 0, 0),
			maths.V(0, 1, 0),
			maths.V(0, 0, 1),
		},
		faces: []voxelTriangle{
			{corners: [3]int{0, 1, 2}, paint: 1},
			{corners: [3]int{0, 3, 1}, paint: 1},
		},
	}
	got := skin.normals(skin.valence())
	if got[2].Dot(maths.ZAxis) >= 0.99 {
		t.Fatalf("unconstrained smoothing failed to blend vertex 2 normal: %v", got[2])
	}
}
