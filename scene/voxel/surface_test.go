package voxel

import (
	"testing"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/scene/shape"
)

// TestWrappedVoxelSurfacesMergeOnlyVisibleFaces
//
//	tests: Grid.Surface
//	behaviour: two touching voxels of one paint make 12 triangles, of two paints 10 each, joining faces omitted
//	added: 2026-12-03
func TestWrappedVoxelSurfacesMergeOnlyVisibleFaces(t *testing.T) {
	grid, err := New(maths.V(2, 1, 1), 0.25)
	if err != nil {
		t.Fatal(err)
	}
	grid.Set(0, 0, 0, 1)
	grid.Set(1, 0, 0, 1)
	surfaces, err := grid.Surface()
	if err != nil {
		t.Fatal(err)
	}
	if len(surfaces) != 1 || surfaces[0].Paint != 1 ||
		surfaceTriangles(surfaces[0]) != 12 {
		t.Fatalf("a solid rectangular block should have 12 triangles: %+v", surfaces)
	}

	grid.Set(1, 0, 0, 2)
	surfaces, err = grid.Surface()
	if err != nil {
		t.Fatal(err)
	}
	if len(surfaces) != 2 {
		t.Fatalf("got %d surfaces for two paints", len(surfaces))
	}
	for i, surface := range surfaces {
		if surface.Paint != Voxel(i+1) || surfaceTriangles(surface) != 10 {
			t.Errorf("paint %d carries %d triangles, want 10", surface.Paint, surfaceTriangles(surface))
		}
	}
}

func surfaceTriangles(surface PaintedSurface) int {
	count := 0
	for _, member := range surface.Mesh.(*shape.MeshGroup).Members() {
		count += len(member.Mesh.(*shape.Mesh).Faces)
	}
	return count
}

// TestWrappedVoxelSurfacesKeepTheOpening
//
//	tests: Grid.Surface
//	behaviour: a U of voxels keeps its opening, rays meeting the places the grid does, the front normal out
//	added: 2026-12-03
func TestWrappedVoxelSurfacesKeepTheOpening(t *testing.T) {
	grid, err := New(maths.V(3, 3, 1), 1)
	if err != nil {
		t.Fatal(err)
	}
	for x := range 3 {
		for y := range 3 {
			if x == 0 || x == 2 || y == 2 {
				grid.Set(x, y, 0, 1)
			}
		}
	}
	surfaces, err := grid.Surface()
	if err != nil {
		t.Fatal(err)
	}
	mesh := surfaces[0].Mesh.(*shape.MeshGroup)
	for _, x := range []float64{-1.1, 0, 1.1} {
		ray := maths.NewRay(maths.V(x, -0.7, 5), maths.ZAxis.Scale(-1))
		want, gridHit := grid.Hit(ray, 0, 10)
		got, meshHit := mesh.Hit(ray, 0, 10)
		if meshHit != gridHit || (meshHit && got != want) {
			t.Errorf("ray at x=%v: mesh (%v, %v), grid (%v, %v)", x, got, meshHit, want, gridHit)
		}
		if meshHit && !mesh.Normal(ray.Point(got)).Near(maths.ZAxis, 1e-10) {
			t.Errorf("front of the opening has an inward normal")
		}
	}
}

// TestWrappedVoxelSurfacesOfAClosedWallHaveNoOpening
//
//	tests: Grid.Surface
//	behaviour: the same U with its opening filled is met by the rays that passed through the opening
//	anti-test of: TestWrappedVoxelSurfacesKeepTheOpening
//	added: 2026-12-10
//
// A U of voxels with its opening filled is a closed wall: every ray meets it,
// where the opening let the middle one through.
func TestWrappedVoxelSurfacesOfAClosedWallHaveNoOpening(t *testing.T) {
	grid, err := New(maths.V(3, 3, 1), 1)
	if err != nil {
		t.Fatal(err)
	}
	for x := range 3 {
		for y := range 3 {
			grid.Set(x, y, 0, 1)
		}
	}
	surfaces, err := grid.Surface()
	if err != nil {
		t.Fatal(err)
	}
	mesh := surfaces[0].Mesh.(*shape.MeshGroup)
	for _, x := range []float64{-1.1, 0, 1.1} {
		ray := maths.NewRay(maths.V(x, -0.7, 5), maths.ZAxis.Scale(-1))
		if _, hit := mesh.Hit(ray, 0, 10); !hit {
			t.Errorf("ray at x=%v passed through a closed wall", x)
		}
	}
}

// TestWrappedVoxelSurfaceAllowsDiagonalContact
//
//	tests: Grid.Surface
//	behaviour: two cubes touching only along an edge keep their 24 triangles; face-sharing cubes merge to 12
//	anti-test of: TestWrappedVoxelSurfacesMergeOnlyVisibleFaces
//	added: 2026-12-03
//
// The two edge-touching cubes are joined to nothing.
func TestWrappedVoxelSurfaceAllowsDiagonalContact(t *testing.T) {
	grid, err := New(maths.V(2, 2, 1), 1)
	if err != nil {
		t.Fatal(err)
	}
	grid.Set(0, 0, 0, 1)
	grid.Set(1, 1, 0, 1)
	surfaces, err := grid.Surface()
	if err != nil {
		t.Fatal(err)
	}
	if len(surfaces) != 1 || surfaceTriangles(surfaces[0]) != 24 {
		t.Fatalf("two edge-touching cubes should have 24 triangles: %+v", surfaces)
	}
}
