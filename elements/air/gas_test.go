package air

import (
	"math"
	"testing"
)

// relative is how far a is from b, as a share of b.
func relative(got, want float64) float64 {
	return math.Abs(got-want) / math.Abs(want)
}

// columnAt is Venus's column at a wavelength of the data given, the test
// stopped where it is refused.
func columnAt(t *testing.T, from data, nanometres float64) Column {
	t.Helper()
	column, err := from.column(nanometres)
	if err != nil {
		t.Fatalf("%g nm: %v", nanometres, err)
	}
	return column
}

// TestCarbonDioxideIndexAt550IsWhatHandWorkingGives
//
//	tests: refractionData.index
//	behaviour: carbon dioxide's index at 550 nm is what hand working gives
//	anti-test of: TestCarbonDioxideIndexRisesTowardTheBlue
//	added: 2026-11-18
//
// Carbon dioxide's refractive index at 550 nm, worked by hand from
// Bideau-Mehu's coefficients, term by term: about 4.502e-4 over one.
// This checks the code's arithmetic against the working; the working is
// not a source.
func TestCarbonDioxideIndexAt550IsWhatHandWorkingGives(t *testing.T) {
	const worked = 4.502e-4 // picked: a hand working of the formula at 0.55 um, 2026-11-15
	index, err := venusRead.Gas.Refraction.index(550)
	if err != nil {
		t.Fatal(err)
	}
	if miss := relative(index-1, worked); miss > 1e-3 { // picked: the hand working's own digits
		t.Errorf("n - 1 = %g, hand working %g", index-1, worked)
	}
}

// TestCarbonDioxideIndexRisesTowardTheBlue
//
//	tests: refractionData.index
//	behaviour: the index is not the same at every wavelength, but larger in the blue
//	anti-test of: TestCarbonDioxideIndexAt550IsWhatHandWorkingGives
//	added: 2026-11-18
//
// The index is not the same at every wavelength: it is larger in the
// blue, which is why blue scatters more.
func TestCarbonDioxideIndexRisesTowardTheBlue(t *testing.T) {
	blue, err := venusRead.Gas.Refraction.index(450)
	if err != nil {
		t.Fatal(err)
	}
	green, err := venusRead.Gas.Refraction.index(550)
	if err != nil {
		t.Fatal(err)
	}
	if blue-1 < 1.01*(green-1) { // picked: a percent, which dispersion exceeds
		t.Errorf("n - 1 is %g at 450 nm and %g at 550", blue-1, green-1)
	}
}

// TestCarbonDioxideCrossSectionAt550IsWhatHandWorkingGives
//
//	tests: gasData.carbonDioxideCross
//	behaviour: carbon dioxide's cross section at 550 nm is what hand working gives
//	anti-test of: TestCarbonDioxideScattersMoreThanAir
//	added: 2026-11-18
//
// Carbon dioxide's cross section at 550 nm, worked by hand from the
// index, 24 pi^3 over lambda^4 and the molecules at the index's
// conditions squared, and king's 1.15: about 1.167e-30 square metres.
func TestCarbonDioxideCrossSectionAt550IsWhatHandWorkingGives(t *testing.T) {
	const worked = 1.167e-30 // picked: a hand working, 2026-11-15
	got, err := venusRead.Gas.carbonDioxideCross(550)
	if err != nil {
		t.Fatal(err)
	}
	if miss := relative(got, worked); miss > 0.01 { // picked: a percent, the working's own digits
		t.Errorf("cross section %g, hand working %g", got, worked)
	}
}

// TestCarbonDioxideScattersMoreThanAir
//
//	tests: gasData.carbonDioxideCross, gasData.standInCross
//	behaviour: carbon dioxide's cross section is about two and a half times air's, not air's own
//	anti-test of: TestCarbonDioxideCrossSectionAt550IsWhatHandWorkingGives
//	added: 2026-12-10
func TestCarbonDioxideScattersMoreThanAir(t *testing.T) {
	got, err := venusRead.Gas.carbonDioxideCross(550)
	if err != nil {
		t.Fatal(err)
	}
	air, err := venusRead.Gas.standInCross(550)
	if err != nil {
		t.Fatal(err)
	}
	if got < 2*air || got > 3*air { // picked: carbon dioxide's is about 2.6 times air's
		t.Errorf("carbon dioxide %g against air %g", got, air)
	}
}

// TestRayleighDepthOfTheColumnAt550
//
//	tests: gasData.meanCross, gasData.scattering
//	behaviour: the Rayleigh optical depth of the whole column at 550 nm is the hand-worked one
//	anti-test of: TestRayleighDepthOfNitrogenAloneIsFarFromIt
//	added: 2026-11-18
//
// The Rayleigh optical depth of the whole column at 550 nm is 16, give
// or take 2: a hand working of 2026-11-15, from Sneep and Ubachs'
// cross section. A check against an independent working, not a source.
func TestRayleighDepthOfTheColumnAt550(t *testing.T) {
	const worked, give = 16.0, 2.0 // picked: a hand working and its give, 2026-11-15
	depth := columnAt(t, venusRead, 550).gasDepth()
	if math.Abs(depth-worked) > give {
		t.Errorf("rayleigh depth %g, working %g +- %g", depth, worked, give)
	}
}

// TestRayleighDepthOfNitrogenAloneIsFarFromIt
//
//	tests: gasData.meanCross, gasData.standInCross
//	behaviour: nitrogen alone, without carbon dioxide's strength, gives a depth far from the column's
//	anti-test of: TestRayleighDepthOfTheColumnAt550
//	added: 2026-11-18
//
// Nitrogen alone, without carbon dioxide's strength, would give a depth
// far from the working's: the test above would notice.
func TestRayleighDepthOfNitrogenAloneIsFarFromIt(t *testing.T) {
	changed := copied(t)
	changed.Gas.CarbonDioxide.Value, changed.Gas.Nitrogen.Value = 0, 1
	depth := columnAt(t, changed, 550).gasDepth()
	if depth >= 14 { // picked: the working's 16 less its give of 2
		t.Errorf("nitrogen alone gives %g", depth)
	}
}

// TestRayleighDepthFallsAsTheFourthPowerOfWavelength
//
//	tests: gasData.scattering
//	behaviour: the Rayleigh depth falls as about the fourth power of wavelength
//	anti-test of: TestParticleDepthDoesNotFallAsTheFourthPower
//	added: 2026-11-18
//
// The depth falls as about the fourth power of wavelength.
func TestRayleighDepthFallsAsTheFourthPowerOfWavelength(t *testing.T) {
	blue := columnAt(t, venusRead, 450).gasDepth()
	red := columnAt(t, venusRead, 750).gasDepth()
	want := math.Pow(750.0/450.0, 4)                  // defined: rayleigh's law
	if miss := relative(blue/red, want); miss > 0.1 { // picked: dispersion adds a few percent
		t.Errorf("depth %g at 450 nm over %g at 750: %g, not near %g",
			blue, red, blue/red, want)
	}
}

// TestParticleDepthDoesNotFallAsTheFourthPower
//
//	tests: data.particles
//	behaviour: the particles' depth does not fall so: its ratio is far from the fourth power
//	anti-test of: TestRayleighDepthFallsAsTheFourthPowerOfWavelength
//	added: 2026-11-18
//
// The particles do not fall so: their ratio is far from the fourth
// power, so the test above is about the gas.
func TestParticleDepthDoesNotFallAsTheFourthPower(t *testing.T) {
	blue := columnAt(t, venusRead, 450).particleDepth()
	red := columnAt(t, venusRead, 750).particleDepth()
	if blue/red > 2 { // picked: far under the fourth power's 7.7
		t.Errorf("particle depth %g over %g", blue, red)
	}
}

// pascalsPerBar is the pressure of a bar in pascals. Defined.
const pascalsPerBar = 1e5

// massed is a planet's column mass a square metre, the mass the surface
// pressure over gravity gives, how near they must be, and a mass and a
// want that must not be near: one made by a wrong scale height or a
// wrong gravity.
type massed struct {
	name                 string
	mass, want           float64
	tolerance            float64
	wrongMass, wrongWant float64
}

// planetMasses are Venus's column mass and Earth's, each with the want
// and the pair that must not hold.
func planetMasses(t *testing.T) []massed {
	t.Helper()
	gas := venusRead.Gas
	venusWant := venusRead.Planet.SurfacePressure.Value * pascalsPerBar /
		venusRead.Planet.Gravity.Value
	shorter := gas
	shorter.ScaleHeight.Value = 10000 // picked: ten kilometres
	sampled, err := standardAt(earthRead.edges())
	if err != nil {
		t.Fatal(err)
	}
	mass := 0.0
	for shell := 0; shell < sampled.shells(); shell++ {
		mass += sampled.mass(shell)
	}
	earthWant := earthRead.Planet.SurfacePressure.Value /
		earthRead.Planet.Gravity.Value
	return []massed{
		{"venus", gas.columnMass(), venusWant, 0.02, // picked: the brief's 2 percent
			shorter.columnMass(), venusWant},
		{"earth", mass, earthWant, 0.01, // picked: the brief's 1 percent
			mass, earthRead.Planet.SurfacePressure.Value /
				venusRead.Planet.Gravity.Value},
	}
}

// TestColumnMassIsTheSurfacePressureOverGravity
//
//	tests: gasData.columnMass, profile.mass, standardAt
//	behaviour: each planet's column mass a square metre is the surface pressure over gravity
//	anti-test of: TestAColumnMassOfAWrongScaleHeightOrGravityIsNotHeld
//	added: 2026-11-18
//
// The column's mass a square metre is the surface pressure over gravity:
// Venus's exponential stand-in for VIRA is held to 92 bar, within 2
// percent, and Earth's density sampled and integrated holds the column to
// a percent.
func TestColumnMassIsTheSurfacePressureOverGravity(t *testing.T) {
	for _, each := range planetMasses(t) {
		if miss := relative(each.mass, each.want); miss > each.tolerance {
			t.Errorf("%s: column mass %g kg m^-2, pressure over gravity %g",
				each.name, each.mass, each.want)
		}
	}
}

// TestAColumnMassOfAWrongScaleHeightOrGravityIsNotHeld
//
//	tests: gasData.columnMass, gasData.meanDensity, profile.mass
//	behaviour: a ten kilometre scale height would not hold Venus's pressure, nor Venus's gravity Earth's
//	anti-test of: TestColumnMassIsTheSurfacePressureOverGravity
//	added: 2026-11-18
//
// A scale height of ten kilometres would not hold to Venus's, and Earth's
// mass would not hold to Venus's gravity.
func TestAColumnMassOfAWrongScaleHeightOrGravityIsNotHeld(t *testing.T) {
	for _, each := range planetMasses(t) {
		if relative(each.wrongMass, each.wrongWant) < each.tolerance {
			t.Errorf("%s: column mass %g still holds to %g", each.name,
				each.wrongMass, each.wrongWant)
		}
	}
}

// TestShellsHoldTheWholeColumn
//
//	tests: gasData.meanDensity, data.shell
//	behaviour: each shell's mean density is its mass over its thickness, so the shells hold the column
//	anti-test of: TestShellsDoNotHoldATallerColumn
//	added: 2026-11-18
//
// Each shell's mean density is the mass it holds over its thickness, so
// that the shells together hold the column's whole mass.
func TestShellsHoldTheWholeColumn(t *testing.T) {
	edges := venusRead.edges()
	held := 0.0
	for index := 1; index < len(edges); index++ {
		held += venusRead.Gas.meanDensity(edges[index-1], edges[index]) *
			(edges[index] - edges[index-1])
	}
	if miss := relative(held, venusRead.Gas.columnMass()); miss > 1e-9 { // picked: rounding only
		t.Errorf("shells hold %g, the column %g", held, venusRead.Gas.columnMass())
	}
}

// TestShellsDoNotHoldATallerColumn
//
//	tests: gasData.meanDensity, gasData.columnMass
//	behaviour: the shells do not hold the mass of a column twice as tall
//	anti-test of: TestShellsHoldTheWholeColumn
//	added: 2026-12-10
func TestShellsDoNotHoldATallerColumn(t *testing.T) {
	edges := venusRead.edges()
	held := 0.0
	for index := 1; index < len(edges); index++ {
		held += venusRead.Gas.meanDensity(edges[index-1], edges[index]) *
			(edges[index] - edges[index-1])
	}
	taller := venusRead.Gas
	taller.Top.Value *= 2
	if relative(held, taller.columnMass()) < 1e-6 { // picked: far over rounding
		t.Errorf("a taller column holds the same")
	}
}

// planetWavelengths are the wavelengths a planet's air is refused at, for
// the table it is read from, and those it is answered at: the ends of
// the table, and inside.
type planetWavelengths struct {
	name    string
	call    func(nanometres float64) error
	outside []float64
	inside  []float64
}

// tables are Venus's index of carbon dioxide and Earth's ozone cross
// sections, as the limits they put on a wavelength.
func tables() []planetWavelengths {
	return []planetWavelengths{
		{"venus", func(nanometres float64) error { _, err := Venus(nanometres); return err },
			[]float64{100, 2000, 0, math.NaN()}, // picked: either side, nought, and no number
			[]float64{1000}},                    // picked: inside, and past the ground's table
		{"earth", func(nanometres float64) error { _, err := Earth(nanometres); return err },
			[]float64{299, 1001, 0, math.NaN()}, // picked: as above
			[]float64{300, 1000}},               // defined: the table's two ends
	}
}

// TestAWavelengthOutsideTheTableIsRefused
//
//	tests: Venus, Earth, refractionData.index, ozoneData.cross
//	behaviour: a wavelength outside the carbon dioxide's index or the ozone's table is refused, as is none
//	anti-test of: TestAWavelengthInsideTheTableIsAnswered
//	added: 2026-11-18
//
// A wavelength the carbon dioxide's index, or the ozone's table, is not
// known at is refused.
func TestAWavelengthOutsideTheTableIsRefused(t *testing.T) {
	for _, each := range tables() {
		for _, nanometres := range each.outside {
			if err := each.call(nanometres); err == nil {
				t.Errorf("%s: %g nm was taken", each.name, nanometres)
			}
		}
	}
}

// TestAWavelengthInsideTheTableIsAnswered
//
//	tests: Venus, Earth, refractionData.index, ozoneData.cross
//	behaviour: a wavelength inside the table, at its ends too, is answered
//	anti-test of: TestAWavelengthOutsideTheTableIsRefused
//	added: 2026-12-10
func TestAWavelengthInsideTheTableIsAnswered(t *testing.T) {
	for _, each := range tables() {
		for _, nanometres := range each.inside {
			if err := each.call(nanometres); err != nil {
				t.Errorf("%s, %g nm: %v", each.name, nanometres, err)
			}
		}
	}
}
