package autopopulate_test

import (
	"math"
	"reflect"
	"strings"
	"testing"

	"github.com/janearc/celestial/measure"
	"github.com/slayer-engine/scrith/scene/autopopulate"
)

// ordinalDefinition is a one-cell region whose mean per cell is the given
// density, for the edge of the ordinal range.
func ordinalDefinition(density float64) autopopulate.Definition {
	return autopopulate.Definition{Name: "ordinal boundary", Seed: 1,
		Bounds: autopopulate.Rect{MaxEast: 100, MaxSouth: 100}, Cell: measure.Metres(100),
		PerHectare: density,
		Species:    []autopopulate.Species{{Recipe: "brush", Weight: 1}}}
}

// TestDensityRefusesAnUnrepresentablePerCellOrdinal
//
//	tests: New
//	behaviour: a cell mean of 2^32 - 1, which can round up past the ordinal range, is refused
//	added: 2026-12-09
func TestDensityRefusesAnUnrepresentablePerCellOrdinal(test *testing.T) {
	definition := ordinalDefinition(math.MaxUint32)
	if _, err := autopopulate.New(definition); err == nil {
		test.Fatal("ordinal range can overflow after randomized rounding")
	}
}

// Each 100 m cell has exactly one candidate at one candidate per hectare.
// A two-by-two-cell region therefore owns four roots. The query halo examines
// four-by-four cells, charging sixteen candidates including twelve rejected.
const (
	cellMetres = 100
	regionSide = 2 * cellMetres
	rootCount  = 4
	haloWork   = 16
)

func region(test *testing.T, density float64) *autopopulate.Region {
	test.Helper()
	value, err := autopopulate.New(autopopulate.Definition{Name: "overlap", Seed: 1,
		Bounds: autopopulate.Rect{MaxEast: regionSide, MaxSouth: regionSide},
		Cell:   measure.Metres(cellMetres), PerHectare: density,
		Species: []autopopulate.Species{{Recipe: "oak", Weight: 1}, {Recipe: "brush", Weight: 3}}})
	if err != nil {
		test.Fatal(err)
	}
	return value
}

func selection(test *testing.T, population *autopopulate.Region,
	query autopopulate.Rect) autopopulate.Selection {
	test.Helper()
	got, err := population.SelectWithUsage(query,
		autopopulate.Budget{Cells: haloWork, Candidates: haloWork})
	if err != nil {
		test.Fatal(err)
	}
	return got
}

func byID(test *testing.T, roots []autopopulate.Candidate) map[autopopulate.ID]autopopulate.Candidate {
	test.Helper()
	found := make(map[autopopulate.ID]autopopulate.Candidate, len(roots))
	for _, root := range roots {
		if _, duplicate := found[root.ID]; duplicate {
			test.Fatal("duplicate spatial identity", root.ID)
		}
		found[root.ID] = root
	}
	return found
}

// TestQueriesPartitionRootsWithoutLosingOrDuplicatingTheSeam
//
//	tests: Region.SelectWithUsage
//	behaviour: two adjoining queries hold every root of the whole once, with the same identity and place
//	added: 2026-12-09
//
// Held in full: two adjoining queries together hold every root of the
// whole once, with the same identity, seed, form and place.
func TestQueriesPartitionRootsWithoutLosingOrDuplicatingTheSeam(test *testing.T) {
	population := region(test, 1)
	whole := selection(test, population, population.Bounds())
	if len(whole.Roots) != rootCount || whole.Cells != haloWork || whole.Generated != haloWork {
		test.Fatal("region or halo accounting changed", whole)
	}
	left := autopopulate.Rect{MaxEast: cellMetres, MaxSouth: regionSide}
	right := autopopulate.Rect{MinEast: cellMetres, MaxEast: regionSide, MaxSouth: regionSide}
	// Enumerate the right crop first; identities must not follow query order.
	second := selection(test, population, right)
	first := selection(test, population, left)
	joined := append(second.Roots, first.Roots...)
	if !reflect.DeepEqual(byID(test, joined), byID(test, whole.Roots)) {
		test.Fatal("adjoining queries changed candidate identity, seed, form or position")
	}
}

// TestOffsetCropKeepsEveryOverlappingCandidateValue
//
//	tests: Region.SelectWithUsage
//	behaviour: a crop that starts inside a cell holds the roots it overlaps unchanged
//	added: 2026-12-09
func TestOffsetCropKeepsEveryOverlappingCandidateValue(test *testing.T) {
	population := region(test, 1)
	whole := selection(test, population, population.Bounds())
	crop := autopopulate.Rect{MinEast: cellMetres / 2, MaxEast: regionSide,
		MaxSouth: regionSide}
	want := map[autopopulate.ID]autopopulate.Candidate{}
	for _, root := range whole.Roots {
		if root.East >= crop.MinEast && root.East < crop.MaxEast &&
			root.South >= crop.MinSouth && root.South < crop.MaxSouth {
			want[root.ID] = root
		}
	}
	got := selection(test, population, crop)
	if !reflect.DeepEqual(byID(test, got.Roots), want) {
		test.Fatal("offset crop reseeded or changed an overlapping candidate")
	}
}

// TestRejectedCandidatesStillConsumeTheSharedAllowance
//
//	tests: Region.SelectWithUsage
//	behaviour: candidates rejected at the query edge still spend the allowance; a second region past it is refused
//	added: 2026-12-09
//
// Held in full: candidates rejected at the query edge still spend the
// allowance, so a second region past it is refused.
func TestRejectedCandidatesStillConsumeTheSharedAllowance(test *testing.T) {
	population := region(test, 1)
	first := selection(test, population, population.Bounds())
	if first.Generated <= len(first.Roots) {
		test.Fatal("fixture must include query-edge rejects")
	}
	left := autopopulate.Budget{Cells: 2*haloWork - 1, Candidates: 2*haloWork - 1}
	left.Cells -= first.Cells
	left.Candidates -= first.Generated
	got, err := population.SelectWithUsage(population.Bounds(), left)
	if err == nil || len(got.Roots) != 0 {
		test.Fatal("a second individually affordable region exceeded the shared allowance", got, err)
	}
}

// TestCellAndCandidateRefusalsReturnNoPartialSelection
//
//	tests: Region.SelectWithUsage
//	behaviour: an allowance one cell or one candidate short is refused with no roots and no usage
//	added: 2026-12-09
func TestCellAndCandidateRefusalsReturnNoPartialSelection(test *testing.T) {
	population := region(test, 1)
	for _, allowance := range []autopopulate.Budget{
		{Cells: haloWork - 1, Candidates: haloWork},
		{Cells: haloWork, Candidates: haloWork - 1},
	} {
		got, err := population.SelectWithUsage(population.Bounds(), allowance)
		if err == nil || !reflect.DeepEqual(got, autopopulate.Selection{}) {
			test.Fatal("budget failure published partial roots or usage", got, err)
		}
	}
}

// TestAnEmptyRegionCostsNothingAfterTheAllowanceIsSpent
//
//	tests: Region.SelectWithUsage
//	behaviour: an empty intersection, or a region of no density, costs nothing from an allowance of nothing
//	added: 2026-12-09
func TestAnEmptyRegionCostsNothingAfterTheAllowanceIsSpent(test *testing.T) {
	for _, population := range []*autopopulate.Region{region(test, 0), region(test, 1)} {
		query := autopopulate.Rect{MinEast: regionSide, MaxEast: 2 * regionSide,
			MaxSouth: regionSide}
		got, err := population.SelectWithUsage(query, autopopulate.Budget{})
		if err != nil || !reflect.DeepEqual(got, autopopulate.Selection{}) {
			test.Fatal("empty intersection consumed an exhausted allowance", got, err)
		}
	}
	empty := region(test, 0)
	got, err := empty.SelectWithUsage(empty.Bounds(), autopopulate.Budget{})
	if err != nil || got.Cells != 0 || got.Generated != 0 {
		test.Fatal("zero density should require no cell traversal", got, err)
	}
}

// TestAnExhaustedNonemptyQueryNamesItsWorkBudget
//
//	tests: Region.SelectWithUsage
//	behaviour: a nonempty query on an allowance of nothing is refused with the 0-cell work budget named
//	anti-test of: TestAnEmptyRegionCostsNothingAfterTheAllowanceIsSpent
//	added: 2026-12-09
func TestAnExhaustedNonemptyQueryNamesItsWorkBudget(test *testing.T) {
	population := region(test, 1)
	_, err := population.SelectWithUsage(population.Bounds(), autopopulate.Budget{})
	if err == nil || !strings.Contains(err.Error(), "0-cell work budget") {
		test.Fatal("exhaustion was not distinguished from malformed input", err)
	}
}

// TestOrientationDoesNotReuseTheGeometrySeedBits
//
//	tests: Region.SelectWithUsage
//	behaviour: a root's turn is not the seed's top bits read as a fraction
//	added: 2026-12-09
func TestOrientationDoesNotReuseTheGeometrySeedBits(test *testing.T) {
	population := region(test, 1)
	roots := selection(test, population, population.Bounds()).Roots
	for _, root := range roots {
		if root.Turn == float64(root.Seed>>11)*0x1p-53 {
			test.Fatal("orientation reused the seed's top bits", root.ID)
		}
	}
}
