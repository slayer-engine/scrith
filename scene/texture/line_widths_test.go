package texture

import (
	"math"
	"testing"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/maths/hexes"
	"go.uber.org/mock/gomock"
)

// within is whether two numbers are as near as tol. a number that is no
// number is near nothing, so a test that asks it cannot pass on one.
func within(got, want, tol float64) bool { return math.Abs(got-want) <= tol }

// near is whether two lights are the same to a part in a billion.
func near(x, y maths.Light) bool {
	return math.Abs(x.R-y.R) < 1e-9 && math.Abs(x.G-y.G) < 1e-9 &&
		math.Abs(x.B-y.B) < 1e-9
}

// TestATiledLineOfNoWidthIsSixHundredthsOfTheSpacing
//
//	tests: Tiled.At
//	behaviour: a tiled line given no width is six hundredths of the spacing, darkening by Lines' share
//	anti-test of: TestATiledLineOfItsOwnWidthIsThatWidth
//	added: 2026-11-01
//
// A line's width of zero is six hundredths of the spacing. With a spacing of
// one that is 0.06, and a point 0.03 from the edge is half way: Smooth(0, 0.06,
// 0.03) is 0.5, so the line is half there.
//
// with Lines of one the paint is scaled by 1 - 0.5, with Lines of 0.5 by 1 -
// 0.25.
func TestATiledLineOfNoWidthIsSixHundredthsOfTheSpacing(t *testing.T) {
	paint := maths.RGB(0.8, 0.4, 0.2)
	tl := oneTileEdge(t, 1, 0.03)
	if got, want := (Tiled{Tiling: tl, Paints: flatPaint(t, paint), Lines: 1}).At(maths.Up),
		paint.Scale(0.5); !near(got, want) {
		t.Errorf("lines of one: %v, want %v", got, want)
	}
	if got, want := (Tiled{Tiling: tl, Paints: flatPaint(t, paint), Lines: 0.5}).At(maths.Up),
		paint.Scale(0.75); !near(got, want) {
		t.Errorf("lines of a half: %v, want %v", got, want)
	}
}

// TestATiledLineOfItsOwnWidthIsThatWidth
//
//	tests: Tiled.At
//	behaviour: a tiled line given a width uses it as it is, whatever the spacing
//	anti-test of: TestATiledLineOfNoWidthIsSixHundredthsOfTheSpacing
//	added: 2026-11-01
//
// A width of its own is used as it is, whatever the spacing: 0.1 with a
// spacing of 7, and a point 0.05 from the edge is half way again.
func TestATiledLineOfItsOwnWidthIsThatWidth(t *testing.T) {
	paint := maths.RGB(0.8, 0.4, 0.2)
	tl := oneTileEdge(t, 7, 0.05)
	got := (Tiled{Tiling: tl, Paints: flatPaint(t, paint), Lines: 1, Width: 0.1}).At(maths.Up)
	if want := paint.Scale(0.5); !near(got, want) {
		t.Errorf("a width of a tenth: %v, want %v", got, want)
	}
}

// TestATiledSurfaceWithNoLinesNeverAsksTheEdge
//
//	tests: Tiled.At
//	behaviour: a tiled surface with Lines of zero or less is its paint and never asks the tiling for the edge
//	anti-test of: TestATiledSurfaceWithLinesAsksTheEdgeOnce
//	added: 2026-11-01
//
// With no lines the edge is not even asked, and a number less than zero is no
// lines either, not light added at the edge. The mock tiling has no edge to
// give, so it fails the test if the edge is asked.
func TestATiledSurfaceWithNoLinesNeverAsksTheEdge(t *testing.T) {
	paint := maths.RGB(0.8, 0.4, 0.2)
	for _, lines := range []float64{0, -0.5} {
		got := (Tiled{Tiling: oneTile(t, 1), Paints: flatPaint(t, paint), Lines: lines}).At(maths.Up)
		if got != paint {
			t.Errorf("lines of %v: %v, want %v", lines, got, paint)
		}
	}
}

// TestATiledSurfaceWithLinesAsksTheEdgeOnce
//
//	tests: Tiled.At
//	behaviour: a tiled surface with lines asks the tiling for the edge of the tile exactly once
//	anti-test of: TestATiledSurfaceWithNoLinesNeverAsksTheEdge
//	added: 2026-12-10
func TestATiledSurfaceWithLinesAsksTheEdgeOnce(t *testing.T) {
	tl := oneTile(t, 1)
	tl.EXPECT().Edge(gomock.Any(), hexes.Tile{Column: oneTileColumn}).Return(0.0).Times(1)
	paint := maths.RGB(0.8, 0.4, 0.2)
	if got := (Tiled{Tiling: tl, Paints: flatPaint(t, paint), Lines: 1}).At(maths.Up); got == paint {
		t.Errorf("a surface with lines on the edge is not darkened: %v", got)
	}
}

// TestAWireOfNoTilingIsBlack
//
//	tests: Wire.At
//	behaviour: a wire with no tiling gives black
//	anti-test of: TestAWireFadesToNothingAtItsWidth
//	added: 2026-11-01
func TestAWireOfNoTilingIsBlack(t *testing.T) {
	if got := (Wire{Light: maths.Grey(1), Width: 1}).At(maths.Up); got != (maths.Light{}) {
		t.Errorf("a wire with no tiling gave %v", got)
	}
}

// TestAWireOfNoWidthIsATenthOfTheSpacing
//
//	tests: Wire.At
//	behaviour: a wire given no width, or one below zero, is a tenth of the spacing wide
//	anti-test of: TestAWireOfAWidthIsThatWidth
//	added: 2026-11-01
//
// A wire's width of zero, or below it, is a tenth of the spacing: 0.1 with a
// spacing of one, so a point 0.05 from the edge is half way and the line is
// half there.
func TestAWireOfNoWidthIsATenthOfTheSpacing(t *testing.T) {
	lamp := maths.RGB(1, 0.5, 0.25)
	for _, width := range []float64{0, -1} {
		got := (Wire{Tiling: oneTileEdge(t, 1, 0.05), Light: lamp, Width: width}).At(maths.Up)
		if want := lamp.Scale(0.5); !near(got, want) {
			t.Errorf("a width of %v: %v, want %v", width, got, want)
		}
	}
}

// TestAWireOfAWidthIsThatWidth
//
//	tests: Wire.At
//	behaviour: a wire given a width, even as little as one with a spacing of one, uses it
//	anti-test of: TestAWireOfNoWidthIsATenthOfTheSpacing
//	added: 2026-12-10
//
// A width of its own, even one with a spacing of one, is used: a point 0.5
// from the edge is half way in it.
func TestAWireOfAWidthIsThatWidth(t *testing.T) {
	lamp := maths.RGB(1, 0.5, 0.25)
	got := (Wire{Tiling: oneTileEdge(t, 1, 0.5), Light: lamp, Width: 1}).At(maths.Up)
	if want := lamp.Scale(0.5); !near(got, want) {
		t.Errorf("a width of one: %v, want %v", got, want)
	}
}

// TestAWireFadesToNothingAtItsWidth
//
//	tests: Wire.At
//	behaviour: a wire is the whole light on the edge and black from a line's width in from it
//	anti-test of: TestAWireOfNoTilingIsBlack
//	added: 2026-11-01
func TestAWireFadesToNothingAtItsWidth(t *testing.T) {
	lamp := maths.RGB(1, 0.5, 0.25)
	for _, c := range []struct {
		edge float64
		want maths.Light
	}{{0, lamp}, {0.1, maths.Light{}}, {0.3, maths.Light{}}} {
		got := (Wire{Tiling: oneTileEdge(t, 1, c.edge), Light: lamp}).At(maths.Up)
		if !near(got, c.want) {
			t.Errorf("%v in from the edge: %v, want %v", c.edge, got, c.want)
		}
	}
}

// TestHexedWithHalfAWorldIsBlack
//
//	tests: Hexed.Paint, Hexed.Tile
//	behaviour: a hexed surface with a palette and no tiling, or a tiling and no palette, paints a tile black
//	anti-test of: TestHexedPaletteOfOnePaintsEveryTileThatOne
//	added: 2026-11-01
//
// A hexed surface with a palette but no tiling paints a tile black, and
// asks for the tile of nothing, which is none; one with a tiling but no
// palette is black too.
func TestHexedWithHalfAWorldIsBlack(t *testing.T) {
	if got := (Hexed{Palette: []maths.Light{sea}}).Paint(hexes.Tile{Column: 1}); got != (maths.Light{}) {
		t.Errorf("no tiling painted %v", got)
	}
	tile, got := (Hexed{Palette: []maths.Light{sea}}).Tile(maths.Up)
	if tile != (hexes.Tile{}) || got != (maths.Light{}) {
		t.Errorf("no tiling gave the tile %v painted %v", tile, got)
	}
	if got := (Hexed{Tiling: oneTile(t, 1)}).Paint(hexes.Tile{Column: 1}); got != (maths.Light{}) {
		t.Errorf("no palette painted %v", got)
	}
}

// TestHexedPaletteOfOnePaintsEveryTileThatOne
//
//	tests: Hexed.Paint
//	behaviour: a hexed surface with a palette of one and a tiling paints every tile that one, whichever the hash
//	anti-test of: TestHexedWithHalfAWorldIsBlack
//	added: 2026-11-01
func TestHexedPaletteOfOnePaintsEveryTileThatOne(t *testing.T) {
	h := Hexed{Tiling: oneTile(t, 1), Palette: []maths.Light{moss}}
	for i := 0; i < 20; i++ {
		h.Seed = uint64(i)
		if got := h.Paint(hexes.Tile{Column: i}); got != moss {
			t.Fatalf("seed %d tile %d is %v, not the one paint", i, i, got)
		}
	}
}
