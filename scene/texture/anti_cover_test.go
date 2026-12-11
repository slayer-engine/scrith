package texture

import (
	"math"
	"testing"

	"github.com/slayer-engine/scrith/maths"
)

// TestCoverIsWholeOutsideItsBlend
//
//	tests: Cover.At
//	behaviour: below the foot of a blend the layer is whole, and above its head the cover under it is whole
//	anti-test of: TestCoverBlendsAcrossItsWidthCentredOnTheEdge
//	added: 2026-12-10
func TestCoverIsWholeOutsideItsBlend(t *testing.T) {
	lowRange := NewRange(math.Inf(-1), 6, coveredBlend)
	anyRange := NewRange(math.Inf(-1), math.Inf(1), 0)
	cover := NewCover(coveredRock, coveredSea).Over(coveredSand, lowRange, anyRange)
	for name, want := range map[string]struct {
		height float64
		colour maths.Light
	}{
		"under the blend": {3, coveredSand},
		"over the blend":  {9, coveredRock},
	} {
		if got := cover.At(maths.V(0, coveredSea+want.height, 0)); !sameLight(got, want.colour) {
			t.Errorf("%s: %v, want %v", name, got, want.colour)
		}
	}
}

// TestCoverLayerWithOneRuleLeavesWhatItsRuleDoesNotHold
//
//	tests: Cover.Facing
//	behaviour: a layer of only a height is not laid above it; one of only a slope is not laid on a steep face
//	anti-test of: TestCoverLayerWithOneRuleHoldsByThatRuleAlone
//	added: 2026-12-10
//
// Held in full: a layer that says only a height is not laid above it, and one
// that says only a slope is not laid on a steep face.
func TestCoverLayerWithOneRuleLeavesWhatItsRuleDoesNotHold(t *testing.T) {
	anything := NewRange(math.Inf(-1), math.Inf(1), 0)
	byHeight := NewCover(coveredRock, coveredSea).Over(coveredSand,
		NewRange(math.Inf(-1), 6, coveredBlend), anything)
	bySlope := NewCover(coveredRock, coveredSea).Over(coveredGrass, anything,
		NewRange(math.Inf(-1), 0.5, coveredBlend/10))
	for name, want := range map[string]struct {
		cover  Cover
		height float64
		normal maths.Vec
	}{
		"high, level, by height": {byHeight, 40, coveredLevel},
		"high, steep, by slope":  {bySlope, 40, coveredSteep},
	} {
		got := want.cover.Facing(maths.V(0, coveredSea+want.height, 0),
			maths.Vec{}, want.normal)
		if !sameLight(got, coveredRock) {
			t.Errorf("%s: %v, want the rock", name, got)
		}
	}
}

// TestOverLaysTheLayerOnTheCoverItReturns
//
//	tests: Cover.Over
//	behaviour: the cover Over returns paints the layer where its range holds and the cover it was laid on elsewhere
//	anti-test of: TestOverLeavesTheCoverItIsCalledOnAlone
//	added: 2026-12-10
func TestOverLaysTheLayerOnTheCoverItReturns(t *testing.T) {
	anything := NewRange(math.Inf(-1), math.Inf(1), 0)
	laid := NewCover(coveredRock, coveredSea).
		Over(coveredSand, NewRange(100, math.Inf(1), 0), anything)
	if got := laid.At(maths.V(0, coveredSea+500, 0)); got != coveredSand {
		t.Errorf("above the layer's foot the cover is %v, want sand", got)
	}
	if got := laid.At(maths.V(0, coveredSea+50, 0)); got != coveredRock {
		t.Errorf("below the layer's foot the cover is %v, want rock", got)
	}
}

// TestCoverPaintsTheUndersideOfGroundAsItsTop
//
//	tests: leanOf, Cover.Facing
//	behaviour: the underside of a face leans as its top does and is painted as its top is
//	anti-test of: TestCoverReadsTheLeanOfANormal
//	added: 2026-12-10
func TestCoverPaintsTheUndersideOfGroundAsItsTop(t *testing.T) {
	underSteep := maths.V(-math.Sqrt2/2, -math.Sqrt2/2, 0)
	if got := leanOf(underSteep); !(math.Abs(got-1) <= coveredTolerance) {
		t.Errorf("the underside of a forty-five degree face leans %v, want 1", got)
	}
	cover := coveredShore()
	point := maths.V(0, coveredSea+1, 0)
	if cover.Facing(point, maths.Vec{}, maths.V(0, -1, 0)) !=
		cover.Facing(point, maths.Vec{}, coveredLevel) {
		t.Error("the underside of level ground was painted unlike its top")
	}
}

// TestRangeWeighsNothingOutsideWhatItHolds
//
//	tests: Range.Weight
//	behaviour: a range above ten weighs nothing below it, and one from ten to twenty weighs nothing outside it
//	anti-test of: TestRangeWeighsWhatItHolds
//	added: 2026-12-10
func TestRangeWeighsNothingOutsideWhatItHolds(t *testing.T) {
	above := NewRange(10, math.Inf(1), coveredBlend)
	if above.Weight(0) != 0 {
		t.Errorf("a range above ten weighs %v below", above.Weight(0))
	}
	between := NewRange(10, 20, coveredBlend)
	if between.Weight(5) != 0 || between.Weight(25) != 0 {
		t.Errorf("a range from ten to twenty weighs %v and %v out",
			between.Weight(5), between.Weight(25))
	}
}

// TestCoverWithAMottleOfNoSpanIsItsBase
//
//	tests: Cover.WithMottle
//	behaviour: a cover given a mottle of no span has no grains and is its base colour wherever it is read
//	anti-test of: TestCoverMottleKeepsDatumAndFiltersRelief
//	added: 2026-12-10
func TestCoverWithAMottleOfNoSpanIsItsBase(t *testing.T) {
	cover := NewCover(coveredGrass, 0).WithMottle(Mottle{}, maths.V(31000, 0, -12000))
	for _, point := range []maths.Vec{maths.V(12.71, .2, -25.43), maths.V(13.24, .2, -24.6)} {
		if got := cover.At(point); !sameLight(got, coveredGrass) {
			t.Errorf("at %v a cover of no mottle is %v, not its base", point, got)
		}
	}
}

// TestCoverOutsideItsStripsIsItsBase
//
//	tests: Cover.OverStrips
//	behaviour: past a strip's width from its line, in map coordinates, the cover is the base under it
//	anti-test of: TestCoverStripsUseMapCoordinatesAcrossCells
//	added: 2026-12-10
func TestCoverOutsideItsStripsIsItsBase(t *testing.T) {
	cover := coveredStrips()
	for _, point := range []maths.Vec{maths.V(2, 0, 1.3), maths.V(11, 0, 3)} {
		if got := cover.At(point); !sameLight(got, coveredGrass) {
			t.Errorf("map-local point %v got %v, want the grass", point, got)
		}
	}
}

// TestCoverLayersAloneDoNotMakeOneOnABareWall
//
//	tests: Cover.Share
//	behaviour: on a wall sand and grass hold nothing between them, so the base is needed to make the shares one
//	anti-test of: TestCoverSharesMakeOne
//	added: 2026-12-10
//
// Held in full: on a wall the sand and the grass hold nothing between them, so
// the base is needed to make the shares one.
func TestCoverLayersAloneDoNotMakeOneOnABareWall(t *testing.T) {
	cover := coveredShore()
	point := maths.V(0, coveredSea, 0)
	layers := cover.Share(shoreSand, point, coveredSteep) +
		cover.Share(shoreGrass, point, coveredSteep)
	if layers > coveredTolerance {
		t.Errorf("the layers hold %v of a wall", layers)
	}
	if rock := cover.Share(shoreRock, point, coveredSteep); math.Abs(rock-1) > coveredTolerance {
		t.Errorf("the base holds %v of a wall, want one", rock)
	}
}

// TestAMottledCoverIsNotAPlainOne
//
//	tests: Cover.FacingWithin
//	behaviour: a mottled cover under a mottled layer paints some points otherwise than one with no mottle or layer
//	anti-test of: TestNoHandOffIsTheBaseFormula
//	added: 2026-12-10
//
// Held in full: a mottled cover under a mottled layer paints some of the points
// a cover with no mottle and no layer paints otherwise.
func TestAMottledCoverIsNotAPlainOne(t *testing.T) {
	cover, _, _ := mottledCover()
	plain := NewCover(coveredRock, coveredSea)
	for step := range 200 {
		point, footprint := mottledPoint(step)
		if !sameLight(cover.FacingWithin(point, maths.Vec{}, coveredLevel, footprint),
			plain.FacingWithin(point, maths.Vec{}, coveredLevel, footprint)) {
			return
		}
	}
	t.Error("a mottled cover paints every point as a plain one does")
}

// TestAHandOffInsideItsBandIsNotNoHandOff
//
//	tests: Cover.WithHandOff
//	behaviour: a point inside the hand-off's band is painted otherwise than by the cover with no hand-off
//	anti-test of: TestAWholeRiseIsNoHandOffToTheBit
//	added: 2026-12-10
func TestAHandOffInsideItsBandIsNotNoHandOff(t *testing.T) {
	plain, hand := handed()
	for step := range 20 {
		point := maths.V(3, coveredSea, 0.05*float64(step+1))
		if !sameLight(hand.At(point), plain.At(point)) {
			return
		}
	}
	t.Error("a hand-off band painted every point as if there were none")
}
