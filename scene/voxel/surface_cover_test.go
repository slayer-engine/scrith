package voxel

import (
	"math"
	"testing"

	"github.com/slayer-engine/scrith/maths"
)

// TestSurfacesOfAGridAndOfAFieldAcceptASmootherThatMovesPoints
//
//	tests: Grid.FittedSurfaceWith, Grid.FieldSurfaceWith
//	behaviour: a smoother that returns each point unmoved still gives a surface, and a shift moves it by that
//	added: 2026-12-10
//
// Both a grid's surface and a field's are asked, the smoother is called, and
// a shift of every point moves the surface by the shift.
func TestSurfacesOfAGridAndOfAFieldAcceptASmootherThatMovesPoints(t *testing.T) {
	lone, err := New(maths.V(4, 4, 4), 1)
	if err != nil {
		t.Fatal(err)
	}
	lone.Set(1, 1, 1, 1)
	calls := 0
	identity, err := lone.FittedSurfaceWith(0.4, func(vertex SmoothingVertex) maths.Vec {
		calls++
		return vertex.Point
	})
	if err != nil || calls == 0 {
		t.Fatalf("custom smoothing calls %d, error %v", calls, err)
	}
	shift := maths.V(0.25, 0, 0)
	moved, err := lone.FittedSurfaceWith(0.4, func(vertex SmoothingVertex) maths.Vec {
		return vertex.Point.Add(shift)
	})
	if err != nil {
		t.Fatal(err)
	}
	if got, want := moved[0].Mesh.Bounds().Min, identity[0].Mesh.Bounds().Min.Add(shift); !got.Near(want, 1e-12) {
		t.Fatalf("custom smoother moved bounds to %v, want %v", got, want)
	}
	still := func(vertex SmoothingVertex) maths.Vec { return vertex.Point }
	if skins, err := pair(t).FittedSurfaceWith(.5, still); err != nil || len(skins) == 0 {
		t.Errorf("a grid with a smoother gave %d surfaces, %v", len(skins), err)
	}
	g, err := New(maths.V(4, 4, 4), 1)
	if err != nil {
		t.Fatal(err)
	}
	sphere := func(p maths.Vec) (float64, Voxel) { return p.Len() - 1.3, 1 }
	if skins, err := g.FieldSurfaceWith(sphere, FieldFinish{Smooth: still}); err != nil || len(skins) == 0 {
		t.Errorf("a field with a smoother gave %d surfaces, %v", len(skins), err)
	}
}

// TestSurfacesRefuseASmootherThatReturnsNoPointAndAnEmptyGrid
//
//	tests: Grid.FittedSurfaceWith, Grid.FieldSurfaceWith, Grid.Surface
//	behaviour: smoothing past one, a smoother that returns NaN, and a grid with no filled voxel are refused
//	anti-test of: TestSurfacesOfAGridAndOfAFieldAcceptASmootherThatMovesPoints
//	added: 2026-12-10
func TestSurfacesRefuseASmootherThatReturnsNoPointAndAnEmptyGrid(t *testing.T) {
	lost := func(SmoothingVertex) maths.Vec { return maths.V(math.NaN(), 0, 0) }
	g, err := New(maths.V(4, 4, 4), 1)
	if err != nil {
		t.Fatal(err)
	}
	sphere := func(p maths.Vec) (float64, Voxel) { return p.Len() - 1.3, 1 }
	if _, err := g.FieldSurfaceWith(sphere, FieldFinish{Smooth: lost}); err == nil {
		t.Error("a field smoother that returned NaN was taken")
	}
	if _, err := pair(t).FittedSurfaceWith(.5, lost); err == nil {
		t.Error("a grid smoother that returned NaN was taken")
	}
	if _, err := pair(t).FittedSurfaceWith(2, nil); err == nil {
		t.Error("smoothing of two was taken")
	}
	if _, err := g.FittedSurfaceWith(.5, nil); err == nil {
		t.Error("an empty grid was fitted")
	}
	if _, err := g.Surface(); err == nil {
		t.Error("an empty grid has a surface")
	}
}
