package terrain

import (
	"math"
	"testing"
)

// riseTolerance is how near a worked rise must come, in metres a metre;
// picked, far under any steepness a stand would say.
const riseTolerance = 1e-12

// planeWindow is three by three points a metre apart on a plane that
// rises east by one share of a metre in each metre and south by another.
func planeWindow(east, south float64) Window {
	window := Window{step: 1, across: 3, down: 3}
	for down := range 3 {
		for across := range 3 {
			window.heights = append(window.heights,
				east*float64(across)+south*float64(down))
		}
	}
	return window
}

// TestARiseIsTheTwoSlopesTakenTogether
//
//	tests: Window.Rise
//	behaviour: the rise is the two slopes taken together, the same climbing or falling, and nought on level ground
//	added: 2026-11-20
func TestARiseIsTheTwoSlopesTakenTogether(t *testing.T) {
	for _, plane := range []struct {
		name        string
		east, south float64
		points      [][2]int
		want        float64
	}{
		{"a 0.3 and 0.4 plane", 0.3, 0.4,
			[][2]int{{1, 1}, {0, 0}, {2, 2}, {0, 2}}, 0.5},
		{"ground climbing 0.6", 0.6, 0, [][2]int{{1, 1}}, 0.6},
		{"ground falling 0.6", -0.6, 0, [][2]int{{1, 1}}, 0.6},
		{"level ground", 0, 0, [][2]int{{1, 1}}, 0},
	} { // picked: the planes
		window := planeWindow(plane.east, plane.south)
		for _, point := range plane.points {
			got := window.Rise(point[0], point[1])
			if math.Abs(got-plane.want) > riseTolerance {
				t.Errorf("%s at %v the rise is %v, not %v", plane.name,
					point, got, plane.want)
			}
		}
	}
}

// TestARiseIsNotEitherSlopeAloneNorTheirSum
//
//	tests: Window.Rise
//	behaviour: a 0.3 and 0.4 plane rises neither 0.3, 0.4 nor 0.7
//	anti-test of: TestARiseIsTheTwoSlopesTakenTogether
//	added: 2026-12-10
func TestARiseIsNotEitherSlopeAloneNorTheirSum(t *testing.T) {
	got := planeWindow(0.3, 0.4).Rise(1, 1)
	for _, wrong := range []float64{0.3, 0.4, 0.7} {
		if math.Abs(got-wrong) < riseTolerance {
			t.Errorf("the rise is %v, which is %v", got, wrong)
		}
	}
}
