package texture

import (
	"testing"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/maths/hexes"
)

var sea, moss = maths.RGB(0.1, 0.3, 0.6), maths.RGB(0.3, 0.5, 0.2)

var hexed = Hexed{Tiling: hexes.Sphere{Splits: 4}, Palette: []maths.Light{sea,
	moss}, Seed: 3, Lines: 0.5}

// TestHexedPaintsEveryTileFromThePalette
//
//	tests: Hexed.At
//	behaviour: every tile is one of the paints, the same at its middle and well inside it, and both paints are used
//	anti-test of: TestHexedEmptyPaletteIsBlack
//	added: 2026-11-01
//
// Every tile is one of the paints, the same at its middle and anywhere
// well inside it, and both paints are used.
func TestHexedPaintsEveryTileFromThePalette(t *testing.T) {
	tl := hexed.Tiling
	seas, mosses := 0, 0
	for _, tile := range tl.Tiles() {
		c := tl.Centre(tile)
		got := hexed.At(c.Scale(3)) // any radius: it is a direction
		switch got {
		case sea:
			seas++
		case moss:
			mosses++
		default:
			t.Fatalf("tile %v is %v, not a paint", tile, got)
		}
		off := c.Add(maths.V(0.002, -0.001, 0.0015)).Unit()
		if tl.Nearest(off) == tile && hexed.At(off) != got {
			t.Fatalf("tile %v changes paint near its middle", tile)
		}
	}
	if seas == 0 || mosses == 0 {
		t.Fatalf("%d sea and %d moss", seas, mosses)
	}
}

// hexedEdge is a point on the edge between a tile and its first neighbour.
func hexedEdge() maths.Vec {
	tl := hexed.Tiling
	tile := tl.Nearest(maths.V(0.2, 0.9, -0.3))
	nb := tl.Neighbours(tile)[0]
	return tl.Centre(tile).Add(tl.Centre(nb)).Unit()
}

// TestHexedDrawsLinesAtEdges
//
//	tests: Hexed.At
//	behaviour: on the edge between two tiles the paint is darkened by the line
//	anti-test of: TestHexedWithNoLinesIsItsPaintAtTheEdge
//	added: 2026-11-01
func TestHexedDrawsLinesAtEdges(t *testing.T) {
	mid := hexedEdge()
	_, paint := hexed.Tile(mid)
	if got := hexed.At(mid); got != paint.Scale(0.5) {
		t.Fatalf("on the edge, %v; the paint is %v", got, paint)
	}
}

// TestHexedWithNoLinesIsItsPaintAtTheEdge
//
//	tests: Hexed.At
//	behaviour: with no lines the paint on the edge between two tiles is not darkened
//	anti-test of: TestHexedDrawsLinesAtEdges
//	added: 2026-12-10
func TestHexedWithNoLinesIsItsPaintAtTheEdge(t *testing.T) {
	mid := hexedEdge()
	_, paint := hexed.Tile(mid)
	plain := hexed
	plain.Lines = 0
	if got := plain.At(mid); got != paint {
		t.Fatalf("with no lines, %v; the paint is %v", got, paint)
	}
}

// TestHexedEmptyPaletteIsBlack
//
//	tests: Hexed.At
//	behaviour: with nothing in the palette every tile is black
//	anti-test of: TestHexedPaintsEveryTileFromThePalette
//	added: 2026-11-01
func TestHexedEmptyPaletteIsBlack(t *testing.T) {
	if got := (Hexed{}).At(maths.Up); got != (maths.Light{}) {
		t.Fatalf("no palette gave %v", got)
	}
}
