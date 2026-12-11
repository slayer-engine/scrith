package over

import (
	"math"
	"slices"
	"testing"

	"github.com/slayer-engine/scrith/maths"
)

// TestDrainageRunsOnlyDownhill
//
//	tests: Drainage
//	behaviour: the slope turned over drains the other way, never upward
//	anti-test of: TestDrainage
//	added: 2026-12-10
func TestDrainageRunsOnlyDownhill(t *testing.T) {
	turned := gridMap{across: 3, down: 3, step: 2,
		height: func(_, row int) float64 { return float64(row) }}
	want := []float64{12, 12, 12, 8, 8, 8, 4, 4, 4}
	if got := Drainage(turned); !slices.Equal(got, want) {
		t.Fatalf("drainage %v, want %v", got, want)
	}
}

// TestFacetOffTheSurveyIsCaught
//
//	tests: laid.sag
//	behaviour: a corner moved off the survey's surface shows as sag
//	anti-test of: TestNoFacetAcrossACrease
//	added: 2026-12-10
func TestFacetOffTheSurveyIsCaught(t *testing.T) {
	read := survey(wall(), 0)
	rules := everything()
	placed := plan(read, within(), rules).lay(read, rules)
	if got := placed.sag(read); got > 1e-9 {
		t.Fatalf("laid ground already sags %g m", got)
	}
	const nudge = 0.9
	placed.corners[placed.grid.faces[0][0]].base.Y += nudge
	if got := placed.sag(read); got < nudge/4 {
		t.Fatalf("a corner %g m off the surface sags only %g m", nudge, got)
	}
}

// TestRoughnessLongerWavesForACoarserSurvey
//
//	tests: newGround
//	behaviour: a coarser survey lets longer waves through than a fine one
//	anti-test of: TestRoughnessBandLimited
//	added: 2026-12-10
func TestRoughnessLongerWavesForACoarserSurvey(t *testing.T) {
	const coarseStep = 16
	coarse := gridMap{across: 14, down: 14, step: coarseStep,
		height: wall().height}
	read := survey(coarse, 0)
	made := newGround(read, within(), everything(), 0.5)
	fineLimit := 2 * survey(wall(), 0).step
	var longest float64
	for _, size := range made.octaves {
		for _, each := range size.waves {
			longest = max(longest, 2*math.Pi/each.number.Len())
		}
	}
	if longest < fineLimit {
		t.Fatalf("longest wave %g m, no longer than a fine survey's %g m",
			longest, fineLimit)
	}
}

// TestRoughnessLeansMoreOnSteeperGround
//
//	tests: Lay
//	behaviour: roughness leans further off steeper ground than off gentler
//	anti-test of: TestRoughnessKeptUnderTheGround
//	added: 2026-12-10
func TestRoughnessLeansMoreOnSteeperGround(t *testing.T) {
	rules := everything()
	rules.Flutes.Depth, rules.Beds.Standout = 0, 0
	rules.Roughness.Gain = 1e6
	rules.Departure = 1
	var largest []float64
	for _, rise := range []float64{0.8, 2.4} {
		from := gridMap{across: 20, down: 20, step: 4,
			height: func(column, row int) float64 {
				return rise*float64(column) +
					0.05*math.Sin(float64(column*row))
			}}
		_, receipt, err := Lay(from, 0, Stretch{Column: 4, Row: 4,
			Across: 10, Down: 10}, rules)
		if err != nil {
			t.Fatal(err)
		}
		largest = append(largest, receipt.Largest)
	}
	if !(0 < largest[0] && largest[0] < largest[1]) {
		t.Fatalf("largest %v m: steeper ground should lean further", largest)
	}
}

// TestDistributionIsNotFlat
//
//	tests: Lay
//	behaviour: on broken ground the median move is under the largest
//	anti-test of: TestDistribution
//	added: 2026-12-10
func TestDistributionIsNotFlat(t *testing.T) {
	_, receipt, err := Lay(broken(), 0, Stretch{Column: 3, Row: 3, Across: 12,
		Down: 12}, everything())
	if err != nil {
		t.Fatal(err)
	}
	if !(receipt.Median < receipt.Largest) {
		t.Fatalf("median %g m, largest %g m: no spread of moves",
			receipt.Median, receipt.Largest)
	}
}

// TestLocateBetweenSamplesIsNoSample
//
//	tests: shape.locate, shape.surface
//	behaviour: a quarter along an edge is the height of neither end
//	anti-test of: TestLocateKeepsSamples
//	added: 2026-12-10
func TestLocateBetweenSamplesIsNoSample(t *testing.T) {
	read := survey(wall(), 0)
	quarter := read.locate(5*read.step+read.step/4, 4*read.step)
	got := read.surface(quarter)
	if got == read.at(5, 4) || got == read.at(6, 4) {
		t.Fatalf("a quarter along an edge is %g m, an end's height", got)
	}
}

// TestMadeCornersMove
//
//	tests: Lay
//	behaviour: the corners made between the samples are moved by the rules
//	anti-test of: TestSurveyedHeightsKept
//	added: 2026-12-10
func TestMadeCornersMove(t *testing.T) {
	_, receipt, err := Lay(wall(), 0, within(), everything())
	if err != nil {
		t.Fatal(err)
	}
	if receipt.Made == 0 || receipt.Largest == 0 {
		t.Fatalf("made corners did not move: %+v", receipt)
	}
}

// TestDepartureBoundFollowsTheRules
//
//	tests: Lay
//	behaviour: a larger departure allowed lets a corner move further
//	anti-test of: TestDepartureBound
//	added: 2026-12-10
func TestDepartureBoundFollowsTheRules(t *testing.T) {
	rules := everything()
	rules.Flutes.Depth, rules.Beds.Standout = 50, 50
	rules.Departure = 0.5
	_, receipt, err := Lay(wall(), 0, within(), rules)
	if err != nil {
		t.Fatal(err)
	}
	if receipt.Bound != 2 || receipt.Largest <= 1 || receipt.Largest > 2 {
		t.Fatalf("bound %g m, largest %g m, want 2 and between 1 and 2",
			receipt.Bound, receipt.Largest)
	}
}

// TestSteepGroundMoves
//
//	tests: Lay
//	behaviour: the same rules that leave flat ground alone move a steep wall
//	anti-test of: TestFlatGetsNothing
//	added: 2026-12-10
func TestSteepGroundMoves(t *testing.T) {
	_, receipt, err := Lay(wall(), 0, within(), everything())
	if err != nil {
		t.Fatal(err)
	}
	if receipt.Largest == 0 {
		t.Fatal("a steep wall under every rule moved nothing")
	}
}

// TestNoDeeperPastTheDrainageAsked
//
//	tests: Lay
//	behaviour: once all ground drains the asked amount, asking less cuts no deeper
//	anti-test of: TestDeeperWhereMoreDrains
//	added: 2026-12-10
func TestNoDeeperPastTheDrainageAsked(t *testing.T) {
	rules := everything()
	rules.Beds.Standout, rules.Roughness.Gain = 0, 0
	rules.Departure = 1
	var largest []float64
	for _, drainage := range []float64{1, 0.01} {
		rules.Flutes.Drainage = drainage
		_, receipt, err := Lay(wall(), 0, within(), rules)
		if err != nil {
			t.Fatal(err)
		}
		largest = append(largest, receipt.Largest)
	}
	if largest[0] != largest[1] {
		t.Fatalf("flutes cut %v m: past the drainage asked, no deeper",
			largest)
	}
}

// TestAnotherSeedAnotherGround
//
//	tests: Lay
//	behaviour: another seed gives another mesh
//	anti-test of: TestSameSeedSameGround
//	added: 2026-11-20
func TestAnotherSeedAnotherGround(t *testing.T) {
	first, _, err := Lay(wall(), 0, within(), everything())
	if err != nil {
		t.Fatal(err)
	}
	other := everything()
	other.Seed++
	third, _, _ := Lay(wall(), 0, within(), other)
	if slices.Equal(first.Points(), third.Points()) {
		t.Fatal("another seed gave the same ground")
	}
}

// TestFacesNotCoarsenedWhenTheyFit
//
//	tests: plan
//	behaviour: with faces enough the spacing stays what the rules ask
//	anti-test of: TestFacesFit
//	added: 2026-12-10
func TestFacesNotCoarsenedWhenTheyFit(t *testing.T) {
	read := survey(wall(), 0)
	rules := everything()
	if got := plan(read, within(), rules).spacing; got != rules.Spacing {
		t.Fatalf("spacing %g m, asked %g m", got, rules.Spacing)
	}
}

// TestCellsNotCutFinerThanTheSpacing
//
//	tests: shape.cuts
//	behaviour: one cut fewer would leave some edge longer than the spacing
//	anti-test of: TestCellsCutFine
//	added: 2026-12-10
func TestCellsNotCutFinerThanTheSpacing(t *testing.T) {
	read := survey(wall(), 0)
	spacing := plan(read, within(), everything()).spacing
	for cell, count := range read.cuts(within(), spacing, [2]int{1, 0}) {
		if count < 2 {
			continue
		}
		var longest float64
		for line := range within().Down + 1 {
			rise := read.at(2+cell+1, 2+line) - read.at(2+cell, 2+line)
			longest = max(longest, math.Hypot(read.step, rise))
		}
		if longest/float64(count-1) <= spacing {
			t.Fatalf("cell %d: cut %d ways, %d would do", cell, count,
				count-1)
		}
	}
}

// TestInnerCornersMove
//
//	tests: grid.lay
//	behaviour: some corner inside the stretch is moved off the survey
//	anti-test of: TestEdgeMeetsPlainGround
//	added: 2026-12-10
func TestInnerCornersMove(t *testing.T) {
	read := survey(wall(), 0)
	rules := everything()
	grid := plan(read, within(), rules)
	for place, each := range grid.lay(read, rules).corners {
		if !grid.onEdge(place) && each.point != each.base {
			return
		}
	}
	t.Fatal("no corner inside the stretch moved")
}

// TestRulesThatCutSomewhereAreLaid
//
//	tests: Lay
//	behaviour: a stretch on the map under whole rules is laid
//	anti-test of: TestRefusals
//	added: 2026-12-10
func TestRulesThatCutSomewhereAreLaid(t *testing.T) {
	stretch := Stretch{Column: 2, Row: 2, Across: 8, Down: 3}
	if _, _, err := Lay(wall(), 0, stretch, everything()); err != nil {
		t.Fatalf("whole rules on the map were refused: %v", err)
	}
}

// TestSeenFinerEyeLaysFiner
//
//	tests: Seen
//	behaviour: an eye that wants finer than the survey has cells cut and made
//	anti-test of: TestSeenUnseenIsTheMap
//	added: 2026-12-10
func TestSeenFinerEyeLaysFiner(t *testing.T) {
	_, receipt, err := Seen(wall(), 0, wanting(0.5), seeing())
	if err != nil {
		t.Fatal(err)
	}
	if receipt.Cells == 0 || receipt.Made == 0 || receipt.Faces == 0 {
		t.Fatalf("a near eye saw nothing to lay: %+v", receipt)
	}
}

// TestSeenEqualLevelsNeedNoMeeting
//
//	tests: laid.meet
//	behaviour: a cell among neighbours cut as finely is left as it was laid
//	anti-test of: TestSeenMeetsCoarserNeighbours
//	added: 2026-12-10
func TestSeenEqualLevelsNeedNoMeeting(t *testing.T) {
	read, detail := seenGround(wanting(0.05))
	const level = 3
	levels := slices.Repeat([]int{level}, (read.across-1)*(read.down-1))
	placed := laidCell(read, detail, 4, 6, level)
	before := slices.Clone(placed.corners)
	placed.meet(read, levels, level)
	if !slices.Equal(before, placed.corners) {
		t.Fatal("a cell among equals was moved to meet them")
	}
}

// TestSeenMakesCornersMove
//
//	tests: Seen
//	behaviour: the corners an eye has made are moved while the survey is not
//	anti-test of: TestSeenSurveyKept
//	added: 2026-12-10
func TestSeenMakesCornersMove(t *testing.T) {
	_, receipt, err := Seen(broken(), 0, wanting(0.2), seeing())
	if err != nil {
		t.Fatal(err)
	}
	if receipt.Made == 0 || receipt.Largest == 0 {
		t.Fatalf("made corners did not move: %+v", receipt)
	}
}

// TestSeenFacesNotDoubledWhenTheyFit
//
//	tests: Seen
//	behaviour: with faces enough the eye's spacing is not doubled
//	anti-test of: TestSeenFacesFit
//	added: 2026-12-10
func TestSeenFacesNotDoubledWhenTheyFit(t *testing.T) {
	_, receipt, err := Seen(wall(), 0, wanting(0.5), seeing())
	if err != nil {
		t.Fatal(err)
	}
	if receipt.Doubled != 0 {
		t.Fatalf("spacing doubled %d times though faces fit", receipt.Doubled)
	}
}

// TestLayWithSomethingMadeSaysItsSpread
//
//	tests: Lay
//	behaviour: a stretch cut finer than the survey makes corners and moves them
//	anti-test of: TestLayWithNothingMadeSaysNoSpread
//	added: 2026-12-10
func TestLayWithSomethingMadeSaysItsSpread(t *testing.T) {
	_, receipt, err := Lay(wall(), 0, within(), everything())
	if err != nil {
		t.Fatal(err)
	}
	if receipt.Made == 0 || receipt.Largest == 0 {
		t.Fatalf("something made, yet the receipt says %+v", receipt)
	}
}

// TestMoreCutsCountMoreFaces
//
//	tests: mostFaces
//	behaviour: cutting cells finer counts more faces
//	anti-test of: TestPlanCountsBeforeItCuts
//	added: 2026-12-10
func TestMoreCutsCountMoreFaces(t *testing.T) {
	coarse := mostFaces([]int{2, 2}, []int{2})
	fine := mostFaces([]int{3, 3}, []int{3})
	if !(coarse < fine) {
		t.Fatalf("cut twice %d faces, cut thrice %d", coarse, fine)
	}
}

// TestWavesShorterThanTheSurveyAreKept
//
//	tests: alongGround
//	behaviour: some wave shorter than the survey along level ground keeps weight
//	anti-test of: TestNoWaveAsLongAsTheSurveyAlongTheGround
//	added: 2026-12-10
func TestWavesShorterThanTheSurveyAreKept(t *testing.T) {
	const survey = 8.0 // picked: two samples of 4 m
	level := maths.V(0, 1, 0)
	for _, size := range octaves(7, 4, 0.1) {
		for _, each := range size.waves {
			long := alongGround(each.number, level)
			kept := 1 - maths.Smooth(alongFrom*survey, survey, long)
			if long < alongFrom*survey && kept > 0 {
				return
			}
		}
	}
	t.Fatal("no short wave kept any weight")
}

// TestSeenAnotherSeedAnotherGround
//
//	tests: Seen
//	behaviour: another seed gives another mesh under the same eye
//	anti-test of: TestSeenSameSeedSameGround
//	added: 2026-11-20
func TestSeenAnotherSeedAnotherGround(t *testing.T) {
	first, _, err := Seen(broken(), 0, wanting(0.5), seeing())
	if err != nil {
		t.Fatal(err)
	}
	other := seeing()
	other.Seed++
	third, _, _ := Seen(broken(), 0, wanting(0.5), other)
	if slices.Equal(first.Points(), third.Points()) {
		t.Fatal("another seed gave the same ground")
	}
}

// TestSeenLaysWithAnEye
//
//	tests: Seen
//	behaviour: an eye, a spacing and faces enough are laid
//	anti-test of: TestSeenRefusals
//	added: 2026-12-10
func TestSeenLaysWithAnEye(t *testing.T) {
	if _, _, err := Seen(wall(), 0, wanting(1), seeing()); err != nil {
		t.Fatalf("whole rules and an eye were refused: %v", err)
	}
}

// TestScalingOfBrokenGroundIsRead
//
//	tests: shape.scaling
//	behaviour: broken ground reads a scaling under one, not the smooth's one
//	anti-test of: TestScalingKeptInBounds
//	added: 2026-12-10
func TestScalingOfBrokenGroundIsRead(t *testing.T) {
	big := gridMap{across: 40, down: 40, step: 4, height: broken().height}
	whole := Stretch{Across: 39, Down: 39}
	if got := survey(big, 0).scaling(whole); !(got < mostScaling) {
		t.Fatalf("broken ground read a scaling of %g, the smooth's", got)
	}
}

// TestContinuedFallsAtTheSquareRoot
//
//	tests: ground.steepness
//	behaviour: continued at the square root a small wave is four times as steep
//	anti-test of: TestNotContinuedIsTheSameSlope
//	added: 2026-11-20
func TestContinuedFallsAtTheSquareRoot(t *testing.T) {
	read := survey(broken(), 0)
	falling := newGround(read, within(), everything(), 0.5)
	unbounded := math.Inf(1)
	falling.scaling = leastScaling
	ratio := falling.steepness(1, 0.25, unbounded) /
		falling.steepness(1, 4, unbounded)
	if math.Abs(ratio-4) > 1e-12 {
		t.Fatalf("at the square root the small wave is %g times as steep",
			ratio)
	}
}

// TestSeenLaysAtTheLimits
//
//	tests: Seen
//	behaviour: a stand and departure at the most allowed are laid
//	anti-test of: TestSeenRefusesTooSteepOrTooFar
//	added: 2026-12-10
func TestSeenLaysAtTheLimits(t *testing.T) {
	rules := seeing()
	rules.Roughness.Stand = mostSeenStand
	rules.Departure = mostSeenDeparture
	if _, _, err := Seen(wall(), 0, wanting(1), rules); err != nil {
		t.Fatalf("the limits themselves were refused: %v", err)
	}
}
