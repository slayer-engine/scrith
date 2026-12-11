package arid

import (
	"math"
	"strings"
	"testing"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/scene/shape"
)

// the numbers the fall-back tests use
const (
	// fallbackAcross is where the rays of these tests stand east, metres:
	// in the collar of the test core, whose edge is at 4 and whose collar
	// is two metres wide.
	fallbackAcross = 5.0
	// fallbackFarAcross is where a ray stands east in the mean plane
	// beyond the collar, metres. Picked: three metres past the collar.
	fallbackFarAcross = 7.0
	// fallbackReach is how far along these rays the searches look.
	// Picked: past the plane the rays cross.
	fallbackReach = 2.0
	// fallbackBudgets is how many step limits the budget sweep tries,
	// from one up. Picked: enough to take the search from giving up at
	// once to finishing without the fall-back.
	fallbackBudgets = 48
	// hugeNumber is a coordinate whose double overflows, so that a sum
	// with it is no number.
	hugeNumber = 1e308
	// hugeSample is a height whose slopes overflow the slope bound's
	// headroom but are themselves numbers, metres.
	hugeSample = 1e307
	// tinyCollar is a collar so narrow its curvature bound overflows,
	// metres.
	tinyCollar = 1e-10
	// tinyLength is the length of a direction so short that a step of
	// an eighth of a cell along it is no number, metres.
	tinyLength = 1e-320
)

// slopedInfinite is the infinite continuation of the sloped test core, or
// the test stops.
func slopedInfinite(t *testing.T) *InfiniteMeanContinuation {
	t.Helper()
	surface, err := NewInfiniteMeanContinuation(continuationCore(t, false),
		coverMean, coverCollar)
	if err != nil {
		t.Fatal(err)
	}
	return surface
}

// acrossCollar is a ray down through the collar of the test core.
func acrossCollar() maths.Ray {
	return maths.Ray{At: maths.V(fallbackAcross, coverHeight, 0),
		Dir: maths.V(0, -1, 0)}
}

// alongPlane is a ray along the mean plane, beyond the collar, where the
// surface is the mean exactly.
func alongPlane() maths.Ray {
	return maths.Ray{At: maths.V(fallbackFarAcross, coverMean, 0),
		Dir: maths.V(1, 0, 0)}
}

// TestAPlaneHitAtNoPlaceIsNotAHit
//
//	tests: InfiniteMeanContinuation.meanPlaneHit
//	behaviour: where the ray meets the mean plane at a point that is no number there is no hit
//	added: 2026-12-10
func TestAPlaneHitAtNoPlaceIsNotAHit(t *testing.T) {
	ray := maths.Ray{At: maths.V(hugeNumber, coverHeight, 0),
		Dir: maths.V(hugeNumber, -1, 0)}
	if along, hit := slopedInfinite(t).meanPlaneHit(ray, 0,
		fallbackReach); hit {
		t.Errorf("a hit at %g is at a place that is no number", along)
	}
}

// TestAPlaneHitAtARealPlaceIsAHit
//
//	tests: InfiniteMeanContinuation.meanPlaneHit
//	behaviour: a ray down beyond the collar meets the mean plane where it crosses it
//	anti-test of: TestAPlaneHitAtNoPlaceIsNotAHit
//	added: 2026-12-10
func TestAPlaneHitAtARealPlaceIsAHit(t *testing.T) {
	ray := maths.Ray{At: maths.V(fallbackFarAcross, coverHeight, 0),
		Dir: maths.V(0, -1, 0)}
	along, hit := slopedInfinite(t).meanPlaneHit(ray, 0, fallbackReach)
	if !hit || math.Abs(along-coverHeight) > coverTolerance {
		t.Errorf("the plane is met at (%g, %t), want %g", along, hit,
			coverHeight)
	}
}

// TestAnIntervalThatEndsBeforeItBeginsHoldsNoHit
//
//	tests: InfiniteMeanContinuation.hitCoreOrCollar
//	behaviour: a span that runs backward is searched for nothing
//	added: 2026-12-10
func TestAnIntervalThatEndsBeforeItBeginsHoldsNoHit(t *testing.T) {
	if along, hit := slopedInfinite(t).hitCoreOrCollar(acrossCollar(), 0,
		fallbackReach, 0); hit {
		t.Errorf("a backward span held a hit at %g", along)
	}
}

// TestAnIntervalAcrossTheCollarHoldsItsHit
//
//	tests: InfiniteMeanContinuation.hitCoreOrCollar
//	behaviour: a span down through the collar finds the surface on it
//	anti-test of: TestAnIntervalThatEndsBeforeItBeginsHoldsNoHit
//	added: 2026-12-10
func TestAnIntervalAcrossTheCollarHoldsItsHit(t *testing.T) {
	surface := slopedInfinite(t)
	ray := acrossCollar()
	along, hit := surface.hitCoreOrCollar(ray, 0, 0, fallbackReach)
	if !hit || math.Abs(surface.Distance(ray.Point(along))) > coverTolerance {
		t.Errorf("the collar was met at (%g, %t), off the surface", along, hit)
	}
}

// TestADirectionTooShortToStepAlongBoundsNothing
//
//	tests: InfiniteMeanContinuation.collarCandidateBound
//	behaviour: a direction whose eighth of a cell is no number gives no candidate
//	added: 2026-12-10
func TestADirectionTooShortToStepAlongBoundsNothing(t *testing.T) {
	if bound, found := slopedInfinite(t).collarCandidateBound(acrossCollar(),
		0, 1, tinyLength); found {
		t.Errorf("a direction of %g found a candidate at %g", tinyLength,
			bound)
	}
}

// TestSearchesOfNoSpanOrNoLengthBoundNothing
//
//	tests: InfiniteMeanContinuation.collarCandidateBound, InfiniteMeanContinuation.conservativeCollarBound
//	behaviour: a span that begins at its end, and a direction of no length, are bounded by neither scan
//	anti-test of: TestACrossingInTheCollarIsBoundedByTheScan
//	added: 2026-12-10
func TestSearchesOfNoSpanOrNoLengthBoundNothing(t *testing.T) {
	surface := slopedInfinite(t)
	if _, found := surface.collarCandidateBound(acrossCollar(), 1, 0,
		1); found {
		t.Error("a span that runs backward was bounded by the candidate scan")
	}
	if _, found := surface.conservativeCollarBound(acrossCollar(), 0, 0,
		fallbackReach, 0); found {
		t.Error("a direction of no length was bounded by the walk")
	}
}

// TestACrossingInTheCollarIsBoundedByTheScan
//
//	tests: InfiniteMeanContinuation.collarCandidateBound
//	behaviour: a ray down through the collar has its sign change bracketed
//	anti-test of: TestADirectionTooShortToStepAlongBoundsNothing
//	added: 2026-12-10
func TestACrossingInTheCollarIsBoundedByTheScan(t *testing.T) {
	bound, found := slopedInfinite(t).collarCandidateBound(acrossCollar(), 0,
		fallbackReach, 1)
	if !found || !(bound > 0) {
		t.Errorf("the crossing was bracketed at (%g, %t)", bound, found)
	}
}

// TestAHitIsOnTheSurfaceAtEveryStepLimit
//
//	tests: InfiniteMeanContinuation.Hit
//	behaviour: with the step limit set from one up, every hit is on the surface
//	added: 2026-12-10
//
// This holds whatever the fall-back finds.
func TestAHitIsOnTheSurfaceAtEveryStepLimit(t *testing.T) {
	surface := slopedInfinite(t)
	for budget := 1; budget <= fallbackBudgets; budget++ {
		limited := *surface
		limited.steps = budget
		for _, ray := range sweptRays(-1) {
			along, hit := limited.Hit(ray, 0, sweepFar)
			if !hit {
				continue
			}
			if gap := limited.Distance(ray.Point(along)); math.Abs(gap) >
				sweepResidual {
				t.Fatalf("limit %d, ray %v: hit at %g, %g m off the surface",
					budget, ray, along, gap)
			}
		}
	}
}

// TestNoStepLimitMakesAClimbingRayHit
//
//	tests: InfiniteMeanContinuation.Hit
//	behaviour: with the step limit set from one up, a ray climbing from over the core never meets the surface
//	anti-test of: TestAHitIsOnTheSurfaceAtEveryStepLimit
//	added: 2026-12-10
func TestNoStepLimitMakesAClimbingRayHit(t *testing.T) {
	surface := slopedInfinite(t)
	for budget := 1; budget <= fallbackBudgets; budget++ {
		limited := *surface
		limited.steps = budget
		for _, ray := range sweptRays(1) {
			if ray.At.Y < sweepClear {
				continue
			}
			if along, hit := limited.Hit(ray, 0, sweepFar); hit {
				t.Fatalf("limit %d, ray %v going up hit at %g", budget, ray,
					along)
			}
		}
	}
}

// TestASubdivisionOfNoIntervalIsDoneWithNothing
//
//	tests: InfiniteMeanContinuation.hitCollarBySubdivision
//	behaviour: a span that runs backward is finished with no hit
//	added: 2026-12-10
func TestASubdivisionOfNoIntervalIsDoneWithNothing(t *testing.T) {
	_, hit, done := slopedInfinite(t).hitCollarBySubdivision(acrossCollar(), 0,
		fallbackReach, 0, 1)
	if hit || !done {
		t.Errorf("a backward span gave hit %t, done %t", hit, done)
	}
}

// TestASubdivisionAcrossACrossingFindsIt
//
//	tests: InfiniteMeanContinuation.hitCollarBySubdivision
//	behaviour: a span down through the collar is finished with the crossing
//	anti-test of: TestASubdivisionOfNoIntervalIsDoneWithNothing
//	added: 2026-12-10
func TestASubdivisionAcrossACrossingFindsIt(t *testing.T) {
	surface := slopedInfinite(t)
	ray := acrossCollar()
	along, hit, done := surface.hitCollarBySubdivision(ray, 0, 0,
		fallbackReach, 1)
	if !hit || !done || math.Abs(surface.Distance(ray.Point(along))) >
		coverTolerance {
		t.Errorf("the crossing gave (%g, %t, %t)", along, hit, done)
	}
}

// TestACrossingBeforeNearIsDoneButNotAHit
//
//	tests: InfiniteMeanContinuation.hitCollarBySubdivision
//	behaviour: where the crossing lies before near the bracket narrows to the end of the floats and it is no hit
//	anti-test of: TestASubdivisionAcrossACrossingFindsIt
//	added: 2026-12-10
func TestACrossingBeforeNearIsDoneButNotAHit(t *testing.T) {
	_, hit, done := slopedInfinite(t).hitCollarBySubdivision(acrossCollar(),
		fallbackReach, 0, fallbackReach, 1)
	if hit || !done {
		t.Errorf("a crossing before near gave hit %t, done %t", hit, done)
	}
}

// TestASpanTooLongToBeANumberIsSearchedAndNotTrusted
//
//	tests: InfiniteMeanContinuation.hitCollarBySubdivision
//	behaviour: an interval whose span overflows is searched to the step limit and finds no hit
//	anti-test of: TestASubdivisionAcrossACrossingFindsIt
//	added: 2026-12-10
func TestASpanTooLongToBeANumberIsSearchedAndNotTrusted(t *testing.T) {
	surface := slopedInfinite(t)
	surface.steps = 8
	const direction, reach = 1e150, 1e170
	ray := maths.Ray{At: maths.V(0, coverHeight, 0),
		Dir: maths.V(direction, -direction, 0)}
	if along, hit, _ := surface.hitCollarBySubdivision(ray, reach, 0, reach,
		ray.Dir.Len()); hit {
		t.Errorf("a span that overflows gave a hit at %g", along)
	}
}

// TestARayAcrossTheCoreIsSplitAtItsGridLines
//
//	tests: InfiniteMeanContinuation.hitCollarBySubdivision
//	behaviour: a ray over the surface across the core's grid lines is split at them and proved to miss
//	added: 2026-12-10
func TestARayAcrossTheCoreIsSplitAtItsGridLines(t *testing.T) {
	const wide, gentle = 12.0, 0.05
	ray := maths.Ray{At: maths.V(-6, coverHeight, 0),
		Dir: maths.V(1, -gentle, 0)}
	_, hit, done := slopedInfinite(t).hitCollarBySubdivision(ray, -1, 0,
		wide, ray.Dir.Len())
	if hit || !done {
		t.Errorf("a ray over the core gave hit %t, done %t", hit, done)
	}
}

// TestASteeperRayAcrossTheCoreMeetsIt
//
//	tests: InfiniteMeanContinuation.hitCollarBySubdivision
//	behaviour: a steeper ray across the same grid lines meets the surface
//	anti-test of: TestARayAcrossTheCoreIsSplitAtItsGridLines
//	added: 2026-12-10
func TestASteeperRayAcrossTheCoreMeetsIt(t *testing.T) {
	const wide, steep = 12.0, 0.2
	ray := maths.Ray{At: maths.V(-6, coverHeight, 0),
		Dir: maths.V(1, -steep, 0)}
	_, hit, done := slopedInfinite(t).hitCollarBySubdivision(ray, -1, 0,
		wide, ray.Dir.Len())
	if !hit || !done {
		t.Errorf("a steeper ray gave hit %t, done %t", hit, done)
	}
}

// TestARayOfNoDirectionHasNoNextParameter
//
//	tests: continuationNextParameter
//	behaviour: a ray with no direction goes on to the next float after the one given
//	anti-test of: TestTheNextParameterOfARayIsPastTheOneGiven
//	added: 2026-12-10
func TestARayOfNoDirectionHasNoNextParameter(t *testing.T) {
	const along = 1.0
	got := continuationNextParameter(maths.Ray{At: maths.V(0, 0, 0)}, along)
	if got != math.Nextafter(along, math.Inf(1)) {
		t.Errorf("a ray of no direction went on to %g", got)
	}
}

// TestASearchThatSpendsItsStepsGivesUpUnfinished
//
//	tests: InfiniteMeanContinuation.hitCollarBySubdivision
//	behaviour: a ray in the mean plane with near past its end cannot be proved empty and is given up
//	added: 2026-12-10
func TestASearchThatSpendsItsStepsGivesUpUnfinished(t *testing.T) {
	_, hit, done := slopedInfinite(t).hitCollarBySubdivision(alongPlane(),
		fallbackReach, 0, fallbackReach, 1)
	if hit || done {
		t.Errorf("a plane ray gave hit %t, done %t", hit, done)
	}
}

// TestARayInThePlaneIsAHitAtItsStartPastNear
//
//	tests: InfiniteMeanContinuation.hitCollarBySubdivision
//	behaviour: the same ray with near before its start is on the surface at once
//	anti-test of: TestASearchThatSpendsItsStepsGivesUpUnfinished
//	added: 2026-12-10
func TestARayInThePlaneIsAHitAtItsStartPastNear(t *testing.T) {
	along, hit, done := slopedInfinite(t).hitCollarBySubdivision(alongPlane(),
		-1, 0, fallbackReach, 1)
	if !hit || !done || along != 0 {
		t.Errorf("a plane ray gave (%g, %t, %t), want its start", along, hit,
			done)
	}
}

// TestAWalkAlongThePlaneWithinNearIsGivenUp
//
//	tests: InfiniteMeanContinuation.conservativeCollarBound
//	behaviour: a ray lying in the plane has no gap to step by, and the walk gives up at its step limit
//	added: 2026-12-10
func TestAWalkAlongThePlaneWithinNearIsGivenUp(t *testing.T) {
	surface := slopedInfinite(t)
	surface.steps = fallbackBudgets
	if bound, found := surface.conservativeCollarBound(alongPlane(),
		fallbackReach, 0, fallbackReach, 1); found {
		t.Errorf("a walk within near found a bound at %g", bound)
	}
}

// TestAWalkAlongThePlaneBeyondNearIsAtOnceAHit
//
//	tests: InfiniteMeanContinuation.conservativeCollarBound
//	behaviour: the same ray with near before its start is within tolerance of the surface at its start
//	anti-test of: TestAWalkAlongThePlaneWithinNearIsGivenUp
//	added: 2026-12-10
func TestAWalkAlongThePlaneBeyondNearIsAtOnceAHit(t *testing.T) {
	bound, found := slopedInfinite(t).conservativeCollarBound(alongPlane(),
		-1, 0, fallbackReach, 1)
	if !found || bound != 0 {
		t.Errorf("the walk found (%g, %t), want its start", bound, found)
	}
}

// TestAWalkOverTheSweepFindsOnlyPlacesOnTheSurface
//
//	tests: InfiniteMeanContinuation.conservativeCollarBound
//	behaviour: any bound the conservative walk gives for the swept rays is on the surface or at a sign change
//	anti-test of: TestAWalkAlongThePlaneWithinNearIsGivenUp
//	added: 2026-12-10
//
// A sign change counts when it lies within a step.
func TestAWalkOverTheSweepFindsOnlyPlacesOnTheSurface(t *testing.T) {
	surface := slopedInfinite(t)
	for _, ray := range sweptRays(-1) {
		bound, found := surface.conservativeCollarBound(ray, 0, 0, sweepFar,
			ray.Dir.Len())
		if !found {
			continue
		}
		if gap := surface.Distance(ray.Point(bound)); math.Abs(gap) >
			sweepResidual {
			t.Fatalf("ray %v: bound at %g, %g m off the surface", ray, bound,
				gap)
		}
	}
}

// slopedCoreOf is a core of three samples a side whose first row runs
// first, second and third in height, and the rest nought, or the test
// stops.
func slopedCoreOf(t *testing.T, first, second, third float64) *shape.HeightField {
	t.Helper()
	heights := make([]float64, 9)
	heights[0], heights[1], heights[2] = first, second, third
	core, err := shape.NewHeightField(heights, 3, 4)
	if err != nil {
		t.Fatal(err)
	}
	return core
}

// TestACoreWhoseSlopeOverflowsIsRefused
//
//	tests: NewFlatMeanContinuation
//	behaviour: a core with a step of two huge heights, whose slope is no number, is refused
//	anti-test of: TestAContinuationOfSoundSamplesIsBuilt
//	added: 2026-12-10
func TestACoreWhoseSlopeOverflowsIsRefused(t *testing.T) {
	core := slopedCoreOf(t, hugeNumber, -hugeNumber, 0)
	_, err := NewFlatMeanContinuation(core, coverMean, 1)
	if err == nil || !strings.Contains(err.Error(), "slope bound") {
		t.Errorf("a core of overflowing slope gave %v", err)
	}
}

// TestACollarSoNarrowItsBoundsOverflowIsRefused
//
//	tests: NewFlatMeanContinuation
//	behaviour: a collar of a width whose curvature bound is no number is refused
//	anti-test of: TestAContinuationOfSoundSamplesIsBuilt
//	added: 2026-12-10
func TestACollarSoNarrowItsBoundsOverflowIsRefused(t *testing.T) {
	core := slopedCoreOf(t, 0, hugeSample, 0)
	_, err := NewFlatMeanContinuation(core, coverMean, tinyCollar)
	if err == nil || !strings.Contains(err.Error(), "finite numeric bounds") {
		t.Errorf("a collar of %g gave %v", tinyCollar, err)
	}
}

// TestAWakeWhoseSlopeOverflowsIsRefused
//
//	tests: NewHeightField
//	behaviour: a wake of the largest amplitude and a short wavelength, whose slope is no number, is refused
//	anti-test of: TestAWakeOfReasonableSlopeIsBuilt
//	added: 2026-12-10
func TestAWakeWhoseSlopeOverflowsIsRefused(t *testing.T) {
	config := testConfig()
	config.SpectralShadingNormals = true
	config.SurfaceWake = &SurfaceWake{AmplitudeMetres: hugeNumber,
		HalfWidthMetres: 5, LengthMetres: 30, WavelengthMetres: 1e-3,
		AddToSpectralShading: true}
	if _, err := NewHeightField(config); err == nil {
		t.Error("a wake whose slope is no number was accepted")
	}
}

// TestAWakeOfReasonableSlopeIsBuilt
//
//	tests: NewHeightField
//	behaviour: a wake of a tenth of a metre with its slopes added to spectral shading is built
//	added: 2026-12-10
func TestAWakeOfReasonableSlopeIsBuilt(t *testing.T) {
	config := testConfig()
	config.SpectralShadingNormals = true
	config.SurfaceWake = &SurfaceWake{AmplitudeMetres: .1, HalfWidthMetres: 5,
		LengthMetres: 30, WavelengthMetres: 12, AddToSpectralShading: true}
	if _, err := NewHeightField(config); err != nil {
		t.Errorf("a wake of a tenth of a metre was refused: %v", err)
	}
}

// TestAFlatGridHasNoPeakAndNoSkew
//
//	tests: peakOf, skewness
//	behaviour: a grid of heights all alike has no peak wave and no skewness
//	added: 2026-12-10
func TestAFlatGridHasNoPeakAndNoSkew(t *testing.T) {
	const count, side = 16, 100.0
	if peak := peakOf(make([]float64, count*count), count, side); peak != 0 {
		t.Errorf("a flat grid has a peak of %g", peak)
	}
	if skew := skewness([]float64{1, 1, 1}); skew != 0 {
		t.Errorf("heights all alike have a skewness of %g", skew)
	}
}

// TestAWavyGridHasAPeakAndSkew
//
//	tests: peakOf, skewness
//	behaviour: a grid holding one wave has a peak wave, and a few tall values among low ones skew above nought
//	anti-test of: TestAFlatGridHasNoPeakAndNoSkew
//	added: 2026-12-10
func TestAWavyGridHasAPeakAndSkew(t *testing.T) {
	const count, side = 16, 100.0
	heights := make([]float64, count*count)
	for at := range heights {
		heights[at] = math.Cos(2 * math.Pi * float64(at%count) / count)
	}
	if peak := peakOf(heights, count, side); !(peak > 0) {
		t.Errorf("a grid of one wave has a peak of %g", peak)
	}
	if skew := skewness([]float64{0, 0, 0, 3}); !(skew > 0) {
		t.Errorf("a few tall values have a skewness of %g", skew)
	}
}

// TestARayThatLeansAwayFromTheSurfaceIsCountedLeaning
//
//	tests: Sea.Seen
//	behaviour: low looks from far off, from every side, are counted where the slope leans away
//	added: 2026-12-10
func TestARayThatLeansAwayFromTheSurfaceIsCountedLeaning(t *testing.T) {
	sea := fixtureSea(t)
	const looks, standoff, low = 200, 100.0, 0.001
	for index := range looks {
		angle := float64(index)
		point := maths.V(float64(index)*1.7, 0, float64(index)*-1.3)
		from := point.Add(maths.V(standoff*math.Cos(angle), low,
			standoff*math.Sin(angle)))
		sea.Seen(point, from, 0)
	}
	if sea.Tally().Leaning == 0 {
		t.Error("no low look met a surface leaning away from it")
	}
}

// TestALookFromHighAboveIsNeverCountedLeaning
//
//	tests: Sea.Seen
//	behaviour: looks straight down from high above meet no slope that leans away from them
//	anti-test of: TestARayThatLeansAwayFromTheSurfaceIsCountedLeaning
//	added: 2026-12-10
func TestALookFromHighAboveIsNeverCountedLeaning(t *testing.T) {
	sea := fixtureSea(t)
	for index := range 200 {
		point := maths.V(float64(index)*1.7, 0, float64(index)*-1.3)
		sea.Seen(point, point.Add(maths.V(0, 1000, 0)), 0)
	}
	if leaning := sea.Tally().Leaning; leaning != 0 {
		t.Errorf("%d looks from straight above leaned away", leaning)
	}
}

// TestARaySkimmingTheSlabIsEndedOnTheMean
//
//	tests: Sea.Hit
//	behaviour: a ray just over the highest crest for the whole search ends on the mean plane, counted
//	added: 2026-12-10
func TestARaySkimmingTheSlabIsEndedOnTheMean(t *testing.T) {
	sea := fixtureSea(t)
	const dive = 1e-6
	ray := maths.Ray{At: maths.V(0, sea.Bounds().Max.Y-seaTouch, 0),
		Dir: maths.V(1, -dive, 0)}
	sea.Hit(ray, 0, 1e9)
	if sea.Tally().OnMean == 0 {
		t.Error("a skimming ray was not counted as ended on the mean")
	}
}

// TestARayThatMeetsTheCrestsIsNotEndedOnTheMean
//
//	tests: Sea.Hit
//	behaviour: a ray down through the slab meets the surface and is not counted as ended on the mean
//	anti-test of: TestARaySkimmingTheSlabIsEndedOnTheMean
//	added: 2026-12-10
func TestARayThatMeetsTheCrestsIsNotEndedOnTheMean(t *testing.T) {
	sea := fixtureSea(t)
	sea.Hit(straightDown(0, 0), 0, 100)
	if onMean := sea.Tally().OnMean; onMean != 0 {
		t.Errorf("a ray down was counted %d times as ended on the mean", onMean)
	}
}

// TestASteepShelfBreaksSurging
//
//	tests: surf.count
//	behaviour: waves reaching a shelf of four in one are counted as surging breakers
//	added: 2026-12-10
func TestASteepShelfBreaksSurging(t *testing.T) {
	_, _, counted := surfed(t, shelf(4))
	if counted.Surging == 0 {
		t.Errorf("a steep shelf counted no surging breakers: %+v", counted)
	}
}

// TestAGentleBeachBreaksMoreSpillingThanSurging
//
//	tests: surf.count
//	behaviour: waves reaching a gentle beach are counted as more spilling breakers than surging
//	anti-test of: TestASteepShelfBreaksSurging
//	added: 2026-12-10
func TestAGentleBeachBreaksMoreSpillingThanSurging(t *testing.T) {
	_, _, counted := surfed(t, beach())
	if counted.Spilling <= counted.Surging {
		t.Errorf("a gentle beach counted %+v", counted)
	}
}

// TestASurfOverAHollowSkipsTheCutSamples
//
//	tests: Sea.Surf
//	behaviour: waves over ground with a hollow are shoaled everywhere but at the samples the coast cuts off
//	added: 2026-12-10
func TestASurfOverAHollowSkipsTheCutSamples(t *testing.T) {
	_, shored, _ := surfed(t, shaped(7, 7, 10, basinHeight))
	if shored == nil {
		t.Fatal("no sea was made over a hollow")
	}
}

// TestASurfOverDeepGroundCutsNothing
//
//	tests: Sea.Surf
//	behaviour: waves over deep ground have no sample cut off
//	anti-test of: TestASurfOverAHollowSkipsTheCutSamples
//	added: 2026-12-10
func TestASurfOverDeepGroundCutsNothing(t *testing.T) {
	_, shored, _ := surfed(t, deep())
	for at, cut := range shored.surf.shore.cut {
		if cut {
			t.Errorf("sample %d of deep ground was cut off", at)
		}
	}
}

// TestAWaveNumberOfNoNumberIsNoNumber
//
//	tests: waveNumber
//	behaviour: a frequency that is no number gives no number, after the rounds are spent
//	added: 2026-12-10
func TestAWaveNumberOfNoNumberIsNoNumber(t *testing.T) {
	if number := waveNumber(math.NaN(), 10); !math.IsNaN(number) {
		t.Errorf("a frequency of no number gave %g", number)
	}
}

// TestAWaveNumberOfARealFrequencyIsANumber
//
//	tests: waveNumber
//	behaviour: a frequency of one radian a second in ten metres of water gives a positive number
//	anti-test of: TestAWaveNumberOfNoNumberIsNoNumber
//	added: 2026-12-10
func TestAWaveNumberOfARealFrequencyIsANumber(t *testing.T) {
	if number := waveNumber(1, 10); !(number > 0) || math.IsInf(number, 0) {
		t.Errorf("a real frequency gave %g", number)
	}
}

// TestAFoldingBandSqueezesWithoutEnd
//
//	tests: squeezed
//	behaviour: where a band's carrying folds the water over, its squeeze has no end
//	added: 2026-12-10
func TestAFoldingBandSqueezesWithoutEnd(t *testing.T) {
	const count, side = 2, 8.0
	band := gridded(count, side)
	for at := range band.StretchXX {
		band.StretchXX[at] = 2
	}
	if squeeze := squeezed(band, 0, 0); !math.IsInf(squeeze, 1) {
		t.Errorf("a folded band squeezed %g", squeeze)
	}
}

// TestABandWithNoStretchSqueezesNothing
//
//	tests: squeezed
//	behaviour: a band that carries its water nowhere squeezes it by nothing
//	anti-test of: TestAFoldingBandSqueezesWithoutEnd
//	added: 2026-12-10
func TestABandWithNoStretchSqueezesNothing(t *testing.T) {
	if squeeze := squeezed(gridded(2, 8), 0, 0); squeeze != 0 {
		t.Errorf("a band with no stretch squeezed %g", squeeze)
	}
}
