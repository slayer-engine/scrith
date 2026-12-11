package terrain

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/slayer-engine/scrith/maths"
)

// TestCitySearchSeedReadsAJSONEscape
//
//	tests: CitySearch.UnmarshalJSON
//	behaviour: a seed written with a JSON escape in a digit, as "1", is accepted as that digit
//	added: 2026-12-10
//
// the seed was read this way before the last pass.
func TestCitySearchSeedReadsAJSONEscape(t *testing.T) {
	var search CitySearch
	text := `{"seed":"12"}`
	if err := json.Unmarshal([]byte(text), &search); err != nil ||
		search.Seed != 12 {
		t.Errorf("seed %d, %v, want 12", search.Seed, err)
	}
}

// TestCitySearchSeedRefusesAnEscapeThatIsNoDigit
//
//	tests: CitySearch.UnmarshalJSON
//	behaviour: a seed with an escape no decimal holds, as "\/1", is refused in words
//	anti-test of: TestCitySearchSeedReadsAJSONEscape
//	added: 2026-12-10
//
// a letter written as an escape is refused in the same way.
func TestCitySearchSeedRefusesAnEscapeThatIsNoDigit(t *testing.T) {
	for _, text := range []string{`{"seed":"\/1"}`, `{"seed":"x"}`} {
		var search CitySearch
		err := json.Unmarshal([]byte(text), &search)
		if err == nil || !strings.Contains(err.Error(), "seed") {
			t.Errorf("%s: %v, want a refusal naming the seed", text, err)
		}
	}
}

// TestGroundOnStandsOnTheFloorGiven
//
//	tests: Window.GroundOn
//	behaviour: a floor at the lowest height puts the lowest point of the ground at nought
//	anti-test of: TestGroundOnStandsWhereTheSceneSays
//	added: 2026-12-10
func TestGroundOnStandsOnTheFloorGiven(t *testing.T) {
	made, err := holeWindow(t).GroundOn(100, 200, 0, nil)
	if err != nil {
		t.Fatal(err)
	}
	if low := made.Bounds().Min.Y; low != 0 {
		t.Errorf("the lowest point is at %g, want 0", low)
	}
}

// TestAFlatGroundIsLevelAndItsNormalsAreUp
//
//	tests: Window.Ground
//	behaviour: a flat window's ground has the faces of its cells, its top at nought and its normals straight up
//	anti-test of: TestTheGroundsNormalsAreItsSlope
//	added: 2026-12-10
func TestAFlatGroundIsLevelAndItsNormalsAreUp(t *testing.T) {
	flat := []float64{5, 5, 5}
	ground, lowest, err := windowOf(4, flat, flat, flat).Ground()
	if err != nil {
		t.Fatal(err)
	}
	normal := ground.Normal(maths.V(4, 0, 4))
	if lowest != 5 || ground.FaceCount() != 8 ||
		ground.Bounds().Max.Y != 0 ||
		normal.Sub(maths.V(0, 1, 0)).Len() > 1e-9 {
		t.Errorf("lowest %v, %d faces, top %v, normal %v", lowest,
			ground.FaceCount(), ground.Bounds().Max.Y, normal)
	}
}

// TestAFlatGroundHasNoHeightAboveItsLowest
//
//	tests: Window.Ground
//	behaviour: the ground of a flat window rises nowhere above its lowest point, where a sloped one does
//	anti-test of: TestAWindowsGroundIsItsHeights
//	added: 2026-12-10
func TestAFlatGroundHasNoHeightAboveItsLowest(t *testing.T) {
	flat := []float64{5, 5, 5}
	level, _, err := windowOf(4, flat, flat, flat).Ground()
	if err != nil {
		t.Fatal(err)
	}
	sloped, _, err := windowOf(4, flat, flat, []float64{9, 9, 9}).Ground()
	if err != nil {
		t.Fatal(err)
	}
	if level.Bounds().Max.Y != 0 || sloped.Bounds().Max.Y != 4 {
		t.Errorf("tops %v and %v, want 0 and 4", level.Bounds().Max.Y,
			sloped.Bounds().Max.Y)
	}
}

// TestPatchGridRowSpacingOfItsOwnIsUsedForRows
//
//	tests: PatchGrid.At
//	behaviour: a grid with its own row step places its rows by that step and not the column spacing
//	anti-test of: TestPatchGridRowSpacingFallsBackToSpacing
//	added: 2026-12-10
func TestPatchGridRowSpacingOfItsOwnIsUsedForRows(t *testing.T) {
	grid := PatchGrid{west: 10, north: 20, spacing: 2, rowStep: 4,
		columns: []int{0, 1}, rows: []int{0, 1},
		heights: []float64{1, 2, 3, 4}, present: []bool{true, true, true, true}}
	if east, north, _, _ := grid.At(1, 1); east != 13 || north != 14 {
		t.Errorf("at (1, 1) east %v, north %v, want 13 and 14", east, north)
	}
}

// TestReliefGridDigestSeparatesGridsOfDifferentHeights
//
//	tests: ReliefGridDigest
//	behaviour: two grids that differ in one height have different digests
//	anti-test of: TestReliefGridDigestCanonicalizesSignedZero
//	added: 2026-12-10
func TestReliefGridDigestSeparatesGridsOfDifferentHeights(t *testing.T) {
	made := func(height float64) Window {
		return laidWindow(t, 2, 2, func(int, int) float64 { return height })
	}
	if ReliefGridDigest(made(1)) == ReliefGridDigest(made(2)) {
		t.Error("grids of different heights had the same digest")
	}
}
