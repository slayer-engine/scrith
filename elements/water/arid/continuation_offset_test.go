package arid

import (
	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/scene/shape"
	"testing"
)

// TestInfiniteMeanContinuationOffsetStaysInsideRidgeCrease
//
//	tests: InfiniteMeanContinuation.OffsetToSide
//	behaviour: an offset into water at a ridge crease stays on the water's side of the surface
//	anti-test of: TestInfiniteMeanContinuationOffsetPreservesSafeSides
//	added: 2026-11-20
//
// Guards OffsetToSide: a lift into the water across a ridge's crease lands
// over the neighbouring face unless the lift is reduced, and the reduced
// lift keeps its direction and ends water-side.
func TestInfiniteMeanContinuationOffsetStaysInsideRidgeCrease(t *testing.T) {
	core, err := shape.NewHeightField([]float64{0, 2, 0, 0, 2, 0, 0, 2, 0}, 3, 2)
	if err != nil {
		t.Fatal(err)
	}
	surface, err := NewInfiniteMeanContinuation(core, 0, 1)
	if err != nil {
		t.Fatal(err)
	}
	// A departure lies just right of the ridge's crease, a grid seam. A
	// normal lift into the water enters the neighboring left cell and
	// incorrectly exits water: the surface there is lower than the lift.
	point := maths.V(.0001, 0, 0)
	height, _, _ := surface.finite.sample(point.X, point.Z)
	point.Y = height
	offset := surface.Normal(point).Scale(-.0015)
	legacy := point.Add(offset)
	height, _, _ = surface.finite.sample(legacy.X, legacy.Z)
	if gap := legacy.Y - height; gap <= .001 {
		t.Fatalf("fixture did not cross crease: raw gap%g", gap)
	}
	got := surface.OffsetToSide(point, offset)
	height, _, _ = surface.finite.sample(got.X, got.Z)
	if gap := got.Y - height; gap >= 0 {
		t.Fatalf("departure is not water-side: raw gap%g at%v", gap, got)
	}
	if got.Sub(point).Len() >= offset.Len() {
		t.Fatal("crossing lift was not reduced")
	}
	if got.Sub(point).Unit().Sub(offset.Unit()).Len() > 1e-8 {
		t.Fatal("lift changed its direction")
	}
}

// TestInfiniteMeanContinuationOffsetStaysOutsideValleyCrease
//
//	tests: InfiniteMeanContinuation.OffsetToSide
//	behaviour: an offset into air at a valley crease stays on the air's side of the surface
//	anti-test of: TestInfiniteMeanContinuationOffsetPreservesSafeSides
//	added: 2026-11-20
func TestInfiniteMeanContinuationOffsetStaysOutsideValleyCrease(t *testing.T) {
	core, err := shape.NewHeightField([]float64{2, 0, 2, 2, 0, 2, 2, 0, 2}, 3, 2)
	if err != nil {
		t.Fatal(err)
	}
	surface, err := NewInfiniteMeanContinuation(core, 0, 1)
	if err != nil {
		t.Fatal(err)
	}
	point := maths.V(.0001, .0002, 0)
	offset := surface.Normal(point).Scale(.0015)
	if gap := surface.Distance(point.Add(offset)); gap >= 0 {
		t.Fatalf("fixture did not cross into water: %g", gap)
	}
	if got := surface.OffsetToSide(point, offset); surface.Distance(got) <= 0 {
		t.Fatalf("departure did not remain air-side: %v", got)
	}
}

// TestInfiniteMeanContinuationOffsetPreservesSafeSides
//
//	tests: InfiniteMeanContinuation.OffsetToSide
//	behaviour: an offset that already lands on its side is not shortened
//	anti-test of: TestInfiniteMeanContinuationOffsetStaysInsideRidgeCrease
//	added: 2026-11-20
func TestInfiniteMeanContinuationOffsetPreservesSafeSides(t *testing.T) {
	surface, err := NewInfiniteMeanContinuation(continuationCore(t, true), 0, 2)
	if err != nil {
		t.Fatal(err)
	}
	point := maths.V(1, 0, 5)
	for _, offset := range []maths.Vec{maths.V(.001, -.002, .001), maths.V(.001, .002, .001)} {
		if got := surface.OffsetToSide(point, offset); got != point.Add(offset) {
			t.Fatalf("safe offset changed: got%v want%v", got, point.Add(offset))
		}
	}
}

// TestInfiniteMeanContinuationOffsetFallsBackAtCoordinatePrecision
//
//	tests: InfiniteMeanContinuation.OffsetToSide
//	behaviour: where an offset rounds back onto the surface one representable step sets the side
//	anti-test of: TestInfiniteMeanContinuationOffsetPreservesSafeSides
//	added: 2026-11-20
func TestInfiniteMeanContinuationOffsetFallsBackAtCoordinatePrecision(t *testing.T) {
	surface, err := NewInfiniteMeanContinuation(continuationCore(t, true), 0, 2)
	if err != nil {
		t.Fatal(err)
	}
	for _, side := range []float64{-1, 1} {
		// A near-root residual can exceed an offset too small to represent.
		point := maths.V(1, -side*1e-12, 5)
		got := surface.OffsetToSide(point, maths.V(0, side*1e-30, 0))
		if gap := surface.Distance(got); gap*side <= 0 {
			t.Fatalf("precision fallback lost side %g: point=%v gap=%g", side, got, gap)
		}
	}
}

// TestSmoothOceanContinuationKeepsTheExactBoundarySide
//
//	tests: InfiniteMeanContinuation.Normal, InfiniteMeanContinuation.GeometricNormal
//	behaviour: a smoothed continuation still gives the exact normal for the side of a hit
//	anti-test of: TestAnUnsmoothedContinuationsNormalIsItsGeometricOne
//	added: 2026-11-20
func TestSmoothOceanContinuationKeepsTheExactBoundarySide(t *testing.T) {
	core, err := shape.NewHeightField([]float64{0, 2, 0, 0, 2, 0, 0, 2, 0}, 3, 2)
	if err != nil {
		t.Fatal(err)
	}
	flat, err := NewInfiniteMeanContinuation(core, 0, 1)
	if err != nil {
		t.Fatal(err)
	}
	smooth, err := flat.WithApproximateSmoothNormals()
	if err != nil {
		t.Fatal(err)
	}
	point := maths.V(.001, 1.998, .19)
	way := maths.V(-1, .1, 0).Unit()
	if smooth.Normal(point).Dot(way) <= 0 || smooth.GeometricNormal(point).Dot(way) >= 0 {
		t.Fatal("fixture must disagree about which side the grazing ray sees")
	}
	if smooth.GeometricNormal(point) != flat.Normal(point) {
		t.Fatal("smoothing changed the geometric boundary")
	}
}
