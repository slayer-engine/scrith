package wake

import (
	"math"
	"testing"

	"github.com/slayer-engine/scrith/maths"
)

// rippled is a window of a wave of a length in samples, running aslant,
// as heights and as the wave itself.
func rippled(length float64) (*Window, []float64,
	func(ahead, across float64) float64) {
	const count = 128
	window := &Window{Aft: -3, Port: 2, Step: 0.5, Ahead: count,
		Across: count}
	turn := 2 * math.Pi / (length * window.Step)
	wave := func(ahead, across float64) float64 {
		return math.Sin(turn * (0.8*ahead + 0.6*across))
	}
	heights := make([]float64, count*count)
	for index := range heights {
		heights[index] = wave(
			window.Aft+float64(index%count)*window.Step,
			window.Port+float64(index/count)*window.Step)
	}
	return window, heights, wave
}

// packed puts heights in a window as its spline's weights.
func packed(window *Window, heights []float64) {
	window.Weights = make([]float32, len(heights))
	for index, height := range heights {
		window.Weights[index] = float32(height)
	}
}

// strayed is the most a window's reading is from a wave, and its climb from
// the wave's own, over places in its middle and between its samples.
func strayed(window *Window, wave func(ahead, across float64) float64) (
	height, climb float64) {
	const reach = 1e-4
	for index := range 400 {
		ahead := window.Aft + window.Step*(40+0.13*float64(index))
		across := window.Port + window.Step*(40+0.117*float64(index))
		got := window.rise(ahead, across)
		height = math.Max(height, math.Abs(got.Height-wave(ahead, across)))
		up := (wave(ahead+reach, across) - wave(ahead-reach, across)) /
			(2 * reach)
		side := (wave(ahead, across+reach) - wave(ahead, across-reach)) /
			(2 * reach)
		climb = math.Max(climb, math.Hypot(got.Ahead-up, got.Across-side))
	}
	return height, climb
}

// TestSplinePassesThroughAWaveOfEightSamples
//
//	tests: weighed, weighedDown, splineAt, Window.rise
//	behaviour: height is within a thousandth and slope a hundredth of the wave
//	anti-test of: TestWeightsReadAsHeightsSmoothTheWave
//	added: 2026-12-23
func TestSplinePassesThroughAWaveOfEightSamples(t *testing.T) {
	window, heights, wave := rippled(8)
	weighed(heights, window.Ahead, window.Across)
	packed(window, heights)
	steepest := 2 * math.Pi / (8 * window.Step)
	height, climb := strayed(window, wave)
	if height > 2e-3 || climb > 1e-2*steepest {
		t.Fatalf("height off by %.4g and slope by %.4g of %.4g", height,
			climb, steepest)
	}
}

// TestSplineOfAGridThatEndsHighDoesNotRing
//
//	tests: weighed, weighedDown, added
//	behaviour: a grid of one height everywhere has weights of that height
//	anti-test of: TestSplineTurnsWithItsGridsEdge
//	added: 2026-12-23
func TestSplineOfAGridThatEndsHighDoesNotRing(t *testing.T) {
	heights := make([]float64, 40*50)
	for index := range heights {
		heights[index] = 0.7
	}
	weighed(heights, 40, 50)
	for index, weight := range heights {
		if math.Abs(weight-0.7) > 1e-12 {
			t.Fatalf("weight %d is %v", index, weight)
		}
	}
}

// TestSplineTurnsWithItsGridsEdge
//
//	tests: weighed
//	behaviour: a grid that falls away at one corner has other weights there
//	anti-test of: TestSplineOfAGridThatEndsHighDoesNotRing
//	added: 2026-12-23
func TestSplineTurnsWithItsGridsEdge(t *testing.T) {
	heights := make([]float64, 40*50)
	heights[0] = 0.7
	weighed(heights, 40, 50)
	// a lone sample at a mirrored edge weighs 3/(2+pole), the root of
	// three, each way
	if want := 0.7 * 3; math.Abs(heights[0]-want) > 1e-12 {
		t.Fatalf("the corner's weight is %v, not %v", heights[0], want)
	}
}

// TestWeightsReadAsHeightsSmoothTheWave
//
//	tests: weighed, Window.rise
//	behaviour: heights not turned into weights are read a tenth too low
//	anti-test of: TestSplinePassesThroughAWaveOfEightSamples
//	added: 2026-12-23
func TestWeightsReadAsHeightsSmoothTheWave(t *testing.T) {
	window, heights, wave := rippled(8)
	packed(window, heights)
	if height, _ := strayed(window, wave); height < 0.05 {
		t.Fatalf("raw heights read within %.4g of the wave", height)
	}
}

// TestWindowsStandRoundTheBody
//
//	tests: windowsOver, windowOver, samples
//	behaviour: each window holds the body, four times coarser than the next
//	anti-test of: TestWindowsOfASmallBodyAreNoFinerThanTheLeastStep
//	added: 2026-12-23
func TestWindowsStandRoundTheBody(t *testing.T) {
	wet := maths.NewBox(maths.V(-25, -4, -3), maths.V(15, 0, 3))
	windows := windowsOver(wet)
	if len(windows) != len(nested)+1 {
		t.Fatalf("%d windows", len(windows))
	}
	for index, window := range windows {
		fore := window.Aft + window.Step*float64(window.Ahead)
		starboard := window.Port + window.Step*float64(window.Across)
		if window.Aft > wet.Min.X-40+1e-9 || fore < wet.Max.X+20-1e-9 ||
			window.Port > wet.Min.Z-3 || starboard < wet.Max.Z+3 {
			t.Errorf("window %d runs %.1f to %.1f and %.1f to %.1f", index,
				window.Aft, fore, window.Port, starboard)
		}
		if index > 0 && math.Abs(windows[index-1].Step/window.Step-4) >
			1e-9 {
			t.Errorf("window %d is stepped %v after %v", index,
				window.Step, windows[index-1].Step)
		}
	}
	if finest := windows[2].Step; math.Abs(finest-100.0/2048) > 1e-12 {
		t.Errorf("the finest step is %v", finest)
	}
}

// TestWindowsOfASmallBodyAreNoFinerThanTheLeastStep
//
//	tests: windowsOver, samples
//	behaviour: a swimmer's windows step two centimetres and hold few samples
//	anti-test of: TestWindowsStandRoundTheBody
//	added: 2026-12-23
func TestWindowsOfASmallBodyAreNoFinerThanTheLeastStep(t *testing.T) {
	windows := windowsOver(maths.NewBox(maths.V(-1, -0.5, -0.2),
		maths.V(1, 0, 0.2)))
	finest := windows[len(windows)-1]
	if finest.Step != leastStep || finest.Ahead != 256 ||
		finest.Across != leastSamples {
		t.Fatalf("stepped %v, %d by %d", finest.Step, finest.Ahead,
			finest.Across)
	}
}

// TestWindowComesInWithoutAStep
//
//	tests: eased, Window.shown, Window.laid
//	behaviour: over its border a window's slope is its height's own change
//	anti-test of: TestWindowShowsNothingBeyondItsEdge
//	added: 2026-12-23
func TestWindowComesInWithoutAStep(t *testing.T) {
	window, heights, _ := rippled(16)
	weighed(heights, window.Ahead, window.Across)
	packed(window, heights)
	const reach = 1e-5
	under := Rise{Height: 0.4}
	for index := range 640 {
		ahead := window.Aft + window.Step*0.2*float64(index)
		across := window.Port + window.Step*(0.3+0.19*float64(index))
		laid := func(ahead, across float64) Rise {
			return window.laid(under, ahead, across, 0)
		}
		got := laid(ahead, across)
		up := (laid(ahead+reach, across).Height -
			laid(ahead-reach, across).Height) / (2 * reach)
		side := (laid(ahead, across+reach).Height -
			laid(ahead, across-reach).Height) / (2 * reach)
		if math.Hypot(got.Ahead-up, got.Across-side) > 1e-3 {
			t.Fatalf("at %.2f, %.2f the slope is %.5f, %.5f and the "+
				"height climbs %.5f, %.5f", ahead, across, got.Ahead,
				got.Across, up, side)
		}
	}
}

// TestWindowShowsNothingBeyondItsEdge
//
//	tests: eased, Window.laid
//	behaviour: outside a window what is under it shows, unchanged
//	anti-test of: TestWindowComesInWithoutAStep
//	added: 2026-12-23
func TestWindowShowsNothingBeyondItsEdge(t *testing.T) {
	window, heights, _ := rippled(16)
	packed(window, heights)
	under := Rise{Height: 0.4, Ahead: 0.1, Across: -0.2}
	for _, place := range [][2]float64{{-50, 20}, {90, 20}, {20, -50},
		{20, 90}} {
		if got := window.laid(under, place[0], place[1], 0); got != under {
			t.Errorf("at %v the water is %v", place, got)
		}
	}
}

// TestWindowIsLeftOutForAPixelTooWideForIt
//
//	tests: Window.sharp, Window.laid
//	behaviour: a pixel two steps wide sees only what is under the window
//	anti-test of: TestWindowIsWholeForAPixelOfOneStep
//	added: 2026-12-23
func TestWindowIsLeftOutForAPixelTooWideForIt(t *testing.T) {
	window, heights, _ := rippled(16)
	packed(window, heights)
	under := Rise{Height: 0.4, Ahead: 0.1, Across: -0.2}
	got := window.laid(under, 30, 30, 2*window.Step)
	if got != under {
		t.Fatalf("a wide pixel sees %+v", got)
	}
}

// TestWindowIsWholeForAPixelOfOneStep
//
//	tests: Window.sharp, Window.laid
//	behaviour: at one step it is whole, and between one and two it is part
//	anti-test of: TestWindowIsLeftOutForAPixelTooWideForIt
//	added: 2026-12-23
func TestWindowIsWholeForAPixelOfOneStep(t *testing.T) {
	window, heights, _ := rippled(16)
	packed(window, heights)
	under := Rise{Height: 0.4}
	whole := window.laid(under, 30, 30, 0)
	if got := window.laid(under, 30, 30, window.Step); got != whole {
		t.Errorf("a pixel of one step sees %+v, not %+v", got, whole)
	}
	half := window.laid(under, 30, 30, 1.5*window.Step)
	if want := (whole.Height + 0.4) / 2; math.Abs(half.Height-want) >
		1e-12 {
		t.Errorf("a pixel between sees %.5f, not %.5f", half.Height, want)
	}
}
