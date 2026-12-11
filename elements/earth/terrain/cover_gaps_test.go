package terrain

import (
	"bytes"
	"math"
	"strings"
	"testing"
)

// flatCityWindow is a window of the given shape, every height the same.
func flatCityWindow(t *testing.T, west, north float64, across, down int,
	step, ground float64) Window {
	t.Helper()
	window, err := BuildWindow(west, north, across, down, step,
		func(int, int) (float64, error) { return ground, nil })
	if err != nil {
		t.Fatal(err)
	}
	return window
}

// cityBase is a request a flat four by four window takes: one city of four
// candidates, one cell about.
func cityBase() CitySearch {
	return CitySearch{Requested: 1, Candidates: 4, FootprintCells: 1}
}

// TestFindCitySitesRefusesWhatItCannotSearch
//
//	tests: checkCitySearch
//	behaviour: each window, count, constraint, feature and assignment it cannot take is refused in words
//	added: 2026-12-10
func TestFindCitySitesRefusesWhatItCannotSearch(t *testing.T) {
	const far = 2e13 // defined: beyond the 1e13 the search takes
	nameless := []CityAssignment{{Name: " "}}
	twice := []CityAssignment{{Name: "a"}, {Name: "a", CityPoint: CityPoint{East: 1}}}
	var crowd []CityAssignment
	for index := range 129 {
		crowd = append(crowd, CityAssignment{Name: strings.Repeat("a", index+1)})
	}
	rows := []struct {
		name   string
		window Window
		change func(*CitySearch)
		says   string
	}{
		{"a step beyond the range", flatCityWindow(t, 0, 0, 4, 4, far, 0),
			func(*CitySearch) {}, "metre window"},
		{"a corner beyond the range", flatCityWindow(t, 9e12, 0, 4, 4, 5e12, 0),
			func(*CitySearch) {}, "exceed the supported"},
		{"a height beyond the range", flatCityWindow(t, 0, 0, 4, 4, 100, far),
			func(*CitySearch) {}, "invalid height"},
		{"more cities than candidates", flatCityWindow(t, 0, 0, 4, 4, 100, 0),
			func(search *CitySearch) { search.Requested = 5 }, "requested cities"},
		{"no candidates", flatCityWindow(t, 0, 0, 4, 4, 100, 0),
			func(search *CitySearch) { search.Requested, search.Candidates = 0, 0 },
			"requested cities"},
		{"a footprint of nine cells", flatCityWindow(t, 0, 0, 4, 4, 100, 0),
			func(search *CitySearch) { search.FootprintCells = 9 }, "footprint radius"},
		{"a slope that is not a number", flatCityWindow(t, 0, 0, 4, 4, 100, 0),
			func(search *CitySearch) { search.MaximumSlope = math.NaN() }, "footprint radius"},
		{"a weight below nothing", flatCityWindow(t, 0, 0, 4, 4, 100, 0),
			func(search *CitySearch) { search.Shore.Weight = -1 }, "preferences"},
		{"a weight with no reach", flatCityWindow(t, 0, 0, 4, 4, 100, 0),
			func(search *CitySearch) { search.Trade = CityPreference{Weight: 1} }, "preferences"},
		{"too many water points", flatCityWindow(t, 0, 0, 4, 4, 100, 0),
			func(search *CitySearch) { search.WaterPoints = make([]CityPoint, 129) }, "per feature class"},
		{"an access point beyond the range", flatCityWindow(t, 0, 0, 4, 4, 100, 0),
			func(search *CitySearch) { search.AccessPoints = []CityPoint{{East: far}} },
			"bounded finite"},
		{"too many assignments", flatCityWindow(t, 0, 0, 4, 4, 100, 0),
			func(search *CitySearch) { search.Assigned = crowd }, "assignments"},
		{"an assignment with no name", flatCityWindow(t, 0, 0, 4, 4, 100, 0),
			func(search *CitySearch) { search.Assigned = nameless }, "unique name"},
		{"two assignments of a name", flatCityWindow(t, 0, 0, 4, 4, 100, 0),
			func(search *CitySearch) { search.Assigned = twice }, "unique name"},
	}
	for _, row := range rows {
		request := cityBase()
		row.change(&request)
		_, err := FindCitySites(row.window, request)
		if err == nil || !strings.Contains(err.Error(), row.says) {
			t.Errorf("%s: %v, want a refusal saying %q", row.name, err, row.says)
		}
	}
}

// TestFindCitySitesTakesTheLimitsItNames
//
//	tests: checkCitySearch
//	behaviour: a request at each limit it names, and a plain one, is searched
//	anti-test of: TestFindCitySitesRefusesWhatItCannotSearch
//	added: 2026-12-10
func TestFindCitySitesTakesTheLimitsItNames(t *testing.T) {
	window := flatCityWindow(t, 0, 0, 4, 4, 100, 0)
	edges := cityBase()
	edges.Requested, edges.Candidates = 4, 4
	edges.FootprintCells = 8
	edges.MaximumSlope = 1000
	edges.Shore = CityPreference{Weight: 1, Reach: 100}
	edges.WaterPoints = make([]CityPoint, 128)
	edges.Assigned = []CityAssignment{{Name: "one"}, {Name: "two",
		CityPoint: CityPoint{East: 1e13}}}
	for name, request := range map[string]CitySearch{"plain": cityBase(),
		"at the limits": edges} {
		if _, err := FindCitySites(window, request); err != nil {
			t.Errorf("%s: %v", name, err)
		}
	}
}

// TestAssignedCitiesAreWarnedOfTheWindowAndOfEachOther
//
//	tests: assignedCityWarnings
//	behaviour: an assignment off the window, and one too near another, are warned of by name
//	added: 2026-12-10
func TestAssignedCitiesAreWarnedOfTheWindowAndOfEachOther(t *testing.T) {
	window := flatCityWindow(t, 0, 0, 4, 4, 100, 10)
	request := cityBase()
	request.Separation = 150
	request.Assigned = []CityAssignment{
		{Name: "off", CityPoint: CityPoint{East: -500, North: 500}},
		{Name: "near", CityPoint: CityPoint{East: 100, North: -100}},
		{Name: "next", CityPoint: CityPoint{East: 150, North: -100}},
	}
	report, err := FindCitySites(window, request)
	if err != nil {
		t.Fatal(err)
	}
	want := [][]string{{"outside_window"}, {"near_assignment"},
		{"near_assignment"}}
	for index, site := range report.Assigned {
		if strings.Join(site.Warnings, ",") != strings.Join(want[index], ",") {
			t.Errorf("%s warned %v, want %v", site.Name, site.Warnings,
				want[index])
		}
	}
}

// TestAnAssignedCityInsideAndApartIsNotWarned
//
//	tests: assignedCityWarnings
//	behaviour: an assignment inside the window and clear of the others has no warning
//	anti-test of: TestAssignedCitiesAreWarnedOfTheWindowAndOfEachOther
//	added: 2026-12-10
func TestAnAssignedCityInsideAndApartIsNotWarned(t *testing.T) {
	window := flatCityWindow(t, 0, 0, 4, 4, 100, 10)
	request := cityBase()
	request.Separation = 50
	request.Assigned = []CityAssignment{
		{Name: "here", CityPoint: CityPoint{East: 100, North: -100}},
		{Name: "there", CityPoint: CityPoint{East: 200, North: -200}},
	}
	report, err := FindCitySites(window, request)
	if err != nil {
		t.Fatal(err)
	}
	for _, site := range report.Assigned {
		if len(site.Warnings) != 0 {
			t.Errorf("%s warned %v", site.Name, site.Warnings)
		}
	}
}

// TestAFeatureOfNoWeightGivesItsDistanceAndNoScore
//
//	tests: FindCitySites
//	behaviour: trade points with no weight give each candidate a distance and a score of nothing
//	added: 2026-12-10
func TestAFeatureOfNoWeightGivesItsDistanceAndNoScore(t *testing.T) {
	window := flatCityWindow(t, 0, 0, 4, 4, 100, 10)
	request := cityBase()
	request.AccessPoints = []CityPoint{{East: 100, North: -100}}
	report, err := FindCitySites(window, request)
	if err != nil {
		t.Fatal(err)
	}
	for _, site := range report.Candidates {
		if site.TradeDistance == nil || site.TradeScore != 0 {
			t.Errorf("candidate %d: distance %v, score %g", site.Draw,
				site.TradeDistance, site.TradeScore)
		}
	}
}

// TestAFeatureOfSomeWeightScoresByDistance
//
//	tests: FindCitySites
//	behaviour: trade points with weight and reach give each candidate a score above nothing
//	anti-test of: TestAFeatureOfNoWeightGivesItsDistanceAndNoScore
//	added: 2026-12-10
func TestAFeatureOfSomeWeightScoresByDistance(t *testing.T) {
	window := flatCityWindow(t, 0, 0, 4, 4, 100, 10)
	request := cityBase()
	request.AccessPoints = []CityPoint{{East: 100, North: -100}}
	request.Trade = CityPreference{Weight: 2, Reach: 100}
	report, err := FindCitySites(window, request)
	if err != nil {
		t.Fatal(err)
	}
	for _, site := range report.Candidates {
		if site.TradeDistance == nil || !(site.TradeScore > 0) {
			t.Errorf("candidate %d: distance %v, score %g", site.Draw,
				site.TradeDistance, site.TradeScore)
		}
	}
}

// TestGeographicElevationRefusesAnInfiniteSample
//
//	tests: Raster.GeographicElevation
//	behaviour: a query that weighs an infinite sample is refused as an overflow
//	added: 2026-12-10
func TestGeographicElevationRefusesAnInfiniteSample(t *testing.T) {
	spec := newTiffSpec(tiffLittle, false, 5, 4, 4, 4,
		func(column, row int) float32 {
			if column == 1 && row == 0 {
				return float32(math.Inf(1))
			}
			return rampAt(column, row)
		}).degrees(2).place(10, 20, 1, 1)
	raster := openSpec(t, spec)
	if _, present, err := raster.GeographicElevation(10.5, 20); present ||
		err == nil || !strings.Contains(err.Error(), "overflow") {
		t.Errorf("between a sample and an infinite one: %v %v", present, err)
	}
}

// TestGeographicElevationSkipsAnInfiniteSampleOfNoWeight
//
//	tests: Raster.GeographicElevation
//	behaviour: a query that gives an infinite sample no weight reads the rest
//	anti-test of: TestGeographicElevationRefusesAnInfiniteSample
//	added: 2026-12-10
func TestGeographicElevationSkipsAnInfiniteSampleOfNoWeight(t *testing.T) {
	spec := newTiffSpec(tiffLittle, false, 5, 4, 4, 4,
		func(column, row int) float32 {
			if column == 1 && row == 0 {
				return float32(math.Inf(1))
			}
			return rampAt(column, row)
		}).degrees(2).place(10, 20, 1, 1)
	raster := openSpec(t, spec)
	if got, present, err := raster.GeographicElevation(10, 20); err != nil ||
		!present || got != 0 {
		t.Errorf("on the sample beside the infinite one: %v %v %v", got,
			present, err)
	}
}

// TestOpenReaderReadsARasterFromMemory
//
//	tests: OpenReader, Raster.Close
//	behaviour: a raster read from memory gives its heights and closes without a file
//	added: 2026-12-10
func TestOpenReaderReadsARasterFromMemory(t *testing.T) {
	spec := newTiffSpec(tiffLittle, false, 4, 4, 4, 4, rampAt)
	file := spec.bytes()
	raster, err := OpenReader(bytes.NewReader(file), int64(len(file)))
	if err != nil {
		t.Fatal(err)
	}
	if got, present, err := raster.sample(2, 1); err != nil || !present ||
		got != 12 {
		t.Errorf("sample %v %v %v, want 12", got, present, err)
	}
	if err := raster.Close(); err != nil {
		t.Errorf("closing a raster with no file: %v", err)
	}
}

// TestOpenReaderRefusesAMissingSourceOrASizeBelowNought
//
//	tests: OpenReader
//	behaviour: no source, or a size below nought, is refused
//	anti-test of: TestOpenReaderReadsARasterFromMemory
//	added: 2026-12-10
func TestOpenReaderRefusesAMissingSourceOrASizeBelowNought(t *testing.T) {
	file := newTiffSpec(tiffLittle, false, 4, 4, 4, 4, rampAt).bytes()
	if _, err := OpenReader(nil, int64(len(file))); err == nil {
		t.Error("a missing source was opened")
	}
	if _, err := OpenReader(bytes.NewReader(file), -1); err == nil {
		t.Error("a size below nought was opened")
	}
}

// TestASignedTileCutShortIsReported
//
//	tests: Raster.decodeSigned
//	behaviour: a signed 16-bit tile whose bytes end before its samples do is an error naming the tile
//	added: 2026-12-10
func TestASignedTileCutShortIsReported(t *testing.T) {
	spec := signedSpec(tiffLittle, 4, 4, 4, 4, signedRamp)
	spec.counts = []uint64{2}
	raster := openSpec(t, spec)
	if _, _, err := raster.sample(0, 0); err == nil ||
		!strings.Contains(err.Error(), "tile 0") {
		t.Errorf("a cut-short signed tile: %v", err)
	}
}

// TestASignedTileWholeIsRead
//
//	tests: Raster.decodeSigned
//	behaviour: a signed 16-bit tile with all its bytes gives its samples
//	anti-test of: TestASignedTileCutShortIsReported
//	added: 2026-12-10
func TestASignedTileWholeIsRead(t *testing.T) {
	raster := openSpec(t, signedSpec(tiffLittle, 4, 4, 4, 4, signedRamp))
	if got, present, err := raster.sample(3, 2); err != nil || !present ||
		got != 23 {
		t.Errorf("sample %v %v %v, want 23", got, present, err)
	}
}

// TestReliefLandMeshRefusesWhatItCannotStand
//
//	tests: ReliefLandMesh
//	behaviour: a sphere too small, samples too high, and ground wholly below the clearance are each refused
//	added: 2026-12-10
func TestReliefLandMeshRefusesWhatItCannotStand(t *testing.T) {
	const radius = 1e6 // defined: a sphere the window's metre step sits on
	for _, row := range []struct {
		name   string
		window Window
		radius float64
		says   string
	}{
		{"a sphere under a hundred metres", flatCityWindow(t, 0, 0, 3, 3, 1, 20),
			50, "bounded metre window"},
		{"samples beyond a hundredth of the radius",
			flatCityWindow(t, 0, 0, 3, 3, 1000, 2e4), radius, "one hundredth"},
		{"ground below the clearance", flatCityWindow(t, 0, 0, 3, 3, 1000, 0),
			radius, "wholly above"},
	} {
		_, _, err := ReliefLandMesh(row.window, row.radius)
		if err == nil || !strings.Contains(err.Error(), row.says) {
			t.Errorf("%s: %v, want a refusal saying %q", row.name, err, row.says)
		}
	}
}

// TestReliefLandMeshStandsOnGroundAboveTheClearance
//
//	tests: ReliefLandMesh
//	behaviour: the same window with ground above the clearance is meshed
//	anti-test of: TestReliefLandMeshRefusesWhatItCannotStand
//	added: 2026-12-10
func TestReliefLandMeshStandsOnGroundAboveTheClearance(t *testing.T) {
	surface, stats, err := ReliefLandMesh(
		flatCityWindow(t, 0, 0, 3, 3, 1000, 20), 1e6)
	if err != nil || surface == nil || stats.Retained == 0 {
		t.Errorf("a window above the clearance: %v %+v", err, stats)
	}
}
