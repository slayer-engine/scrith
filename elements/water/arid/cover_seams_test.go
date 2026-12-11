package arid

import (
	"errors"
	"testing"

	"go.uber.org/mock/gomock"

	"github.com/slayer-engine/scrith/elements/water/arid/mocks"
	"github.com/slayer-engine/scrith/elements/water/arid/oceantex"
	"github.com/slayer-engine/scrith/materials"
	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/scene/shape"
	"github.com/slayer-engine/scrith/scene/thing"
)

// errSeam is the failure a mock gives for a call that, for what arid sends
// it, never fails.
var errSeam = errors.New("a call that never fails, failing")

// seamCove is a cove of a small water, whose shaper the test may replace.
func seamCove(t *testing.T, composition *materials.WaterComposition) *Cove {
	t.Helper()
	made, err := New([]thing.Thing{{Shape: shape.Plane{}}}, &Water{
		Name: "seam cove", Sea: oceantex.Sea{Wind: 3, Fetch: 1100, Depth: 8},
		Extinction: maths.Grey(.1), Extent: 24, Collar: 6, Samples: 33, Seed: 8,
		Composition: composition, OpticalSource: "a test",
	})
	if err != nil {
		t.Fatal(err)
	}
	return made
}

// TestASmoothingThatFailsIsRefused
//
//	tests: InfiniteMeanContinuation.WithApproximateSmoothNormals
//	behaviour: when the shape package cannot smooth the core, the continuation is refused with its error
//	anti-test of: TestInfiniteOceanSmoothNormalsKeepTheSameInterface
//	added: 2026-12-10
func TestASmoothingThatFailsIsRefused(t *testing.T) {
	surface, err := NewInfiniteMeanContinuation(continuationCore(t, false), 0, 2)
	if err != nil {
		t.Fatal(err)
	}
	shapes := mocks.NewMockshaper(gomock.NewController(t))
	shapes.EXPECT().Smooth(gomock.Any()).Return(nil, errSeam)
	smooth, err := surface.smoothedBy(shapes)
	if !errors.Is(err, errSeam) || smooth != nil {
		t.Fatalf("a core that could not be smoothed gave %v, %v", smooth, err)
	}
}

// TestACoveWhoseSmoothingFailsDoesNotAdvance
//
//	tests: Cove.Advance
//	behaviour: when the water's surface cannot be smoothed the cove does not advance and keeps its world
//	anti-test of: TestAdvanceSharesTheWaterAndKeepsTheShore
//	added: 2026-12-10
func TestACoveWhoseSmoothingFailsDoesNotAdvance(t *testing.T) {
	made := seamCove(t, nil)
	shapes := mocks.NewMockshaper(gomock.NewController(t))
	shapes.EXPECT().Smooth(gomock.Any()).Return(nil, errSeam)
	made.shapes = shapes
	if err := made.Advance(0, nil); !errors.Is(err, errSeam) {
		t.Fatalf("a surface that could not be smoothed advanced: %v", err)
	}
	if made.World().OceanSurface != nil {
		t.Fatal("a cove that did not advance published water")
	}
}

// TestACoveCarriesItsWaterComposition
//
//	tests: New
//	behaviour: the composition a water is given stays on the medium of the surface the cove stages
//	anti-test of: TestACoveWithoutCompositionStagesWaterWithNone
//	added: 2026-12-10
func TestACoveCarriesItsWaterComposition(t *testing.T) {
	composition, err := materials.NewWaterComposition(
		&materials.WaterObservation{Value: 35, Source: "a test"}, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	made := seamCove(t, composition)
	if err := made.Advance(0, nil); err != nil {
		t.Fatal(err)
	}
	medium := made.World().OceanSurface.Boundary.Material.ClearMedium
	got, source, carried := medium.WaterComposition()
	if !carried || got != composition || source != "a test" {
		t.Fatalf("the medium carries %v from %q, %t", got, source, carried)
	}
}

// TestACoveWithoutCompositionStagesWaterWithNone
//
//	tests: New
//	behaviour: a water given no composition stages a surface whose medium carries none
//	anti-test of: TestACoveCarriesItsWaterComposition
//	added: 2026-12-10
func TestACoveWithoutCompositionStagesWaterWithNone(t *testing.T) {
	made := seamCove(t, nil)
	if err := made.Advance(0, nil); err != nil {
		t.Fatal(err)
	}
	medium := made.World().OceanSurface.Boundary.Material.ClearMedium
	if got, _, carried := medium.WaterComposition(); carried || got != nil {
		t.Fatalf("the medium carries %v, %t", got, carried)
	}
}

// TestACoreThatCannotBeCopiedIsRefused
//
//	tests: newFlatMeanContinuation
//	behaviour: a core the shape package cannot copy for the continuation is refused with its error
//	anti-test of: TestFlatMeanContinuationOwnsSamplesAndBounds
//	added: 2026-12-10
func TestACoreThatCannotBeCopiedIsRefused(t *testing.T) {
	shapes := mocks.NewMockshaper(gomock.NewController(t))
	shapes.EXPECT().Field(gomock.Any(), 9, 8.0).Return(nil, errSeam)
	continued, err := newFlatMeanContinuation(shapes,
		continuationCore(t, false), 0, 2, false)
	if !errors.Is(err, errSeam) || continued != nil {
		t.Fatalf("a core that could not be copied gave %v, %v", continued, err)
	}
}

// TestAHeightFieldTheShapePackageRefusesIsRefused
//
//	tests: NewHeightField
//	behaviour: when the shape package refuses the sampled heights, the field is refused with its error
//	anti-test of: TestHeightFieldUsesPeriodicEastNorthUpCascadesInEastUpSouth
//	added: 2026-12-10
func TestAHeightFieldTheShapePackageRefusesIsRefused(t *testing.T) {
	shapes := mocks.NewMockshaper(gomock.NewController(t))
	config := testConfig()
	shapes.EXPECT().Field(gomock.Any(), config.Samples,
		config.Extent).Return(nil, errSeam)
	field, err := newHeightField(shapes, config)
	if !errors.Is(err, errSeam) || field != nil {
		t.Fatalf("heights the shape package refused gave %v, %v", field, err)
	}
}

// TestSpectralNormalsTheShapePackageRefusesAreRefused
//
//	tests: NewHeightField
//	behaviour: when the shape package refuses the spectral slopes, the field is refused with its error
//	anti-test of: TestSpectralShadingNormalsKeepGeometryAndUseEastNorthSlopes
//	added: 2026-12-10
func TestSpectralNormalsTheShapePackageRefusesAreRefused(t *testing.T) {
	config := testConfig()
	config.SpectralShadingNormals = true
	shapes := mocks.NewMockshaper(gomock.NewController(t))
	shapes.EXPECT().Field(gomock.Any(), config.Samples, config.Extent).DoAndReturn(
		shapeFields{}.Field)
	shapes.EXPECT().Spectral(gomock.Any(), gomock.Any(),
		gomock.Any()).Return(nil, errSeam)
	field, err := newHeightField(shapes, config)
	if !errors.Is(err, errSeam) || field != nil {
		t.Fatalf("slopes the shape package refused gave %v, %v", field, err)
	}
}

// TestASeaWithNoBandsIsRefused
//
//	tests: NewSea
//	behaviour: a sea source that gives no bands is refused
//	anti-test of: TestSeaStillSeaIsAPlane
//	added: 2026-12-10
func TestASeaWithNoBandsIsRefused(t *testing.T) {
	source := mocks.NewMockseaSource(gomock.NewController(t))
	source.EXPECT().Cascades(0.0, uint64(7)).Return(nil, nil)
	if sea, err := newSea(source, 0, 7); err == nil || sea != nil {
		t.Fatalf("a sea of no bands was made: %v, %v", sea, err)
	}
}

// TestASeaWhoseSlopeIsNoNumberIsRefused
//
//	tests: NewSea
//	behaviour: when the sea cannot say its slope budget, the sea is refused with its error
//	anti-test of: TestSeaGlintBudgetSplitsTheTotal
//	added: 2026-12-10
func TestASeaWhoseSlopeIsNoNumberIsRefused(t *testing.T) {
	bands, err := oceantex.WaveCascades(windSea, 0, 7)
	if err != nil {
		t.Fatal(err)
	}
	source := mocks.NewMockseaSource(gomock.NewController(t))
	source.EXPECT().Cascades(0.0, uint64(7)).Return(bands, nil)
	source.EXPECT().Budget(gomock.Any(), gomock.Any()).Return(
		oceantex.SlopeBudget{}, errSeam)
	if sea, err := newSea(source, 0, 7); !errors.Is(err, errSeam) ||
		sea != nil {
		t.Fatalf("a sea with no slope was made: %v, %v", sea, err)
	}
}
