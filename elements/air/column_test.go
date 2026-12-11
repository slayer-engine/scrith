package air

import (
	"errors"
	"fmt"
	"math"
	"slices"
	"testing"
)

// The wavelengths the tests look at, in nanometres.
var visible = []float64{400, 450, 500, 550, 600, 630, 650, 700, 750, 800, 1000} // picked: the visible and the first near-infrared

// faults are what is wrong with a column's shells as a stack: one that
// does not begin on the ground, a gap or an overlap, a shell with no
// thickness, or a top that is not the air's.
func faults(column Column, top float64) []string {
	var found []string
	height := 0.0
	for index, layer := range column.Layers {
		if layer.Bottom != height {
			found = append(found, fmt.Sprintf("shell %d begins at %g, the last ended at %g",
				index, layer.Bottom, height))
		}
		if !(layer.Top > layer.Bottom) {
			found = append(found, fmt.Sprintf("shell %d has no thickness", index))
		}
		height = layer.Top
	}
	if height != top {
		found = append(found, fmt.Sprintf("the stack ends at %g, not %g", height, top))
	}
	return found
}

// outOfRange is what is outside its range in a column: an albedo outside
// nought to one, an asymmetry outside minus one to one, a gas that does
// not scatter or that absorbs less than nothing, and, where the planet's
// particles are in every shell, a shell with none.
func outOfRange(column Column, particlesEverywhere bool) []string {
	var found []string
	if column.GroundAlbedo < 0 || column.GroundAlbedo > 1 {
		found = append(found, fmt.Sprintf("ground albedo %g", column.GroundAlbedo))
	}
	for index, layer := range column.Layers {
		if layer.ParticleAlbedo < 0 || layer.ParticleAlbedo > 1 ||
			layer.ParticleAsymmetry < -1 || layer.ParticleAsymmetry > 1 ||
			layer.GasScattering <= 0 || layer.GasAbsorption < 0 ||
			particlesEverywhere && layer.ParticleExtinction <= 0 {
			found = append(found, fmt.Sprintf("shell %d: %+v", index, layer))
		}
	}
	return found
}

// planetColumn is what the column tests say of one planet: its name, its
// column at a wavelength, the wavelengths to look at, the top of its air,
// whether its particles are in every shell, the shell to take out for a
// gap, and what is its own to say of the shells' shape.
type planetColumn struct {
	name                string
	at                  func(t *testing.T, nanometres float64) Column
	wavelengths         []float64
	top                 float64
	particlesEverywhere bool
	gapAt               int
	shape               func(t *testing.T, column Column)
}

// planetColumns are Venus's column and Earth's.
func planetColumns() []planetColumn {
	return []planetColumn{
		{"venus", func(t *testing.T, nanometres float64) Column {
			return columnAt(t, venusRead, nanometres)
		}, visible, 90000, false, 10, // defined: the brief's 90 km; picked: the eleventh shell taken out
			func(t *testing.T, column Column) {
				for _, layer := range column.Layers {
					if layer.Top-layer.Bottom > venusRead.Gas.Shell.Value+1e-9 { // picked: rounding only
						t.Errorf("a shell %g to %g is thicker than the shell the data allows",
							layer.Bottom, layer.Top)
					}
				}
			}},
		{"earth", func(t *testing.T, nanometres float64) Column {
			return earthColumnAt(t, earthRead, nanometres)
		}, earthWavelengths, 86000, true, 20, // defined: the standard atmosphere's top, 86 km; picked: the twenty-first shell taken out
			func(t *testing.T, column Column) {
				last := column.Layers[len(column.Layers)-1]
				if column.Layers[0].Top != 500 || last.Top-last.Bottom != 6000 { // defined: the first and last runs' thicknesses
					t.Errorf("the lowest shell ends at %g, the highest is %g thick",
						column.Layers[0].Top, last.Top-last.Bottom)
				}
			}},
	}
}

// TestShellsRunFromTheGroundToTheTopWithoutGaps
//
//	tests: Venus, Earth, data.edges, earthData.edges
//	behaviour: each planet's shells run without a gap from the ground to the air's top, at every wavelength
//	anti-test of: TestAStackWithAGapOrAnOverlapIsFound
//	added: 2026-11-18
//
// The shells run without a gap from the ground to the top of the air, at
// every wavelength: Venus's to 90 km, no thicker than the data allows,
// Earth's to the standard atmosphere's 86 km, the thinnest at the ground
// and the thickest aloft.
func TestShellsRunFromTheGroundToTheTopWithoutGaps(t *testing.T) {
	for _, each := range planetColumns() {
		for _, nanometres := range each.wavelengths {
			column := each.at(t, nanometres)
			if found := faults(column, each.top); len(found) > 0 {
				t.Errorf("%s, %g nm: %v", each.name, nanometres, found)
			}
			each.shape(t, column)
		}
	}
}

// TestAStackWithAGapOrAnOverlapIsFound
//
//	tests: Venus, Earth, data.edges, earthData.edges
//	behaviour: a stack with a shell taken out, or one set over another, is found
//	anti-test of: TestShellsRunFromTheGroundToTheTopWithoutGaps
//	added: 2026-11-18
//
// A stack with a shell taken out, or one set over another, or short, or
// with a shell of no thickness, is found.
func TestAStackWithAGapOrAnOverlapIsFound(t *testing.T) {
	for _, each := range planetColumns() {
		column := each.at(t, 550) // picked: the middle of the visible
		gap := Column{Layers: append(append([]Layer{}, column.Layers[:each.gapAt]...),
			column.Layers[each.gapAt+1:]...)}
		if len(faults(gap, each.top)) == 0 {
			t.Errorf("%s: a gap was not found", each.name)
		}
		overlap := Column{Layers: append([]Layer{column.Layers[0]}, column.Layers...)}
		if len(faults(overlap, each.top)) == 0 {
			t.Errorf("%s: an overlap was not found", each.name)
		}
		if len(faults(Column{Layers: column.Layers[:5]}, each.top)) == 0 { // picked: five shells, a short stack
			t.Errorf("%s: a short stack was not found", each.name)
		}
	}
	empty := Column{Layers: []Layer{{Bottom: 0, Top: 0}}}
	if len(faults(empty, 0)) == 0 {
		t.Error("a shell with no thickness was not found")
	}
}

// TestParticleDepthAt630IsThirty
//
//	tests: Venus, data.particles
//	behaviour: the particles, cloud and haze together, are 30 optical depths at 630 nm
//	anti-test of: TestAPickedDepthChangesTheTotal
//	added: 2026-11-18
//
// The air's particles, cloud and haze together, are 30 optical depths at
// 630 nm, whatever Mie says of the modes.
func TestParticleDepthAt630IsThirty(t *testing.T) {
	got := columnAt(t, venusRead, 630).particleDepth()
	if math.Abs(got-30) > 1e-9 { // defined: the brief's total; picked: rounding only
		t.Errorf("optical depth %g at 630 nm", got)
	}
}

// TestAPickedDepthChangesTheTotal
//
//	tests: Venus, data.particles
//	behaviour: a depth picked a little other than the layers' own would not total 30
//	anti-test of: TestParticleDepthAt630IsThirty
//	added: 2026-11-18
//
// A depth picked a little other than the layers' own would not be 30:
// the picks are the sum.
func TestAPickedDepthChangesTheTotal(t *testing.T) {
	changed := copied(t)
	changed.Layers[1].Depth.Value = 11 // picked: inside the lower cloud's range
	got := columnAt(t, changed, 630).particleDepth()
	if math.Abs(got-30) < 0.5 { // picked: well over rounding
		t.Errorf("optical depth %g after a pick moved by a unit", got)
	}
}

// TestParticleDepthAtOtherColoursIsMiesShape
//
//	tests: Venus, data.particles
//	behaviour: at 450 and 750 nm the particles' depth differs from 630's only as the mode's size gives
//	anti-test of: TestParticleDepthIsNotTheSameAtEveryColour
//	added: 2026-11-18
//
// At 450 and at 750 nm the particles' depth differs from 630's only as
// Mie's shape does: within 15 percent.
func TestParticleDepthAtOtherColoursIsMiesShape(t *testing.T) {
	for _, nanometres := range []float64{450, 750} { // defined: the brief's two
		got := columnAt(t, venusRead, nanometres).particleDepth()
		if math.Abs(got-30) > 0.15*30 { // defined: the brief's 15 percent of 30
			t.Errorf("optical depth %g at %g nm", got, nanometres)
		}
	}
}

// TestParticleDepthIsNotTheSameAtEveryColour
//
//	tests: Venus, data.particles
//	behaviour: the particles' depth is not one scale at every wavelength
//	anti-test of: TestParticleDepthAtOtherColoursIsMiesShape
//	added: 2026-11-18
//
// And it does differ: the same scale at every wavelength is not the same
// depth at every wavelength, which is the shape.
func TestParticleDepthIsNotTheSameAtEveryColour(t *testing.T) {
	blue := columnAt(t, venusRead, 450).particleDepth()
	red := columnAt(t, venusRead, 750).particleDepth()
	if math.Abs(blue-red) < 0.1 { // picked: a tenth of a depth
		t.Errorf("depth %g at 450 nm and %g at 750", blue, red)
	}
}

// TestAlbedosAndAsymmetriesAreInRange
//
//	tests: Venus, Earth, data.mix, earthData.colour
//	behaviour: every albedo is from nought to one and every asymmetry from minus one to one
//	anti-test of: TestAnAlbedoOrAsymmetryOutOfRangeIsFound
//	added: 2026-11-18
//
// Every albedo is between nought and one and every asymmetry between
// minus one and one, the gas scatters in every shell, and Earth's
// aerosol is in every shell.
//
// held for each planet.
func TestAlbedosAndAsymmetriesAreInRange(t *testing.T) {
	for _, each := range planetColumns() {
		for _, nanometres := range each.wavelengths {
			column := each.at(t, nanometres)
			if found := outOfRange(column, each.particlesEverywhere); len(found) > 0 {
				t.Errorf("%s, %g nm: %v", each.name, nanometres, found)
			}
		}
	}
}

// TestAnAlbedoOrAsymmetryOutOfRangeIsFound
//
//	tests: Column
//	behaviour: an albedo or asymmetry out of range, a non-scattering gas, or a shell lacking aerosol is found
//	anti-test of: TestAlbedosAndAsymmetriesAreInRange
//	added: 2026-12-10
//
// the shell with no aerosol is found where the planet's particles are in
// every shell.
func TestAnAlbedoOrAsymmetryOutOfRangeIsFound(t *testing.T) {
	for name, edit := range map[string]func(*Column){
		"a ground albedo over one":     func(column *Column) { column.GroundAlbedo = 1.5 },
		"a ground albedo under nought": func(column *Column) { column.GroundAlbedo = -0.1 },
		"a particle albedo over one":   func(column *Column) { column.Layers[10].ParticleAlbedo = 1.5 },
		"an asymmetry over one":        func(column *Column) { column.Layers[10].ParticleAsymmetry = 1.5 },
		"an asymmetry under minus one": func(column *Column) { column.Layers[10].ParticleAsymmetry = -1.5 },
		"a gas that does not scatter":  func(column *Column) { column.Layers[10].GasScattering = 0 },
		"a gas that absorbs under nought": func(column *Column) {
			column.Layers[10].GasAbsorption = -1
		},
	} {
		column := columnAt(t, venusRead, 550) // picked: the middle of the visible
		column.Layers = slices.Clone(column.Layers)
		edit(&column)
		if len(outOfRange(column, false)) == 0 {
			t.Errorf("%s was not found", name)
		}
	}
	bare := earthColumnAt(t, earthRead, 550) // picked: as above
	bare.Layers = slices.Clone(bare.Layers)
	bare.Layers[3].ParticleExtinction = 0 // picked: any shell
	if len(outOfRange(bare, true)) == 0 {
		t.Error("a shell with no aerosol was not found where it is wanted")
	}
	if found := outOfRange(bare, false); len(found) > 0 {
		t.Errorf("a shell with no particles was found where it is not wanted: %v", found)
	}
}

// TestClearAirHasNoParticles
//
//	tests: Venus, data.particles
//	behaviour: the clear air has no particles: no extinction, albedo or asymmetry
//	anti-test of: TestTheCloudHasParticles
//	added: 2026-11-18
//
// The clear air has no particles: no extinction, and so no albedo and no
// asymmetry to speak of.
func TestClearAirHasNoParticles(t *testing.T) {
	clear := columnAt(t, venusRead, 550).Layers[0] // picked: the lowest shell, and the middle of the visible
	if clear.ParticleExtinction != 0 || clear.ParticleAlbedo != 0 || clear.ParticleAsymmetry != 0 {
		t.Errorf("the lowest shell: %+v", clear)
	}
}

// TestTheCloudHasParticles
//
//	tests: Venus, data.particles
//	behaviour: a shell of the cloud has extinction, albedo and asymmetry
//	anti-test of: TestClearAirHasNoParticles
//	added: 2026-12-10
func TestTheCloudHasParticles(t *testing.T) {
	column := columnAt(t, venusRead, 550)          // picked: the middle of the visible
	cloud := column.Layers[len(column.Layers)/2+5] // picked: a shell in the cloud
	if cloud.ParticleExtinction <= 0 || cloud.ParticleAlbedo <= 0 || cloud.ParticleAsymmetry <= 0 {
		t.Errorf("a shell of the cloud: %+v", cloud)
	}
}

// TestAcidDropletsAreConservative
//
//	tests: Venus, data.particles
//	behaviour: the droplets do not absorb, so what they take out they scatter
//	anti-test of: TestDropletsWithSomeAbsorptionScatterLessThanTheyTake
//	added: 2026-11-18
//
// The droplets do not absorb, so what they take out they scatter.
func TestAcidDropletsAreConservative(t *testing.T) {
	for _, layer := range columnAt(t, venusRead, 550).Layers {
		if layer.ParticleExtinction > 0 && math.Abs(layer.ParticleAlbedo-1) > 1e-9 { // picked: rounding only
			t.Errorf("albedo %g with no absorption", layer.ParticleAlbedo)
		}
	}
}

// TestDropletsWithSomeAbsorptionScatterLessThanTheyTake
//
//	tests: Venus, data.particles
//	behaviour: with some absorption in the droplets their albedo is under one
//	anti-test of: TestAcidDropletsAreConservative
//	added: 2026-12-10
func TestDropletsWithSomeAbsorptionScatterLessThanTheyTake(t *testing.T) {
	changed := copied(t)
	changed.Particles.Imaginary.Value = 0.01 // picked: a little absorption, a tenth of the way to soot
	for _, layer := range columnAt(t, changed, 550).Layers {
		if layer.ParticleExtinction > 0 && layer.ParticleAlbedo > 0.999 { // picked: visibly under one
			t.Errorf("albedo %g with absorption", layer.ParticleAlbedo)
		}
	}
}

// TestAbsorbersAbsorbWhereTheyAre
//
//	tests: Venus, optics.absorbed
//	behaviour: an absorber takes light out only where it is and shortward of its edge
//	anti-test of: TestAbsorbersAtNoughtChangeNothing
//	added: 2026-11-18
//
// An absorber takes light out only where it is and shortward of its
// limit, and what it takes is the particles' to lose: their albedo falls.
func TestAbsorbersAbsorbWhereTheyAre(t *testing.T) {
	changed := copied(t)
	changed.Absorbers[0].Absorption.Value = 1e-5 // picked: a visible amount a metre
	changed.Absorbers[1].Absorption.Value = 1e-5 // picked: as above
	base, with := columnAt(t, venusRead, 450), columnAt(t, changed, 450)
	for index, layer := range with.Layers {
		middle := (layer.Bottom + layer.Top) / 2
		inside := (middle > 64000 && middle < 70000) || (middle > 15000 && middle < 40000) // defined: the data's two ranges
		extra := layer.ParticleExtinction - base.Layers[index].ParticleExtinction
		if inside && (math.Abs(extra-1e-5) > 1e-12 || layer.ParticleAlbedo >= 1) {
			t.Errorf("shell %d at %g: extra %g albedo %g", index, middle, extra, layer.ParticleAlbedo)
		}
		if !inside && layer != base.Layers[index] {
			t.Errorf("shell %d at %g changed outside the absorbers", index, middle)
		}
	}
	ultraviolet := copied(t)
	ultraviolet.Absorbers[0].Absorption.Value = 1e-5 // picked: as above
	if columnAt(t, ultraviolet, 550).particleDepth() != columnAt(t, venusRead, 550).particleDepth() {
		t.Error("an absorber with a limit of 500 nm absorbed at 550 nm")
	}
}

// TestAbsorbersAtNoughtChangeNothing
//
//	tests: Venus, optics.absorbed
//	behaviour: with the absorbers at nought, as shipped, the column's depths are as without them
//	anti-test of: TestAbsorbersAbsorbWhereTheyAre
//	added: 2026-11-18
//
// With the absorbers at nought, as shipped, the column's depths are as
// if they were not there: the anti-test of the one above, where they are
// not nought and the depth grows.
func TestAbsorbersAtNoughtChangeNothing(t *testing.T) {
	changed := copied(t)
	changed.Absorbers = nil
	with, without := columnAt(t, venusRead, 450), columnAt(t, changed, 450)
	if relative(with.particleDepth(), without.particleDepth()) > 1e-9 || // picked: rounding only
		relative(with.gasDepth(), without.gasDepth()) > 1e-9 {
		t.Error("absorbers at nought changed the column")
	}
	changed = copied(t)
	changed.Absorbers[1].Absorption.Value = 1e-5 // picked: as above
	added := columnAt(t, changed, 450).particleDepth() - with.particleDepth()
	if math.Abs(added-0.25) > 1e-9 { // defined: 25 km at 1e-5 a metre; picked: rounding only
		t.Errorf("a blue absorber of 1e-5 a metre adds %g of a depth, not 0.25", added)
	}
}

// TestDataThatCouldNotBeReadStopsTheAirs
//
//	tests: Venus, Earth, Sun.AtVenus
//	behaviour: data that could not be read stops Venus, the sun at Venus and Earth, and says why
//	anti-test of: TestDataThatWasReadLetsTheAirsAndTheSunGo
//	added: 2026-11-18
//
// Data that could not be read stops Venus and the sun at Venus, and
// Earth, and says why.
func TestDataThatCouldNotBeReadStopsTheAirs(t *testing.T) {
	for _, each := range []struct {
		name   string
		failed *error
		call   func() error
	}{
		{"venus", &venusError, func() error { _, err := Venus(550); return err }}, // picked: the middle of the visible
		{"the sun at venus", &venusError, func() error {
			_, err := fixtureSun(t).AtVenus(400, 400.05)
			return err
		}},
		{"earth", &earthError, func() error { _, err := Earth(550); return err }}, // picked: as above
	} {
		before := *each.failed
		t.Cleanup(func() { *each.failed = before })
		*each.failed = errors.New("the file was not read")
		if err := each.call(); !errors.Is(err, *each.failed) {
			t.Errorf("%s with unread data: %v", each.name, err)
		}
		*each.failed = before
	}
}

// TestDataThatWasReadLetsTheAirsAndTheSunGo
//
//	tests: Venus, Earth, Sun.AtVenus
//	behaviour: with the data read, Venus, the sun at Venus and Earth go on
//	anti-test of: TestDataThatCouldNotBeReadStopsTheAirs
//	added: 2026-12-10
func TestDataThatWasReadLetsTheAirsAndTheSunGo(t *testing.T) {
	if _, err := Venus(550); err != nil { // picked: the middle of the visible
		t.Errorf("Venus with the data read: %v", err)
	}
	if _, err := fixtureSun(t).AtVenus(400, 400.05); err != nil {
		t.Errorf("the sun at Venus with the data read: %v", err)
	}
	if _, err := Earth(550); err != nil { // picked: as above
		t.Errorf("Earth with the data read: %v", err)
	}
}

// TestColumnCarriesTheRadius
//
//	tests: Venus, Earth
//	behaviour: each planet's column carries the planet's radius, from its data
//	anti-test of: TestThePlanetsDoNotShareARadius
//	added: 2026-11-18
//
// The column carries the planet's radius, from the data: Venus's from
// slayer's own, Earth's from celestial, and it is slayer's own 6371 km to
// a tenth of a percent.
func TestColumnCarriesTheRadius(t *testing.T) {
	if got := columnAt(t, venusRead, 550).Radius; got != 6051800 { // defined: scene/bodies/template/venus.go's 6051.8 km
		t.Errorf("venus radius %g", got)
	}
	got := earthColumnAt(t, earthRead, 550).Radius // picked: the middle of the visible
	if got != 6371008.7714 {                       // defined: celestial's earth-mean-radius-m
		t.Errorf("earth radius %g", got)
	}
	if relative(got, 6371000) > 0.001 { // defined: slayer's km(6371); picked: a tenth of a percent
		t.Errorf("earth radius %g is not slayer's 6371 km", got)
	}
}

// TestThePlanetsDoNotShareARadius
//
//	tests: Venus, Earth
//	behaviour: Earth's column does not carry Venus's radius, nor Venus's Earth's
//	anti-test of: TestColumnCarriesTheRadius
//	added: 2026-12-10
func TestThePlanetsDoNotShareARadius(t *testing.T) {
	venus := columnAt(t, venusRead, 550).Radius // picked: the middle of the visible
	earth := earthColumnAt(t, earthRead, 550).Radius
	if venus == earth || earth == venusRead.Planet.Radius.Value {
		t.Errorf("Venus has a radius of %g and Earth %g", venus, earth)
	}
}

// TestMeansOfAColumnMadeByHand
//
//	tests: Column
//	behaviour: the column's means, for a column made by hand
//	anti-test of: TestMeansOfAnEmptyColumnAreNought
//	added: 2026-11-18
//
// What the column's means are, for a column made by hand.
func TestMeansOfAColumnMadeByHand(t *testing.T) {
	column := Column{Layers: []Layer{
		{Bottom: 0, Top: 1, ParticleExtinction: 1, ParticleAlbedo: 1, ParticleAsymmetry: 0.5},
		{Bottom: 1, Top: 3, ParticleExtinction: 1, ParticleAlbedo: 0.5, ParticleAsymmetry: 0.8},
	}}
	if got := column.meanAlbedo(); math.Abs(got-2.0/3.0) > 1e-12 { // defined: (1 + 2 x 0.5) over 3
		t.Errorf("mean albedo %g", got)
	}
	if got := column.meanAsymmetry(); math.Abs(got-0.65) > 1e-12 { // defined: (1 x 0.5 + 1 x 0.8) over 2
		t.Errorf("mean asymmetry %g", got)
	}
}

// TestMeansOfAnEmptyColumnAreNought
//
//	tests: Column
//	behaviour: the means of a column with no shells are nought, not no number
//	anti-test of: TestMeansOfAColumnMadeByHand
//	added: 2026-12-10
func TestMeansOfAnEmptyColumnAreNought(t *testing.T) {
	if got := (Column{}).meanAlbedo(); got != 0 {
		t.Errorf("an empty column's mean albedo %g", got)
	}
	if got := (Column{}).meanAsymmetry(); got != 0 {
		t.Errorf("an empty column's mean asymmetry %g", got)
	}
}
