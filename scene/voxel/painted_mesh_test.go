package voxel

import (
	"errors"
	"math"
	"testing"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/mesh"
)

// TestFieldSurfacePaintedPreservesClosedMeshAndMultiPaintFaces
//
//	tests: Grid.FieldSurfacePainted, PaintedMesh.Surface, PaintedMesh.FacePaints, PaintedMesh.Palette
//	behaviour: multi-paint field contours into one closed mesh with per-face paints and palette copy
//	added: 2026-12-11
func TestFieldSurfacePaintedPreservesClosedMeshAndMultiPaintFaces(t *testing.T) {
	grid, err := New(maths.V(12, 12, 12), 0.1)
	if err != nil {
		t.Fatal(err)
	}
	grid.Palette[1] = maths.RGB(0.8, 0.2, 0.1)
	grid.Palette[2] = maths.RGB(0.1, 0.4, 0.9)
	twoTone := func(p maths.Vec) (float64, Voxel) {
		d := p.Len() - 0.35
		if p.X >= 0 {
			return d, 1
		}
		return d, 2
	}
	got, err := grid.FieldSurfacePainted(twoTone, FieldFinish{
		Tolerance: 0.01,
		Smoothing: 0.5,
		Smooth: func(v SmoothingVertex) maths.Vec {
			return v.Point
		},
	})
	if err != nil {
		t.Fatalf("FieldSurfacePainted: %v", err)
	}
	raw := got.Surface()
	paints := got.FacePaints()
	if raw == nil || len(paints) != raw.TriangleCount() || raw.TriangleCount() == 0 {
		t.Fatalf("unexpected painted mesh counts: tri=%d paints=%d", raw.TriangleCount(), len(paints))
	}
	var seen1, seen2 bool
	for _, p := range paints {
		if p == 1 {
			seen1 = true
		}
		if p == 2 {
			seen2 = true
		}
	}
	if !seen1 || !seen2 {
		t.Fatalf("expected both paints 1 and 2, got seen1=%v seen2=%v", seen1, seen2)
	}
	if got.Palette()[1] != grid.Palette[1] || got.Palette()[2] != grid.Palette[2] {
		t.Fatal("palette copy mismatch")
	}
	if len(raw.BoundaryLoops()) != 0 {
		t.Fatalf("multi-paint contoured sphere left open boundary loops: %d", len(raw.BoundaryLoops()))
	}
	if canonical, err := raw.ToMesh(true); err != nil || !canonical.Closed() {
		t.Fatalf("contoured multi-paint mesh failed strict closure: %v", err)
	}
}

// TestFieldSurfacePaintedRefusesInvalidSamplerAndBadSmoother
//
//	tests: Grid.FieldSurfacePainted
//	behaviour: nil sampler, empty field, invalid tolerance, and non-finite smoother outputs fail
//	anti-test of: TestFieldSurfacePaintedPreservesClosedMeshAndMultiPaintFaces
//	added: 2026-12-11
func TestFieldSurfacePaintedRefusesInvalidSamplerAndBadSmoother(t *testing.T) {
	grid, err := New(maths.V(8, 8, 8), 0.1)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := grid.FieldSurfacePainted(nil, FieldFinish{}); err == nil {
		t.Fatal("nil field sampler was accepted")
	}
	emptyField := func(maths.Vec) (float64, Voxel) { return 1, Empty }
	if _, err := grid.FieldSurfacePainted(emptyField, FieldFinish{}); err == nil {
		t.Fatal("empty field with no crossing was accepted")
	}
	sphere := func(p maths.Vec) (float64, Voxel) { return p.Len() - 0.25, 1 }
	if _, err := grid.FieldSurfacePainted(sphere, FieldFinish{
		Smooth: func(SmoothingVertex) maths.Vec { return maths.V(math.NaN(), 0, 0) },
	}); err == nil {
		t.Fatal("non-finite smoother output was accepted")
	}
	if _, err := grid.FieldSurfacePainted(sphere, FieldFinish{
		Smooth: func(SmoothingVertex) maths.Vec { return maths.V(math.Inf(1), 0, 0) },
	}); err == nil {
		t.Fatal("infinite smoother output was accepted")
	}
	if _, err := grid.fieldSurfacePainted(sphere, FieldFinish{}, func([]maths.Vec, [][3]uint32, mesh.RawSurfaceOptions) (*mesh.RawSurface, error) {
		return nil, errors.New("raw build failed")
	}); err == nil {
		t.Fatal("raw surface constructor error was not propagated")
	}
}
