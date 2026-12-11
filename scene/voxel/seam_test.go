package voxel

import (
	"testing"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/scene/shape"
)

// seamedSphere is a sphere of radius 2.3 painted 1 where x is below the
// seam, 2 where x is above it, and not painted in the seam between.
func seamedSphere(seamLow, seamHigh float64) SurfaceField {
	return func(p maths.Vec) (float64, Voxel) {
		paint := Voxel(1)
		switch {
		case p.X >= seamLow && p.X <= seamHigh:
			paint = Empty
		case p.X > seamHigh:
			paint = 2
		}
		return p.Len() - 2.3, paint
	}
}

// TestAFieldWithAnUnpaintedSeamMakesItsPaintedSurfaces
//
//	tests: Grid.FieldSurface
//	behaviour: a sphere painted either side of an unpainted seam no sample lies in is contoured, a surface a paint
//	added: 2026-12-10
//
// The seam is unpainted and no sample lies in it, so each side is contoured
// by its own paint.
func TestAFieldWithAnUnpaintedSeamMakesItsPaintedSurfaces(t *testing.T) {
	g, err := New(maths.V(8, 8, 8), 1)
	if err != nil {
		t.Fatal(err)
	}
	parts, err := g.FieldSurface(seamedSphere(0.6, 1.4), 0)
	if err != nil {
		t.Fatal(err)
	}
	paints := map[Voxel]bool{}
	for _, part := range parts {
		paints[part.Paint] = true
	}
	if !paints[1] || !paints[2] {
		t.Errorf("the surfaces are of paints %v; want 1 and 2", paints)
	}
}

// TestAnUnpaintedSeamOnASampleIsRefused
//
//	tests: Grid.FieldSurface
//	behaviour: the same sphere with a seam wide enough to hold samples is refused for empty paint inside
//	anti-test of: TestAFieldWithAnUnpaintedSeamMakesItsPaintedSurfaces
//	added: 2026-12-10
func TestAnUnpaintedSeamOnASampleIsRefused(t *testing.T) {
	g, err := New(maths.V(8, 8, 8), 1)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := g.FieldSurface(seamedSphere(0.2, 1.8), 0); err == nil {
		t.Error("a seam over the samples was accepted")
	}
}

// TestAFlatFieldAndAStepFieldNeedNoRefining
//
//	tests: Grid.FieldSurface
//	behaviour: a flat field and a stepped field, with no curve to refine by, are contoured with a tolerance
//	added: 2026-12-10
//
// A flat field has no curve, and a field that only steps across its surface
// has no slope, to refine by; each is still contoured, with a tolerance, and
// gives a surface.
func TestAFlatFieldAndAStepFieldNeedNoRefining(t *testing.T) {
	g, err := New(maths.V(6, 6, 6), 1)
	if err != nil {
		t.Fatal(err)
	}
	for name, field := range map[string]SurfaceField{
		"flat": func(p maths.Vec) (float64, Voxel) { return p.Y - 0.3, 1 },
		"step": func(p maths.Vec) (float64, Voxel) {
			if p.Len() < 2.3 {
				return -0.5, 1
			}
			return 0.5, Empty
		},
	} {
		parts, err := g.FieldSurface(field, 0.015)
		if err != nil || len(parts) != 1 {
			t.Errorf("%s: %d surfaces, %v; want one", name, len(parts), err)
		}
	}
}

// TestACurvedFieldIsRefinedWhereAFlatOneIsNot
//
//	tests: Grid.FieldSurface
//	behaviour: a sphere with a tolerance has more triangles than with none; a flat field has as many
//	anti-test of: TestAFlatFieldAndAStepFieldNeedNoRefining
//	added: 2026-12-10
func TestACurvedFieldIsRefinedWhereAFlatOneIsNot(t *testing.T) {
	g, err := New(maths.V(6, 6, 6), 1)
	if err != nil {
		t.Fatal(err)
	}
	flat := func(p maths.Vec) (float64, Voxel) { return p.Y - 0.3, 1 }
	sphere := func(p maths.Vec) (float64, Voxel) { return p.Len() - 2.3, 1 }
	count := func(field SurfaceField, tolerance float64) int {
		parts, err := g.FieldSurface(field, tolerance)
		if err != nil {
			t.Fatal(err)
		}
		return len(parts[0].Mesh.(*shape.Mesh).Vertices)
	}
	if count(flat, 0.015) != count(flat, 0) || count(sphere, 0.015) <= count(sphere, 0) {
		t.Error("refining changed a flat field or left a sphere alone")
	}
}
