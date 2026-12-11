package oceantex

import (
	"math"
	"testing"
)

// glintSea is the reel sea's: 7 m/s, fully developed over 500 km, deep,
// running north.
var glintSea = Sea{Wind: 7, Fetch: 500000, Toward: math.Pi / 2}

// TestCoxMunkSlopeAtSevenMetresASecond
//
//	tests: coxMunkSlope
//	behaviour: Cox and Munk's clean-surface slope at 7 m/s is 0.003 + 0.00512 * 7
//	added: 2026-12-09
func TestCoxMunkSlopeAtSevenMetresASecond(t *testing.T) {
	if got := coxMunkSlope(7); math.Abs(got-0.03884) > 1e-12 {
		t.Fatalf("Cox and Munk at 7 m/s = %v, want 0.03884", got)
	}
}

// TestCoxMunkSlopeIsBothWaysAndCalmIsTheOffset
//
//	tests: coxMunkSlope
//	behaviour: the slope is both ways together, and a calm or backward wind leaves only the offset
//	anti-test of: TestCoxMunkSlopeAtSevenMetresASecond
//	added: 2026-12-09
func TestCoxMunkSlopeIsBothWaysAndCalmIsTheOffset(t *testing.T) {
	along, _ := roughness(7)
	if coxMunkSlope(7) == along {
		t.Fatal("the slope is the along-wind variance alone")
	}
	for _, wind := range []float64{0, -3} {
		if got := coxMunkSlope(wind); got != 0.003 {
			t.Errorf("wind %v gives %v, want the calm 0.003", wind, got)
		}
	}
}

// TestResolvedSlopeRisesWithFinerGrids
//
//	tests: Sea.resolvedSlope
//	behaviour: the finer the grid, the more of the sea's slope it resolves
//	added: 2026-12-09
func TestResolvedSlopeRisesWithFinerGrids(t *testing.T) {
	last := 0.0
	for _, spacing := range []float64{4, 2, 1, 0.5, 0.25} {
		got := glintSea.resolvedSlope(spacing)
		if !(got > last) {
			t.Errorf("a %v m grid resolves %v, no more than the coarser %v",
				spacing, got, last)
		}
		last = got
	}
}

// TestResolvedSlopeOfNoSeaIsNothing
//
//	tests: Sea.resolvedSlope
//	behaviour: a calm or fetchless sea resolves nothing, and a grid coarser than the longest waves almost nothing
//	anti-test of: TestResolvedSlopeRisesWithFinerGrids
//	added: 2026-12-09
func TestResolvedSlopeOfNoSeaIsNothing(t *testing.T) {
	for _, sea := range []Sea{{Wind: 0, Fetch: 500000}, {Wind: 7}} {
		if got := sea.resolvedSlope(1); got != 0 {
			t.Errorf("%+v resolves %v", sea, got)
		}
	}
	coarse, fine := glintSea.resolvedSlope(1000), glintSea.resolvedSlope(1)
	if !(coarse < fine/1000) {
		t.Errorf("a 1 km grid resolves %v of a 1 m grid's %v", coarse, fine)
	}
}

// TestResolvedSlopeMatchesAPatchSum
//
//	tests: Sea.resolvedSlope, patch.resolved
//	behaviour: the integral agrees with the sum over a patch's own grid of the same waves
//	added: 2026-12-09
func TestResolvedSlopeMatchesAPatchSum(t *testing.T) {
	patch, err := newPatch(glintSea, 512, 512, 1)
	if err != nil {
		t.Fatal(err)
	}
	along, across := patch.resolved()
	got, want := glintSea.resolvedSlope(1), along+across
	if math.Abs(got/want-1) > 0.02 {
		t.Errorf("integral %v, patch sum %v", got, want)
	}
}

// TestSlopeBudgetAtTheReelSeaGrid
//
//	tests: Sea.SlopeBudget
//	behaviour: at a 1 m grid the budget is Cox and Munk's total, the resolved part and exactly the rest
//	added: 2026-12-09
func TestSlopeBudgetAtTheReelSeaGrid(t *testing.T) {
	budget, err := glintSea.SlopeBudget(1)
	if err != nil {
		t.Fatal(err)
	}
	if budget.Total != coxMunkSlope(7) ||
		budget.Resolved != glintSea.resolvedSlope(1) ||
		budget.Unresolved != budget.Total-budget.Resolved ||
		budget.Nyquist != math.Pi || budget.Floored || budget.Exceeds {
		t.Fatalf("budget at 1 m = %+v", budget)
	}
	if !(budget.Resolved > 0 && budget.Unresolved > slopeFloor) {
		t.Fatalf("budget at 1 m = %+v", budget)
	}
}

// TestSlopeBudgetSaysWhenTheSpectrumExceedsCoxMunk
//
//	tests: Sea.SlopeBudget
//	behaviour: a grid resolving more than Cox and Munk measured says so, and bad spacings are refused
//	anti-test of: TestSlopeBudgetAtTheReelSeaGrid
//	added: 2026-12-09
//
// Such a grid floors the unresolved part.
func TestSlopeBudgetSaysWhenTheSpectrumExceedsCoxMunk(t *testing.T) {
	budget, err := glintSea.SlopeBudget(1e-6)
	if err != nil {
		t.Fatal(err)
	}
	if !budget.Exceeds || !budget.Floored ||
		budget.Unresolved != slopeFloor || !(budget.Resolved > budget.Total) {
		t.Fatalf("budget at a micrometre = %+v", budget)
	}
	for _, spacing := range []float64{0, -1, math.NaN(), math.Inf(1)} {
		if _, err := glintSea.SlopeBudget(spacing); err == nil {
			t.Errorf("spacing %v accepted", spacing)
		}
	}
	if _, err := (Sea{Wind: math.NaN(), Fetch: 1}).SlopeBudget(1); err == nil {
		t.Error("a wind that is not a number gave a budget")
	}
}
