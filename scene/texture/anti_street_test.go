package texture

import (
	"math"
	"testing"

	"github.com/slayer-engine/scrith/maths"
)

// TestALoneRaySeesTheMottlingOfTheRoad
//
//	tests: Asphalt.At
//	behaviour: a lone ray along a road sees a colour a wide pixel does not see everywhere, the binder mottled
//	anti-test of: TestAWidePixelSeesTheSameRoadEverywhere
//	added: 2026-12-10
//
// Held in full: a lone ray along a road sees a colour that is not the one a
// wide pixel sees everywhere, the binder being mottled.
func TestALoneRaySeesTheMottlingOfTheRoad(t *testing.T) {
	road := pavedFor(0.3)
	first := road.Within(maths.V(0.1, 0, 0.2), 4)
	for index := range 40 {
		at := maths.V(0.037*float64(index), 0, 0.091*float64(index))
		if math.Abs(road.At(at).Luminance()-first.Luminance()) > 1e-6 {
			return
		}
	}
	t.Error("a lone ray saw an even road, which has mottling")
}

// TestARoadWithoutTracksHasNoTrack
//
//	tests: Asphalt.track
//	behaviour: a road with no tracks has no track at the distance of a wheel
//	anti-test of: TestWheelTracksAreDampBeforeTheRoadBetween
//	added: 2026-12-10
func TestARoadWithoutTracksHasNoTrack(t *testing.T) {
	road := pavedFor(0.2)
	road.Tracks = 0
	if road.track(1.75) != 0 {
		t.Error("a road without tracks has a track")
	}
}

// TestTheMiddleOfASlabIsNotInAJoint
//
//	tests: Slabs.InJoint
//	behaviour: the middle of a slab, and a point well inside it, are not in a joint
//	anti-test of: TestPavingSlabsDarkenWhenWetAndHaveJoints
//	added: 2026-12-10
func TestTheMiddleOfASlabIsNotInAJoint(t *testing.T) {
	slabs := Slabs{Slab: maths.RGB(0.3, 0.3, 0.3), Size: 0.6, Joint: 0.02,
		Seed: 3}
	for _, at := range []maths.Vec{maths.V(0.3, 0, 0.3), maths.V(0.2, 0, 0.2)} {
		if slabs.InJoint(at) {
			t.Errorf("the point %v inside a slab is in a joint", at)
		}
	}
}

// TestANarrowPixelSeesAJointNotASlab
//
//	tests: Slabs.jointed
//	behaviour: a lone ray finds more joint at a joint's middle than a slab's; a wide pixel finds the same
//	anti-test of: TestAWidePixelSeesPavingAsOneShare
//	added: 2026-12-10
//
// Held in full: a lone ray finds more joint at the middle of a joint than at
// the middle of a slab, where a wide pixel finds the same.
func TestANarrowPixelSeesAJointNotASlab(t *testing.T) {
	slabs := Slabs{Slab: maths.RGB(0.3, 0.3, 0.3), Size: 0.6, Joint: 0.02,
		Seed: 3}
	joint, slab := maths.V(0.6, 0, 0.3), maths.V(0.3, 0, 0.3)
	if !(slabs.jointed(joint, 0) > slabs.jointed(slab, 0)) {
		t.Errorf("a lone ray finds %g of joint in a joint and %g on a slab",
			slabs.jointed(joint, 0), slabs.jointed(slab, 0))
	}
}

// TestAGratingSeenWideIsItsMean
//
//	tests: Grate.Within
//	behaviour: a grating seen by a pixel as wide as its pitch is the bar's light less the slots' share
//	anti-test of: TestAGratingHasBarsAndBlackSlots
//	added: 2026-12-10
//
// Held in full: a grating seen by a pixel as wide as its pitch is the bar's
// light less the slots' share, and not the black of a slot.
func TestAGratingSeenWideIsItsMean(t *testing.T) {
	grate := Grate{Bar: maths.RGB(0.2, 0.2, 0.2), Pit: maths.RGB(0, 0, 0),
		Pitch: 0.06}
	bar := grate.At(maths.V(0, 0, 0.01))
	mean := grate.Within(maths.V(0, 0, 0.05), 1)
	want := bar.Scale(1 - grateSlot)
	if math.Abs(mean.Luminance()-want.Luminance()) > 1e-9 || mean.Luminance() == 0 {
		t.Errorf("seen wide, %v; want %v", mean, want)
	}
}

// TestAFeatureIsLostToAWidePixel
//
//	tests: resolved
//	behaviour: a feature is not resolved at all by a pixel as wide as it or wider
//	anti-test of: TestAFeatureResolvesAsThePixelNarrows
//	added: 2026-12-10
func TestAFeatureIsLostToAWidePixel(t *testing.T) {
	if resolved(0.1, 0.1) != 0 || resolved(0.1, 1) != 0 {
		t.Error("a wide pixel sees a feature")
	}
}
