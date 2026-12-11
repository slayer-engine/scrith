package texture

import (
	"math"
	"testing"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/maths/hexes"
)

// TestDetailIsNoneOfItFar
//
//	tests: Detail
//	behaviour: a feature is none shown for a pixel as wide as it or wider
//	anti-test of: TestDetailIsAllOfItNearAndFadesBetween
//	added: 2026-12-10
func TestDetailIsNoneOfItFar(t *testing.T) {
	for _, footprint := range []float64{1, 9} {
		if got := Detail(footprint, 1); math.Abs(got) > 1e-12 {
			t.Errorf("a pixel of %v on a feature of 1 shows %v, wanted none", footprint, got)
		}
	}
}

// TestDustedNearStillVaries
//
//	tests: Dusted.Within
//	behaviour: dust seen by a narrow pixel still runs from dusted to bare across the points
//	anti-test of: TestDustedFarAwayIsItsAverage
//	added: 2026-12-10
func TestDustedNearStillVaries(t *testing.T) {
	dusted := Dusted{Rock: maths.Grey(0.8), Dust: maths.Grey(0.4), Share: 0.5,
		Patch: 1, Seed: 3}
	low, high := spread(func(p maths.Vec) maths.Light {
		return Sample(dusted, p, 0.01)
	})
	if high-low < 0.2 {
		t.Errorf("near it runs only from %v to %v", low, high)
	}
}

// TestWoodNearStillVaries
//
//	tests: Wood.Within
//	behaviour: wood seen by a narrow pixel still runs from early to late across the points
//	anti-test of: TestWoodFarAwayIsItsAverage
//	added: 2026-12-10
func TestWoodNearStillVaries(t *testing.T) {
	wood := Wood{Early: maths.Grey(0.8), Late: maths.Grey(0.2), Ring: 0.1,
		LateShare: 0.25}
	low, high := spread(func(p maths.Vec) maths.Light {
		return Sample(wood, p, 0.001)
	})
	if high-low < 0.3 {
		t.Errorf("near it runs only from %v to %v", low, high)
	}
}

// TestTiledLinesStayNear
//
//	tests: Hexed.Within
//	behaviour: tile lines seen by a pixel a hundredth of their width remain: some point is over half as dark
//	anti-test of: TestTiledLinesFadeToAShareOfThePaintFar
//	added: 2026-12-10
//
// Held in full: tile lines seen by a pixel a hundredth of their width are still
// there, some point being darker than half the line's darkening.
func TestTiledLinesStayNear(t *testing.T) {
	tiled := Hexed{Tiling: hexes.Sphere{Splits: 4},
		Palette: []maths.Light{maths.Grey(0.5)}, Lines: 0.8}
	width := Tiled{Tiling: tiled.Tiling, Width: tiled.Width}.width()
	lowest := 1.0
	for _, p := range sphereRing() {
		lowest = math.Min(lowest, tiled.Within(p, width/100).R)
	}
	if lowest > 0.5*(1-0.5*0.8) {
		t.Errorf("near, no point is on a line: darkest %v", lowest)
	}
}

// TestAWireSeenNearIsStillOnItsLines
//
//	tests: Wire.Within
//	behaviour: a wire seen by a lone ray on the edge between two tiles is bright, though seen wide it is dim
//	anti-test of: TestAWireFarAwayIsTheShareOfTheSurfaceItsLinesCover
//	added: 2026-12-10
func TestAWireSeenNearIsStillOnItsLines(t *testing.T) {
	tl := hexes.Sphere{Splits: 4}
	wire := Wire{Tiling: tl, Light: maths.Grey(1)}
	tile := tl.Nearest(maths.V(0.3, 0.9, 0.1).Unit())
	edge := tl.Centre(tile).Add(tl.Centre(tl.Neighbours(tile)[0])).Unit()
	seen := Sample(wire, edge, 0).Luminance()
	if seen < 0.9 {
		t.Errorf("on the edge a lone ray sees %v, want it bright", seen)
	}
	if far := wire.Within(edge, 100).Luminance(); far > seen/2 {
		t.Errorf("seen wide the edge is %v, want under half of %v", far, seen)
	}
}

// TestATextureWithAWideFootprintIsNotPaintedAsItAlwaysWas
//
//	tests: Dusted.Within
//	behaviour: a texture asked with a wide footprint is not as At paints it at every point
//	anti-test of: TestATextureWithNoFootprintIsPaintedAsItAlwaysWas
//	added: 2026-12-10
func TestATextureWithAWideFootprintIsNotPaintedAsItAlwaysWas(t *testing.T) {
	dusted := Dusted{Rock: maths.Grey(0.8), Dust: maths.Grey(0.4), Share: 0.5,
		Patch: 1, Seed: 3}
	for _, p := range bandPoints() {
		if dusted.Within(p, 10) != dusted.At(p) {
			return
		}
	}
	t.Error("a wide pixel saw every point as a lone ray does")
}
