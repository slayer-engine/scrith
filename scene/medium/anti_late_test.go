package medium

import (
	"testing"

	"github.com/slayer-engine/scrith/maths"
)

// antiLateBeyond is how far past the midpoint of a plume, on x, a point is
// taken, clear of its bounds.
const antiLateBeyond = 1000

// antiLateTowers is how many directions of a sphere a tower must stand in
// for the share of density at its top to mean anything.
const antiLateTowers = 30

// TestAWorldThatTurnsKeepsAStepAtTheTopOfItsClouds
//
//	tests: Clouds.Density
//	behaviour: a twentieth below its top a cloud of a world that turns keeps a tenth of its density
//	anti-test of: TestALockedWorldsTowersThinToNothingAtTheirTops
//	added: 2026-12-10
//
// It keeps a step there, where a locked world's density thins to nothing.
func TestAWorldThatTurnsKeepsAStepAtTheTopOfItsClouds(t *testing.T) {
	turning := cloudsLayer(t)
	turning.Cover = 3
	step, found := topShare(turning)
	if found < antiLateTowers || step < cloudVisible {
		t.Errorf("a turning cloud has %v of its density at its top over %d "+
			"solid directions", step, found)
	}
}

// TestTheShippedMistChoicesAreReadWithoutAFault
//
//	tests: readMistChoices
//	behaviour: the mist choices that ship are read with no fault, and give a count of octaves above nought
//	anti-test of: TestMistChoicesFaultOnBadData
//	added: 2026-12-10
func TestTheShippedMistChoicesAreReadWithoutAFault(t *testing.T) {
	defer func() {
		if got := recover(); got != nil {
			t.Errorf("the shipped mist choices faulted with %v", got)
		}
	}()
	if got := readMistChoices(); got.octaves <= nought {
		t.Errorf("the shipped mist has %d octaves", got.octaves)
	}
}

// TestAClearCloudAroundAPlumeIsNothingPastItsBounds
//
//	tests: SedimentPlume.Density
//	behaviour: a plume wrapped in a clear cloud has no density far past its bounds, as at its midpoint
//	anti-test of: TestSedimentPlumeCanJoinClearWater
//	added: 2026-12-10
func TestAClearCloudAroundAPlumeIsNothingPastItsBounds(t *testing.T) {
	plume, err := NewSedimentPlume(sedimentConfig(t, "join"))
	if err != nil {
		t.Fatal(err)
	}
	wrapped, err := NewClearCloud(plume)
	if err != nil {
		t.Fatal(err)
	}
	midpoint := sedimentProbe(t, "join-midpoint")
	beyond := midpoint.Add(maths.V(antiLateBeyond, nought, nought))
	if got := wrapped.Density(beyond); got != nought {
		t.Errorf("density %v far past the plume", got)
	}
	if got := wrapped.Density(midpoint); !(got > nought) {
		t.Errorf("density %v at the plume's midpoint", got)
	}
}
