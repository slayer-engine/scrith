//go:build draw

package fuelbed_test

import (
	"math"
	"testing"

	"github.com/slayer-engine/scrith/elements/fire/fuelbed"
)

// TestABedMadeFromAChangedSpecIsChanged
//
//	tests: New, Bed.At
//	behaviour: a bed made from a spec whose hot cell was cooled gives another cell than the hot bed after a second
//	anti-test of: TestSnapshotsRewindAndCannotMutateTheBed
//	added: 2026-12-10
func TestABedMadeFromAChangedSpecIsChanged(t *testing.T) {
	changed := fixtureWithHot()
	changed.Initial[4].Excess = 0
	got := must(t, changed, 1)
	ref := must(t, fixtureWithHot(), 1)
	if got[4] == ref[4] {
		t.Fatal("a cooled spec gave the hot bed's cell", got[4])
	}
}

// TestGrassKeepsTheGridItWasGiven
//
//	tests: Grass
//	behaviour: the grass spec keeps the grid, cell, step, ambient and initial cells it was given
//	anti-test of: TestGrassProxyCoefficientsHoldTheirPublishedPowers
//	added: 2026-12-10
func TestGrassKeepsTheGridItWasGiven(t *testing.T) {
	given := fixture()
	s := fuelbed.Grass(given)
	if s.Width != given.Width || s.Depth != given.Depth || s.Cell != given.Cell ||
		s.Step != given.Step || s.Ambient != given.Ambient || len(s.Initial) != len(given.Initial) {
		t.Fatal("the grass spec changed the grid it was given", s)
	}
	if s.Diffusion == given.Diffusion {
		t.Fatal("the grass spec kept the given diffusion")
	}
}

// TestInsulatedHeatIsNotConservedWhenItCools
//
//	tests: Bed.At
//	behaviour: with the edges insulated and cooling at a tenth, the heat after 10 s is under half of the start
//	anti-test of: TestInsulatedDiffusionConservesHeatWithoutWrappingEdges
//	added: 2026-12-10
func TestInsulatedHeatIsNotConservedWhenItCools(t *testing.T) {
	s := fixture()
	s.Heating = 1
	s.Cooling = .1
	s.Initial[0].Excess = 900
	sum := 0.0
	for _, c := range must(t, s, 10) {
		sum += c.Excess
	}
	if !(sum < 450) {
		t.Fatal("a cooling bed kept its heat", sum)
	}
}

// TestATimeJustShortOfThreeStepsCountsTwo
//
//	tests: ticks, Bed.At
//	behaviour: a time of 0.29 s at a step of 0.1 s counts two steps, leaving 900 times 0.9 squared
//	anti-test of: TestFixedTickBoundaryDoesNotLoseTheThirdStep
//	added: 2026-12-10
func TestATimeJustShortOfThreeStepsCountsTwo(t *testing.T) {
	s := fixture()
	s.Step, s.Heating, s.Cooling, s.Diffusion = 0.1, 1, 1, 0
	s.Initial[4].Excess = 900
	got := must(t, s, 0.29)
	if !(math.Abs(got[4].Excess-729) <= 1e-9) {
		t.Fatal("0.29 seconds did not count two steps", got[4])
	}
}

// TestAStillBedHasNoStepDifference
//
//	tests: Bed.At
//	behaviour: a bed of cold fuel evolves the same at a step and at half the step, so no error is left to shrink
//	anti-test of: TestCoupledHeatAndFuelHaveFirstOrderTimeConvergence
//	added: 2026-12-10
func TestAStillBedHasNoStepDifference(t *testing.T) {
	s := fixture()
	for i := range s.Initial {
		s.Initial[i].Fuel = 1
	}
	coarse := must(t, s, 5)
	s.Step /= 2
	fine := must(t, s, 5)
	for i := range coarse {
		if coarse[i] != fine[i] {
			t.Fatal("a still bed changed with the step", i, coarse[i], fine[i])
		}
	}
}

// TestAdvectionReleasesNoHeatWhereThereIsNoFuel
//
//	tests: NewAdvected, Bed.At
//	behaviour: a cell with no fuel keeps half its old heat from the inflow and releases none
//	anti-test of: TestAdvectionReleasesHeatOnlyForTheFuelActuallyConsumed
//	added: 2026-12-10
func TestAdvectionReleasesNoHeatWhereThereIsNoFuel(test *testing.T) {
	data := advectionData(test)
	row := data.Cases["ambient-inflow"]
	spec := data.spec(row)
	spec.Initial[0].Fuel = 0
	bed, err := fuelbed.NewAdvected(spec, row.transport())
	if err != nil {
		test.Fatal(err)
	}
	got, err := bed.At(spec.Step)
	if err != nil {
		test.Fatal(err)
	}
	if !(math.Abs(got[0].Excess-spec.Initial[0].Excess/2) <= data.CPUHeld) || got[0].Fuel != 0 {
		test.Fatal("heat came from fuel that was not there", got[0])
	}
}
