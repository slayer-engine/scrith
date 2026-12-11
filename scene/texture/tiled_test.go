package texture

import (
	"testing"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/maths/hexes"
	"github.com/slayer-engine/scrith/scene/texture/mocks"
	"go.uber.org/mock/gomock"
)

// byID is a generated mock painter that paints a tile by its id, so a check
// knows what to expect, and the light the painting works out for a tile.
func byID(t *testing.T, tl hexes.Tiling) (*mocks.MockPainter, func(hexes.Tile) maths.Light) {
	t.Helper()
	paint := func(tile hexes.Tile) maths.Light {
		return maths.Grey(float64(tl.ID(tile)%7) / 7)
	}
	painter := mocks.NewMockPainter(gomock.NewController(t))
	painter.EXPECT().Paint(gomock.Any()).DoAndReturn(paint).AnyTimes()
	return painter, paint
}

// TestTiledPaintsByTileAndLinesTheEdges
//
//	tests: Tiled.At
//	behaviour: a tiled surface asks its painter for every tile and darkens the edges by the lines
//	anti-test of: TestTiledNoPainterIsBlack
//	added: 2026-11-01
func TestTiledPaintsByTileAndLinesTheEdges(t *testing.T) {
	tl := hexes.Sphere{Splits: 3}
	painter, paint := byID(t, tl)
	td := Tiled{Tiling: tl, Paints: painter, Lines: 0.5}
	for _, tile := range tl.Tiles() {
		c := tl.Centre(tile)
		if got, want := td.At(c), paint(tile); got != want {
			t.Fatalf("tile %v: %v, want %v", tile, got, want)
		}
	}
	tile := tl.Nearest(maths.V(0.1, 0.9, 0.2))
	nb := tl.Centre(tl.Neighbours(tile)[0])
	mid := tl.Centre(tile).Add(nb).Unit()
	if td.At(mid) != paint(tl.Nearest(mid)).Scale(0.5) {
		t.Fatalf("on the edge, %v", td.At(mid))
	}
}

// TestTiledNoPainterIsBlack
//
//	tests: Tiled.At
//	behaviour: with no painter every tile is black
//	anti-test of: TestTiledPaintsByTileAndLinesTheEdges
//	added: 2026-11-01
func TestTiledNoPainterIsBlack(t *testing.T) {
	if got := (Tiled{}).At(maths.Up); got != (maths.Light{}) {
		t.Fatalf("no painter gave %v", got)
	}
}
