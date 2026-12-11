package voxel

import (
	"math"
	"testing"

	"github.com/slayer-engine/scrith/maths"
)

// TestAFieldOfTwoPaintsIsDividedIntoASurfaceForEach
//
//	tests: Grid.FieldSurface
//	behaviour: a sphere whose paint changes across it gives a painted surface for each paint, junctions too
//	added: 2026-12-10
//
// A three-paint junction is still divided.
func TestAFieldOfTwoPaintsIsDividedIntoASurfaceForEach(t *testing.T) {
	g, err := New(maths.V(8, 8, 8), 1)
	if err != nil {
		t.Fatal(err)
	}
	paintAt := func(p maths.Vec) Voxel {
		switch {
		case p.X < -.3:
			return 1
		case p.Y < .4:
			return 2
		}
		return 3
	}
	sphere := func(p maths.Vec) (float64, Voxel) { return p.Len() - 2.3, paintAt(p) }
	skins, err := g.FieldSurface(sphere, 0)
	if err != nil {
		t.Fatal(err)
	}
	if len(skins) != 3 {
		t.Errorf("a sphere of three paints has %d surfaces", len(skins))
	}
}

// TestFieldSurfaceRefusesAFieldItCannotContour
//
//	tests: Grid.FieldSurface, Grid.FieldSurfaceWith
//	behaviour: no sampler, a bad tolerance or smoothing, a bad distance, empty paint inside or no surface: refused
//	anti-test of: TestAFieldOfTwoPaintsIsDividedIntoASurfaceForEach
//	added: 2026-12-10
func TestFieldSurfaceRefusesAFieldItCannotContour(t *testing.T) {
	g, err := New(maths.V(4, 4, 4), 1)
	if err != nil {
		t.Fatal(err)
	}
	sphere := func(p maths.Vec) (float64, Voxel) { return p.Len() - 1.3, 1 }
	rows := map[string]struct {
		field  SurfaceField
		finish FieldFinish
	}{
		"no sampler":            {nil, FieldFinish{}},
		"a negative tolerance":  {sphere, FieldFinish{Tolerance: -1}},
		"smoothing past one":    {sphere, FieldFinish{Smoothing: 2}},
		"a distance not number": {func(maths.Vec) (float64, Voxel) { return math.NaN(), 1 }, FieldFinish{}},
		"empty paint inside":    {func(p maths.Vec) (float64, Voxel) { return p.Len() - 1.3, Empty }, FieldFinish{}},
		"nothing inside":        {func(maths.Vec) (float64, Voxel) { return 1, 1 }, FieldFinish{}},
	}
	for name, row := range rows {
		if _, err := g.FieldSurfaceWith(row.field, row.finish); err == nil {
			t.Errorf("%s: a surface was made", name)
		}
	}
}
