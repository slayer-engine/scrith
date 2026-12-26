package wake

import (
	"math"
	"slices"
	"testing"
)

// side is how many samples a side these tests' sheets have, and sheetStep
// how many metres apart.
const side, sheetStep = 96, 0.1

// sheetOf is a sheet whose heights and body are given by column and row.
func sheetOf(height func(column, row int) float64,
	body func(column, row int) bool) *sheet {
	made := &sheet{ahead: side, across: side, step: sheetStep}
	for index := range side * side {
		made.height = append(made.height, height(index%side, index/side))
		made.body = append(made.body, body(index%side, index/side))
	}
	return made
}

// noBody is a sheet's body that stands nowhere.
func noBody(int, int) bool { return false }

// basins is a sheet high on one half of its columns and low on the other.
func basins(column, _ int) float64 {
	if column < side/2 {
		return 1.2
	}
	return 0
}

// leans is the most two samples of water beside each other differ, in metres
// a metre.
func leans(made *sheet) float64 {
	var most float64
	for index := range made.height {
		for _, other := range [...]int{index - 1, index - made.ahead} {
			if other < 0 || index%made.ahead == 0 || made.body[index] ||
				made.body[other] {
				continue
			}
			most = math.Max(most, math.Abs(made.height[index]-
				made.height[other])/made.step)
		}
	}
	return most
}

// total is all of a sheet's heights together.
func total(made *sheet) float64 {
	var sum float64
	for _, height := range made.height {
		sum += height
	}
	return sum
}

// TestSteepWaterRunsDownUntilItCanStand
//
//	tests: sheet.spilled, sheet.run, sheet.runs, sheet.given, sheet.between
//	behaviour: a step over a metre high ends no steeper than 30 degrees
//	anti-test of: TestGentleWaterIsLeftAsItWas
//	added: 2026-12-23
func TestSteepWaterRunsDownUntilItCanStand(t *testing.T) {
	made := sheetOf(basins, noBody)
	before := total(made)
	made.spilled()
	if got := leans(made); got > 1.01*mostLean {
		t.Errorf("it still leans %.4f", got)
	}
	if math.Abs(total(made)-before) > 1e-9*before {
		t.Errorf("%.6f of water became %.6f", before, total(made))
	}
	if got := made.height[side/2*side+5]; math.Abs(got-1.2) > 1e-9 {
		t.Errorf("far up the high side it stands %.4f", got)
	}
}

// TestGentleWaterIsLeftAsItWas
//
//	tests: sheet.spilled, sheet.given
//	behaviour: a wave that leans half a metre a metre is not touched
//	anti-test of: TestSteepWaterRunsDownUntilItCanStand
//	added: 2026-12-23
func TestGentleWaterIsLeftAsItWas(t *testing.T) {
	const turn = 0.25
	made := sheetOf(func(column, _ int) float64 {
		return 0.5 * sheetStep / turn * math.Sin(turn*float64(column))
	}, noBody)
	before := slices.Clone(made.height)
	made.spilled()
	if !slices.Equal(before, made.height) {
		t.Fatal("gentle water was moved")
	}
}

// TestNoWaterRunsThroughABody
//
//	tests: sheet.spilled, sheet.halved, sheet.four
//	behaviour: a wall two samples thick keeps high water from low
//	anti-test of: TestWaterRunsRoundTheEndOfABody
//	added: 2026-12-23
func TestNoWaterRunsThroughABody(t *testing.T) {
	made := sheetOf(basins, func(column, _ int) bool {
		return column == side/2 || column == side/2-1
	})
	before := slices.Clone(made.height)
	made.spilled()
	if !slices.Equal(before, made.height) {
		t.Fatal("water went through a wall")
	}
}

// TestWaterRunsRoundTheEndOfABody
//
//	tests: sheet.spilled, sheet.runs
//	behaviour: past the wall's end it runs down, and far along it stays high
//	anti-test of: TestNoWaterRunsThroughABody
//	added: 2026-12-23
func TestWaterRunsRoundTheEndOfABody(t *testing.T) {
	made := sheetOf(basins, func(column, row int) bool {
		return row > side/2 && (column == side/2 || column == side/2-1)
	})
	made.spilled()
	open, along := 10*side+side/2+3, (side-2)*side+side/2+3
	if made.height[open] < 0.1 {
		t.Errorf("in the open it stands only %.4f", made.height[open])
	}
	if made.height[along] > 0.01 {
		t.Errorf("behind the wall it stands %.4f", made.height[along])
	}
}

// block is a body some thirty samples a side in the middle of a sheet.
func block(column, row int) bool {
	return max(column-side/2, side/2-column, row-side/2, side/2-row) < 16
}

// TestInsideOfABodyIsFilledFromRoundIt
//
//	tests: sheet.filled, sheet.around, sheet.between, sheet.pair
//	behaviour: over a body in sloping water the sheet slopes with the water
//	anti-test of: TestFillingTouchesNoWater
//	added: 2026-12-23
func TestInsideOfABodyIsFilledFromRoundIt(t *testing.T) {
	slope := func(column, row int) float64 {
		return 0.3 + 0.02*float64(column) - 0.01*float64(row)
	}
	made := sheetOf(func(column, row int) float64 {
		if block(column, row) {
			return 9
		}
		return slope(column, row)
	}, block)
	made.filled()
	for index, got := range made.height {
		want := slope(index%side, index/side)
		if math.Abs(got-want) > 0.03 {
			t.Fatalf("at %d, %d it stands %.4f, not %.4f", index%side,
				index/side, got, want)
		}
	}
}

// TestFillingTouchesNoWater
//
//	tests: sheet.filled
//	behaviour: round a body, with none, and with no water, heights are kept
//	anti-test of: TestInsideOfABodyIsFilledFromRoundIt
//	added: 2026-12-23
func TestFillingTouchesNoWater(t *testing.T) {
	everywhere := func(int, int) bool { return true }
	rough := func(column, row int) float64 {
		return math.Sin(float64(7*column + 3*row))
	}
	for name, body := range map[string]func(int, int) bool{"none": noBody,
		"all": everywhere, "a block": block} {
		made := sheetOf(rough, body)
		before := slices.Clone(made.height)
		made.filled()
		for index, height := range before {
			if height != made.height[index] &&
				(name == "all" || !made.body[index]) {
				t.Fatalf("with a body of %s, sample %d was changed", name,
					index)
			}
		}
	}
}

// TestWaterIsHeldUnderItsHead
//
//	tests: held
//	behaviour: however high the theory has it, it stands under U²/2g, evenly
//	anti-test of: TestLowWaterIsNotHeld
//	added: 2026-12-23
func TestWaterIsHeldUnderItsHead(t *testing.T) {
	const head = 1.7
	before := 0.0
	for height := 0.01; height < 9; height += 0.01 {
		got := held(height, head)
		if got > head || got > height || !(got > before) {
			t.Fatalf("%.2f is held at %.5f, the one before at %.5f", height,
				got, before)
		}
		if got-before > 0.01+1e-9 {
			t.Fatalf("at %.2f it jumps by %.5f", height, got-before)
		}
		before = got
	}
	if before < 0.99*head {
		t.Errorf("far over its head it stands only %.4f", before)
	}
}

// TestLowWaterIsNotHeld
//
//	tests: held
//	behaviour: a trough, and water under half its head, are as they were
//	anti-test of: TestWaterIsHeldUnderItsHead
//	added: 2026-12-23
func TestLowWaterIsNotHeld(t *testing.T) {
	for _, height := range []float64{-5, -0.2, 0, 0.3, 0.5} {
		if got := held(height, 1); got != height {
			t.Errorf("%.2f became %.4f", height, got)
		}
	}
}

// standing is which samples a body two metres by one stands on, in a window
// stepped a tenth of a metre, and the window.
func standing(t *testing.T) (*Window, []bool) {
	t.Helper()
	body := bodyOf(t, box(-1, 1, -0.5, 0.5, -0.5, 0.5))
	window := windowOver(body.Wetted(), 0.1, 64, 64)
	grid := planOver(body.Wetted(), window.Step/finer)
	return window, window.stands(grid, body.shut(grid, 0))
}

// TestSamplesBesideABodyAreInsideIt
//
//	tests: Window.stands, Window.place
//	behaviour: every sample on the body or within a step of it is inside
//	anti-test of: TestSamplesAwayFromABodyAreWater
//	added: 2026-12-23
func TestSamplesBesideABodyAreInsideIt(t *testing.T) {
	window, inside := standing(t)
	for index, is := range inside {
		ahead, across := window.place(index)
		if !is && math.Abs(ahead) < 1.1 && math.Abs(across) < 0.6 {
			t.Fatalf("the sample at %.2f, %.2f is water", ahead, across)
		}
	}
}

// TestSamplesAwayFromABodyAreWater
//
//	tests: Window.stands
//	behaviour: every sample over three steps from the body is water
//	anti-test of: TestSamplesBesideABodyAreInsideIt
//	added: 2026-12-23
func TestSamplesAwayFromABodyAreWater(t *testing.T) {
	window, inside := standing(t)
	for index, is := range inside {
		ahead, across := window.place(index)
		if is && (math.Abs(ahead) > 1.35 || math.Abs(across) > 0.85) {
			t.Fatalf("the sample at %.2f, %.2f is inside", ahead, across)
		}
	}
}

// TestWindowSaysHowItClimbsWhereItShows
//
//	tests: Raised.lay, Window.bounds, Window.unseen, Window.atBorder
//	behaviour: clear of a hull no window climbs or reaches past what it says
//	anti-test of: TestWhatNothingSeesIsNotCounted
//	added: 2026-12-23
func TestWindowSaysHowItClimbsWhereItShows(t *testing.T) {
	raised := raisedBy(t, wedge(0.2, 5, 18, 0.8), 5)
	windows := raised.Windows()
	for index := range 60000 {
		back := -14 + 0.0043*float64(index)
		across := math.Mod(float64(index)*0.7548776662466927, 1)*60 + 1.15
		var at *Window
		for _, window := range windows {
			if window.shown(-back, across).Height > 0 {
				at = window
			}
		}
		if at == nil {
			continue
		}
		got := raised.At(-back, across)
		if math.Abs(got.Height) > at.Reach ||
			math.Hypot(got.Ahead, got.Across) > at.Climb {
			t.Fatalf("%.2f aft and %.2f across it is %+v, past %.4f and %.4f",
				back, across, got, at.Reach, at.Climb)
		}
	}
	// a face at its steepest leans mostLean along both ways of the grid, a
	// wave four samples long has weights half as high again, and beside the
	// hull a face may not have run quite down
	if windows[0].Climb > windows[2].Climb ||
		windows[2].Climb > 2*math.Sqrt2*mostLean {
		t.Errorf("the windows climb %.3f, %.3f and %.3f", windows[0].Climb,
			windows[1].Climb, windows[2].Climb)
	}
}

// TestWhatNothingSeesIsNotCounted
//
//	tests: Window.bounds
//	behaviour: a spike among hidden samples is left out, and seen it is not
//	anti-test of: TestWindowSaysHowItClimbsWhereItShows
//	added: 2026-12-23
func TestWhatNothingSeesIsNotCounted(t *testing.T) {
	window := windowAt(0, 0, 0.5, 16, 16)
	window.Weights = make([]float32, 16*16)
	window.Weights[8*16+8] = 3
	hidden := make([]bool, len(window.Weights))
	if reach, climb := window.bounds(0, hidden); reach != 3 || climb < 6 {
		t.Errorf("seen, the spike reaches %v and climbs %v", reach, climb)
	}
	for index := range hidden {
		hidden[index] = index/16 > 5
	}
	if reach, climb := window.bounds(0, hidden); reach != 0 || climb != 0 {
		t.Errorf("hidden, the spike reaches %v and climbs %v", reach, climb)
	}
}
