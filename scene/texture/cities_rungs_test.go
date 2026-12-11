package texture

import (
	"math"
	"testing"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/maths/hexes"
	hexmocks "github.com/slayer-engine/scrith/maths/hexes/mocks"
	"go.uber.org/mock/gomock"
)

// rungSpec is what one rung of a made-up tiling says: how far apart its
// middles are, how far from an edge every point is, which tile it names
// for any point, where each tile's middle is, and which tiles each one
// touches.
//
// the numbers are the test's own, so a city's share and its light can be
// worked by hand.
type rungSpec struct {
	spacing float64
	edge    float64
	nearest int
	centres map[int]maths.Vec
	around  map[int][]int
}

// rungsOf is a chain of generated mock tilings, one for each rungSpec, and
// the chain's first: the world's tiling, whose Finer is the next, and so
// down. Each mock answers by its spec for the methods Cities asks. A method
// not set here, and anything asked of a rung past the last, fail the test, so
// a test learns at once when the texture asks for more than the spec says.
func rungsOf(t *testing.T, specs []rungSpec) hexes.Tiling {
	t.Helper()
	return rungChain(t, specs)[0]
}

// rungChain is the mocks rungsOf chains, each as the mock it is, so a test
// can say which rung a tiling is.
func rungChain(t *testing.T, specs []rungSpec) []*hexmocks.MockTiling {
	t.Helper()
	ctrl := gomock.NewController(t)
	chain := make([]*hexmocks.MockTiling, len(specs))
	for at, spec := range specs {
		tiling := hexmocks.NewMockTiling(ctrl)
		tiling.EXPECT().Nearest(gomock.Any()).
			Return(hexes.Tile{Column: spec.nearest}).AnyTimes()
		tiling.EXPECT().Centre(gomock.Any()).DoAndReturn(
			func(tile hexes.Tile) maths.Vec { return spec.centres[tile.Column] }).AnyTimes()
		tiling.EXPECT().Edge(gomock.Any(), gomock.Any()).Return(spec.edge).AnyTimes()
		tiling.EXPECT().ID(gomock.Any()).DoAndReturn(
			func(tile hexes.Tile) int64 { return int64(tile.Column) }).AnyTimes()
		tiling.EXPECT().Spacing().Return(spec.spacing).AnyTimes()
		tiling.EXPECT().Neighbours(gomock.Any()).DoAndReturn(
			func(tile hexes.Tile) []hexes.Tile {
				var out []hexes.Tile
				for _, column := range spec.around[tile.Column] {
					out = append(out, hexes.Tile{Column: column})
				}
				return out
			}).AnyTimes()
		chain[at] = tiling
	}
	for at, tiling := range chain {
		if at+1 < len(chain) {
			tiling.EXPECT().Finer().Return(chain[at+1]).AnyTimes()
			continue
		}
		tiling.EXPECT().Finer().Return(hexmocks.NewMockTiling(ctrl)).AnyTimes()
	}
	return chain
}

// the places the cities tests stand on, all unit vectors. heart is a metro's
// middle, 6/13 from the direction (3, 4, 12)/13 that a point of (0.3, 0.4, 1.2)
// looks toward: the difference of the two is (6/13, 0, 0).
//
// deep is a middle at sea, since a middle is land when its Z is not below zero.
// town is a fine tile's middle at 35 degrees of latitude, where the weight is
// one (it is the bell's own height).
var (
	heart = maths.V(-3.0/13, 4.0/13, 12.0/13)
	deep  = maths.V(0.6, 0, -0.8)
	town  = maths.V(math.Cos(35*maths.Degree), math.Sin(35*maths.Degree), 0)
)

// inland is land by the Z of a middle, as the specs above say.
func inland(point maths.Vec) bool { return point.Z >= 0 }

// junk is a rung the test never means to be asked about: if it is, the
// numbers say so at once.
var junk = rungSpec{spacing: 99, edge: 99, nearest: 999}
