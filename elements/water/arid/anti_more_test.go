package arid

import (
	"math"
	"strings"
	"testing"

	"github.com/slayer-engine/scrith/elements/water/arid/oceantex"
	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/scene/shape"
)

// boundLooseness is how many times wider than the rise a test finds a
// bound on the surface's rise may be before it is called slack. Picked: a
// bound that is the worst case of a grid is some multiple of what a few
// thousand places show, and twenty is well over it.
const boundLooseness = 20

// TestAMiddleDepthIsNeitherTheDeepNorTheShallowWaveNumber
//
//	tests: waveNumber
//	behaviour: in a depth between deep and shallow the wave number is neither limit's value
//	anti-test of: TestWaveNumberIsDeepAndShallowAtItsLimits
//	added: 2026-12-10
func TestAMiddleDepthIsNeitherTheDeepNorTheShallowWaveNumber(t *testing.T) {
	const omega, depth = 1.1, 3.0
	got := waveNumber(omega, depth)
	deep, shallow := omega*omega/gravity, omega/math.Sqrt(gravity*depth)
	if math.Abs(got/deep-1) < 1e-3 || math.Abs(got/shallow-1) < 1e-3 {
		t.Errorf("at %g m the wave number %g is deep %g or shallow %g", depth,
			got, deep, shallow)
	}
}

// TestADeepWaveNumberDoesNotMeetTheDispersionRelationInShallowWater
//
//	tests: waveNumber
//	behaviour: the deep water wave number, read in shallow water, misses the dispersion relation
//	anti-test of: TestWaveNumberMeetsTheDispersionRelation
//	added: 2026-12-10
func TestADeepWaveNumberDoesNotMeetTheDispersionRelationInShallowWater(t *testing.T) {
	const omega, depth = 0.8, 0.2
	number := waveNumber(omega, 0)
	got := gravity * number * math.Tanh(number*depth)
	if math.Abs(got-omega*omega) < 1e-2*omega*omega {
		t.Errorf("a deep wave number meets the relation in %g m: %g, want "+
			"far from %g", depth, got, omega*omega)
	}
}

// TestGroupSpeedInAMiddleDepthIsBetweenHalfAndWholeThePhaseSpeed
//
//	tests: groupSpeed
//	behaviour: in a depth between deep and shallow the group speed is between half and the whole of the phase speed
//	anti-test of: TestGroupSpeedIsHalfInDeepAndWholeInShallow
//	added: 2026-12-10
func TestGroupSpeedInAMiddleDepthIsBetweenHalfAndWholeThePhaseSpeed(t *testing.T) {
	const omega, depth = 0.9, 10.0
	phase := omega / waveNumber(omega, depth)
	if share := groupSpeed(omega, depth) / phase; !(share > 0.55 &&
		share < 0.95) {
		t.Errorf("at %g m the group speed is %g of the phase speed", depth,
			share)
	}
}

// TestWavesInTheDepthTheyCameFromAreNotShoaled
//
//	tests: shoaling
//	behaviour: waves over the depth they were made in are shoaled by exactly one
//	anti-test of: TestShoalingDipsBeforeItGrows
//	added: 2026-12-10
func TestWavesInTheDepthTheyCameFromAreNotShoaled(t *testing.T) {
	for _, depth := range []float64{0.1, 5, 50} {
		if got := shoaling(1, depth, depth); got != 1 {
			t.Errorf("waves at %g m in their own %g m are shoaled by %g",
				depth, depth, got)
		}
	}
}

// TestBreakingStopsGrowingAtTheLimit
//
//	tests: breakingFraction
//	behaviour: at and past the limit ratio the breaking fraction is all, and does not grow further
//	anti-test of: TestBreakingFractionGrowsWithTheRatio
//	added: 2026-12-10
func TestBreakingStopsGrowingAtTheLimit(t *testing.T) {
	for _, ratio := range []float64{1, 1.5, 3, 100} {
		if got := breakingFraction(ratio); got != 1 {
			t.Errorf("at the ratio %g the fraction is %g, not all", ratio, got)
		}
	}
	if got := breakingFraction(0.99); !(got < 1) {
		t.Errorf("just under the limit the fraction is %g, already all", got)
	}
}

// TestOneRatiosBreakingFractionDoesNotMeetAnothers
//
//	tests: breakingFraction
//	behaviour: the fraction of one ratio does not satisfy the relation of a different ratio
//	anti-test of: TestBreakingFractionMeetsBattjesAndJanssen
//	added: 2026-12-10
func TestOneRatiosBreakingFractionDoesNotMeetAnothers(t *testing.T) {
	share := breakingFraction(0.5)
	if got := (1 - share) / math.Log(share); math.Abs(got+0.7*0.7) < 0.1 {
		t.Errorf("the fraction of 0.5 meets the relation of 0.7: %g", got)
	}
}

// TestAFaceRunsUpLessThanStockdonsBeach
//
//	tests: runup
//	behaviour: on a slope with a face's surf similarity the run-up is held below what Stockdon's beach law gives
//	anti-test of: TestRunupIsStockdonsTwoInAHundred
//	added: 2026-12-10
func TestAFaceRunsUpLessThanStockdonsBeach(t *testing.T) {
	const slope, height, length = 5.0, 1.5, 80.0
	mean, deviation := runup(slope, height, length)
	scale := math.Sqrt(height * length)
	beach := 1.1 * (0.35*slope*scale + 0.5*math.Sqrt(math.Pow(0.75*slope*scale,
		2)+math.Pow(0.06*scale, 2)))
	if got := mean + 2*deviation; !(got < beach) {
		t.Errorf("a face runs up %g, not under a beach's %g", got, beach)
	}
}

// TestAGentleShoresRunupIsNotHeldToAFace
//
//	tests: heldToFace
//	behaviour: below the surging bound the run-up is left as it is, however high, and above it is held lower
//	anti-test of: TestACliffRunsUpNoHigherThanFourWaveHeights, TestTheRunupOnAFaceIsHeldToEurOtops
//	added: 2026-12-10
func TestAGentleShoresRunupIsNotHeldToAFace(t *testing.T) {
	const mean, deviation, height = 10.0, 5.0, 1.0
	if held, spread := heldToFace(mean, deviation, 1, height); held != mean ||
		spread != deviation {
		t.Errorf("a plunging shore's run-up was held to %g, %g", held, spread)
	}
	if held, spread := heldToFace(mean, deviation, 2*surgingAbove,
		height); !(held < mean && spread < deviation) {
		t.Errorf("a face's run-up was left at %g, %g", held, spread)
	}
}

// TestFaceShareIsNotLinearInTheSimilarity
//
//	tests: faceShare
//	behaviour: the face share is half at the geometric middle of the plunging range and more at its arithmetic one
//	anti-test of: TestFaceShareFollowsTheSurfSimilarity
//	added: 2026-12-10
func TestFaceShareIsNotLinearInTheSimilarity(t *testing.T) {
	const height, length = 1.0, 64.0
	steepness := math.Sqrt(height / length)
	geometric := math.Sqrt(spillingBelow * surgingAbove)
	if got := faceShare(geometric*steepness, height, length); math.Abs(
		got-0.5) > 1e-9 {
		t.Errorf("the geometric middle is %g a face, want half", got)
	}
	arithmetic := (spillingBelow + surgingAbove) / 2
	if got := faceShare(arithmetic*steepness, height, length); !(got > 0.6) {
		t.Errorf("the arithmetic middle is %g a face, want over 0.6", got)
	}
}

// TestWindDoublingMakesWhitecapsManyTimesMore
//
//	tests: whitecapCover
//	behaviour: doubling the wind multiplies the whitecap cover by a power of two, not by two
//	anti-test of: TestWhitecapsFollowMonahan
//	added: 2026-12-10
func TestWindDoublingMakesWhitecapsManyTimesMore(t *testing.T) {
	ratio := whitecapCover(20) / whitecapCover(10)
	if math.Abs(ratio-math.Pow(2, 3.41)) > 1e-9 || math.Abs(ratio-2) < 1 {
		t.Errorf("twice the wind makes %g times the cover", ratio)
	}
}

// TestJustInsideThePlungingRangeABreakerIsPlunging
//
//	tests: breakerKind
//	behaviour: a surf similarity just over the spilling bound, and just under the surging bound, is plunging
//	anti-test of: TestBreakerKindsFollowBattjes
//	added: 2026-12-10
func TestJustInsideThePlungingRangeABreakerIsPlunging(t *testing.T) {
	const height, length = 1.0, 64.0
	steepness := math.Sqrt(height / length)
	for _, similar := range []float64{spillingBelow * (1 + 1e-6),
		surgingAbove * (1 - 1e-6)} {
		if got := breakerKind(similar*steepness, height, length); got != plunging {
			t.Errorf("surf similarity %g: %d, want plunging", similar, got)
		}
	}
}

// TestAMiddlingShoreIsPartFaceAndGrowsMoreFaceWithSlope
//
//	tests: Sea.Surf
//	behaviour: a shore neither gentle nor steep is part face, and a steeper one is no less
//	anti-test of: TestTheShoresOwnSlopeChoosesAFaceOrABeach
//	added: 2026-12-10
func TestAMiddlingShoreIsPartFaceAndGrowsMoreFaceWithSlope(t *testing.T) {
	out := 6*shelfColumns + shelfWaterline - 20
	var last float64
	var between bool
	for _, slope := range []float64{0.05, 0.1, 0.2, 0.4, 0.8, 2} {
		_, shored, _ := surfed(t, shelf(slope))
		faced := shored.surf.faced[out]
		if faced < last {
			t.Fatalf("a slope of %g is %g a face, less than %g", slope, faced,
				last)
		}
		between = between || faced > 0 && faced < 1
		last = faced
	}
	if !between {
		t.Error("no slope between a beach's and a cliff's is part face")
	}
}

// TestAPeakBeyondEveryBandIsEachBandsCut
//
//	tests: bandNumbers
//	behaviour: a peak beyond every band is held to each band's own cut, one below them all to the cut before
//	anti-test of: TestBandNumbersHoldThePeakToEachBand, TestBendUsesCascadeCutForBandRanges, TestBendConfiguredCascadeTransitions
//	added: 2026-12-10
//
// A peak below every band leaves the others at the cut before them.
func TestAPeakBeyondEveryBandIsEachBandsCut(t *testing.T) {
	bands := []*oceantex.Field{{N: 256, Extent: 4096}, {N: 256, Extent: 512},
		{N: 256, Extent: 64}}
	first := oceantex.CascadeCut() * math.Pi * 256 / 4096
	second := oceantex.CascadeCut() * math.Pi * 256 / 512
	third := oceantex.CascadeCut() * math.Pi * 256 / 64
	for peak, want := range map[float64][]float64{
		1e9:  {first, second, third},
		1e-9: {1e-9, first, second},
	} {
		got := bandNumbers(bands, peak)
		for index := range want {
			if math.Abs(got[index]-want[index]) > 1e-12 {
				t.Errorf("peak %g band %d: %g, want %g", peak, index,
					got[index], want[index])
			}
		}
	}
}

// TestOverDeepGroundNoBandLagsOverADistance
//
//	tests: surf.bend
//	behaviour: over deep ground the lag of every band grows by nothing along the way
//	anti-test of: TestBendSelectedBandReachesShoreLag
//	added: 2026-12-10
func TestOverDeepGroundNoBandLagsOverADistance(t *testing.T) {
	const count = 1024
	fields := []*oceantex.Field{{N: count, Extent: 4096}, {N: count,
		Extent: 512}, {N: count, Extent: 64}, {N: count, Extent: 8}}
	shore := testCoast(t, shaped(40, 3, 0.25, evenHeight(400)))
	waves := &surf{shore: shore, toward: [2]float64{1, 0}}
	waves.bend(&Sea{bands: fields}, arrival{peak: math.Sqrt(gravity * 0.67),
		rms: 0.01})
	for index, lags := range waves.lags {
		if got := (lags[40+30] - lags[40+10]) / (20 * 0.25); math.Abs(got) > 1e-9 {
			t.Errorf("band %d lags %g a metre over deep ground", index, got)
		}
	}
}

// TestTheLandBetweenTheWaterTakesALagAndNotNought
//
//	tests: coast.lag
//	behaviour: land with water to the west takes that water's lag, which is not nought
//	anti-test of: TestBendFillsTheLandBetweenTheWater
//	added: 2026-12-10
func TestTheLandBetweenTheWaterTakesALagAndNotNought(t *testing.T) {
	shore := testCoast(t, shaped(41, 3, 5, rampHeight))
	lags, _ := shore.lag(0.1, 0, 0.5, [2]float64{1, 0})
	var carried bool
	for column := 21; column < 41; column++ {
		carried = carried || math.Abs(lags[41+column]) > 1e-9
	}
	if !carried {
		t.Error("every sample of the land lags nothing")
	}
}

// TestTheOpenSeasTroughsGoThroughTheBed
//
//	tests: Sea.height
//	behaviour: over a beach the open sea's surface goes further from its mean than the water is deep
//	anti-test of: TestSurfTroughsStayOverTheBed
//	added: 2026-12-10
func TestTheOpenSeasTroughsGoThroughTheBed(t *testing.T) {
	open, shored, _ := surfed(t, beach())
	var through int
	for index := range 2000 {
		east := math.Mod(float64(index)*0.731, 236)
		south := math.Mod(float64(index)*3.17, 76)
		depth := -shored.coast.ground(shored.coast.locate(east, south))
		if math.Abs(open.height(east, south)) > math.Max(depth, 0)+1e-12 {
			through++
		}
	}
	if through == 0 {
		t.Error("the open sea stood within the water over the whole beach")
	}
}

// TestARayAwayFromTheSurfaceIsNotHit
//
//	tests: Sea.Hit
//	behaviour: over a shore and the surf a ray going up from above the water is not hit
//	anti-test of: TestSurfHitFindsWhatSteppingFinds, TestShoredSeaHitFindsWhatSteppingFinds
//	added: 2026-12-10
//
// Stepping along the same ray finds nothing either.
func TestARayAwayFromTheSurfaceIsNotHit(t *testing.T) {
	_, surfing, _ := surfed(t, beach())
	coasting, _ := ashore(t, fixtureSea(t), shaped(41, 41, 5, rampHeight))
	for name, sea := range map[string]*Sea{"surf": surfing, "coast": coasting} {
		for index := range 12 {
			angle := float64(index)
			ray := maths.Ray{At: maths.V(20, 5, 40),
				Dir: maths.V(math.Cos(angle), 0.5, math.Sin(angle))}
			if _, found := brute(sea, ray, 300, 0.01); found {
				t.Fatalf("%s ray %d: stepping found a surface going up", name,
					index)
			}
			if _, hit := sea.Hit(ray, 0, 300); hit {
				t.Fatalf("%s ray %d: hit a surface going up", name, index)
			}
		}
	}
}

// TestACalmSeaFoamsNowhereInTheSurfZone
//
//	tests: Sea.Foam
//	behaviour: over the same beach a sea with no waves to break has no foam where a breaking sea foams
//	anti-test of: TestSurfFoamsMoreWhereTheWavesBreak
//	added: 2026-12-10
func TestACalmSeaFoamsNowhereInTheSurfZone(t *testing.T) {
	calm, _, err := fixtureSurfSea(t).Surf(oceantex.Sea{}, beach(), 0, 0, 0)
	if err != nil {
		t.Fatal(err)
	}
	for index := range 2000 {
		east := 120 + math.Mod(float64(index)*0.913, 28)
		south := math.Mod(float64(index)*0.377, 76)
		if cover, _ := calm.Foam(maths.V(east, 0, south)); cover != 0 {
			t.Fatalf("a calm sea foams %g at %g, %g", cover, east, south)
		}
	}
}

// TestDeepWaterIsNotAllBrokenAtTheWestEdge
//
//	tests: Sea.Surf
//	behaviour: in the deep water at the beach's west edge the waves are not all broken
//	anti-test of: TestSurfIsAllBrokenAtTheWaterline
//	added: 2026-12-10
func TestDeepWaterIsNotAllBrokenAtTheWestEdge(t *testing.T) {
	_, shored, _ := surfed(t, beach())
	if breaking := shored.surf.breaking[10*60]; !(breaking < 1) {
		t.Fatalf("12 m of water carries %g of the waves broken", breaking)
	}
}

// TestASurflineOfOtherCountsSaysThoseAndNotTheFirst
//
//	tests: Surfline.String
//	behaviour: a surfline of other counts says its own and none of another's
//	anti-test of: TestSurflineSaysItsCounts
//	added: 2026-12-10
func TestASurflineOfOtherCountsSaysThoseAndNotTheFirst(t *testing.T) {
	said := Surfline{Spilling: 9, Plunging: 8, Surging: 7, Rocks: 5}.String()
	for _, part := range []string{"spilling at 9", "plunging at 8",
		"surging at 7", "5 rocks"} {
		if !strings.Contains(said, part) {
			t.Errorf("%q does not say %q", said, part)
		}
	}
	for _, part := range []string{"spilling at 3", "2 rocks", "[3 2 2] rounds"} {
		if strings.Contains(said, part) {
			t.Errorf("%q says %q, another line's count", said, part)
		}
	}
}

// TestASeaOfAnotherSeedHoldsOtherWaveFields
//
//	tests: NewSea
//	behaviour: a sea made from another seed holds other wave fields than the fixture's
//	anti-test of: TestSeaFixturesKeepDiagnosticsAndBandListsIndependent
//	added: 2026-12-10
//
// It holds other heights too, not only other fields.
func TestASeaOfAnotherSeedHoldsOtherWaveFields(t *testing.T) {
	fixture := fixtureSea(t)
	other, err := NewSea(windSea, 0, 8)
	if err != nil {
		t.Fatal(err)
	}
	if other.bands[0] == fixture.bands[0] {
		t.Fatal("a sea of another seed shares the fixture's wave field")
	}
	if other.height(3.3, -7.1) == fixture.height(3.3, -7.1) {
		t.Error("a sea of another seed has the fixture's height")
	}
}

// TestASeaOfFlatWavesHasAnUprightNormalAndTheWindSeasLeans
//
//	tests: Sea.Normal
//	behaviour: a sea whose waves are flat has the upright normal everywhere, which the wind sea's has nowhere
//	anti-test of: TestSeaNormalIsOneUnitAndLeansWithTheSlope
//	added: 2026-12-10
func TestASeaOfFlatWavesHasAnUprightNormalAndTheWindSeasLeans(t *testing.T) {
	flat, wind := raisedSea(t), fixtureSea(t)
	var leaned int
	for index := range 50 {
		at := maths.V(float64(index)*7.3, 0, float64(index)*-5.1)
		if flat.Normal(at) != maths.Up {
			t.Fatalf("a flat sea's normal at %v is %v", at, flat.Normal(at))
		}
		if wind.Normal(at) != maths.Up {
			leaned++
		}
	}
	if leaned == 0 {
		t.Error("the wind sea's normal is straight up everywhere")
	}
}

// TestADistanceOnTheSurfaceIsNought
//
//	tests: Sea.Distance
//	behaviour: a point on the surface is no distance from it, neither above nor below
//	anti-test of: TestSeaDistanceIsAtMostTheGapAndSignedBySide
//	added: 2026-12-10
func TestADistanceOnTheSurfaceIsNought(t *testing.T) {
	sea := fixtureSea(t)
	for index := range 30 {
		at := maths.V(float64(index)*11, 0, float64(index)*3)
		at.Y = sea.height(at.X, at.Z)
		if distance := sea.Distance(at); math.Abs(distance) > 1e-9 {
			t.Fatalf("on the surface at %v the distance is %g", at, distance)
		}
	}
}

// TestAQuieterWindLeavesASmallerSlopeBudget
//
//	tests: Sea.GlintBudget
//	behaviour: the slope budget for a quieter wind is smaller than the budget for the sea's own wind
//	anti-test of: TestSeaGlintBudgetSplitsTheTotal
//	added: 2026-12-10
func TestAQuieterWindLeavesASmallerSlopeBudget(t *testing.T) {
	sea := fixtureSea(t)
	own, err := sea.GlintBudget(windSea)
	if err != nil {
		t.Fatal(err)
	}
	quiet, err := sea.GlintBudget(oceantex.Sea{Wind: 2, Fetch: windSea.Fetch})
	if err != nil {
		t.Fatal(err)
	}
	if !(quiet.Total < own.Total) {
		t.Errorf("a 2 m/s wind's total %g is not under %g", quiet.Total,
			own.Total)
	}
}

// TestASpikeInABandRisesAtItsEdgesAndAFlatBandNowhere
//
//	tests: steepestRise
//	behaviour: a flat band rises nowhere and a single spike rises by its height over a sample across both ways
//	anti-test of: TestSteepestRiseIsAtLeastEverySampleStep
//	added: 2026-12-10
func TestASpikeInABandRisesAtItsEdgesAndAFlatBandNowhere(t *testing.T) {
	flat, spike := gridded(4, 8), gridded(4, 8)
	spike.Height[5] = 1
	if got := steepestRise(flat); got != 0 {
		t.Errorf("a flat band rises %g a metre", got)
	}
	if got, want := steepestRise(spike), math.Sqrt2/2; math.Abs(got-want) > 1e-12 {
		t.Errorf("a spike rises %g a metre, want %g", got, want)
	}
}

// surfaceRise is one surface whose rise a test measures: its height, the
// bound it is said to rise within, and the places it is read at.
type surfaceRise struct {
	height func(east, south float64) float64
	bound  float64
	apart  float64
	place  func(index int) (east, south float64)
}

// TestTheBoundsAreNotLooserThanTwentyTimesTheRiseSeen
//
//	tests: Sea.height
//	behaviour: the bound on each surface's rise is within twenty times the greatest rise a few thousand pairs show
//	anti-test of: TestNestedSurfaceRisesNoFasterThanItsBound, TestShoredSeaRisesNoFasterThanItsBound, TestShoredSeaRisesNoFasterThanItsBoundOverAnExactSea, TestSurfRisesNoFasterThanItsBound
//	added: 2026-12-10
func TestTheBoundsAreNotLooserThanTwentyTimesTheRiseSeen(t *testing.T) {
	open := fixtureSea(t)
	shored, _ := ashore(t, fixtureSea(t), shaped(30, 30, 4, planeHeight))
	exact, _ := ashore(t, slopedSea(t), shaped(30, 30, 4, planeHeight))
	_, surfing, _ := surfed(t, beach())
	shoreAt := func(index int) (float64, float64) {
		return -20 + math.Mod(float64(index)*7.31, 160),
			-20 + math.Mod(float64(index)*3.17, 160)
	}
	for name, row := range map[string]surfaceRise{
		"nested": {open.waves, open.steepest, 0.01, func(index int) (float64,
			float64) {
			return float64(index)*1.618 - 900, float64(index)*-0.731 + 300
		}},
		"shored": {shored.height, shored.steepest, 0.3, shoreAt},
		"exact":  {exact.height, exact.steepest, 0.3, shoreAt},
		"surf": {surfing.height, surfing.steepest, 0.3, func(index int) (float64,
			float64) {
			return -40 + math.Mod(float64(index)*7.31, 320),
				-20 + math.Mod(float64(index)*3.17, 120)
		}},
	} {
		var most float64
		for index := range 4000 {
			east, south := row.place(index)
			turn := float64(index) * 2.399
			there := row.height(east+row.apart*math.Cos(turn),
				south+row.apart*math.Sin(turn))
			most = math.Max(most, math.Abs(there-row.height(east, south)))
		}
		if !(most > row.bound*row.apart/boundLooseness) {
			t.Errorf("%s: the most rise seen in %g m is %g, under a "+
				"%dth of the bound %g a metre", name, row.apart, most,
				boundLooseness, row.bound)
		}
	}
}

// TestGroundWithNoDiagonalPairsCutsNothingOff
//
//	tests: Sea.Ashore
//	behaviour: ground with no low pair along either diagonal cuts no sample off
//	anti-test of: TestCoastJoinsOnlyAlongTheDrawnDiagonal
//	added: 2026-12-10
func TestGroundWithNoDiagonalPairsCutsNothingOff(t *testing.T) {
	shored, _ := ashore(t, raisedSea(t), shaped(5, 4, 10, evenHeight(5)))
	for at, cut := range shored.coast.cut {
		if cut {
			t.Errorf("sample %d of even ground was cut off", at)
		}
	}
}

// TestOverEvenDeepGroundTheShoredNormalIsTheFlatSeasUp
//
//	tests: Sea.Normal
//	behaviour: over deep even ground the share is all everywhere and the normal of a flat sea is straight up
//	anti-test of: TestShoredNormalLeansWithTheShare
//	added: 2026-12-10
func TestOverEvenDeepGroundTheShoredNormalIsTheFlatSeasUp(t *testing.T) {
	shored, _ := ashore(t, raisedSea(t), shaped(3, 41, 5, evenHeight(500)))
	for index := range 40 {
		at := maths.V(2.3+float64(index%7), 0, 102.1+float64(index)*0.37)
		if normal := shored.Normal(at); normal.Sub(maths.Up).Len() > 1e-9 {
			t.Fatalf("at %v the normal is %v, not straight up", at, normal)
		}
	}
}

// TestInsideTheGridTheShareIsPartOfTheWholeSea
//
//	tests: Sea.height
//	behaviour: where the ground is shallow inside the grid the surface is a share of the sea
//	anti-test of: TestShoredSeaOffTheGridTakesTheEdge
//	added: 2026-12-10
//
// The share is neither the whole sea nor none of it.
func TestInsideTheGridTheShareIsPartOfTheWholeSea(t *testing.T) {
	shored, _ := ashore(t, raisedSea(t), shaped(41, 3, 5, rampHeight))
	if height := shored.height(95, 1); !(height > 0 && height < 1) {
		t.Errorf("half a metre of water holds a surface %g, want between none "+
			"and the whole 1", height)
	}
}

// TestOverDeepGroundTheSurfaceIsTheOpenSeasWhole
//
//	tests: Sea.height
//	behaviour: over deep even ground the depth sets no bound and the shored surface is the open sea's
//	anti-test of: TestShoredSeaStandsNoTallerThanTheDepthCarries
//	added: 2026-12-10
func TestOverDeepGroundTheSurfaceIsTheOpenSeasWhole(t *testing.T) {
	open := fixtureSea(t)
	shored, _ := ashore(t, open, shaped(41, 3, 5, evenHeight(500)))
	for index := range 40 {
		east, south := 1+float64(index)*4.7, 1+float64(index%8)
		if math.Abs(shored.height(east, south)-open.height(east, south)) > 1e-9 {
			t.Fatalf("at %g, %g deep ground holds the open sea back", east,
				south)
		}
	}
}

// TestDeepGroundHasNoLandHollowOrFilledSamples
//
//	tests: Sea.Ashore
//	behaviour: ground a metre under the sea everywhere counts no land, hollow or filled sample
//	anti-test of: TestShorelineCountsWhatTheOpenSeaCovered
//	added: 2026-12-10
func TestDeepGroundHasNoLandHollowOrFilledSamples(t *testing.T) {
	_, counted := ashore(t, raisedSea(t), shaped(7, 7, 10, deepHeight))
	if counted.Samples != 49 || counted.Land != 0 || counted.Hollow != 0 ||
		counted.Filled != 0 || counted.Lapped != 0 {
		t.Fatalf("deep ground counted %+v", counted)
	}
}

// TestLandWellOverTheSeaIsNotLapped
//
//	tests: Sea.Ashore
//	behaviour: land far above the sea's reach is counted as land and the waves lapped none of it
//	anti-test of: TestShorelineCountsLowLandTheWavesLapped
//	added: 2026-12-10
func TestLandWellOverTheSeaIsNotLapped(t *testing.T) {
	_, counted := ashore(t, fixtureSea(t), shaped(30, 30, 2,
		func(column, _ int) float64 {
			if column == 0 {
				return -20
			}
			return 20
		}))
	if counted.Land != 29*30 || counted.Lapped != 0 {
		t.Fatalf("land %d, lapped %d: want %d, none", counted.Land,
			counted.Lapped, 29*30)
	}
}

// TestAShorelineOfOtherCountsSaysThoseAndNotTheFirst
//
//	tests: Shoreline.String
//	behaviour: a shoreline of other counts says its own and none of another's
//	anti-test of: TestShorelineSaysItsCounts
//	added: 2026-12-10
func TestAShorelineOfOtherCountsSaysThoseAndNotTheFirst(t *testing.T) {
	said := Shoreline{Samples: 8, Land: 2, Lapped: 1, Hollow: 4, Filled: 3}.String()
	for _, part := range []string{"8 heights", "2 are above", "over 1",
		"filled 3"} {
		if !strings.Contains(said, part) {
			t.Errorf("%q does not say %q", said, part)
		}
	}
	for _, part := range []string{"49 heights", "16 are above", "over 3",
		"filled 9"} {
		if strings.Contains(said, part) {
			t.Errorf("%q says %q, another line's count", said, part)
		}
	}
}

// TestTheSlopeChangesWithTheWaterTheLongBandCarried
//
//	tests: Sea.Normal
//	behaviour: the nested surface's slope is not the unnested bands' sum; it moves with the long band
//	anti-test of: TestSlopeIsTheNestedSurfacesOwn
//	added: 2026-12-10
//
// It moves when the long band carries water.
func TestTheSlopeChangesWithTheWaterTheLongBandCarried(t *testing.T) {
	still, _ := carrying(t, 0)
	carried, _ := carrying(t, 1.5)
	// the sea keeps its own crested copy of each band, shortest last
	for _, sea := range []*Sea{still, carried} {
		short := sea.bands[len(sea.bands)-1]
		for at := range short.SlopeX {
			short.SlopeX[at] = -math.Sin(2 * math.Pi *
				float64(at%short.N) / float64(short.N))
		}
	}
	var moved bool
	for index := range 40 {
		east, south := float64(index)*0.37, float64(index)*-0.21
		stillEast, _ := still.slope(east, south)
		carriedEast, _ := carried.slope(east, south)
		moved = moved || math.Abs(stillEast-carriedEast) > 1e-6
	}
	if !moved {
		t.Error("carrying the short band 1.5 m east moved no slope")
	}
}

// TestTheGrainIsAPatternAndNotAConstant
//
//	tests: Sea.grain
//	behaviour: the grain is the same at one place every time and differs from place to place
//	anti-test of: TestGrainHasAMeanOfNoughtAndAVarianceOfOne
//	added: 2026-12-10
func TestTheGrainIsAPatternAndNotAConstant(t *testing.T) {
	sea := folding(1)
	if sea.grain(0.3, 0.3) != sea.grain(0.3, 0.3) {
		t.Error("the grain at one place changes")
	}
	var differs bool
	for index := 1; index < 40; index++ {
		differs = differs || sea.grain(float64(index)*3.7, 0.3) != sea.grain(0.3, 0.3)
	}
	if !differs {
		t.Error("the grain is the same at every place")
	}
}

// TestCubicWeightsAtTheNextSampleAreTheNextsNotThisOnes
//
//	tests: cubicWeights
//	behaviour: the cubic weights a whole step on are one for the next sample and nought for the others
//	anti-test of: TestCubicWeightsPassThroughTheSamples
//	added: 2026-12-10
func TestCubicWeightsAtTheNextSampleAreTheNextsNotThisOnes(t *testing.T) {
	want := [cubicTaps]float64{0, 0, 1, 0}
	got := cubicWeights(1)
	for index := range want {
		if math.Abs(got[index]-want[index]) > 1e-12 {
			t.Errorf("weights at the next sample %v, want %v", got, want)
		}
	}
	if got == cubicWeights(0) {
		t.Error("the weights at two samples are the same")
	}
}

// TestALookEnteringFromAboveStartsAboveTheSurface
//
//	tests: Sea.Clearance
//	behaviour: a look entering the surface, begun the clearance above where a ray met it, starts above the surface
//	anti-test of: TestSeaClearanceStartsALeavingLookOnItsSide
//	added: 2026-12-10
func TestALookEnteringFromAboveStartsAboveTheSurface(t *testing.T) {
	sea := fixtureSea(t)
	ray := maths.Ray{At: maths.V(0, 2, 0), Dir: down}
	along, met := sea.Hit(ray, 0, math.Inf(1))
	if !met {
		t.Fatal("the falling ray missed the sea")
	}
	start := ray.Point(along).Add(maths.V(0, sea.Clearance(), 0))
	if gap := start.Y - sea.height(start.X, start.Z); !(gap > 0) {
		t.Errorf("an entering look starts %g above the surface", gap)
	}
}

// TestTheSurfaceSeenFromAboveFacesUp
//
//	tests: Sea.Seen
//	behaviour: the surface seen from above has its normal facing up
//	anti-test of: TestSeaSeenFromBelowFacesDown
//	added: 2026-12-10
func TestTheSurfaceSeenFromAboveFacesUp(t *testing.T) {
	sea := fixtureSea(t)
	point := maths.V(3.3, sea.height(3.3, -7.1)+seaTouch/2, -7.1)
	seen, _ := sea.Seen(point, point.Sub(down), seenNear)
	if !(seen.Y > 0) {
		t.Errorf("seen from above %v, want it facing up", seen)
	}
}

// TestPeriodicSampleHalfAPeriodAwayIsAnotherSample
//
//	tests: periodicSample
//	behaviour: coordinates half a period apart read different samples where a whole period apart read the same
//	anti-test of: TestPeriodicSampleWrapsNegativeAndPastPeriodCoordinates
//	added: 2026-12-10
func TestPeriodicSampleHalfAPeriodAwayIsAnotherSample(t *testing.T) {
	field := &oceantex.Field{N: 2, Extent: 2, Height: []float64{0, 10, 20, 30}}
	near := periodicSample(field, field.Height, 0.25, 0)
	half := periodicSample(field, field.Height, 1.25, 0)
	if near == half || near != 2.5 || half != 7.5 {
		t.Errorf("a quarter period in reads %g and half a period on %g, "+
			"want 2.5 and 7.5", near, half)
	}
}

// TestHeightFieldNormalsLeanWithTheSurface
//
//	tests: NewHeightField
//	behaviour: the normals of a field over a wind sea lean and are not all straight up
//	anti-test of: TestHeightFieldNormalsAreFiniteAndFaceUp
//	added: 2026-12-10
func TestHeightFieldNormalsLeanWithTheSurface(t *testing.T) {
	field, err := NewHeightField(testConfig())
	if err != nil {
		t.Fatal(err)
	}
	heights, n, extent, _, _, _ := field.Pack()
	step := extent / float64(n-1)
	var leaned bool
	for _, rowColumn := range [][2]int{{1, 1}, {4, 4}, {7, 6}} {
		row, column := rowColumn[0], rowColumn[1]
		normal := field.Normal(maths.V(-extent/2+float64(column)*step,
			heights[row*n+column], -extent/2+float64(row)*step))
		leaned = leaned || math.Abs(normal.X)+math.Abs(normal.Z) > 1e-6
	}
	if !leaned {
		t.Error("every normal of the field is straight up")
	}
}

// TestAnotherSeedMakesAnotherFieldNode
//
//	tests: NewHeightField
//	behaviour: the same sea from another seed samples a different height at the same node
//	anti-test of: TestHeightFieldUsesPeriodicEastNorthUpCascadesInEastUpSouth
//	added: 2026-12-10
func TestAnotherSeedMakesAnotherFieldNode(t *testing.T) {
	config := testConfig()
	first, err := NewHeightField(config)
	if err != nil {
		t.Fatal(err)
	}
	config.Seed++
	second, err := NewHeightField(config)
	if err != nil {
		t.Fatal(err)
	}
	one, n, _, _, _, _ := first.Pack()
	other, _, _, _, _, _ := second.Pack()
	if one[1*n+2] == other[1*n+2] {
		t.Errorf("seeds 41 and 42 sample %g at one node", one[1*n+2])
	}
}

// TestAWakeAMillionMetresAwayLeavesTheFieldBare
//
//	tests: NewHeightField
//	behaviour: a wake whose trail never reaches the field leaves its heights as the bare cascades make them
//	anti-test of: TestSurfaceWakeIsOptInAndTracksItsAuthoredPoseOverTime
//	added: 2026-12-10
func TestAWakeAMillionMetresAwayLeavesTheFieldBare(t *testing.T) {
	config := testConfig()
	config.Samples = 33
	bare, err := NewHeightField(config)
	if err != nil {
		t.Fatal(err)
	}
	config.SurfaceWake = &SurfaceWake{OriginEastMetres: 1e6,
		HeadingRadians: math.Pi / 2, AmplitudeMetres: .2, HalfWidthMetres: 12,
		LengthMetres: 48, WavelengthMetres: 16}
	far, err := NewHeightField(config)
	if err != nil {
		t.Fatal(err)
	}
	want, _, _, _, _, _ := bare.Pack()
	got, _, _, _, _, _ := far.Pack()
	for at := range want {
		if math.Abs(got[at]-want[at]) > 1e-12 {
			t.Fatalf("node %d is %g with a distant wake, %g bare", at,
				got[at], want[at])
		}
	}
}

// TestAWakeDoesNotReachBeyondItsLength
//
//	tests: SurfaceWake.sample
//	behaviour: a wake has no displacement further aft of its anchor than its length, where it has some within it
//	anti-test of: TestSurfaceWakeIsBoundedAndMovesAlongAuthoredHeading
//	added: 2026-12-10
func TestAWakeDoesNotReachBeyondItsLength(t *testing.T) {
	wake := SurfaceWake{HeadingRadians: math.Pi / 2, SpeedMetresPerSecond: 2,
		AmplitudeMetres: .2, HalfWidthMetres: 5, LengthMetres: 40,
		WavelengthMetres: 12}
	if inside, _, _ := wake.sample(-8, 0, 1); inside == 0 {
		t.Fatal("the wake has no displacement within its length")
	}
	if beyond, _, _ := wake.sample(-60, 0, 1); math.Abs(beyond) > 1e-12 {
		t.Errorf("the wake displaces %g beyond its length", beyond)
	}
}

// TestACoarserSheetHasLessResolvedSlope
//
//	tests: GlintSlopes
//	behaviour: the same sea sampled on a coarser sheet resolves less slope, at a lower Nyquist, in another budget
//	anti-test of: TestGlintSlopesAgainstTheSheet, TestGlintSlopesUseTheSheetSpacing
//	added: 2026-12-10
func TestACoarserSheetHasLessResolvedSlope(t *testing.T) {
	fine, err := GlintSlopes(reelSea, 512, 513)
	if err != nil {
		t.Fatal(err)
	}
	coarse, err := GlintSlopes(reelSea, 512, 65)
	if err != nil {
		t.Fatal(err)
	}
	if !(coarse.Resolved < fine.Resolved) || !(coarse.Nyquist < fine.Nyquist) ||
		coarse == fine {
		t.Errorf("a coarse sheet's budget %+v is not under a fine one's %+v",
			coarse, fine)
	}
}

// TestABoundedCollarCarriesLessThanAnUnboundedOne
//
//	tests: NewBoundedInfiniteMeanContinuation
//	behaviour: over the same edge a bounded collar's top stands lower than an unbounded one's
//	anti-test of: TestBoundedContinuationLimitsEdgeExtrapolation
//	added: 2026-12-10
func TestABoundedCollarCarriesLessThanAnUnboundedOne(t *testing.T) {
	core, err := shape.NewHeightField([]float64{0, 0, 1, 0, 0, 1, 0, 0, 1}, 3, 2)
	if err != nil {
		t.Fatal(err)
	}
	bounded, err := NewBoundedInfiniteMeanContinuation(core, 0, 2)
	if err != nil {
		t.Fatal(err)
	}
	unbounded, err := NewInfiniteMeanContinuation(core, 0, 2)
	if err != nil {
		t.Fatal(err)
	}
	if !(bounded.finite.top < unbounded.finite.top) {
		t.Errorf("the bounded top %g is not under the unbounded %g",
			bounded.finite.top, unbounded.finite.top)
	}
}

// TestBeyondTheBoundedCollarTheSurfaceIsTheFlatMean
//
//	tests: NewBoundedInfiniteMeanContinuation
//	behaviour: far beyond the collar the bounded surface is the mean level with no slope
//	anti-test of: TestBoundedContinuationPierWaves
//	added: 2026-12-10
func TestBeyondTheBoundedCollarTheSurfaceIsTheFlatMean(t *testing.T) {
	surface, err := NewBoundedInfiniteMeanContinuation(continuationCore(t,
		false), 0, 2)
	if err != nil {
		t.Fatal(err)
	}
	if height, dx, dz := surface.finite.sample(1000, -1000); height != 0 ||
		dx != 0 || dz != 0 {
		t.Errorf("far beyond the collar the surface is %g with slope %g, %g",
			height, dx, dz)
	}
}

// TestBeyondTheSquareAFiniteContinuationIsFarAndAnInfiniteOneIsNear
//
//	tests: FlatMeanContinuation.Distance
//	behaviour: level with the mean and beyond the square, the finite distance is the gap, the infinite none
//	anti-test of: TestFlatMeanContinuationDistanceAndBoundsAreFinite
//	added: 2026-12-10
//
// The gap is the sideways one, past the edge of the square.
func TestBeyondTheSquareAFiniteContinuationIsFarAndAnInfiniteOneIsNear(t *testing.T) {
	core := continuationCore(t, false)
	finite, err := NewFlatMeanContinuation(core, 0, 3)
	if err != nil {
		t.Fatal(err)
	}
	infinite, err := NewInfiniteMeanContinuation(core, 0, 3)
	if err != nil {
		t.Fatal(err)
	}
	const beyond = 10.0
	point := maths.V(finite.outerHalf+beyond, 0, 0)
	if got := finite.Distance(point); math.Abs(got-beyond) > 1e-9 {
		t.Errorf("the finite distance is %g, want the sideways %g", got, beyond)
	}
	if got := infinite.Distance(point); math.Abs(got) > 1 {
		t.Errorf("the infinite distance is %g, want only the vertical gap", got)
	}
}

// TestTheCoreEdgeStandsOffTheMeanWhereTheOuterEdgeIsOnIt
//
//	tests: FlatMeanContinuation
//	behaviour: at the core's edge the surface is off the mean level, and at the collar's outer edge it is on it
//	anti-test of: TestFlatMeanContinuationHeightAndSlopeAreContinuousAtEdgesAndCorners
//	added: 2026-12-10
func TestTheCoreEdgeStandsOffTheMeanWhereTheOuterEdgeIsOnIt(t *testing.T) {
	continued, err := NewFlatMeanContinuation(continuationCore(t, false), -.25, 2)
	if err != nil {
		t.Fatal(err)
	}
	if edge, _, _ := continued.sample(continued.half, 0); edge == continued.mean {
		t.Errorf("the core's edge is on the mean %g", continued.mean)
	}
	if outer, _, _ := continued.sample(continued.outerHalf, 0); outer != continued.mean {
		t.Errorf("the outer edge is %g, off the mean %g", outer, continued.mean)
	}
}

// TestAContinuationBuiltAfterTheCallersWriteSeesTheWrite
//
//	tests: NewFlatMeanContinuation
//	behaviour: a continuation made after the caller changes the core's samples carries the changed heights
//	anti-test of: TestFlatMeanContinuationOwnsSamplesAndBounds
//	added: 2026-12-10
func TestAContinuationBuiltAfterTheCallersWriteSeesTheWrite(t *testing.T) {
	const samples, extent = 9, 8.0
	heights := make([]float64, samples*samples)
	core, err := shape.NewHeightField(heights, samples, extent)
	if err != nil {
		t.Fatal(err)
	}
	for at := range heights {
		heights[at] = 1000
	}
	continued, err := NewFlatMeanContinuation(core, 0, 2)
	if err != nil {
		t.Fatal(err)
	}
	if height, _, _ := continued.sample(0, 0); height != 1000 {
		t.Errorf("a continuation made after the write reads %g, want 1000",
			height)
	}
}

// TestAFlatCoresCollarBoundsLessSlopeThanASlopedCores
//
//	tests: FlatMeanContinuation
//	behaviour: a flat core's collar states a smaller slope bound than a sloped core's
//	anti-test of: TestFlatMeanContinuationSlopeBoundEnclosesNumericalSamples
//	added: 2026-12-10
func TestAFlatCoresCollarBoundsLessSlopeThanASlopedCores(t *testing.T) {
	flat, err := NewFlatMeanContinuation(continuationCore(t, true), 0, 2)
	if err != nil {
		t.Fatal(err)
	}
	sloped, err := NewFlatMeanContinuation(continuationCore(t, false), -.25, 2)
	if err != nil {
		t.Fatal(err)
	}
	if !(1/flat.slant < 1/sloped.slant) {
		t.Errorf("the flat bound %g is not under the sloped %g", 1/flat.slant,
			1/sloped.slant)
	}
}

// TestAFlatCoreAtTheMeanIsOnePlaneAtEveryDistance
//
//	tests: InfiniteMeanContinuation.Hit
//	behaviour: a flat core at the mean is one plane, met at the same distance in the core and in the collar
//	anti-test of: TestInfiniteMeanContinuationFlatCoreAwayFromMeanKeepsCollar
//	added: 2026-12-10
func TestAFlatCoreAtTheMeanIsOnePlaneAtEveryDistance(t *testing.T) {
	surface, err := NewInfiniteMeanContinuation(continuationCore(t, true), 0, 2)
	if err != nil {
		t.Fatal(err)
	}
	for _, east := range []float64{0, 5, 7} {
		ray := maths.Ray{At: maths.V(east, 3, 0), Dir: maths.V(0, -1, 0)}
		if got, ok := surface.Hit(ray, 0, 5); !ok || math.Abs(got-3) > 1e-10 {
			t.Errorf("at %g east the plane is met at (%g, %t), want 3", east,
				got, ok)
		}
	}
}

// TestFromHalfAStepOffAGridLineTheNextSeamIsHalfAStepOn
//
//	tests: InfiniteMeanContinuation.nextCoreGridSeam
//	behaviour: from a ray half a step off a grid line the next seam is half a step on, not a whole one
//	anti-test of: TestInfiniteMeanContinuationGridSeamsAdvanceFromExactBoundaries
//	added: 2026-12-10
func TestFromHalfAStepOffAGridLineTheNextSeamIsHalfAStepOn(t *testing.T) {
	surface, err := NewInfiniteMeanContinuation(continuationCore(t, false), 0, 2)
	if err != nil {
		t.Fatal(err)
	}
	step := surface.finite.coreExtent / float64(surface.finite.samples-1)
	line := -surface.finite.half + float64(surface.finite.samples/2)*step
	ray := maths.Ray{At: maths.V(line+step/2, 0, 0), Dir: maths.V(1, 0, 0)}
	if seam := surface.nextCoreGridSeam(ray, 0, 10*step); math.Abs(
		seam-step/2) > 1e-12 {
		t.Errorf("the next seam is %g on, want half a step, %g", seam, step/2)
	}
}

// TestARayUpFromTheFarPlaneIsNotHit
//
//	tests: InfiniteMeanContinuation.Hit
//	behaviour: a ray going up from over the far plane never meets it
//	anti-test of: TestInfiniteMeanContinuationSolvesFarPlaneAndRejectsCoplanarRay
//	added: 2026-12-10
func TestARayUpFromTheFarPlaneIsNotHit(t *testing.T) {
	field, err := shape.NewHeightField(make([]float64, 9), 3, 2)
	if err != nil {
		t.Fatal(err)
	}
	surface, err := NewInfiniteMeanContinuation(field, 0, 1)
	if err != nil {
		t.Fatal(err)
	}
	ray := maths.Ray{At: maths.V(10, 2, -10), Dir: maths.V(0, 1, 0)}
	if got, hit := surface.Hit(ray, 0, 3); hit {
		t.Fatalf("a ray going away from the plane met it at %g", got)
	}
}

// TestAContinuationBuildsFromAGoodCoreAndCollar
//
//	tests: NewInfiniteMeanContinuation, NewBoundedInfiniteMeanContinuation
//	behaviour: a core and a collar of some width are built into a continuation, bounded or not
//	anti-test of: TestAContinuationRefusesWhatItCannotBuildFrom
//	added: 2026-12-10
func TestAContinuationBuildsFromAGoodCoreAndCollar(t *testing.T) {
	core := continuationCore(t, true)
	if surface, err := NewInfiniteMeanContinuation(core, coverMean,
		coverCollar); err != nil || surface == nil {
		t.Errorf("a good core was refused: %v", err)
	}
	if surface, err := NewBoundedInfiniteMeanContinuation(core, coverMean,
		coverCollar); err != nil || surface == nil {
		t.Errorf("a good core was refused when bounded: %v", err)
	}
}

// TestARayDownAtThePlaneIsHitWhereItCrosses
//
//	tests: InfiniteMeanContinuation.Hit
//	behaviour: a ray with a direction, a span and a number for a place is hit where it crosses the plane
//	anti-test of: TestARayThatIsNoRayIsNotHit
//	added: 2026-12-10
func TestARayDownAtThePlaneIsHitWhereItCrosses(t *testing.T) {
	along, hit := flatInfinite(t).Hit(downward(), 0, coverReach)
	if !hit || math.Abs(along-coverHeight) > coverTolerance {
		t.Errorf("the ray down was hit at %g, %t, want %g", along, hit,
			coverHeight)
	}
}

// TestARockWithNoCellsAddsNoCollarToOneWithCells
//
//	tests: Sea.Surf
//	behaviour: a second footing that fills no cell leaves the white water of a rock as one rock makes it
//	anti-test of: TestTwoRocksCollarsLayOverEachOther
//	added: 2026-12-10
func TestARockWithNoCellsAddsNoCollarToOneWithCells(t *testing.T) {
	one, _ := rocked(t, deep(), square(true))
	hollow, _ := rocked(t, deep(), square(true), square(false))
	if got, want := whiteAt(hollow, 161, 155), whiteAt(one, 161, 155); got != want {
		t.Fatalf("a second footing of no cells lays %g, one rock lays %g", got,
			want)
	}
}
