package air

import (
	"math"
	"slices"
	"strings"
	"testing"

	"github.com/janearc/celestial/atmosphere"
	"github.com/janearc/celestial/measure"
)

// earthWavelengths are the wavelengths the Earth tests look at, in
// nanometres: the ozone table's two ends and the visible between them.
var earthWavelengths = []float64{300, 350, 400, 450, 500, 550, 600, 650, 700, 750, 800, 1000} // picked: the table's range, in steps that reach the Chappuis band

// copiedEarth is Earth's data as shipped, with every slice in it copied,
// so that a test may change them.
func copiedEarth(t *testing.T) earthData {
	t.Helper()
	if earthError != nil {
		t.Fatal(earthError)
	}
	changed := earthRead
	changed.Shells.Runs = slices.Clone(earthRead.Shells.Runs)
	changed.Ozone.Layers = slices.Clone(earthRead.Ozone.Layers)
	changed.Ozone.CrossSection.Points = slices.Clone(earthRead.Ozone.CrossSection.Points)
	changed.Aerosol.Albedo.Points = slices.Clone(earthRead.Aerosol.Albedo.Points)
	changed.Aerosol.Asymmetry.Points = slices.Clone(earthRead.Aerosol.Asymmetry.Points)
	changed.Ground.Points = slices.Clone(earthRead.Ground.Points)
	return changed
}

// earthColumnAt is Earth's column at a wavelength of the data given, the
// test stopped where it is refused.
func earthColumnAt(t *testing.T, from earthData, nanometres float64) Column {
	t.Helper()
	column, err := from.column(nanometres)
	if err != nil {
		t.Fatalf("%g nm: %v", nanometres, err)
	}
	return column
}

// celestialDepth is celestial's own Rayleigh optical depth, straight up
// from the ground, at a wavelength in nanometres: Bodhaine and others'
// equation 25, from the pressure at the ground and a latitude.
func celestialDepth(t *testing.T, nanometres float64) float64 {
	t.Helper()
	air, err := atmosphere.DryAir(earthRead.Gas.CarbonDioxide.Value)
	if err != nil {
		t.Fatal(err)
	}
	depth, err := air.DepthAbove(measure.Metres(nanometres*1e-9), // defined: metres in a nanometre
		atmosphere.Pascals(earthRead.Planet.SurfacePressure.Value),
		measure.Degrees(45), measure.Metres(0)) // picked: mid-latitude, at sea level
	if err != nil {
		t.Fatal(err)
	}
	return *depth
}

// TestEarthRayleighDepthIsCelestials
//
//	tests: Earth, earthGas.cross
//	behaviour: the Rayleigh optical depth of the whole column is celestial's, two codes with one answer
//	anti-test of: TestEarthColumnCutShortIsNotCelestials
//	added: 2026-11-18
//
// Two codes, one answer: the Rayleigh optical depth of the whole column
// is celestial's own, from the pressure at the ground, to a percent, at
// every wavelength.
func TestEarthRayleighDepthIsCelestials(t *testing.T) {
	for _, nanometres := range earthWavelengths {
		got := earthColumnAt(t, earthRead, nanometres).gasDepth()
		want := celestialDepth(t, nanometres)
		if miss := relative(got, want); miss > 0.01 { // picked: the brief's 1 percent
			t.Errorf("%g nm: column depth %g, celestial's %g", nanometres, got, want)
		}
	}
}

// TestEarthColumnCutShortIsNotCelestials
//
//	tests: Earth
//	behaviour: a column with its air cut at 20 km is short of celestial's
//	anti-test of: TestEarthRayleighDepthIsCelestials
//	added: 2026-11-18
//
// A column with its air cut at 20 km is short of celestial's by the
// twentieth of its mass, so the test above would notice a missing top.
func TestEarthColumnCutShortIsNotCelestials(t *testing.T) {
	short := copiedEarth(t)
	short.Shells.Runs = short.Shells.Runs[:2]
	short.Gas.Top.Value = 20000                       // picked: the end of the second run
	got := earthColumnAt(t, short, 550).gasDepth()    // picked: the middle of the visible
	if relative(got, celestialDepth(t, 550)) < 0.01 { // picked: the brief's 1 percent
		t.Errorf("a column cut at 20 km has depth %g, near celestial's", got)
	}
}

// TestEarthRayleighDepthIsLevysAtThreeChannels
//
//	tests: Earth, earthGas.cross
//	behaviour: the Rayleigh optical depth agrees with Levy and others' Table 2 at three channels
//	anti-test of: TestEarthRayleighDepthAt553IsNotTheRedChannels
//	added: 2026-11-18
//
// A third working: Levy and others 2007's Table 2 (NTRS 20070016619,
// p 26) gives the sea-level Rayleigh optical depth for three MODIS
// channels, which the column holds to four percent.
func TestEarthRayleighDepthIsLevysAtThreeChannels(t *testing.T) {
	for nanometres, want := range map[float64]float64{
		466: 0.1948, // read: Levy Table 2, band 3, 0.466 um
		553: 0.0963, // read: Levy Table 2, band 4, 0.553 um
		646: 0.0520, // read: Levy Table 2, band 1, 0.646 um
	} {
		got := earthColumnAt(t, earthRead, nanometres).gasDepth()
		if miss := relative(got, want); miss > 0.04 { // picked: four percent: the table does not say if its depth is the centre's or the band's, and at 646 nm it is 3 percent over this column's
			t.Errorf("%g nm: depth %g, Levy's %g", nanometres, got, want)
		}
	}
}

// TestEarthRayleighDepthAt553IsNotTheRedChannels
//
//	tests: Earth, earthGas.cross
//	behaviour: the depth at 553 nm is not the red channel's
//	anti-test of: TestEarthRayleighDepthIsLevysAtThreeChannels
//	added: 2026-12-10
func TestEarthRayleighDepthAt553IsNotTheRedChannels(t *testing.T) {
	if got := earthColumnAt(t, earthRead, 553).gasDepth(); relative(got, 0.0520) < 0.5 { // picked: the red channel's depth, far from it
		t.Errorf("depth at 553 nm %g is the red channel's", got)
	}
}

// TestShellMassFollowsTheDensityFallingByAFactor
//
//	tests: profile.mass
//	behaviour: a shell's mass follows the density's fall by a constant factor across it
//	anti-test of: TestAShellsMassIsNotTheMeanDensitysTimesItsThickness
//	added: 2026-11-18
//
// A shell's mass is the density's fall by a constant factor across it:
// two to one over a thousand metres is a thousand over the natural log
// of two.
func TestShellMassFollowsTheDensityFallingByAFactor(t *testing.T) {
	sampled := profile{edges: []float64{0, 1000}, density: []float64{2, 1}} // picked: a density halving over a kilometre
	got := sampled.mass(0)
	if want := 1000 / math.Ln2; math.Abs(got-want) > 1e-9 { // defined: a thousand metres over the natural log of two
		t.Errorf("mass %g, want %g", got, want)
	}
}

// TestAShellsMassIsNotTheMeanDensitysTimesItsThickness
//
//	tests: profile.mass
//	behaviour: a shell's mass is not the mean of its two densities times its thickness
//	anti-test of: TestShellMassFollowsTheDensityFallingByAFactor
//	added: 2026-12-10
func TestAShellsMassIsNotTheMeanDensitysTimesItsThickness(t *testing.T) {
	sampled := profile{edges: []float64{0, 1000}, density: []float64{2, 1}} // picked: a density halving over a kilometre
	if got := sampled.mass(0); relative(got, 1500) < 0.01 {                 // picked: the mean density, 1.5, times a thousand metres
		t.Errorf("mass %g is the mean density's", got)
	}
}

// TestProfileAboveTheStandardAtmosphereIsRefused
//
//	tests: standardAt
//	behaviour: the standard atmosphere refuses a height above its top
//	anti-test of: TestAProfileFromTheGroundToTheStandardsTopIsTaken
//	added: 2026-11-18
//
// The standard atmosphere refuses a height above its top: the profile
// gives celestial's error.
func TestProfileAboveTheStandardAtmosphereIsRefused(t *testing.T) {
	if _, err := standardAt([]float64{0, 90000}); err == nil { // picked: 90 km, above the 86 km top
		t.Error("a height above the standard atmosphere was taken")
	}
}

// TestAProfileFromTheGroundToTheStandardsTopIsTaken
//
//	tests: standardAt
//	behaviour: the standard atmosphere gives a profile from the ground to its top
//	anti-test of: TestProfileAboveTheStandardAtmosphereIsRefused
//	added: 2026-12-10
func TestAProfileFromTheGroundToTheStandardsTopIsTaken(t *testing.T) {
	sampled, err := standardAt([]float64{0, 86000}) // defined: the ground and the top
	if err != nil || sampled.shells() != 1 {
		t.Errorf("the ground to the top: %v, %d shells", err, sampled.shells())
	}
}

// TestEarthAerosolDepthAt550IsThePick
//
//	tests: aerosolData.depthAt, Earth
//	behaviour: the aerosol's depth at 550 nm is the pick, whatever the shells are
//	anti-test of: TestEarthAerosolDepthAtOtherColoursFollowsAngstromsLaw
//	added: 2026-11-18
//
// The aerosol's depth at 550 nm is the pick, whatever the shells are.
func TestEarthAerosolDepthAt550IsThePick(t *testing.T) {
	got := earthColumnAt(t, earthRead, 550).particleDepth() // picked: the reference wavelength
	if math.Abs(got-earthRead.Aerosol.Depth.Value) > 1e-9 { // picked: rounding only
		t.Errorf("depth %g, the pick %g", got, earthRead.Aerosol.Depth.Value)
	}
}

// TestEarthAerosolDepthAtOtherColoursFollowsAngstromsLaw
//
//	tests: aerosolData.depthAt, Earth
//	behaviour: at another colour the aerosol's depth is Angstrom's law's, not the pick
//	anti-test of: TestEarthAerosolDepthAt550IsThePick
//	added: 2026-12-10
func TestEarthAerosolDepthAtOtherColoursFollowsAngstromsLaw(t *testing.T) {
	blue := earthColumnAt(t, earthRead, 450).particleDepth() // picked: the blue
	want := earthRead.Aerosol.Depth.Value * math.Pow(550.0/450.0,
		earthRead.Aerosol.Angstrom.Value) // defined: Angstrom's law between 550 and 450 nm
	if math.Abs(blue-want) > 1e-9 { // picked: rounding only
		t.Errorf("depth %g at 450 nm, Angstrom's law gives %g", blue, want)
	}
	if relative(blue, earthRead.Aerosol.Depth.Value) < 0.05 { // picked: a twentieth, far over rounding
		t.Errorf("depth %g at 450 nm is the depth at 550", blue)
	}
}

// shareBelow4km is the share of the aerosol's depth that is below 4 km, an
// edge of the shells, in the column of the data given.
func shareBelow4km(t *testing.T, from earthData) float64 {
	t.Helper()
	column := earthColumnAt(t, from, 550) // picked: the reference wavelength
	held := 0.0
	for _, layer := range column.Layers {
		if layer.Top <= 4000 { // picked: an edge of the shells
			held += layer.ParticleExtinction * (layer.Top - layer.Bottom)
		}
	}
	return held / column.particleDepth()
}

// exponentialShareBelow4km is the share an exponential of the scale height
// gives below 4 km of a column of the top given.
func exponentialShareBelow4km(height, top float64) float64 {
	return (1 - math.Exp(-4000/height)) / (1 - math.Exp(-top/height)) // defined: an exponential to 4 km
}

// TestEarthAerosolFallsByTheScaleHeight
//
//	tests: earthData.aerosolShare
//	behaviour: the aerosol falls by the scale height: its share below a height is the scale's
//	anti-test of: TestATallerScaleHeightGivesAnotherShareOfTheAerosol
//	added: 2026-11-18
//
// The aerosol falls by the scale height: the share below 4 km, an edge
// of the shells, is what an exponential gives.
func TestEarthAerosolFallsByTheScaleHeight(t *testing.T) {
	want := exponentialShareBelow4km(earthRead.Aerosol.ScaleHeight.Value, earthRead.Gas.Top.Value)
	if got := shareBelow4km(t, earthRead); math.Abs(got-want) > 1e-9 { // picked: rounding only
		t.Errorf("share below 4 km %g, want %g", got, want)
	}
}

// TestATallerScaleHeightGivesAnotherShareOfTheAerosol
//
//	tests: earthData.aerosolShare
//	behaviour: with a taller scale height the share below a height is not the shipped scale's
//	anti-test of: TestEarthAerosolFallsByTheScaleHeight
//	added: 2026-12-10
func TestATallerScaleHeightGivesAnotherShareOfTheAerosol(t *testing.T) {
	height := earthRead.Aerosol.ScaleHeight.Value
	taller := copiedEarth(t)
	taller.Aerosol.ScaleHeight.Value = 2 * height // picked: twice the scale height
	want := exponentialShareBelow4km(height, earthRead.Gas.Top.Value)
	if math.Abs(shareBelow4km(t, taller)-want) < 0.05 { // picked: over rounding by far
		t.Error("a taller scale height gave the same share")
	}
}

// TestEarthAerosolTablesAreHeldToTheirRanges
//
//	tests: earthData.checkAerosol
//	behaviour: an albedo over one or under nought, or an asymmetry over one, is refused
//	anti-test of: TestAnAsymmetryUnderNoughtIsTaken
//	added: 2026-11-18
//
// An albedo over one or an asymmetry over one is refused, and an albedo
// under nought.
func TestEarthAerosolTablesAreHeldToTheirRanges(t *testing.T) {
	changed := copiedEarth(t)
	changed.Aerosol.Albedo.Points[0][1] = 1.5 // picked: over one
	if why := refusedEarth(t, changed); !strings.Contains(why, "albedo") {
		t.Errorf("an albedo of 1.5: %s", why)
	}
	changed = copiedEarth(t)
	changed.Aerosol.Albedo.Points[0][1] = -0.1 // picked: under nought
	if why := refusedEarth(t, changed); !strings.Contains(why, "albedo") {
		t.Errorf("an albedo of -0.1: %s", why)
	}
	changed = copiedEarth(t)
	changed.Aerosol.Asymmetry.Points[0][1] = 1.5 // picked: over one
	if why := refusedEarth(t, changed); !strings.Contains(why, "asymmetry") {
		t.Errorf("an asymmetry of 1.5: %s", why)
	}
}

// TestAnAsymmetryUnderNoughtIsTaken
//
//	tests: earthData.checkAerosol
//	behaviour: an asymmetry under nought, backward scattering, is taken
//	anti-test of: TestEarthAerosolTablesAreHeldToTheirRanges
//	added: 2026-12-10
func TestAnAsymmetryUnderNoughtIsTaken(t *testing.T) {
	takenAll(t, []change{
		onEarth("an asymmetry of -0.5", func(changed *earthData) {
			changed.Aerosol.Asymmetry.Points[0][1] = -0.5 // picked: backward scattering, allowed
		}),
	})
}

// TestEarthGroundAlbedoIsOnePickedFigure
//
//	tests: Earth
//	behaviour: the ground's albedo is the one pick, 0.15, at every wavelength
//	anti-test of: TestAChangedGroundTableChangesTheAlbedo
//	added: 2026-11-18
//
// The ground's albedo is the one pick, 0.15, at every wavelength.
func TestEarthGroundAlbedoIsOnePickedFigure(t *testing.T) {
	for _, nanometres := range earthWavelengths {
		if got := earthColumnAt(t, earthRead, nanometres).GroundAlbedo; got != 0.15 { // picked: the ground's albedo
			t.Errorf("%g nm: ground albedo %g", nanometres, got)
		}
	}
}

// TestAChangedGroundTableChangesTheAlbedo
//
//	tests: Earth
//	behaviour: a table of two different albedos is not flat: the column follows it
//	anti-test of: TestEarthGroundAlbedoIsOnePickedFigure
//	added: 2026-12-10
func TestAChangedGroundTableChangesTheAlbedo(t *testing.T) {
	changed := copiedEarth(t)
	changed.Ground.Points[1][1] = 0.25                                    // picked: a brighter ground at the red end
	if got := earthColumnAt(t, changed, 1000).GroundAlbedo; got != 0.25 { // picked: the table's end
		t.Errorf("a changed table gave %g", got)
	}
}

// TestAbsorptionDepthOfAColumnMadeByHand
//
//	tests: Column
//	behaviour: the absorption depth of a column made by hand is each shell's, summed
//	anti-test of: TestAbsorptionDepthOfAColumnWithNoShellsIsNought
//	added: 2026-11-18
//
// The absorption depth of a column made by hand is each shell's
// absorption over its thickness, added.
func TestAbsorptionDepthOfAColumnMadeByHand(t *testing.T) {
	column := Column{Layers: []Layer{
		{Bottom: 0, Top: 1, GasAbsorption: 0.5},
		{Bottom: 1, Top: 3, GasAbsorption: 0.25},
	}}
	if got := column.absorptionDepth(); math.Abs(got-1) > 1e-12 { // defined: 0.5 x 1 + 0.25 x 2
		t.Errorf("absorption depth %g", got)
	}
}

// TestAbsorptionDepthOfAColumnWithNoShellsIsNought
//
//	tests: Column
//	behaviour: the absorption depth of a column with no shells is nought
//	anti-test of: TestAbsorptionDepthOfAColumnMadeByHand
//	added: 2026-12-10
func TestAbsorptionDepthOfAColumnWithNoShellsIsNought(t *testing.T) {
	if got := (Column{}).absorptionDepth(); got != 0 {
		t.Errorf("an empty column's absorption depth %g", got)
	}
}

// TestCutsKeepTheMarksAndTheShellLimit
//
//	tests: cuts
//	behaviour: the cuts keep every mark, put equal pieces between, and leave the marks given as they were
//	anti-test of: TestThickerShellsGiveFewerCuts
//	added: 2026-11-18
//
// The cuts keep every mark, put equal pieces between, and leave the
// marks given as they were.
func TestCutsKeepTheMarksAndTheShellLimit(t *testing.T) {
	marks := []float64{3500, 0, 1000, 1000}                       // picked: out of order and repeated
	got := cuts(marks, 500)                                       // picked: half a kilometre
	want := []float64{0, 500, 1000, 1500, 2000, 2500, 3000, 3500} // defined: by hand
	if !slices.Equal(got, want) {
		t.Errorf("cuts %v, want %v", got, want)
	}
	if !slices.Equal(marks, []float64{3500, 0, 1000, 1000}) { // picked: as above
		t.Errorf("the marks given were changed: %v", marks)
	}
}

// TestThickerShellsGiveFewerCuts
//
//	tests: cuts
//	behaviour: with thicker shells there are fewer cuts between the marks
//	anti-test of: TestCutsKeepTheMarksAndTheShellLimit
//	added: 2026-12-10
func TestThickerShellsGiveFewerCuts(t *testing.T) {
	marks := []float64{3500, 0, 1000, 1000}                    // picked: as above
	coarse := cuts(marks, 2000)                                // picked: two kilometres
	if !slices.Equal(coarse, []float64{0, 1000, 2250, 3500}) { // defined: by hand, 2500 m in two pieces
		t.Errorf("coarse cuts %v", coarse)
	}
}
