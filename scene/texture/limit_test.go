package texture

import (
	"math"
	"testing"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/maths/hexes"
)

// bandPoints are places across a patch of a surface, in units.
func bandPoints() []maths.Vec {
	var points []maths.Vec
	for x := 0; x < 12; x++ {
		for z := 0; z < 12; z++ {
			across := 0.37 * float64(x)
			along := 0.41 * float64(z)
			points = append(points, maths.V(across, 0.1,
				along))
		}
	}
	return points
}

// spread is how far the brightest of a texture's paint is from its
// darkest, in the red, over the points.
func spread(paint func(maths.Vec) maths.Light) (low, high float64) {
	low, high = math.Inf(1), math.Inf(-1)
	for _, p := range bandPoints() {
		low, high = math.Min(low, paint(p).R), math.Max(high, paint(p).R)
	}
	return low, high
}

// bandTolerance is how near its average a far texture must paint, in the
// light's own units.
const bandTolerance = 1e-9

// TestDetailIsAllOfItNearAndFadesBetween
//
//	tests: Detail
//	behaviour: a feature is all shown for a pixel up to half its size, half at three quarters, all with no size
//	anti-test of: TestDetailIsNoneOfItFar
//	added: 2026-11-19
//
// Held in full: a feature is all shown for a pixel up to half its size, half
// shown at three quarters, and all shown if it has no size.
func TestDetailIsAllOfItNearAndFadesBetween(t *testing.T) {
	for _, c := range []struct{ footprint, want float64 }{{0, 1}, {-1, 1},
		{0.05, 1}, {0.5, 1}, {0.75, 0.5}} {
		if got := Detail(c.footprint, 1); math.Abs(got-c.want) > 1e-12 {
			t.Errorf("a pixel of %v on a feature of 1 shows %v, wanted %v",
				c.footprint, got, c.want)
		}
	}
	if Detail(5, 0) != 1 {
		t.Errorf("a feature of no size is all shown")
	}
}

// TestDustedFarAwayIsItsAverage
//
//	tests: Dusted.Within
//	behaviour: dust seen by a pixel wider than its patches is its average, wherever it looks
//	anti-test of: TestDustedNearStillVaries
//	added: 2026-11-19
func TestDustedFarAwayIsItsAverage(t *testing.T) {
	dusted := Dusted{Rock: maths.Grey(0.8), Dust: maths.Grey(0.4), Share: 0.5,
		Patch: 1, Seed: 3}
	average := 0.6
	low, high := spread(func(p maths.Vec) maths.Light {
		return dusted.Within(p, 10)
	})
	if low < average-bandTolerance || high > average+bandTolerance {
		t.Errorf("far away it runs from %v to %v, wanted %v", low, high,
			average)
	}
}

// TestWoodFarAwayIsItsAverage
//
//	tests: Wood.Within
//	behaviour: wood seen by a pixel wider than its rings is the mean of its rings, wherever it looks
//	anti-test of: TestWoodNearStillVaries
//	added: 2026-11-19
func TestWoodFarAwayIsItsAverage(t *testing.T) {
	wood := Wood{Early: maths.Grey(0.8), Late: maths.Grey(0.2), Ring: 0.1,
		LateShare: 0.25}
	// the rings' true mean: a quarter turns late, less half of each of
	// the two soft edges of wood-soft's 0.08, so 0.17 of the ring is late
	average := 0.8 - 0.6*(0.25-0.08)
	low, high := spread(func(p maths.Vec) maths.Light {
		return Sample(wood, p, 5)
	})
	if low < average-bandTolerance || high > average+bandTolerance {
		t.Errorf("far away it runs from %v to %v, wanted %v", low, high,
			average)
	}
}

// TestTiledLinesFadeToAShareOfThePaintFar
//
//	tests: Hexed.Within
//	behaviour: tile lines seen by a pixel ten line widths wide fade to the paint less their share of the surface
//	anti-test of: TestTiledLinesStayNear
//	added: 2026-11-19
//
// Held in full: tile lines seen by a pixel ten line widths wide fade to the
// paint less the share of the surface they cover.
func TestTiledLinesFadeToAShareOfThePaintFar(t *testing.T) {
	tiled := Hexed{Tiling: hexes.Sphere{Splits: 4},
		Palette: []maths.Light{maths.Grey(0.5)}, Lines: 0.8}
	width := Tiled{Tiling: tiled.Tiling, Width: tiled.Width}.width()
	cover := math.Min(1, lineCover*width/tiled.Tiling.Spacing())
	want := 0.5 * (1 - 0.8*cover)
	for _, p := range sphereRing() {
		far := tiled.Within(p, 10*width).R
		if math.Abs(far-want) > bandTolerance {
			t.Fatalf("far away a line is %v, wanted %v", far, want)
		}
	}
}

// sphereRing is points round the unit sphere's equator, close enough
// together that some are on the lines between tiles.
func sphereRing() []maths.Vec {
	var points []maths.Vec
	for step := 0; step < 2000; step++ {
		angle := 2 * math.Pi * float64(step) / 2000
		cosine := math.Cos(angle)
		sine := math.Sin(angle)
		points = append(points, maths.V(cosine, 0, sine))
	}
	return points
}

// TestAWireFarAwayIsTheShareOfTheSurfaceItsLinesCover
//
//	tests: Wire.Within
//	behaviour: a wire seen by a wide pixel is its light times its lines' share; with no tiling, black
//	anti-test of: TestAWireSeenNearIsStillOnItsLines
//	added: 2026-11-19
//
// Held in full: a wire seen by a wide pixel is its light times the share of the
// surface its lines cover, and a wire with no tiling is black.
func TestAWireFarAwayIsTheShareOfTheSurfaceItsLinesCover(t *testing.T) {
	wire := Wire{Tiling: hexes.Sphere{Splits: 4}, Light: maths.Grey(1)}
	want := float64(lineCover) / float64(wireShare)
	for _, p := range sphereRing()[:50] {
		if far := wire.Within(p, 100).R; math.Abs(far-want) > bandTolerance {
			t.Fatalf("far away the wire is %v, wanted %v", far, want)
		}
	}
	if (Wire{}).Within(maths.Vec{}, 1) != (maths.Light{}) {
		t.Errorf("a wire with no tiling is not black")
	}
}

// TestATextureWithNoFootprintIsPaintedAsItAlwaysWas
//
//	tests: Dusted.Within
//	behaviour: a texture asked with no footprint, a lone ray, is as At paints it
//	anti-test of: TestATextureWithAWideFootprintIsNotPaintedAsItAlwaysWas
//	added: 2026-11-19
func TestATextureWithNoFootprintIsPaintedAsItAlwaysWas(t *testing.T) {
	dusted := Dusted{Rock: maths.Grey(0.8), Dust: maths.Grey(0.4), Share: 0.5,
		Patch: 1, Seed: 3}
	for _, p := range bandPoints() {
		if dusted.Within(p, 0) != dusted.At(p) {
			t.Fatalf("a lone ray saw %v, not %v", dusted.Within(p, 0),
				dusted.At(p))
		}
	}
}
