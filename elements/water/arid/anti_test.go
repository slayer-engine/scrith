package arid

import (
	"math"
	"slices"
	"testing"

	"github.com/slayer-engine/scrith/maths"
)

// TestADeepGroundCutsNothingOffAndLeavesTheSeaWet
//
//	tests: Sea.Ashore
//	behaviour: over ground far below the sea no sample is cut off and a ray down meets the water
//	anti-test of: TestCoastCutsOffAHollowAndKeepsTheEdgeJoined, TestShoredSeaIsDryOverAHollow
//	added: 2026-12-10
func TestADeepGroundCutsNothingOffAndLeavesTheSeaWet(t *testing.T) {
	shored, _ := ashore(t, fixtureSea(t), deep())
	for at, cut := range shored.coast.cut {
		if cut {
			t.Errorf("sample %d of deep ground was cut off", at)
		}
	}
	if _, hit := shored.Hit(straightDown(30, 30), 0, 100); !hit {
		t.Error("a ray down over deep ground met no water")
	}
}

// TestAShoredSeaIsNotItsWaves
//
//	tests: Sea.height
//	behaviour: over land the shored sea stands lower than its waves
//	anti-test of: TestOpenSeaIsItsWaves
//	added: 2026-12-10
func TestAShoredSeaIsNotItsWaves(t *testing.T) {
	shored, _ := ashore(t, raisedSea(t), shaped(41, 3, 5, rampHeight))
	const land = 190.0
	if shored.height(land, 1) == shored.waves(land, 1) {
		t.Errorf("the surface over land is its waves, %g", shored.waves(land, 1))
	}
}

// TestAshoreTakesGroundItCanRead
//
//	tests: Sea.Ashore
//	behaviour: ground of three columns with a step and heights is taken
//	anti-test of: TestAshoreRefusesWhatItCannotRead
//	added: 2026-12-10
func TestAshoreTakesGroundItCanRead(t *testing.T) {
	good := shaped(3, 3, 1, deepHeight)
	if _, _, err := raisedSea(t).Ashore(good, 0, 0, 0); err != nil {
		t.Fatalf("readable ground was refused: %v", err)
	}
}

// TestTheFarCollarIsTheMeanNotTheCore
//
//	tests: FlatMeanContinuation
//	behaviour: far from the core the continuation is the mean level with no slope
//	anti-test of: TestFlatMeanContinuationPreservesCoreHeightAndNormalExactly
//	added: 2026-12-10
//
// The core's edge, by contrast, stands off the mean.
func TestTheFarCollarIsTheMeanNotTheCore(t *testing.T) {
	flat, err := NewFlatMeanContinuation(continuationCore(t, false),
		coverMean, coverCollar)
	if err != nil {
		t.Fatal(err)
	}
	if height, east, south := flat.sample(100, 0); height != coverMean ||
		east != 0 || south != 0 {
		t.Errorf("far away the surface is %g with slope %g, %g", height, east,
			south)
	}
	if edge, _, _ := flat.sample(4, 0); edge == coverMean {
		t.Error("the core's edge stands on the mean")
	}
}

// TestAContinuationOfSoundSamplesIsBuilt
//
//	tests: NewFlatMeanContinuation, NewInfiniteMeanContinuation, NewBoundedInfiniteMeanContinuation
//	behaviour: a flat and a sloped core with a collar within one core's width are continued, three ways
//	anti-test of: TestFlatMeanContinuationRejectsInvalidOrOverBudgetInputs, TestFlatMeanContinuationNamesItsSpectralNormalRefusal
//	added: 2026-12-10
func TestAContinuationOfSoundSamplesIsBuilt(t *testing.T) {
	for _, flat := range []bool{true, false} {
		core := continuationCore(t, flat)
		if _, err := NewFlatMeanContinuation(core, coverMean, coverCollar); err != nil {
			t.Errorf("flat %t: %v", flat, err)
		}
		if _, err := NewInfiniteMeanContinuation(core, coverMean, coverCollar); err != nil {
			t.Errorf("infinite, flat %t: %v", flat, err)
		}
		if _, err := NewBoundedInfiniteMeanContinuation(core, coverMean, coverCollar); err != nil {
			t.Errorf("bounded, flat %t: %v", flat, err)
		}
	}
}

// TestAnUnsmoothedContinuationsNormalIsItsGeometricOne
//
//	tests: InfiniteMeanContinuation.Normal
//	behaviour: with no smoothing the normal is the geometric one at every place
//	anti-test of: TestInfiniteOceanSmoothNormalsKeepTheSameInterface, TestSmoothOceanContinuationKeepsTheExactBoundarySide
//	added: 2026-12-10
func TestAnUnsmoothedContinuationsNormalIsItsGeometricOne(t *testing.T) {
	surface, err := NewInfiniteMeanContinuation(continuationCore(t, false),
		coverMean, coverCollar)
	if err != nil {
		t.Fatal(err)
	}
	for _, east := range []float64{0, 1.5, 3.9, 5} {
		point := maths.V(east, 0, 0.5)
		if surface.Normal(point) != surface.GeometricNormal(point) {
			t.Errorf("at %g east an unsmoothed normal is not the geometric one", east)
		}
	}
}

// TestACoreOffTheMeanIsNoExactPlane
//
//	tests: InfiniteMeanContinuation.ExactPlaneLevel
//	behaviour: a sloped core is no plane
//	anti-test of: TestInfiniteContinuationExactPlaneRequiresCoreAndCollarAgreement
//	added: 2026-12-10
func TestACoreOffTheMeanIsNoExactPlane(t *testing.T) {
	surface, err := NewInfiniteMeanContinuation(continuationCore(t, false),
		coverMean, coverCollar)
	if err != nil {
		t.Fatal(err)
	}
	if level, plane := surface.ExactPlaneLevel(); plane {
		t.Errorf("a sloped core is the plane at %g", level)
	}
}

// TestARayThatCannotReachTheSurfaceFindsNothing
//
//	tests: InfiniteMeanContinuation.Hit
//	behaviour: a ray out of range, past its near, or climbing away from above meets nothing
//	anti-test of: TestInfiniteMeanContinuationUsesExactCoreHitForGrazingCrossing, TestInfiniteMeanContinuationFindsASkyRayFromUnderTheCollar, TestInfiniteMeanContinuationFindsAViewRayAcrossTheCoreEdgeBeforeAirSideSample, TestInfiniteMeanContinuationFindsTIRViewRayCrossingInCollar, TestInfiniteMeanContinuationFindsCollarHitBeforeCore, TestInfiniteMeanContinuationFindsAGrazingViewRayCrossingInTheCollar, TestInfiniteMeanContinuationFindsAWaterToSkyCollarCrossing, TestInfiniteMeanContinuationFindsADeepSourceRayCrossing
//	added: 2026-12-10
func TestARayThatCannotReachTheSurfaceFindsNothing(t *testing.T) {
	surface, err := NewInfiniteMeanContinuation(continuationCore(t, false),
		coverMean, coverCollar)
	if err != nil {
		t.Fatal(err)
	}
	for name, row := range map[string]struct {
		ray       maths.Ray
		near, far float64
	}{
		"out of range": {maths.Ray{At: maths.V(0, 1000, 0),
			Dir: maths.V(0, -1, 0)}, 0, 10},
		"past its near": {maths.Ray{At: maths.V(0, 5, 0),
			Dir: maths.V(0, -1, 0)}, 100, 200},
		"climbing away": {maths.Ray{At: maths.V(0, 5, 0),
			Dir: maths.V(0, 1, 0)}, 0, 200},
	} {
		if along, hit := surface.Hit(row.ray, row.near, row.far); hit {
			t.Errorf("%s: met the surface at %g", name, along)
		}
	}
}

// TestAWindSeaIsNotAPlane
//
//	tests: Sea.Normal
//	behaviour: a sea under a 7 m/s wind leans away from up somewhere
//	anti-test of: TestSeaStillSeaIsAPlane
//	added: 2026-12-10
func TestAWindSeaIsNotAPlane(t *testing.T) {
	sea := fixtureSea(t)
	for index := range 50 {
		point := maths.V(float64(index)*3.7, 0, float64(index)*-2.9)
		if sea.Normal(point) != maths.Up {
			return
		}
	}
	t.Error("a wind sea faced up at fifty places")
}

// TestAPointAboveTheBoundsIsClearOfTheSurface
//
//	tests: Sea.Bounds, Sea.Distance
//	behaviour: a point above the bounds is a positive distance from the surface
//	anti-test of: TestSeaBoundsHoldTheSurface
//	added: 2026-12-10
func TestAPointAboveTheBoundsIsClearOfTheSurface(t *testing.T) {
	sea := fixtureSea(t)
	above := maths.V(0, sea.Bounds().Max.Y+10, 0)
	if gap := sea.Distance(above); !(gap > 0) {
		t.Errorf("a point above the bounds is %g from the surface", gap)
	}
}

// TestASeaDiffersWhereItIsNotAPeriodApart
//
//	tests: Sea.height
//	behaviour: two places a third of a period apart stand at different heights
//	anti-test of: TestSeaRepeatsOnlyAtItsLongestBand
//	added: 2026-12-10
func TestASeaDiffersWhereItIsNotAPeriodApart(t *testing.T) {
	sea := fixtureSea(t)
	one := sea.height(1.3, 2.7)
	other := sea.height(1.3+sea.period/3, 2.7)
	if one == other {
		t.Errorf("places a third of a period apart both stand at %g", one)
	}
}

// TestSeaTakesBandsItCanHold
//
//	tests: seaOf
//	behaviour: one finite square band is made into a sea of one band
//	anti-test of: TestSeaRefusesBandsItCannotHold
//	added: 2026-12-10
func TestSeaTakesBandsItCanHold(t *testing.T) {
	if sea := raisedSea(t); len(sea.bands) != 1 {
		t.Errorf("a sea of one band holds %d", len(sea.bands))
	}
}

// TestUnseenIsSomethingUnderAFreshWind
//
//	tests: Sea.Unseen
//	behaviour: under a 7 m/s wind some slope variance lies in waves shorter than any band
//	anti-test of: TestUnseenIsNoughtUnderAMirrorCalmWind
//	added: 2026-12-10
func TestUnseenIsSomethingUnderAFreshWind(t *testing.T) {
	if unseen := fixtureSea(t).Unseen(); !(unseen > 0) {
		t.Errorf("a fresh wind leaves %g unseen", unseen)
	}
}

// TestAnotherTimeIsAnotherHeightField
//
//	tests: NewHeightField
//	behaviour: the same sea ten seconds later is a field with other heights
//	anti-test of: TestHeightFieldIsDeterministicAtAnExplicitTime
//	added: 2026-12-10
func TestAnotherTimeIsAnotherHeightField(t *testing.T) {
	config := testConfig()
	first, err := NewHeightField(config)
	if err != nil {
		t.Fatal(err)
	}
	config.Seconds += 10
	later, err := NewHeightField(config)
	if err != nil {
		t.Fatal(err)
	}
	now, _, _, _, _, _ := first.Pack()
	then, _, _, _, _, _ := later.Pack()
	if slices.Equal(now, then) || math.IsNaN(now[0]) {
		t.Error("the same sea ten seconds apart has the same heights")
	}
}
