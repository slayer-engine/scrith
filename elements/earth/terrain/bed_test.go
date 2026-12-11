package terrain

import (
	"math"
	"testing"
)

// the shelf the tests lay: a sea half a metre over the model's flat face,
// samples five metres apart
const (
	testLevel = 0.5 // picked: the study's sea
	testStep  = 5   // picked: the study's step
)

// laidWindow is a window of across by down samples, testStep apart, each
// height from its column and row.
func laidWindow(t *testing.T, across, down int,
	height func(column, row int) float64) Window {
	t.Helper()
	window, err := BuildWindow(0, 0, across, down, testStep,
		func(column, row int) (float64, error) {
			return height(column, row), nil
		})
	if err != nil {
		t.Fatal(err)
	}
	return window
}

// shore is six samples by two: land in the first column, two metres up,
// and the model's sea at nought past it.
func shore(t *testing.T) Window {
	t.Helper()
	return laidWindow(t, 6, 2, func(column, _ int) float64 {
		if column == 0 {
			return 2
		}
		return 0
	})
}

// near is whether two heights agree to a nanometre.
func near(one, other float64) bool { return math.Abs(one-other) < 1e-9 }

// TestBeddedLaysTheShelfByTheSlopeAndTheDepth
//
//	tests: Window.Bedded
//	behaviour: a drowned height falls by slope times distance from land, never lifts ground, stops at the depth
//	added: 2026-12-02
func TestBeddedLaysTheShelfByTheSlopeAndTheDepth(t *testing.T) {
	for _, row := range []struct {
		name         string
		depth, slope float64
		column, line int
		want         float64
		drowned      int // zero where the row does not count them
	}{
		{"twenty metres out at 0.05 is a metre under the sea", 30, 0.05,
			4, 1, testLevel - 1, 10},
		{"five metres out the face is kept, not lifted", 30, 0.05,
			1, 0, 0, 10},
		{"the foot of the shelf is held at the depth", 2, 1,
			5, 0, testLevel - 2, 0},
	} { // picked: the rows
		laid, count := shore(t).Bedded(testLevel, row.depth, row.slope)
		if got := laid.At(row.column, row.line); !near(got, row.want) {
			t.Errorf("%s: the shelf is at %g, want %g", row.name, got,
				row.want)
		}
		if laid.At(0, 0) != 2 {
			t.Errorf("%s: the land is at %g, want 2", row.name,
				laid.At(0, 0))
		}
		if row.drowned != 0 && count != row.drowned {
			t.Errorf("%s: %d were laid, want %d", row.name, count,
				row.drowned)
		}
	}
}

// TestBeddedLaysALoneIslandsShelfByStraightDistance
//
//	tests: Window.Bedded
//	behaviour: a lone island's shelf falls the same every way, by straight distance
//	added: 2026-12-02
func TestBeddedLaysALoneIslandsShelfByStraightDistance(t *testing.T) {
	laid := loneIslandShelf(t)
	for _, place := range [][2]int{{6, 3}, {3, 0}, {5, 5}, {0, 0}, {6, 6}} {
		away := testStep * math.Hypot(float64(place[0]-3),
			float64(place[1]-3))
		want := testLevel - loneIslandSlope*away
		if got := laid.At(place[0], place[1]); !near(got, want) {
			t.Errorf("at %v the shelf is at %g, want %g", place, got, want)
		}
	}
}

// loneIslandSlope is the slope a lone island's shelf falls by. Picked.
const loneIslandSlope = 0.1

// loneIslandShelf is the shelf laid round an island of one cell in a
// level sea, seven cells across.
func loneIslandShelf(t *testing.T) Window {
	t.Helper()
	island := laidWindow(t, 7, 7, func(column, row int) float64 {
		if column == 3 && row == 3 {
			return 10
		}
		return 0
	})
	laid, _ := island.Bedded(testLevel, 30, loneIslandSlope) // picked
	return laid
}

// TestBeddedDoesNotLayALoneIslandsShelfByStepsAlongTheRows
//
//	tests: Window.Bedded
//	behaviour: a lone island's shelf at a diagonal is not laid by the steps along columns and rows
//	anti-test of: TestBeddedLaysALoneIslandsShelfByStraightDistance
//	added: 2026-12-10
func TestBeddedDoesNotLayALoneIslandsShelfByStepsAlongTheRows(t *testing.T) {
	laid := loneIslandShelf(t)
	bySteps := testLevel - loneIslandSlope*testStep*4 // two columns and two rows
	if got := laid.At(5, 5); near(got, bySteps) {
		t.Errorf("the diagonal shelf is at %g, the by-steps %g", got, bySteps)
	}
}

// TestBeddedLaysASeaWithNoLandAtTheDepth
//
//	tests: Window.Bedded
//	behaviour: a window with no land is all at the depth
//	anti-test of: TestBeddedLaysTheShelfByTheSlopeAndTheDepth
//	added: 2026-12-02
func TestBeddedLaysASeaWithNoLandAtTheDepth(t *testing.T) {
	sea := laidWindow(t, 4, 3, func(int, int) float64 { return 0 })
	laid, count := sea.Bedded(testLevel, 30, 0.05) // picked
	if got := laid.At(2, 1); !near(got, testLevel-30) || count != 12 {
		t.Errorf("the sea is at %g with %d laid, want -29.5 and 12", got,
			count)
	}
}

// TestBeddedLeavesTheWindowItCameFrom
//
//	tests: Window.Bedded
//	behaviour: the window bedded is a copy; the original keeps its heights
//	anti-test of: TestBeddedLaysTheShelfByTheSlopeAndTheDepth
//	added: 2026-12-02
func TestBeddedLeavesTheWindowItCameFrom(t *testing.T) {
	window := shore(t)
	window.Bedded(testLevel, 30, 1) // picked
	if got := window.At(5, 0); got != 0 {
		t.Errorf("the window's last height became %g", got)
	}
}

// TestBeddedLaysNoneForADepthOrSlopeThatIsNotOne
//
//	tests: Window.Bedded
//	behaviour: a depth or slope of nought, below it or without end lays none
//	anti-test of: TestBeddedLaysTheShelfByTheSlopeAndTheDepth
//	added: 2026-12-02
func TestBeddedLaysNoneForADepthOrSlopeThatIsNotOne(t *testing.T) {
	for _, bad := range []float64{0, -1, math.Inf(1), math.NaN()} {
		for _, pair := range [][2]float64{{bad, 0.05}, {30, bad}} {
			laid, count := shore(t).Bedded(testLevel, pair[0], pair[1])
			if count != 0 || laid.At(5, 0) != 0 {
				t.Errorf("depth %g, slope %g laid %d heights", pair[0],
					pair[1], count)
			}
		}
	}
}
