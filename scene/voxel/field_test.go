package voxel

import (
	"math"
	"testing"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/scene/shape"
)

// TestFieldSurfaceRefinesCurvesAndKeepsSharedEdges
//
//	tests: Grid.FieldSurface
//	behaviour: a tolerance refines a sphere's mesh into more faces, every edge shared by two, vertices on it
//	added: 2026-12-03
func TestFieldSurfaceRefinesCurvesAndKeepsSharedEdges(t *testing.T) {
	g, err := New(maths.V(8, 8, 8), 1)
	if err != nil {
		t.Fatal(err)
	}
	const radius = 2.3
	sphere := func(p maths.Vec) (float64, Voxel) { return p.Len() - radius, 1 }
	coarse, err := g.FieldSurface(sphere, 0)
	if err != nil {
		t.Fatal(err)
	}
	fine, err := g.FieldSurface(sphere, 0.015)
	if err != nil {
		t.Fatal(err)
	}
	base, mesh := coarse[0].Mesh.(*shape.Mesh), fine[0].Mesh.(*shape.Mesh)
	if len(mesh.Faces) <= len(base.Faces) {
		t.Fatalf("fine mesh has %d faces (coarse %d)", len(mesh.Faces), len(base.Faces))
	}
	edges := make(map[surfaceEdge]int)
	for _, face := range mesh.Faces {
		for i, a := range face {
			edges[edgeOf(a, face[(i+1)%3])]++
		}
	}
	for edge, uses := range edges {
		if uses != 2 {
			t.Fatalf("edge %v occurs %d times", edge, uses)
		}
	}
	for _, p := range mesh.Vertices {

		if delta := math.Abs(p.Len() - radius); delta > 0.002 {
			t.Fatalf("vertex %v misses sphere by %g", p, delta)
		}
	}
}

// TestAToleranceAboveTheDeviationRefinesNothing
//
//	tests: Grid.FieldSurface
//	behaviour: a tolerance larger than the sphere's chord deviation gives the same faces as no tolerance
//	anti-test of: TestFieldSurfaceRefinesCurvesAndKeepsSharedEdges
//	added: 2026-12-10
//
// A tolerance wider than any chord's deviation from the sphere splits no
// edge, so the mesh is the one the lattice gave.
func TestAToleranceAboveTheDeviationRefinesNothing(t *testing.T) {
	g, err := New(maths.V(8, 8, 8), 1)
	if err != nil {
		t.Fatal(err)
	}
	sphere := func(p maths.Vec) (float64, Voxel) { return p.Len() - 2.3, 1 }
	coarse, err := g.FieldSurface(sphere, 0)
	if err != nil {
		t.Fatal(err)
	}
	wide, err := g.FieldSurface(sphere, 1)
	if err != nil {
		t.Fatal(err)
	}
	if got, want := len(wide[0].Mesh.(*shape.Mesh).Faces), len(coarse[0].Mesh.(*shape.Mesh).Faces); got != want {
		t.Errorf("a wide tolerance gave %d faces, want the unrefined %d", got, want)
	}
}

// TestFieldSurfaceCutsBothPaintsAtTheSameBoundary
//
//	tests: Grid.FieldSurface
//	behaviour: a sphere of two paints cut at one boundary has each paint's vertices on its side, seam shared
//	added: 2026-12-03
func TestFieldSurfaceCutsBothPaintsAtTheSameBoundary(t *testing.T) {
	g, err := New(maths.V(8, 8, 8), 1)
	if err != nil {
		t.Fatal(err)
	}
	const boundary = 0.17
	parts, err := g.FieldSurface(func(p maths.Vec) (float64, Voxel) {
		if p.X < boundary {
			return p.Len() - 2.3, 1
		}
		return p.Len() - 2.3, 2
	}, 0.015)
	if err != nil {
		t.Fatal(err)
	}
	if len(parts) != 2 {
		t.Fatalf("got %d paints, want two", len(parts))
	}
	seam := make(map[maths.Vec]int)
	for _, part := range parts {
		for _, p := range part.Mesh.(*shape.Mesh).Vertices {
			if part.Paint == 1 && p.X > boundary+0.0003 || part.Paint == 2 && p.X < boundary-0.0003 {
				t.Fatalf("paint %d crosses the seam at %v", part.Paint, p)
			}
			if math.Abs(p.X-boundary) <= 0.0003 {
				seam[p]++
			}
		}
	}
	matched := 0
	for _, paints := range seam {
		if paints == 2 {
			matched++
		}
	}
	if matched < 3 {
		t.Fatalf("only %d shared seam vertices", matched)
	}
}

// TestAFieldOfOnePaintHasNoSeam
//
//	tests: Grid.FieldSurface
//	behaviour: the same sphere of one paint, refined the same, is one surface
//	anti-test of: TestFieldSurfaceCutsBothPaintsAtTheSameBoundary
//	added: 2026-12-10
//
// The same sphere of one paint has one surface and no seam.
func TestAFieldOfOnePaintHasNoSeam(t *testing.T) {
	g, err := New(maths.V(8, 8, 8), 1)
	if err != nil {
		t.Fatal(err)
	}
	parts, err := g.FieldSurface(func(p maths.Vec) (float64, Voxel) { return p.Len() - 2.3, 1 }, 0.015)
	if err != nil || len(parts) != 1 {
		t.Errorf("a sphere of one paint gave %d surfaces, %v; want one", len(parts), err)
	}
}
