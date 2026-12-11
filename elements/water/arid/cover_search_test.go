package arid

import (
	"math"
	"testing"
	"time"

	"github.com/slayer-engine/scrith/elements/water/arid/oceantex"
	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/scene/thing"
)

// the numbers the swept rays and the refused coves are laid out by
const (
	// sweepFar is how far along a swept ray a hit is looked for, in
	// metres. Picked: past where the shallowest swept ray meets the plane.
	sweepFar = 1e4
	// sweepStart is how far west of the core, in metres, the swept rays
	// begin: well outside the core and its collar.
	sweepStart = -20.0
	// sweepResidual is how far, in metres, a hit may stand off the
	// surface it is a hit of. Picked: the continuation's own tolerance is
	// finer, so this is a bound the answer must keep, not a match to it.
	sweepResidual = 1e-6
	// sweepClear is how high, in metres, a ray begins to be over every
	// part of the sloped core, whose highest ground is a third of a metre.
	sweepClear = 0.5
	// landEast is a place east of the beach's waterline, which is at 150 m.
	landEast = 220.0
	// coveSamples is a sample count under the two a height field needs.
	coveSamples = 1
)

// sweepAngles are the angles, in radians below the horizontal, the swept
// rays go at: from steep to grazing.
var sweepAngles = []float64{1e-1, 1e-2, 1e-3, 1e-4, 1e-5, 1e-6}

// sweepHeights are how high, in metres, the swept rays begin over the
// mean plane: nearly on it, a little over it and well over it.
var sweepHeights = []float64{0.001, 0.05, 0.5}

// sweepAcross are the lines, in metres across the core, the swept rays
// run along.
var sweepAcross = []float64{-3, -0.7, 0, 1.3, 3}

// sweptRays is a table of rays from west of the continuation, going east
// at each angle, height and line: down when facing is -1, up when 1.
func sweptRays(facing float64) []maths.Ray {
	var rays []maths.Ray
	for _, angle := range sweepAngles {
		for _, height := range sweepHeights {
			for _, across := range sweepAcross {
				rays = append(rays, maths.Ray{
					At:  maths.V(sweepStart, height, across),
					Dir: maths.V(math.Cos(angle), facing*math.Sin(angle), 0)})
			}
		}
	}
	return rays
}

// TestEveryRayOfASweepOverASlopedCoreFindsItsFirstSurface
//
//	tests: InfiniteMeanContinuation.Hit
//	behaviour: a table of steep to grazing rays over a sloped core each meets the surface, at a place on it
//	added: 2026-12-10
func TestEveryRayOfASweepOverASlopedCoreFindsItsFirstSurface(t *testing.T) {
	surface, err := NewInfiniteMeanContinuation(continuationCore(t, false),
		coverMean, coverCollar)
	if err != nil {
		t.Fatal(err)
	}
	for _, ray := range sweptRays(-1) {
		along, hit := surface.Hit(ray, 0, sweepFar)
		reaches := ray.At.Y/-ray.Dir.Y < sweepFar
		if reaches && !hit {
			t.Fatalf("ray %v over a plane it reaches was not hit", ray)
		}
		if !hit {
			continue
		}
		if gap := surface.Distance(ray.Point(along)); math.Abs(gap) >
			sweepResidual {
			t.Fatalf("ray %v hit at %g, %g m off the surface", ray, along,
				gap)
		}
	}
}

// TestNoRayOfASweepGoingUpMeetsTheSurface
//
//	tests: InfiniteMeanContinuation.Hit
//	behaviour: the same table turned to go up from over the core's highest ground meets nothing
//	anti-test of: TestEveryRayOfASweepOverASlopedCoreFindsItsFirstSurface
//	added: 2026-12-10
func TestNoRayOfASweepGoingUpMeetsTheSurface(t *testing.T) {
	surface, err := NewInfiniteMeanContinuation(continuationCore(t, false),
		coverMean, coverCollar)
	if err != nil {
		t.Fatal(err)
	}
	for _, ray := range sweptRays(1) {
		if ray.At.Y < sweepClear {
			continue
		}
		if along, hit := surface.Hit(ray, 0, sweepFar); hit {
			t.Fatalf("ray %v going up hit at %g", ray, along)
		}
	}
}

// TestACoveRefusesWaterItCannotShow
//
//	tests: New, Cove.Advance
//	behaviour: water with no name, a negative extinction, too few samples or no collar is refused
//	added: 2026-12-10
func TestACoveRefusesWaterItCannotShow(t *testing.T) {
	whole := func() Water {
		return Water{Name: "test cove", Sea: oceantex.Sea{Wind: 3,
			Fetch: 1100, Depth: 8}, Extinction: maths.Grey(.1), Extent: 24,
			Collar: 6, Samples: 33, Seed: 8}
	}
	unnamed, murky := whole(), whole()
	unnamed.Name, murky.Extinction = "", maths.Grey(-1)
	for name, water := range map[string]Water{"no name": unnamed,
		"a negative extinction": murky} {
		if _, err := New(nil, &water); err == nil {
			t.Errorf("%s: a cove was made", name)
		}
	}
	coarse, bare := whole(), whole()
	coarse.Samples, bare.Collar = coveSamples, 0
	for name, water := range map[string]Water{"too few samples": coarse,
		"no collar": bare} {
		made, err := New(nil, &water)
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if err := made.Advance(time.Second, nil); err == nil {
			t.Errorf("%s: a frame was staged", name)
		}
	}
}

// TestACoveStagesWaterItCanShow
//
//	tests: New, Cove.Advance
//	behaviour: the same recipe with a name, an extinction, samples and a collar stages a frame
//	anti-test of: TestACoveRefusesWaterItCannotShow
//	added: 2026-12-10
func TestACoveStagesWaterItCanShow(t *testing.T) {
	made, err := New([]thing.Thing{}, &Water{Name: "test cove",
		Sea:        oceantex.Sea{Wind: 3, Fetch: 1100, Depth: 8},
		Extinction: maths.Grey(.1), Extent: 24, Collar: 6, Samples: 33,
		Seed: 8})
	if err != nil {
		t.Fatal(err)
	}
	if err := made.Advance(time.Second, nil); err != nil {
		t.Errorf("a whole recipe was refused: %v", err)
	}
}

// TestASurfedSeaTakesAPlaceThatIsNoNumberAsTheOpenSeas
//
//	tests: surf.height, surf.normal
//	behaviour: a place that is not a number has no waves in the surf and an upward normal
//	added: 2026-12-10
func TestASurfedSeaTakesAPlaceThatIsNoNumberAsTheOpenSeas(t *testing.T) {
	_, shored, _ := surfed(t, beach())
	nowhere := math.NaN()
	got, want := shored.height(nowhere, 5), shored.waves(nowhere, 5)
	if got != want && !(math.IsNaN(got) && math.IsNaN(want)) {
		t.Errorf("height %g at no place, the open sea's %g", got, want)
	}
	if normal := shored.surf.normal(shored, nowhere, 5); normal !=
		maths.V(0, 1, 0) {
		t.Errorf("a normal of %v at no place", normal)
	}
}

// TestASurfedSeaLeansWhereThePlaceIsReal
//
//	tests: surf.normal
//	behaviour: at a place that is a number in the shallows the normal is not straight up
//	anti-test of: TestASurfedSeaTakesAPlaceThatIsNoNumberAsTheOpenSeas
//	added: 2026-12-10
func TestASurfedSeaLeansWhereThePlaceIsReal(t *testing.T) {
	_, shored, _ := surfed(t, beach())
	if normal := shored.surf.normal(shored, 100, 5); normal ==
		maths.V(0, 1, 0) {
		t.Error("the surface of the shallows was flat")
	}
}

// TestACoveWithABoundedEdgeStagesItsWater
//
//	tests: Cove.Advance
//	behaviour: water that limits its edge's extrapolation stages a frame with an ocean surface
//	anti-test of: TestACoveRefusesWaterItCannotShow
//	added: 2026-12-10
func TestACoveWithABoundedEdgeStagesItsWater(t *testing.T) {
	made, err := New(nil, &Water{Name: "test cove",
		Sea:        oceantex.Sea{Wind: 3, Fetch: 1100, Depth: 8},
		Extinction: maths.Grey(.1), Extent: 24, Collar: 6, Samples: 33,
		Seed: 8, BoundedEdge: true})
	if err != nil {
		t.Fatal(err)
	}
	if err := made.Advance(time.Second, nil); err != nil {
		t.Fatal(err)
	}
	if made.World().OceanSurface == nil {
		t.Error("no ocean surface was staged")
	}
}

// TestASeaTheSpectrumRefusesIsRefused
//
//	tests: NewHeightField, NewSea
//	behaviour: a sea whose wind is not a number makes no height field and no sea
//	anti-test of: TestACoveStagesWaterItCanShow
//	added: 2026-12-10
func TestASeaTheSpectrumRefusesIsRefused(t *testing.T) {
	windless := oceantex.Sea{Wind: math.NaN(), Fetch: 1100, Depth: 8}
	if _, err := NewHeightField(HeightFieldConfig{Sea: windless, Extent: 24,
		Samples: 33, Seed: 8}); err == nil {
		t.Error("a height field was made of a sea of no wind")
	}
	if _, err := NewSea(windless, 0, 8); err == nil {
		t.Error("a sea was made of a wind that is no number")
	}
}

// TestNothingBreaksOnTheLandOfASurf
//
//	tests: Sea.whitecap
//	behaviour: no water over land, no whitecap
//	anti-test of: TestWhitecapIsAllWhereTheWaterFallsPastTheThreshold
//	added: 2026-12-10
func TestNothingBreaksOnTheLandOfASurf(t *testing.T) {
	_, shored, _ := surfed(t, beach())
	if cover := shored.whitecap(landEast, 5); cover != 0 {
		t.Errorf("whitecaps over %g of the land", cover)
	}
}
