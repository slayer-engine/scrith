package skyglow

import (
	"math"
	"runtime"
	"strings"
	"testing"

	"github.com/slayer-engine/scrith/maths"
)

// TestSummaryNamesWhatWasSolved
//
//	tests: Report.Summary
//	behaviour: the line carries the counts, the grid, each order's share
//	anti-test of: TestSummaryOfOneOrderHasNoSeparator
//	added: 2026-12-10
func TestSummaryNamesWhatWasSolved(t *testing.T) {
	report := Report{Nodes: [3]int{4, 3, 2}, Spacing: [3]float64{10, 5, 2.5},
		Sources: 7, Traced: 2, Shares: []float64{0.7, 0.3}, Tail: 0.05,
		Peak: maths.RGB(1, 2, 3)}
	line := report.Summary()
	for _, part := range []string{"7 sources (2 scattered", "4x3x2 nodes",
		"10.0 by 5.0 by 2.5 m", "shares by order 0.700 0.300,",
		"tail 0.050", "peak mean radiance 1 2 3"} {
		if !strings.Contains(line, part) {
			t.Errorf("%q is not in %q", part, line)
		}
	}
}

// TestSummaryOfOneOrderHasNoSeparator
//
//	tests: Report.Summary
//	behaviour: a single order is written alone, with no space after it
//	anti-test of: TestSummaryNamesWhatWasSolved
//	added: 2026-12-10
func TestSummaryOfOneOrderHasNoSeparator(t *testing.T) {
	line := (Report{Shares: []float64{1}}).Summary()
	if !strings.Contains(line, "shares by order 1.000,") {
		t.Errorf("one order written as %q", line)
	}
}

// TestTheTestsOptionsAreNotTheDefaults
//
//	tests: DefaultOptions
//	behaviour: the coarse grid and short series the tests solve with are not the defaults a run gets
//	anti-test of: TestDefaultOptionsUseEveryProcessor
//	added: 2026-12-10
func TestTheTestsOptionsAreNotTheDefaults(t *testing.T) {
	if testOptions() == DefaultOptions() {
		t.Error("the tests' options are the defaults")
	}
}

// TestDefaultOptionsUseEveryProcessor
//
//	tests: DefaultOptions
//	behaviour: the grid and series are the defaults, on every processor
//	anti-test of: TestTheTestsOptionsAreNotTheDefaults
//	added: 2026-12-10
func TestDefaultOptionsUseEveryProcessor(t *testing.T) {
	got := DefaultOptions()
	want := Options{Nodes: [3]int{defaultAcross, defaultLevels, defaultAcross},
		Orders: defaultOrders, Tolerance: defaultTolerance,
		Workers: runtime.GOMAXPROCS(0)}
	if got != want {
		t.Errorf("options %v, wanted %v", got, want)
	}
}

// TestARegionIsTheSourcesExtentPadded
//
//	tests: RegionAround
//	behaviour: east and south reach past the sources by a unit of depth and up is the air's own height
//	anti-test of: TestARegionOfThinAirIsPaddedByTheCap
//	added: 2026-12-10
func TestARegionIsTheSourcesExtentPadded(t *testing.T) {
	air := Air{Extinction: 1.0 / 500, Base: 10, Depth: 400, Albedo: 0.9}
	region := RegionAround(air, []Source{
		{At: maths.V(0, 3, 0)}, {At: maths.V(100, 3, -300)}})
	if region.Low != maths.V(-500, 10, -800) ||
		region.High != maths.V(600, 410, 500) {
		t.Errorf("region %v", region)
	}
}

// TestARegionOfThinAirIsPaddedByTheCap
//
//	tests: RegionAround
//	behaviour: the padding is held to the cap in air too thin to need more
//	anti-test of: TestARegionIsTheSourcesExtentPadded
//	added: 2026-12-10
func TestARegionOfThinAirIsPaddedByTheCap(t *testing.T) {
	air := Air{Extinction: 1e-6, Depth: 400, Albedo: 0.9}
	region := RegionAround(air, []Source{{At: maths.V(0, 0, 0)}})
	if math.Abs(region.High.X-padCap) > 1e-9 {
		t.Errorf("padded by %v, not %v", region.High.X, padCap)
	}
}

// TestAPathOfNoLengthPointsUp
//
//	tests: reached
//	behaviour: a path of no length reaches the least, pointing up
//	anti-test of: TestALongPathReachesItsLengthAlongItsWay
//	added: 2026-12-10
func TestAPathOfNoLengthPointsUp(t *testing.T) {
	if far, way := reached(maths.V(0, 0, 0), 3); far != 3 || way != maths.Up {
		t.Errorf("reached %v toward %v", far, way)
	}
}

// TestALongPathReachesItsLengthAlongItsWay
//
//	tests: reached
//	behaviour: a path past the least is its own length and unit way
//	anti-test of: TestAPathOfNoLengthPointsUp
//	added: 2026-12-10
func TestALongPathReachesItsLengthAlongItsWay(t *testing.T) {
	far, way := reached(maths.V(0, 0, 10), 3)
	if far != 10 || way != maths.V(0, 0, 1) {
		t.Errorf("reached %v toward %v", far, way)
	}
}

// TestSharesOfAGrowingSeriesLeaveAllOfTheTail
//
//	tests: shares
//	behaviour: orders that do not fall off leave the whole tail unsolved
//	anti-test of: TestSharesOfAFallingSeriesLeaveAPartOfTheTail
//	added: 2026-12-10
func TestSharesOfAGrowingSeriesLeaveAllOfTheTail(t *testing.T) {
	if _, tail := shares([]float64{1, 2}); tail != 1 {
		t.Errorf("tail %v, wanted 1", tail)
	}
}

// TestSharesOfAFallingSeriesLeaveAPartOfTheTail
//
//	tests: shares
//	behaviour: orders that fall off leave the tail their ratio gives
//	anti-test of: TestSharesOfAGrowingSeriesLeaveAllOfTheTail
//	added: 2026-12-10
func TestSharesOfAFallingSeriesLeaveAPartOfTheTail(t *testing.T) {
	_, tail := shares([]float64{4, 2})
	if want := 2.0 / 8; math.Abs(tail-want) > 1e-12 {
		t.Errorf("tail %v, wanted %v", tail, want)
	}
}

// TestBinsOfOtherCellsAreOrderedByCell
//
//	tests: compareKeys
//	behaviour: a bin in a lower cell comes before one in a higher cell, whether or not either is traced
//	anti-test of: TestBinsAreOrderedWithTheTracedLast
//	added: 2026-12-10
func TestBinsOfOtherCellsAreOrderedByCell(t *testing.T) {
	low, high := binKey{x: 1, traced: true}, binKey{x: 2}
	if compareKeys(low, high) != -1 || compareKeys(high, low) != 1 {
		t.Error("the bins are not ordered by their cell first")
	}
}

// TestBinsAreOrderedWithTheTracedLast
//
//	tests: compareKeys
//	behaviour: keys of one cell and class put the traced after the untraced, and a key equals itself
//	anti-test of: TestBinsOfOtherCellsAreOrderedByCell
//	added: 2026-12-10
func TestBinsAreOrderedWithTheTracedLast(t *testing.T) {
	plain, traced := binKey{x: 1}, binKey{x: 1, traced: true}
	if compareKeys(traced, plain) != 1 || compareKeys(plain, traced) != -1 {
		t.Error("the traced bin does not come last")
	}
	if compareKeys(plain, plain) != 0 {
		t.Error("a key is not equal to itself")
	}
}
