package sky_test

import (
	"math"
	"slices"
	"testing"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/scene/sky"
	"github.com/slayer-engine/scrith/scene/sky/skymock"
	"go.uber.org/mock/gomock"
)

// lopsidedLight is the light of a sky that is different every way: red to
// the east, green overhead, blue to the north.
func lopsidedLight(toward maths.Vec) maths.Light {
	toward = toward.Unit()
	return maths.RGB(0.5+0.5*toward.X, 0.5+0.5*toward.Y,
		0.5-0.5*toward.Z)
}

// lopsided is a generated sky that gives lopsidedLight every way.
func lopsided(t *testing.T) *skymock.MockSky {
	t.Helper()
	mock := skymock.NewMockSky(gomock.NewController(t))
	mock.EXPECT().Light(gomock.Any()).DoAndReturn(lopsidedLight).AnyTimes()
	return mock
}

// flat is a generated sky of one light every way.
func flat(t *testing.T, light maths.Light) *skymock.MockSky {
	t.Helper()
	mock := skymock.NewMockSky(gomock.NewController(t))
	mock.EXPECT().Light(gomock.Any()).Return(light).AnyTimes()
	return mock
}

// TestTheTableReadsTheSkyTheWayItLies
//
//	tests: Table.Light
//	behaviour: the table gives a smooth sky back as it lies, east red and overhead green, within a hundredth
//	added: 2026-12-07
//
// The sky has east red, west not, overhead green, north blue, south not,
// and every way between within a hundredth, so a table mirrored, turned
// or transposed is caught.
func TestTheTableReadsTheSkyTheWayItLies(t *testing.T) {
	table := sky.NewTable(lopsided(t))
	ways := []maths.Vec{maths.V(1, 0, 0), maths.V(-1, 0, 0),
		maths.V(0, 1, 0), maths.V(0, 0, -1), maths.V(0, 0, 1),
		maths.V(0.3, 0.5, -0.8), maths.V(-0.6, 0.2, 0.4),
		maths.V(0.1, -0.7, 0.2)}
	for _, way := range ways {
		got, want := table.Light(way), lopsidedLight(way)
		for _, pair := range [][2]float64{{got.R, want.R},
			{got.G, want.G}, {got.B, want.B}} {
			if !(math.Abs(pair[0]-pair[1]) <= 0.01) {
				t.Errorf("toward %v the table gives %v, the sky %v", way,
					got, want)
				break
			}
		}
	}
}

// TestNoSkyIsDark
//
//	tests: Table.Light
//	behaviour: a table of no sky is dark every way
//	anti-test of: TestTheTableReadsTheSkyTheWayItLies
//	added: 2026-12-07
func TestNoSkyIsDark(t *testing.T) {
	table := sky.NewTable(nil)
	if got := table.Light(maths.V(0.2, 0.9, 0.1)); got != (maths.Light{}) {
		t.Errorf("no sky gives %v", got)
	}
}

// TestCellsAreRowByRowFromNadirAndEveryCellOfAFlatSky
//
//	tests: Table.Cells
//	behaviour: the cells run row by row from the nadir, and a flat sky fills each with its one light
//	added: 2026-12-07
//
// The cells are the table's size, row by row from nadir to zenith and
// column by column from negative z toward x.
func TestCellsAreRowByRowFromNadirAndEveryCellOfAFlatSky(t *testing.T) {
	want := maths.Light{R: 0.25, G: 0.5, B: 1}
	const rows, columns = 33, 64
	table := sky.NewTable(flat(t, want))
	cells := slices.Collect(table.Cells())
	if len(cells) != rows*columns || table.CellCount() != len(cells) {
		t.Fatalf("the table has %d cells, want %d", len(cells),
			rows*columns)
	}
	for place, got := range cells {
		if math.Abs(got.R-want.R) > 1e-12 || math.Abs(got.G-want.G) > 1e-12 ||
			math.Abs(got.B-want.B) > 1e-12 {
			t.Fatalf("cell %d is %v, want %v", place, got, want)
		}
	}
	cells = slices.Collect(sky.NewTable(lopsided(t)).Cells())
	nadir, zenith := cells[0], cells[(rows-1)*columns]
	if nadir.G > 0.01 || zenith.G < 0.99 {
		t.Errorf("green is %v at the nadir and %v at the zenith, want "+
			"about 0 and 1", nadir.G, zenith.G)
	}
	middle := (rows - 1) / 2 * columns
	east, west := cells[middle+columns/4],
		cells[middle+3*columns/4]
	if east.R < 0.99 || west.R > 0.01 {
		t.Errorf("red is %v east and %v west at the horizon, want about 1 "+
			"and 0", east.R, west.R)
	}
}
