package air

import (
	"strings"
	"testing"
)

// refusedEarth is the error a changed copy of Earth's data gives, the
// test stopped where it gives none.
func refusedEarth(t *testing.T, changed earthData) string {
	t.Helper()
	err := changed.check()
	if err == nil {
		t.Fatal("the changed data was taken")
	}
	return err.Error()
}

// TestEarthShellsAreHeldToTheirShape
//
//	tests: earthData.checkShells
//	behaviour: the shells have a note and run up from the ground, each with a thickness, or are refused
//	anti-test of: TestEarthShellsOfAnotherThicknessAreTaken
//	added: 2026-11-18
//
// The shells have a note, run up from the ground each with a thickness,
// and end at the top of the air.
func TestEarthShellsAreHeldToTheirShape(t *testing.T) {
	for name, change := range map[string]func(*earthData){
		"note":      func(each *earthData) { each.Shells.Picked = "" },
		"no runs":   func(each *earthData) { each.Shells.Runs = nil },
		"thickness": func(each *earthData) { each.Shells.Runs[1].Thickness = 0 },
		"order":     func(each *earthData) { each.Shells.Runs[1].To = each.Shells.Runs[0].To },
		"short":     func(each *earthData) { each.Shells.Runs = each.Shells.Runs[:2] },
	} {
		changed := copiedEarth(t)
		change(&changed)
		if why := refusedEarth(t, changed); !strings.Contains(why, "shell") &&
			!strings.Contains(why, "top of the air") {
			t.Errorf("%s: %s", name, why)
		}
	}
}

// TestEarthShellsOfAnotherThicknessAreTaken
//
//	tests: earthData.checkShells
//	behaviour: the shells as shipped are taken, and so are runs of twice the thickness
//	anti-test of: TestEarthShellsAreHeldToTheirShape
//	added: 2026-12-10
func TestEarthShellsOfAnotherThicknessAreTaken(t *testing.T) {
	takenAll(t, []change{
		onEarth("the shells as shipped", func(*earthData) {}),
		onEarth("a run of twice the thickness", func(changed *earthData) {
			changed.Shells.Runs[1].Thickness *= 2 // picked: any thickness above nought
		}),
	})
}

// TestEarthOzoneLayersAreContiguousAndMakeTheTotal
//
//	tests: ozoneData.checkLayers
//	behaviour: the ozone's layers run on from the ground's pressure down and make the total, or are refused
//	anti-test of: TestEarthOzoneMovedBetweenLayersIsTaken
//	added: 2026-11-18
//
// The ozone's layers run on from the pressure at the ground down, each
// noted, and make the total.
func TestEarthOzoneLayersAreContiguousAndMakeTheTotal(t *testing.T) {
	for name, change := range map[string]func(*earthData){
		"gap":       func(each *earthData) { each.Ozone.Layers[2].Bottom -= 1 },   // picked: a hectopascal
		"ground":    func(each *earthData) { each.Ozone.Layers[0].Bottom = 1000 }, // picked: not the ground's 1013.25
		"note":      func(each *earthData) { each.Ozone.Layers[3].Read = "" },
		"thickness": func(each *earthData) { each.Ozone.Layers[3].Top = each.Ozone.Layers[3].Bottom },
		"negative":  func(each *earthData) { each.Ozone.Layers[3].Amount = -1 }, // picked: under nought
		"total":     func(each *earthData) { each.Ozone.Total.Value = 310 },     // picked: ten over
	} {
		changed := copiedEarth(t)
		change(&changed)
		why := refusedEarth(t, changed)
		if !strings.Contains(why, "Umkehr") && !strings.Contains(why, "ozone") {
			t.Errorf("%s: %s", name, why)
		}
	}
}

// TestEarthOzoneMovedBetweenLayersIsTaken
//
//	tests: ozoneData.checkLayers
//	behaviour: ozone moved from one layer to the next, or a layer left with none, keeps the total
//	anti-test of: TestEarthOzoneLayersAreContiguousAndMakeTheTotal
//	added: 2026-12-10
func TestEarthOzoneMovedBetweenLayersIsTaken(t *testing.T) {
	takenAll(t, []change{
		onEarth("five Dobson units moved", func(changed *earthData) {
			changed.Ozone.Layers[3].Amount += 5 // picked: any amount the layer can spare
			changed.Ozone.Layers[4].Amount -= 5
		}),
		onEarth("a layer left with none", func(changed *earthData) {
			changed.Ozone.Layers[4].Amount += changed.Ozone.Layers[3].Amount
			changed.Ozone.Layers[3].Amount = 0
		}),
	})
}

// TestEarthOzoneCrossSectionsAreHeldToAShape
//
//	tests: earthData.checkOzone
//	behaviour: the ozone's cross sections are a table of figures above nought, or are refused
//	anti-test of: TestEarthOzoneCrossSectionsAtTheirLimitsAreTaken
//	added: 2026-11-18
//
// The ozone's cross sections are a table of figures above nought, from
// two points, that rise in wavelength.
func TestEarthOzoneCrossSectionsAreHeldToAShape(t *testing.T) {
	for name, change := range map[string]func(*tableData){
		"note":     func(each *tableData) { each.Read = "" },
		"one":      func(each *tableData) { each.Points = each.Points[:1] },
		"order":    func(each *tableData) { each.Points[5][0] = each.Points[4][0] },
		"nought":   func(each *tableData) { each.Points[5][1] = 0 },
		"negative": func(each *tableData) { each.Points[5][1] = -1e-21 }, // picked: under nought
	} {
		changed := copiedEarth(t)
		change(&changed.Ozone.CrossSection)
		if why := refusedEarth(t, changed); !strings.Contains(why, "ozone cross section") {
			t.Errorf("%s: %s", name, why)
		}
	}
}

// TestEarthOzoneCrossSectionsAtTheirLimitsAreTaken
//
//	tests: earthData.checkOzone
//	behaviour: a table of two points, or with a figure far under the rest but above nought, is taken
//	anti-test of: TestEarthOzoneCrossSectionsAreHeldToAShape
//	added: 2026-12-10
func TestEarthOzoneCrossSectionsAtTheirLimitsAreTaken(t *testing.T) {
	takenAll(t, []change{
		onEarth("two points", func(changed *earthData) {
			changed.Ozone.CrossSection.Points = changed.Ozone.CrossSection.Points[:2]
		}),
		onEarth("a figure of the least size", func(changed *earthData) {
			changed.Ozone.CrossSection.Points[5][1] = 1e-40 // picked: far under any figure, above nought
		}),
	})
}

// TestATableHasOneNoteReadOrPicked
//
//	tests: tableData.checkWithin
//	behaviour: a table has a note, read or picked, and not both
//	anti-test of: TestATableWithItsNoteReadOrPickedIsTaken
//	added: 2026-11-18
//
// A table has a note, read or picked, and not both: the ground's picked
// albedo is taken, and the same with a read note too is refused.
func TestATableHasOneNoteReadOrPicked(t *testing.T) {
	if earthRead.Ground.Picked == "" || earthRead.Ground.Read != "" {
		t.Fatal("Earth's ground is not a picked table")
	}
	changed := copiedEarth(t)
	changed.Ground.Read = "both"
	if why := refusedEarth(t, changed); !strings.Contains(why, "ground") {
		t.Errorf("a ground with both notes: %s", why)
	}
	changed = copiedEarth(t)
	changed.Ground.Picked = ""
	if why := refusedEarth(t, changed); !strings.Contains(why, "ground") {
		t.Errorf("a ground with no note: %s", why)
	}
}

// TestATableWithItsNoteReadOrPickedIsTaken
//
//	tests: tableData.checkWithin
//	behaviour: a table with one note, picked as shipped or read instead, is taken
//	anti-test of: TestATableHasOneNoteReadOrPicked
//	added: 2026-12-10
func TestATableWithItsNoteReadOrPickedIsTaken(t *testing.T) {
	takenAll(t, []change{
		onEarth("a picked note as shipped", func(*earthData) {}),
		onEarth("the note read instead", func(changed *earthData) {
			changed.Ground.Read, changed.Ground.Picked = changed.Ground.Picked, ""
		}),
	})
}
