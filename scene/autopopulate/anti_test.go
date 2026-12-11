package autopopulate_test

import (
	"math"
	"testing"

	"github.com/janearc/celestial/measure"
	"github.com/slayer-engine/scrith/scene/autopopulate"
)

// TestNewAcceptsAValidDefinition
//
//	tests: New
//	behaviour: a definition with a name, bounds, cell, density and one species makes a region
//	anti-test of: TestNewRefusesBadDefinitions
//	added: 2026-12-10
func TestNewAcceptsAValidDefinition(t *testing.T) {
	if got, err := autopopulate.New(definition()); err != nil || got == nil {
		t.Errorf("the unspoiled definition: %v, %v", got, err)
	}
}

// TestSelectOfAValidQueryHoldsItsRoots
//
//	tests: Region.SelectWithUsage
//	behaviour: a query over one cell with an ample allowance gives that cell's one root
//	anti-test of: TestSelectRefusesBadQueries
//	added: 2026-12-10
func TestSelectOfAValidQueryHoldsItsRoots(t *testing.T) {
	query := autopopulate.Rect{MaxEast: cellMetres, MaxSouth: cellMetres}
	got, err := region(t, 1).SelectWithUsage(query,
		autopopulate.Budget{Cells: haloWork, Candidates: haloWork})
	if err != nil || len(got.Roots) != 1 {
		t.Errorf("one cell gave %d roots, %v", len(got.Roots), err)
	}
}

// TestAWholeMeanGivesOneCandidateACell
//
//	tests: Region.SelectWithUsage
//	behaviour: a mean of one per cell gives exactly one candidate a cell, with no random rounding
//	anti-test of: TestFractionalMeanRoundsRandomly
//	added: 2026-12-10
func TestAWholeMeanGivesOneCandidateACell(t *testing.T) {
	d := definition()
	d.Bounds = autopopulate.Rect{MaxEast: 4000, MaxSouth: 4000}
	population, err := autopopulate.New(d)
	if err != nil {
		t.Fatal(err)
	}
	got, err := population.SelectWithUsage(d.Bounds,
		autopopulate.Budget{Cells: 1 << 20, Candidates: 1 << 20})
	if err != nil || got.Generated != got.Cells {
		t.Errorf("%d candidates in %d cells, %v", got.Generated, got.Cells, err)
	}
}

// TestAModestFootprintIsNumbered
//
//	tests: Region.SelectWithUsage
//	behaviour: a footprint of a hundred by a hundred one-metre cells is selected without refusal
//	anti-test of: TestFootprintBeyondTheLatticeIsRefused
//	added: 2026-12-10
func TestAModestFootprintIsNumbered(t *testing.T) {
	d := definition()
	d.Cell = measure.Metres(1)
	d.Bounds = autopopulate.Rect{MaxEast: 100, MaxSouth: 100}
	population, err := autopopulate.New(d)
	if err != nil {
		t.Fatal(err)
	}
	big := autopopulate.Budget{Cells: math.MaxInt, Candidates: math.MaxInt}
	if _, err := population.SelectWithUsage(d.Bounds, big); err != nil {
		t.Errorf("a modest footprint was refused: %v", err)
	}
}

// TestNearTheOriginNoRootIsHeldBackFromTheEdge
//
//	tests: Region.SelectWithUsage
//	behaviour: where numbers are fine enough for the draw, no root is moved to just inside the far edge
//	anti-test of: TestRootsStayInsideTheirCellFarFromTheOrigin
//	added: 2026-12-10
func TestNearTheOriginNoRootIsHeldBackFromTheEdge(t *testing.T) {
	d := definition()
	d.Cell = measure.Metres(1)
	d.PerHectare = 10000
	d.Bounds = autopopulate.Rect{MaxEast: 64, MaxSouth: 64}
	population, err := autopopulate.New(d)
	if err != nil {
		t.Fatal(err)
	}
	got, err := population.SelectWithUsage(d.Bounds,
		autopopulate.Budget{Cells: 1 << 20, Candidates: 1 << 20})
	if err != nil || len(got.Roots) < 1000 {
		t.Fatalf("%d roots, %v", len(got.Roots), err)
	}
	for _, root := range got.Roots {
		low := float64(root.ID.Column)
		if root.East == math.Nextafter(low+1, low) {
			t.Fatalf("root of cell %d was held at the edge", root.ID.Column)
		}
	}
}

// TestTheLastSupportedCellMeanIsAccepted
//
//	tests: New
//	behaviour: a cell mean of 2^32 - 2, which cannot round past the ordinal range, makes a region
//	anti-test of: TestDensityRefusesAnUnrepresentablePerCellOrdinal
//	added: 2026-12-10
func TestTheLastSupportedCellMeanIsAccepted(t *testing.T) {
	if _, err := autopopulate.New(ordinalDefinition(math.MaxUint32 - 1)); err != nil {
		t.Errorf("last supported integral cell mean refused: %v", err)
	}
}

// TestACropOutsideTheRegionHoldsNoRoot
//
//	tests: Region.SelectWithUsage
//	behaviour: a crop wholly beyond the region's edge holds no root, where an overlapping crop holds its own
//	anti-test of: TestOffsetCropKeepsEveryOverlappingCandidateValue
//	added: 2026-12-10
func TestACropOutsideTheRegionHoldsNoRoot(t *testing.T) {
	population := region(t, 1)
	crop := autopopulate.Rect{MinEast: 2 * regionSide, MaxEast: 3 * regionSide,
		MaxSouth: regionSide}
	if got := selection(t, population, crop); len(got.Roots) != 0 {
		t.Errorf("a crop beyond the region held %d roots", len(got.Roots))
	}
}

// TestOneQueryHoldsOnlyItsOwnRoots
//
//	tests: Region.SelectWithUsage
//	behaviour: the left half's query holds fewer roots than the whole, all west of the seam
//	anti-test of: TestQueriesPartitionRootsWithoutLosingOrDuplicatingTheSeam
//	added: 2026-12-10
func TestOneQueryHoldsOnlyItsOwnRoots(t *testing.T) {
	population := region(t, 1)
	left := selection(t, population,
		autopopulate.Rect{MaxEast: cellMetres, MaxSouth: regionSide})
	if len(left.Roots) >= rootCount {
		t.Errorf("the left half held %d roots of %d", len(left.Roots), rootCount)
	}
	for _, root := range left.Roots {
		if root.East >= cellMetres {
			t.Errorf("a root at %v is east of the seam", root.East)
		}
	}
}

// TestAnAmpleSharedAllowanceTakesASecondRegion
//
//	tests: Region.SelectWithUsage
//	behaviour: an allowance that covers both queries' work, rejected candidates included, takes the second
//	anti-test of: TestRejectedCandidatesStillConsumeTheSharedAllowance
//	added: 2026-12-10
func TestAnAmpleSharedAllowanceTakesASecondRegion(t *testing.T) {
	population := region(t, 1)
	first := selection(t, population, population.Bounds())
	left := autopopulate.Budget{Cells: 2 * haloWork, Candidates: 2 * haloWork}
	left.Cells -= first.Cells
	left.Candidates -= first.Generated
	got, err := population.SelectWithUsage(population.Bounds(), left)
	if err != nil || len(got.Roots) != rootCount {
		t.Errorf("a second region gave %d roots, %v", len(got.Roots), err)
	}
}

// TestTheExactAllowanceIsEnough
//
//	tests: Region.SelectWithUsage
//	behaviour: an allowance of exactly the halo's cells and candidates is enough, and gives every root
//	anti-test of: TestCellAndCandidateRefusalsReturnNoPartialSelection
//	added: 2026-12-10
func TestTheExactAllowanceIsEnough(t *testing.T) {
	population := region(t, 1)
	got, err := population.SelectWithUsage(population.Bounds(),
		autopopulate.Budget{Cells: haloWork, Candidates: haloWork})
	if err != nil || len(got.Roots) != rootCount {
		t.Errorf("the exact allowance gave %d roots, %v", len(got.Roots), err)
	}
}

// TestTurnsDifferBetweenRoots
//
//	tests: Region.SelectWithUsage
//	behaviour: the roots of a region do not all share one turn
//	anti-test of: TestOrientationDoesNotReuseTheGeometrySeedBits
//	added: 2026-12-10
func TestTurnsDifferBetweenRoots(t *testing.T) {
	population := region(t, 1)
	turns := map[float64]bool{}
	for _, root := range selection(t, population, population.Bounds()).Roots {
		turns[root.Turn] = true
	}
	if len(turns) < 2 {
		t.Errorf("%d distinct turns among the roots", len(turns))
	}
}
