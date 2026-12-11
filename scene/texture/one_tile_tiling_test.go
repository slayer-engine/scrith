package texture

import (
	"testing"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/maths/hexes"
	hexmocks "github.com/slayer-engine/scrith/maths/hexes/mocks"
	"github.com/slayer-engine/scrith/scene/texture/mocks"
	"go.uber.org/mock/gomock"
)

// oneTileColumn is the column of the one tile the tests' tiling names.
const oneTileColumn = 7

// oneTile is a generated mock of a tiling of a single tile whose spacing is a
// number the test sets, so a line's width and weight can be worked by hand.
// It names the tile for every point and numbers it by its column. The edge
// is not set: a test that means the edge to be asked says how far it is, and
// one that does not is failed by the mock if it is asked.
func oneTile(t *testing.T, spacing float64) *hexmocks.MockTiling {
	t.Helper()
	tiling := hexmocks.NewMockTiling(gomock.NewController(t))
	tiling.EXPECT().Nearest(gomock.Any()).
		Return(hexes.Tile{Column: oneTileColumn}).AnyTimes()
	tiling.EXPECT().ID(gomock.Any()).DoAndReturn(
		func(tile hexes.Tile) int64 { return int64(tile.Column) }).AnyTimes()
	tiling.EXPECT().Spacing().Return(spacing).AnyTimes()
	return tiling
}

// oneTileEdge is oneTile whose every point is the distance given from the
// tile's edge, asked as often as the texture likes.
func oneTileEdge(t *testing.T, spacing, edge float64) *hexmocks.MockTiling {
	t.Helper()
	tiling := oneTile(t, spacing)
	tiling.EXPECT().Edge(gomock.Any(), gomock.Any()).Return(edge).AnyTimes()
	return tiling
}

// flatPaint is a generated mock painter that paints every tile one light.
func flatPaint(t *testing.T, light maths.Light) *mocks.MockPainter {
	t.Helper()
	painter := mocks.NewMockPainter(gomock.NewController(t))
	painter.EXPECT().Paint(gomock.Any()).Return(light).AnyTimes()
	return painter
}
