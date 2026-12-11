package air

import (
	"slices"
	"strings"
	"testing"
)

// refused is the error a changed copy of the data gives, the test stopped
// where it gives none.
func refused(t *testing.T, changed data) string {
	t.Helper()
	err := changed.check()
	if err == nil {
		t.Fatal("the changed data was taken")
	}
	return err.Error()
}

// copied is the data as shipped, with its layers and absorbers copied,
// so that a test may change them.
func copied(t *testing.T) data {
	t.Helper()
	if venusError != nil {
		t.Fatal(venusError)
	}
	changed := venusRead
	changed.Layers = slices.Clone(venusRead.Layers)
	changed.Absorbers = slices.Clone(venusRead.Absorbers)
	changed.Ground.Points = slices.Clone(venusRead.Ground.Points)
	return changed
}

// change is one change to a planet's data: what it is, the check of the
// changed copy, and the words a refusal of it holds, where it is refused.
type change struct {
	planet string
	what   string
	apply  func(t *testing.T) error
	words  []string
}

// onVenus is a change made to a copy of Venus's data by the function
// given.
func onVenus(what string, edit func(*data), words ...string) change {
	return change{"venus", what, func(t *testing.T) error {
		changed := copied(t)
		edit(&changed)
		return changed.check()
	}, words}
}

// onEarth is a change made to a copy of Earth's data by the function
// given.
func onEarth(what string, edit func(*earthData), words ...string) change {
	return change{"earth", what, func(t *testing.T) error {
		changed := copiedEarth(t)
		edit(&changed)
		return changed.check()
	}, words}
}

// refusedAll fails each change the check took, and each refused without
// the words it should hold.
func refusedAll(t *testing.T, changes []change) {
	t.Helper()
	for _, each := range changes {
		err := each.apply(t)
		if err == nil {
			t.Errorf("%s, %s: the change was taken", each.planet, each.what)
			continue
		}
		for _, word := range each.words {
			if !strings.Contains(err.Error(), word) {
				t.Errorf("%s, %s: %q is not in %q", each.planet, each.what,
					word, err.Error())
			}
		}
	}
}

// takenAll fails each change the check refused.
func takenAll(t *testing.T, changes []change) {
	t.Helper()
	for _, each := range changes {
		if err := each.apply(t); err != nil {
			t.Errorf("%s, %s: the change was refused: %v", each.planet,
				each.what, err)
		}
	}
}

// TestTheShippedFilesAreReadAndChecked
//
//	tests: readData, readEarth, data.check, earthData.check
//	behaviour: each planet's file as shipped is read and checked, every number with a note
//	anti-test of: TestANumberWithoutASourceNoteIsRefused
//	added: 2026-11-18
//
// The file as shipped is read and checked, and every number in it has a
// note: check refuses one that has not, so a file that is read has.
func TestTheShippedFilesAreReadAndChecked(t *testing.T) {
	for _, each := range []struct {
		planet  string
		failed  error
		check   func() error
		numbers int
		least   int
		layers  int
	}{
		{"venus", venusError, venusRead.check, len(venusRead.numbers()),
			20, len(venusRead.Layers)}, // picked: far fewer than the file holds
		{"earth", earthError, earthRead.check, len(earthRead.numbers()),
			12, len(earthRead.Ozone.Layers)}, // picked: as above
	} {
		if each.failed != nil {
			t.Fatal(each.failed)
		}
		if err := each.check(); err != nil {
			t.Errorf("%s: %v", each.planet, err)
		}
		if each.layers == 0 || each.numbers < each.least {
			t.Errorf("%s: the file was read as %d numbers in %d layers",
				each.planet, each.numbers, each.layers)
		}
	}
}

// TestANumberWithoutASourceNoteIsRefused
//
//	tests: entry.check
//	behaviour: a number with neither a read nor a picked note, or with both, is refused
//	anti-test of: TestTheShippedFilesAreReadAndChecked
//	added: 2026-11-18
//
// A number with no note, read or picked, is refused, and one with both
// is refused: the note is how the number was got.
//
// held in either planet's data.
func TestANumberWithoutASourceNoteIsRefused(t *testing.T) {
	refusedAll(t, []change{
		onVenus("gravity with no note", func(changed *data) {
			changed.Planet.Gravity.Picked = ""
		}, "gravity", "neither"),
		onVenus("radius with both notes", func(changed *data) {
			changed.Planet.Radius.Picked = "both"
		}, "radius", "both"),
		onVenus("a width with no note", func(changed *data) {
			changed.Layers[1].Modes = slices.Clone(changed.Layers[1].Modes)
			changed.Layers[1].Modes[0].Width.Picked = ""
		}, "width"),
		onVenus("a layer with no note", func(changed *data) {
			changed.Layers[0].Read = ""
		}, "lower haze"),
		onEarth("gravity with no note", func(changed *earthData) {
			changed.Planet.Gravity.Read = ""
		}, "gravity", "neither"),
		onEarth("depth with both notes", func(changed *earthData) {
			changed.Aerosol.Depth.Read = "both"
		}, "depth", "both"),
	})
}

// TestAFileWithNoNoteOrAnUnknownKeyIsRefusedAsItIsRead
//
//	tests: readData, readEarth
//	behaviour: a file with a missing note, or a key the data has no field for, is refused as read
//	anti-test of: TestTheFilesAsShippedAreReadFromTheirBytes
//	added: 2026-11-18
//
// A file whose text has a missing note is refused as it is read, too, and
// so is a key the data has no field for.
func TestAFileWithNoNoteOrAnUnknownKeyIsRefusedAsItIsRead(t *testing.T) {
	const note = "    picked: >-\n      the value commonly given for " +
		"Venus's surface; no source for it\n      is in the tree or in " +
		"the facts file. To be pinned.\n"
	const unclosed, empty = "planet: [unclosed", "planet: {}\n"
	for _, each := range []struct {
		what, planet, word string
		text               []byte
		reads              func([]byte) error
	}{
		{"no note", "venus", "gravity", edited(t, venusRaw, note, ""), venusReads},
		{"an unknown key", "venus", "", edited(t, venusRaw,
			"picked: >-\n      the value", "peeked: >-\n      the value"),
			venusReads},
		{"an unknown key", "earth", "", edited(t, earthRaw, "dry-air-mass:",
			"dry-air-weight:"), earthReads},
		{"bytes that are not yaml", "venus", "", []byte(unclosed), venusReads},
		{"bytes that are not yaml", "earth", "", []byte(unclosed), earthReads},
		{"data with nothing in it", "venus", "", []byte(empty), venusReads},
		{"data with nothing in it", "earth", "", []byte(empty), earthReads},
	} {
		if err := each.reads(each.text); err == nil ||
			!strings.Contains(err.Error(), each.word) {
			t.Errorf("%s with %s was taken: %v", each.planet, each.what, err)
		}
	}
}

// edited is the file with the first of old replaced by new, the test
// stopped where the file has no such text.
func edited(t *testing.T, raw []byte, old, replacement string) []byte {
	t.Helper()
	text := strings.Replace(string(raw), old, replacement, 1)
	if text == string(raw) {
		t.Fatalf("the file has no %q to change", old)
	}
	return []byte(text)
}

// venusReads is the error of reading Venus's data from the bytes given.
func venusReads(text []byte) error {
	_, err := readData(text)
	return err
}

// earthReads is the error of reading Earth's data from the bytes given.
func earthReads(text []byte) error {
	_, err := readEarth(text)
	return err
}

// TestTheFilesAsShippedAreReadFromTheirBytes
//
//	tests: readData, readEarth
//	behaviour: each planet's file as shipped is read again from its bytes
//	anti-test of: TestAFileWithNoNoteOrAnUnknownKeyIsRefusedAsItIsRead
//	added: 2026-12-10
func TestTheFilesAsShippedAreReadFromTheirBytes(t *testing.T) {
	if err := venusReads(venusRaw); err != nil {
		t.Errorf("venus as shipped: %v", err)
	}
	if err := earthReads(earthRaw); err != nil {
		t.Errorf("earth as shipped: %v", err)
	}
}

// TestNumbersAreHeldToTheirUnitsSizesAndRanges
//
//	tests: data.check, earthData.check, entry.check
//	behaviour: a number is held to its unit, a size above nought and its range, in either planet's data
//	anti-test of: TestANumberAtItsAllowedLimitIsTaken
//	added: 2026-11-18
//
// A number is held to the unit it is read in, to a size above nought
// where it must, and to its range where it has one.
func TestNumbersAreHeldToTheirUnitsSizesAndRanges(t *testing.T) {
	refusedAll(t, []change{
		onVenus("a wrong unit", func(changed *data) {
			changed.Planet.Radius.Unit = "km"
		}, "km"),
		onVenus("a scale height of nought", func(changed *data) {
			changed.Gas.ScaleHeight.Value = 0
		}, "scale height"),
		onVenus("a negative absorption", func(changed *data) {
			changed.Gas.Absorption.Value = -1
		}, "absorption"),
		onVenus("a depth out of its range", func(changed *data) {
			changed.Layers[1].Depth.Value = 13 // picked: over Table 1's 12 for the lower cloud
		}, "lower cloud", "range"),
		onEarth("a wrong unit", func(changed *earthData) {
			changed.Planet.Radius.Unit = "km"
		}, "km"),
		onEarth("a scale height of nought", func(changed *earthData) {
			changed.Aerosol.ScaleHeight.Value = 0
		}, "scale height"),
		onEarth("an exponent out of its range", func(changed *earthData) {
			changed.Aerosol.Angstrom.Value = 2 // picked: over the range read, 1.02 to 1.71
		}, "range"),
	})
}

// TestANumberAtItsAllowedLimitIsTaken
//
//	tests: data.check, earthData.check, entry.check
//	behaviour: a number of nought where nought is allowed, or at the end of its range, is taken
//	anti-test of: TestNumbersAreHeldToTheirUnitsSizesAndRanges
//	added: 2026-12-10
func TestANumberAtItsAllowedLimitIsTaken(t *testing.T) {
	takenAll(t, []change{
		onVenus("an absorption of nought", func(changed *data) {
			changed.Gas.Absorption.Value = 0
		}),
		onVenus("a depth at the top of its range", func(changed *data) {
			changed.Layers[1].Depth.Value = changed.Layers[1].Depth.High
		}),
		onEarth("an Angstrom exponent of nought", func(changed *earthData) {
			changed.Aerosol.Angstrom.Value = 0
			changed.Aerosol.Angstrom.Low, changed.Aerosol.Angstrom.High = 0, 0
		}),
		onEarth("an exponent at the top of its range", func(changed *earthData) {
			changed.Aerosol.Angstrom.Value = changed.Aerosol.Angstrom.High
		}),
	})
}

// TestLayersAreContiguousAndWholeOrRefused
//
//	tests: data.checkLayers, layerData.check
//	behaviour: the layers run on from one to the next, from above the ground to the top, or are refused
//	anti-test of: TestLayersMovedTogetherStayContiguousAndAreTaken
//	added: 2026-11-18
//
// The layers run on from one to the next, from above the ground to the
// top of the air, each with a range of depth and modes of its own.
func TestLayersAreContiguousAndWholeOrRefused(t *testing.T) {
	changed := copied(t)
	changed.Layers[2].Bottom += 100 // picked: a gap of a hundred metres
	if why := refused(t, changed); !strings.Contains(why, "middle cloud") ||
		!strings.Contains(why, "gap") {
		t.Errorf("a gap: %s", why)
	}
	changed = copied(t)
	changed.Layers[0].Bottom = 0
	if why := refused(t, changed); !strings.Contains(why, "above the ground") {
		t.Errorf("a layer on the ground: %s", why)
	}
	changed = copied(t)
	changed.Layers[len(changed.Layers)-1].Top -= 1000 // picked: a kilometre short
	if why := refused(t, changed); !strings.Contains(why, "top of the air") {
		t.Errorf("a short top: %s", why)
	}
	changed = copied(t)
	changed.Layers[3].Top = changed.Layers[3].Bottom
	if why := refused(t, changed); !strings.Contains(why, "upper cloud") {
		t.Errorf("a layer with no thickness: %s", why)
	}
	changed = copied(t)
	changed.Layers[1].Depth.Low, changed.Layers[1].Depth.High = 0, 0
	if why := refused(t, changed); !strings.Contains(why, "range") {
		t.Errorf("a depth with no range: %s", why)
	}
	changed = copied(t)
	changed.Layers[1].Modes = nil
	if why := refused(t, changed); !strings.Contains(why, "modes") {
		t.Errorf("a layer with no modes: %s", why)
	}
}

// TestLayersMovedTogetherStayContiguousAndAreTaken
//
//	tests: data.checkLayers, layerData.check
//	behaviour: a boundary moved on both sides, or the first layer lifted a metre, leaves layers whole
//	anti-test of: TestLayersAreContiguousAndWholeOrRefused
//	added: 2026-12-10
//
// the moved layers are taken as well as left whole.
func TestLayersMovedTogetherStayContiguousAndAreTaken(t *testing.T) {
	takenAll(t, []change{
		onVenus("a boundary moved on both sides", func(changed *data) {
			changed.Layers[1].Top += 100 // picked: as far as the gap above
			changed.Layers[2].Bottom += 100
		}),
		onVenus("the first layer a metre up", func(changed *data) {
			changed.Layers[0].Bottom = 1 // picked: a metre
		}),
	})
}

// TestModesAreHeldToTheirSizes
//
//	tests: modeData.check
//	behaviour: a mode is a size, a number and a width above one, with a note, or is refused
//	anti-test of: TestModesOfAnotherSizeAreTaken
//	added: 2026-11-18
//
// A mode is a size, a number and a width above one, with a note.
func TestModesAreHeldToTheirSizes(t *testing.T) {
	for name, change := range map[string]func(*modeData){
		"diameter": func(mode *modeData) { mode.Diameter = 0 },
		"number":   func(mode *modeData) { mode.Number = 0 },
		"width":    func(mode *modeData) { mode.Width.Value = 1 },
		"note":     func(mode *modeData) { mode.Read = "" },
	} {
		changed := copied(t)
		changed.Layers[1].Modes = slices.Clone(changed.Layers[1].Modes)
		change(&changed.Layers[1].Modes[1])
		if why := refused(t, changed); !strings.Contains(why, "lower cloud") ||
			!strings.Contains(why, "mode 2") {
			t.Errorf("%s: %s", name, why)
		}
	}
}

// TestModesOfAnotherSizeAreTaken
//
//	tests: modeData.check
//	behaviour: a mode of twice the size or the number is taken
//	anti-test of: TestModesAreHeldToTheirSizes
//	added: 2026-12-10
func TestModesOfAnotherSizeAreTaken(t *testing.T) {
	takenAll(t, []change{
		onVenus("twice the diameter", func(changed *data) {
			changed.Layers[1].Modes = slices.Clone(changed.Layers[1].Modes)
			changed.Layers[1].Modes[1].Diameter *= 2 // picked: any size above nought
		}),
		onVenus("twice the number", func(changed *data) {
			changed.Layers[1].Modes = slices.Clone(changed.Layers[1].Modes)
			changed.Layers[1].Modes[1].Number *= 2 // picked: as above
		}),
	})
}

// TestGasIsHeldToItsShares
//
//	tests: data.check, refractionData.check
//	behaviour: the gas's shares make a whole and its index has its limits, or the gas is refused
//	anti-test of: TestAGasOfOtherSharesThatMakeAWholeIsTaken
//	added: 2026-11-18
//
// The gas's shares make a whole, its index has its limits and its
// conditions, and nothing is read from nowhere.
func TestGasIsHeldToItsShares(t *testing.T) {
	changed := copied(t)
	changed.Gas.Nitrogen.Value = 0.05 // picked: shares of 1.015
	if why := refused(t, changed); !strings.Contains(why, "share") {
		t.Errorf("shares over one: %s", why)
	}
	changed = copied(t)
	changed.Gas.Refraction.Terms = nil
	if why := refused(t, changed); !strings.Contains(why, "index") {
		t.Errorf("an index with no terms: %s", why)
	}
	changed = copied(t)
	changed.Gas.Refraction.Longest = changed.Gas.Refraction.Shortest
	if why := refused(t, changed); !strings.Contains(why, "index") {
		t.Errorf("an index with no range: %s", why)
	}
	changed = copied(t)
	changed.Gas.Refraction.Pressure = 0
	if why := refused(t, changed); !strings.Contains(why, "index") {
		t.Errorf("an index at no pressure: %s", why)
	}
	changed = copied(t)
	changed.Gas.Refraction.Read = ""
	if why := refused(t, changed); !strings.Contains(why, "index") {
		t.Errorf("an index with no note: %s", why)
	}
}

// TestAGasOfOtherSharesThatMakeAWholeIsTaken
//
//	tests: data.check, refractionData.check
//	behaviour: shares moved between the two gases, still a whole, are taken, as is a longer index range
//	anti-test of: TestGasIsHeldToItsShares
//	added: 2026-12-10
func TestAGasOfOtherSharesThatMakeAWholeIsTaken(t *testing.T) {
	takenAll(t, []change{
		onVenus("a hundredth moved to nitrogen", func(changed *data) {
			changed.Gas.CarbonDioxide.Value -= 0.01 // picked: a hundredth
			changed.Gas.Nitrogen.Value += 0.01
		}),
		onVenus("an index held to a longer wavelength", func(changed *data) {
			changed.Gas.Refraction.Longest *= 2 // picked: any wider range
		}),
	})
}

// TestAbsorbersAreHeldToTheAir
//
//	tests: data.checkAbsorbers
//	behaviour: the absorbers are in the air, below a wavelength, and noted, or are refused
//	anti-test of: TestAbsorbersAtTheEdgesOfTheAirAreTaken
//	added: 2026-11-18
//
// The absorbers are in the air, below a wavelength, and noted.
func TestAbsorbersAreHeldToTheAir(t *testing.T) {
	for name, change := range map[string]func(*absorberData){
		"inverted": func(each *absorberData) { each.Bottom = each.Top },
		"above":    func(each *absorberData) { each.Top = 1e6 }, // picked: far above the air
		"limit":    func(each *absorberData) { each.Below = 0 },
		"note":     func(each *absorberData) { each.Read = "" },
	} {
		changed := copied(t)
		changed.Absorbers[0] = venusRead.Absorbers[0]
		change(&changed.Absorbers[0])
		if why := refused(t, changed); !strings.Contains(why, "ultraviolet") {
			t.Errorf("%s: %s", name, why)
		}
	}
}

// TestAbsorbersAtTheEdgesOfTheAirAreTaken
//
//	tests: data.checkAbsorbers
//	behaviour: an absorber from the ground, or up to the air's top, or with a short limit, is taken
//	anti-test of: TestAbsorbersAreHeldToTheAir
//	added: 2026-12-10
func TestAbsorbersAtTheEdgesOfTheAirAreTaken(t *testing.T) {
	takenAll(t, []change{
		onVenus("from the ground", func(changed *data) {
			changed.Absorbers[0].Bottom = 0
		}),
		onVenus("up to the top of the air", func(changed *data) {
			changed.Absorbers[0].Top = changed.Gas.Top.Value
		}),
		onVenus("a limit of a nanometre", func(changed *data) {
			changed.Absorbers[0].Below = 1 // picked: any wavelength above nought
		}),
	})
}

// TestGroundTableIsHeldToItsShape
//
//	tests: groundData.check, tableData.checkWithin
//	behaviour: the ground's albedo is a noted table, ascending, between nought and one, or is refused
//	anti-test of: TestAGroundTableAtItsLimitsIsTaken
//	added: 2026-11-18
//
// The ground's albedo is a table: noted, ascending, between nought and
// one, of two points at least.
func TestGroundTableIsHeldToItsShape(t *testing.T) {
	for name, change := range map[string]func(*groundData){
		"note":      func(each *groundData) { each.Read = "" },
		"one point": func(each *groundData) { each.Points = each.Points[:1] },
		"order":     func(each *groundData) { each.Points[1][0] = each.Points[0][0] },
		"albedo":    func(each *groundData) { each.Points[2][1] = 1.5 },
		"negative":  func(each *groundData) { each.Points[2][1] = -0.1 },
	} {
		changed := copied(t)
		change(&changed.Ground)
		if why := refused(t, changed); !strings.Contains(why, "ground") {
			t.Errorf("%s: %s", name, why)
		}
	}
}

// TestAGroundTableAtItsLimitsIsTaken
//
//	tests: groundData.check, tableData.checkWithin
//	behaviour: a ground table of two points, or with an albedo of exactly nought or one, is taken
//	anti-test of: TestGroundTableIsHeldToItsShape
//	added: 2026-12-10
func TestAGroundTableAtItsLimitsIsTaken(t *testing.T) {
	takenAll(t, []change{
		onVenus("two points", func(changed *data) {
			changed.Ground.Points = changed.Ground.Points[:2]
		}),
		onVenus("an albedo of nought", func(changed *data) {
			changed.Ground.Points[2][1] = 0
		}),
		onVenus("an albedo of one", func(changed *data) {
			changed.Ground.Points[2][1] = 1
		}),
	})
}

// tableRounding is how far a table's figure may be from the one worked by
// hand. Picked: rounding only.
const tableRounding = 1e-12

// interpolated is a table's figures, worked by hand: the wavelengths and
// figures between, at, below and above its points, and the wavelengths
// of the two points either side of between.
type interpolated struct {
	name                         string
	at                           func(float64) float64
	between, point, below, above [2]float64
	left, right                  float64
}

// interpolations are the tables the figures are worked for: Venus's
// ground, and the albedo of Earth's aerosol.
func interpolations() []interpolated {
	return []interpolated{
		{"venus ground", venusRead.Ground.albedo,
			[2]float64{585, 0.0421875}, // picked: 0.4375 of the way from 550 to 630
			[2]float64{630, 0.045}, [2]float64{300, 0.04},
			[2]float64{1500, 0.145}, 550, 630},
		{"earth aerosol albedo", earthRead.Aerosol.Albedo.at,
			[2]float64{510, 0.895}, // defined: halfway from 0.90 at 470 nm to 0.89 at 550
			[2]float64{550, 0.89}, [2]float64{300, 0.90},
			[2]float64{1000, 0.88}, 470, 550},
	}
}

// TestATableIsLinearBetweenItsPoints
//
//	tests: tableData.at, tableData.locate, groundData.albedo
//	behaviour: a table's figure is linear between its points, and at a point is the point's own
//	anti-test of: TestATableIsFlatPastItsEnds
//	added: 2026-11-18
//
// A table's figure is linear between its points: the ground's albedo at
// 585 nm and the aerosol's at 510 are between their points, worked by hand.
func TestATableIsLinearBetweenItsPoints(t *testing.T) {
	for _, each := range interpolations() {
		for name, want := range map[string][2]float64{
			"between": each.between, "a point": each.point,
		} {
			if got := each.at(want[0]); got-want[1] > tableRounding ||
				want[1]-got > tableRounding {
				t.Errorf("%s, %s: figure %g at %g nm, want %g", each.name,
					name, got, want[0], want[1])
			}
		}
		middle := each.at(each.between[0])
		if middle == each.at(each.left) || middle == each.at(each.right) {
			t.Errorf("%s: the figure between two points is a point's own",
				each.name)
		}
	}
}

// TestATableIsFlatPastItsEnds
//
//	tests: tableData.at, tableData.locate, groundData.albedo
//	behaviour: a table's figure below its first point and above its last is the end's own, not carried on
//	anti-test of: TestATableIsLinearBetweenItsPoints
//	added: 2026-12-10
func TestATableIsFlatPastItsEnds(t *testing.T) {
	for _, each := range interpolations() {
		for name, want := range map[string][2]float64{
			"below": each.below, "above": each.above,
		} {
			if got := each.at(want[0]); got-want[1] > tableRounding ||
				want[1]-got > tableRounding {
				t.Errorf("%s, %s: figure %g at %g nm, want %g", each.name,
					name, got, want[0], want[1])
			}
		}
	}
}
