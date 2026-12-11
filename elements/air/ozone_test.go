package air

import (
	"math"
	"testing"
)

// The two standard profiles of the TOMS guide (NTRS 19940019882),
// Appendix D, p 83, Mid Latitude (45 degrees), in Dobson units a layer,
// layers 0 and 1 together first and layer 10 last. The shipped layers
// are their means.
var (
	profile275 = []float64{28.0, 15.0, 29.0, 58.0, 63.7, 40.6, 24.5, 11.1, 3.7, 1.4} // read: the guide's 275 Dobson unit column
	profile325 = []float64{30.0, 26.0, 45.0, 74.7, 66.9, 41.7, 24.5, 11.1, 3.7, 1.4} // read: the guide's 325 Dobson unit column
)

// ozoneColumn is the ozone in the shells of a data, in Dobson units,
// added up over the shells.
func ozoneColumn(t *testing.T, from earthData) float64 {
	t.Helper()
	sampled, err := standardAt(from.edges())
	if err != nil {
		t.Fatal(err)
	}
	total := 0.0
	for shell := 0; shell < sampled.shells(); shell++ {
		total += from.Ozone.amount(sampled.pressure[shell], sampled.pressure[shell+1])
	}
	return total
}

// meanHeight is the mean height of what the shells hold, in metres,
// weighted by the amount of it in each shell.
func meanHeight(t *testing.T, weight func(sampled profile, shell int) float64) float64 {
	t.Helper()
	sampled, err := standardAt(earthRead.edges())
	if err != nil {
		t.Fatal(err)
	}
	moment, total := 0.0, 0.0
	for shell := 0; shell < sampled.shells(); shell++ {
		held := weight(sampled, shell)
		moment += held * (sampled.edges[shell] + sampled.edges[shell+1]) / 2
		total += held
	}
	return moment / total
}

// ozoneWeight is the ozone in a shell of the profile.
func ozoneWeight(sampled profile, shell int) float64 {
	return earthRead.Ozone.amount(sampled.pressure[shell], sampled.pressure[shell+1])
}

// airWeight is the air's mass in a shell of the profile.
func airWeight(sampled profile, shell int) float64 {
	return sampled.mass(shell)
}

// TestOzoneLayersAreTheMeansOfTheGuidesProfiles
//
//	tests: Earth, earthData.shell
//	behaviour: the layers are the means of the guide's 275 and 325 profiles
//	anti-test of: TestOzoneLayersAreNeitherOfTheGuidesProfilesAlone
//	added: 2026-11-18
//
// The layers are the means of the guide's 275 and 325 profiles, and the
// guide's two profiles are themselves 275 and 325 Dobson units.
func TestOzoneLayersAreTheMeansOfTheGuidesProfiles(t *testing.T) {
	sums := [2]float64{}
	for index, layer := range earthRead.Ozone.Layers {
		sums[0] += profile275[index]
		sums[1] += profile325[index]
		mean := (profile275[index] + profile325[index]) / 2 // defined: halfway between the two profiles
		if math.Abs(layer.Amount-mean) > 1e-9 {             // picked: rounding only
			t.Errorf("%s holds %g, the mean of the guide's is %g", layer.Name,
				layer.Amount, mean)
		}
	}
	if len(earthRead.Ozone.Layers) != len(profile275) {
		t.Fatalf("%d layers, the guide has %d", len(earthRead.Ozone.Layers), len(profile275))
	}
	if math.Abs(sums[0]-275) > 1e-9 || math.Abs(sums[1]-325) > 1e-9 { // defined: the guide's totals; picked: rounding only
		t.Errorf("the guide's profiles make %g and %g", sums[0], sums[1])
	}
}

// TestOzoneLayersAreNeitherOfTheGuidesProfilesAlone
//
//	tests: Earth, earthData.shell
//	behaviour: where the guide's two profiles differ, a layer is neither one, but between them
//	anti-test of: TestOzoneLayersAreTheMeansOfTheGuidesProfiles
//	added: 2026-12-10
func TestOzoneLayersAreNeitherOfTheGuidesProfilesAlone(t *testing.T) {
	for index, layer := range earthRead.Ozone.Layers {
		if profile275[index] == profile325[index] {
			continue // the two profiles are one there, and so is the layer
		}
		if layer.Amount <= profile275[index] || layer.Amount >= profile325[index] {
			t.Errorf("%s holds %g, not between the guide's %g and %g", layer.Name,
				layer.Amount, profile275[index], profile325[index])
		}
	}
}

// TestOzoneColumnOfTheShellsIsTheSources
//
//	tests: ozoneData.amount
//	behaviour: the ozone in the shells, in Dobson units, is the source's column
//	anti-test of: TestOzoneColumnWithALayerLeftOutIsNotTheSources
//	added: 2026-11-18
//
// The ozone in the shells, in Dobson units, is the source's column to a
// percent: nothing is lost between the layers and the shells.
func TestOzoneColumnOfTheShellsIsTheSources(t *testing.T) {
	want := (275.0 + 325.0) / 2                                       // defined: the mean of the guide's two profiles' totals
	if got := ozoneColumn(t, earthRead); relative(got, want) > 0.01 { // picked: the brief's 1 percent
		t.Errorf("ozone column %g Dobson units, the source's %g", got, want)
	}
	if got := ozoneColumn(t, earthRead); relative(got, earthRead.Ozone.Total.Value) > 0.01 { // picked: as above
		t.Errorf("ozone column %g, the data's total %g", got, earthRead.Ozone.Total.Value)
	}
}

// TestOzoneColumnWithALayerLeftOutIsNotTheSources
//
//	tests: ozoneData.amount
//	behaviour: a column with a layer left out is short of the source's by far more than the tolerance
//	anti-test of: TestOzoneColumnOfTheShellsIsTheSources
//	added: 2026-11-18
//
// A column with a layer left out is short of the source's by far more
// than a percent, so the test above would notice a lost layer.
func TestOzoneColumnWithALayerLeftOutIsNotTheSources(t *testing.T) {
	changed := copiedEarth(t)
	changed.Ozone.Layers[4].Amount = 0                            // picked: the fifth layer, 66 Dobson units
	if got := ozoneColumn(t, changed); relative(got, 300) < 0.1 { // picked: a tenth of the column
		t.Errorf("ozone column %g with a layer gone", got)
	}
}

// TestOzoneSitsAtTheHeightsOfTheStratosphere
//
//	tests: Earth, ozoneData.amount
//	behaviour: the ozone's mean height is in the stratosphere
//	anti-test of: TestOzoneSitsHigherThanTheAir
//	added: 2026-11-18
//
// The ozone sits in the stratosphere: its mean height is between 18 and
// 30 km; and there is none above the table's top, the middle of layer
// 10's pressure, about 55 km.
func TestOzoneSitsAtTheHeightsOfTheStratosphere(t *testing.T) {
	if mean := meanHeight(t, ozoneWeight); mean < 18000 || mean > 30000 { // picked: the ozone layer's heights, 18 to 30 km
		t.Errorf("the mean height of the ozone is %g m", mean)
	}
	column := earthColumnAt(t, earthRead, 600) // picked: the Chappuis band's peak
	if top := column.Layers[len(column.Layers)-1]; top.GasAbsorption != 0 {
		t.Errorf("absorption %g in the highest shell", top.GasAbsorption)
	}
	if low := column.Layers[0]; low.GasAbsorption <= 0 {
		t.Errorf("no absorption in the lowest shell: %g", low.GasAbsorption)
	}
}

// TestOzoneSitsHigherThanTheAir
//
//	tests: Earth, ozoneData.amount
//	behaviour: the ozone's mean height is far above the mean height of the air's mass
//	anti-test of: TestOzoneSitsAtTheHeightsOfTheStratosphere
//	added: 2026-12-10
func TestOzoneSitsHigherThanTheAir(t *testing.T) {
	ozone, air := meanHeight(t, ozoneWeight), meanHeight(t, airWeight)
	if ozone < 2*air { // picked: the ozone's is four or five times the air's
		t.Errorf("the ozone's mean height %g m, the air's %g m", ozone, air)
	}
}

// TestOzoneAbsorptionDepthIsCrossSectionTimesColumn
//
//	tests: ozoneData.cross, Column
//	behaviour: the ozone's absorption depth at 600 nm is its cross section there times its column
//	anti-test of: TestAColumnOfNoOzoneAbsorbsNothing
//	added: 2026-11-18
//
// The ozone's absorption depth at 600 nm is its cross section there times
// its column, 300 Dobson units of 2.687e20 molecules a square metre: about
// 0.04, as the Chappuis band is known to take.
func TestOzoneAbsorptionDepthIsCrossSectionTimesColumn(t *testing.T) {
	const loschmidtDobson = 2.687e20                          // defined: molecules in a square metre of a Dobson unit, 2.687e20, Loschmidt's number a hundredth of a millimetre thick
	want := 5.035e-21 * 1e-4 * 300 * loschmidtDobson          // read: the cross section at 600 nm, 5.035e-21 cm2, the table; defined: square metres in a square centimetre; picked: 300 Dobson units
	got := earthColumnAt(t, earthRead, 600).absorptionDepth() // picked: the Chappuis band's peak
	if miss := relative(got, want); miss > 0.01 {             // picked: a percent, the constants' digits
		t.Errorf("ozone depth %g, working %g", got, want)
	}
	if got < 0.03 || got > 0.05 { // picked: about 0.04, the Chappuis band at 300 Dobson units
		t.Errorf("ozone depth %g is not about 0.04", got)
	}
}

// TestAColumnOfNoOzoneAbsorbsNothing
//
//	tests: ozoneData.cross, Column
//	behaviour: with no ozone in any layer the absorption depth is nought
//	anti-test of: TestOzoneAbsorptionDepthIsCrossSectionTimesColumn
//	added: 2026-12-10
func TestAColumnOfNoOzoneAbsorbsNothing(t *testing.T) {
	changed := copiedEarth(t)
	for index := range changed.Ozone.Layers {
		changed.Ozone.Layers[index].Amount = 0
	}
	if got := earthColumnAt(t, changed, 600).absorptionDepth(); got != 0 { // picked: the Chappuis band's peak
		t.Errorf("a column of no ozone absorbs %g", got)
	}
}

// TestOzoneAbsorbsInTheChappuisBand
//
//	tests: ozoneData.cross
//	behaviour: ozone takes light in the Chappuis band, 500 to 700 nm, far more than in the blue
//	anti-test of: TestOzoneAbsorbsLittleInTheBlueAndLessAtTheMinimum
//	added: 2026-11-18
//
// Ozone takes light in the Chappuis band, 500 to 700 nm: the twilight
// zenith is blue because the red and green are the ozone's.
func TestOzoneAbsorbsInTheChappuisBand(t *testing.T) {
	red := earthColumnAt(t, earthRead, 600).absorptionDepth()  // picked: the peak
	blue := earthColumnAt(t, earthRead, 450).absorptionDepth() // picked: the blue
	if red < 20*blue {                                         // picked: the cross sections are 30 times apart
		t.Errorf("depth %g at 600 nm, %g at 450", red, blue)
	}
}

// TestOzoneAbsorbsLittleInTheBlueAndLessAtTheMinimum
//
//	tests: ozoneData.cross
//	behaviour: ozone takes little in the blue and still less at the minimum near 380 nm
//	anti-test of: TestOzoneAbsorbsInTheChappuisBand
//	added: 2026-12-10
func TestOzoneAbsorbsLittleInTheBlueAndLessAtTheMinimum(t *testing.T) {
	blue := earthColumnAt(t, earthRead, 450).absorptionDepth() // picked: the blue
	dip := earthColumnAt(t, earthRead, 380).absorptionDepth()  // picked: the minimum between Huggins and Chappuis
	if dip > blue/50 {                                         // picked: the cross sections are over 100 times apart
		t.Errorf("depth %g at 380 nm, %g at 450", dip, blue)
	}
	if blue < dip {
		t.Errorf("the blue's depth %g is under the minimum's %g", blue, dip)
	}
}

// bandIntegral is the table's integral over 410 to 690 nm, in square
// centimetre nanometres, with its figures scaled by the number given.
func bandIntegral(scale float64) float64 {
	points := earthRead.Ozone.CrossSection.Points
	sum := 0.0
	for index := 1; index < len(points); index++ {
		low, high := points[index-1], points[index]
		if low[0] >= 410 && high[0] <= 690 { // defined: the Chappuis band's limits in the paper
			sum += scale * (low[1] + high[1]) / 2 * (high[0] - low[0])
		}
	}
	return sum
}

// bandPaper is the integral over the band that the paper gives:
// Serdyuchenko and others 2014, Table 3, "This work", Chappuis, 221 K, in
// 1e-19 square centimetres nanometres. Read.
const bandPaper = 6.15e-19

// TestOzoneCrossSectionsIntegrateToTheBandsFigure
//
//	tests: ozoneData.cross
//	behaviour: the table's integral over 410 to 690 nm is the paper's, to two figures
//	anti-test of: TestATableFivePercentHighDoesNotIntegrateToTheBandsFigure
//	added: 2026-11-18
//
// The table's integral over 410 to 690 nm is the paper's, to two
// percent: Serdyuchenko and others 2014, Table 3, 6.15e-19 square
// centimetre nanometres at 221 K.
func TestOzoneCrossSectionsIntegrateToTheBandsFigure(t *testing.T) {
	if miss := relative(bandIntegral(1), bandPaper); miss > 0.02 { // picked: two percent, the table's spacing
		t.Errorf("band integral %g, the paper's %g", bandIntegral(1), bandPaper)
	}
}

// TestATableFivePercentHighDoesNotIntegrateToTheBandsFigure
//
//	tests: ozoneData.cross
//	behaviour: a table scaled by five percent is not within two percent of the paper's integral
//	anti-test of: TestOzoneCrossSectionsIntegrateToTheBandsFigure
//	added: 2026-12-10
func TestATableFivePercentHighDoesNotIntegrateToTheBandsFigure(t *testing.T) {
	if relative(bandIntegral(1.05), bandPaper) < 0.02 { // picked: scaled by 5 percent
		t.Errorf("a table 5 percent high still holds to the paper's")
	}
}

// crossBetweenFirstPoints is the ozone's cross section at 305 nm, between
// the table's first two points, and the two points' figures in square
// centimetres.
func crossBetweenFirstPoints(t *testing.T) (got, low, high float64) {
	t.Helper()
	got, err := earthRead.Ozone.cross(305) // picked: between the first two points
	if err != nil {
		t.Fatal(err)
	}
	points := earthRead.Ozone.CrossSection.Points
	return got, points[0][1], points[1][1]
}

// TestOzoneCrossSectionIsLogarithmicBetweenPoints
//
//	tests: ozoneData.cross
//	behaviour: between the table's points the cross section is straight in its logarithm
//	anti-test of: TestOzoneCrossSectionBetweenPointsIsNotTheArithmeticMean
//	added: 2026-11-18
//
// Between the table's points the cross section is straight in its
// logarithm: at 305 nm it is the geometric mean of the points at 300 and
// 310.
func TestOzoneCrossSectionIsLogarithmicBetweenPoints(t *testing.T) {
	got, low, high := crossBetweenFirstPoints(t)
	want := math.Sqrt(low*high) * 1e-4 // defined: the geometric mean; and square metres in a square centimetre
	if relative(got, want) > 1e-9 {    // picked: rounding only
		t.Errorf("cross section %g, geometric mean %g", got, want)
	}
}

// TestOzoneCrossSectionBetweenPointsIsNotTheArithmeticMean
//
//	tests: ozoneData.cross
//	behaviour: between the table's points the cross section is under the arithmetic mean of the two
//	anti-test of: TestOzoneCrossSectionIsLogarithmicBetweenPoints
//	added: 2026-12-10
func TestOzoneCrossSectionBetweenPointsIsNotTheArithmeticMean(t *testing.T) {
	got, low, high := crossBetweenFirstPoints(t)
	if arithmetic := (low + high) / 2 * 1e-4; relative(got, arithmetic) < 0.1 { // picked: a tenth, far over rounding
		t.Errorf("cross section %g is the arithmetic mean %g", got, arithmetic)
	}
}

// TestOzoneCrossSectionIsRefusedOutsideItsTable
//
//	tests: ozoneData.cross
//	behaviour: the ozone's cross section is refused outside its table's wavelengths
//	anti-test of: TestOzoneCrossSectionIsGivenAtItsEnds
//	added: 2026-11-18
//
// The ozone's cross section is refused outside its table's wavelengths.
func TestOzoneCrossSectionIsRefusedOutsideItsTable(t *testing.T) {
	for _, nanometres := range []float64{299.9, 1000.1, math.NaN()} { // picked: just outside either end, and no number
		if _, err := earthRead.Ozone.cross(nanometres); err == nil {
			t.Errorf("%g nm was taken", nanometres)
		}
	}
}

// TestOzoneCrossSectionIsGivenAtItsEnds
//
//	tests: ozoneData.cross
//	behaviour: the ozone's cross section is given, above nought, at the table's two ends
//	anti-test of: TestOzoneCrossSectionIsRefusedOutsideItsTable
//	added: 2026-12-10
func TestOzoneCrossSectionIsGivenAtItsEnds(t *testing.T) {
	for _, nanometres := range []float64{300, 1000} { // defined: the table's ends
		if got, err := earthRead.Ozone.cross(nanometres); err != nil || !(got > 0) {
			t.Errorf("%g nm: %g, %v", nanometres, got, err)
		}
	}
}

// guideCentres are the guide's central pressures for the Umkehr layers 2
// to 10, in millibars. Read: Appendix C, p 81.
var guideCentres = []float64{190, 95, 48, 24, 12, 6, 3, 1.5, 0.75}

// TestOzoneLayersAreAFactorOfTwoAboutTheGuidesCentres
//
//	tests: Earth, earthData.shell
//	behaviour: the layers are a factor of two about the guide's central pressures, all the source gives
//	anti-test of: TestAShiftedOzoneLayerIsNotAboutTheGuidesCentre
//	added: 2026-11-18
//
// The source gives each layer's central pressure and no more; the layers
// are taken as a factor of two in pressure, and the central pressures are
// their middles, to two percent.
func TestOzoneLayersAreAFactorOfTwoAboutTheGuidesCentres(t *testing.T) {
	layers := earthRead.Ozone.Layers[1:]
	for index, centre := range guideCentres {
		layer := layers[index]
		if relative((layer.Bottom+layer.Top)/2, centre) > 0.02 { // picked: two percent; the layers' middles are within about one
			t.Errorf("%s: middle %g hPa, the guide's centre %g", layer.Name,
				(layer.Bottom+layer.Top)/2, centre)
		}
		if layer.Bottom/layer.Top != 2 { // defined: a factor of two in pressure
			t.Errorf("%s spans %g in pressure", layer.Name, layer.Bottom/layer.Top)
		}
	}
}

// TestAShiftedOzoneLayerIsNotAboutTheGuidesCentre
//
//	tests: Earth, earthData.shell
//	behaviour: a layer three times as high in pressure is not about the guide's centre
//	anti-test of: TestOzoneLayersAreAFactorOfTwoAboutTheGuidesCentres
//	added: 2026-12-10
func TestAShiftedOzoneLayerIsNotAboutTheGuidesCentre(t *testing.T) {
	layers := earthRead.Ozone.Layers[1:]
	shifted := (layers[3].Bottom*3 + layers[3].Top*3) / 2 // picked: the same layer three times as high in pressure
	if relative(shifted, guideCentres[3]) < 0.02 {        // picked: two percent
		t.Error("a layer three times higher in pressure still holds to the centre")
	}
}
