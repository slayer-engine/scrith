package sky

import (
	"math"
	"testing"

	"github.com/slayer-engine/scrith/maths"
)

// TestAHugeWayIsShadedLikeItsDirectionWithACompressedHorizon
//
//	tests: Gradient.Light
//	behaviour: a way too long for Unit, 15 degrees up, is the zenith of a gradient compressed to eight degrees
//	added: 2026-12-10
func TestAHugeWayIsShadedLikeItsDirectionWithACompressedHorizon(t *testing.T) {
	horizon, zenith := maths.RGB(0.7, 0.2, 0.05), maths.RGB(0.05, 0.1, 0.25)
	painted := Gradient{Horizon: horizon, Zenith: zenith, ZenithAltitude: 8 * maths.Degree}
	angle := 15 * maths.Degree
	huge := maths.V(1e200*math.Cos(angle), 1e200*math.Sin(angle), 0)
	if got := painted.Light(huge); !near(got, zenith, 1e-9) {
		t.Errorf("a huge way 15 degrees up gives %v, want %v", got, zenith)
	}
}

// TestAHugeWayBelowTheHorizonIsGround
//
//	tests: Gradient.Light
//	behaviour: a way too long for Unit and pointing down is the ground colour
//	anti-test of: TestAHugeWayIsShadedLikeItsDirectionWithACompressedHorizon
//	added: 2026-12-10
func TestAHugeWayBelowTheHorizonIsGround(t *testing.T) {
	ground := maths.RGB(.1, .2, .3)
	painted := Gradient{Ground: ground, Zenith: maths.Grey(1), ZenithAltitude: 8 * maths.Degree}
	if got := painted.Light(maths.V(0, -1e200, 0)); got != ground {
		t.Errorf("a huge way down gives %v, want the ground %v", got, ground)
	}
}

// TestCloudsLeaveAWayAwayFromThemTheBaseSky
//
//	tests: Clouded.Light
//	behaviour: a way far from every puff, though above the horizon, is the base sky's light
//	added: 2026-12-10
func TestCloudsLeaveAWayAwayFromThemTheBaseSky(t *testing.T) {
	base := Gradient{Horizon: maths.RGB(.7, .2, .05), Zenith: maths.RGB(.05, .1, .25)}
	puff := NewPuff(30*maths.Degree, 18*maths.Degree, 6*maths.Degree, 31)
	clouded := Clouded{Base: base, Puffs: []Puff{puff}}
	away := maths.V(-1, .5, 0)
	if got := clouded.Light(away); got != base.Light(away) {
		t.Errorf("a way away from the puff gives %v, want the base %v", got, base.Light(away))
	}
}

// TestCloudsChangeTheLightWhereTheyAre
//
//	tests: Clouded.Light
//	behaviour: toward a puff's middle the light is not the base sky's
//	anti-test of: TestCloudsLeaveAWayAwayFromThemTheBaseSky
//	added: 2026-12-10
func TestCloudsChangeTheLightWhereTheyAre(t *testing.T) {
	base := Gradient{Horizon: maths.RGB(.7, .2, .05), Zenith: maths.RGB(.05, .1, .25)}
	puff := NewPuff(30*maths.Degree, 18*maths.Degree, 6*maths.Degree, 31)
	clouded := Clouded{Base: base, Puffs: []Puff{puff}}
	toward := puff.centre
	if clouded.Light(toward) == base.Light(toward) {
		t.Error("a puff left its own middle unchanged")
	}
}

// TestATableCanBeReadOnlyPartWay
//
//	tests: Table.Cells
//	behaviour: stopping a read of the cells after the first leaves it at one cell
//	added: 2026-12-10
func TestATableCanBeReadOnlyPartWay(t *testing.T) {
	table := NewTable(nil)
	count := 0
	for range table.Cells() {
		count++
		break
	}
	if count != 1 || table.CellCount() <= 1 {
		t.Errorf("read %d of %d cells", count, table.CellCount())
	}
}

// TestATableIsReadToItsEnd
//
//	tests: Table.Cells
//	behaviour: reading every cell yields as many as the table counts
//	anti-test of: TestATableCanBeReadOnlyPartWay
//	added: 2026-12-10
func TestATableIsReadToItsEnd(t *testing.T) {
	table := NewTable(nil)
	count := 0
	for range table.Cells() {
		count++
	}
	if count != table.CellCount() {
		t.Errorf("read %d of %d cells", count, table.CellCount())
	}
}
