package planet

import (
	"math"
	"slices"
	"strings"
	"testing"

	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/scatter/rayleigh"
)

// garbageSink is where the garbage anti-test puts what it makes, so the
// compiler cannot keep it off the heap.
var garbageSink []byte

// the sizes and places the anti-tests ask at
const (
	// antiGarbage is how many bytes the garbage anti-test makes a run.
	// Picked: a cache line.
	antiGarbage = 64
	// antiRuns is how many runs the garbage anti-test measures over.
	antiRuns = 10
	// antiSteps is how many steps the scaled phase is summed over.
	antiSteps = 20000
	// antiPolar is a latitude, degrees, short of a pole by a degree.
	antiPolar = 89.0
)

// TestAFaceWithNoAirglowGlowsNothing
//
//	tests: Face.glowedAt
//	behaviour: a face whose band holds no glow sends none, in or past the band
//	anti-test of: TestTheAirglowIsSodiumsTwoLines
//	added: 2026-12-10
func TestAFaceWithNoAirglowGlowsNothing(t *testing.T) {
	face := glowing(nil)
	face.airglow = 0
	for _, latitude := range []float64{0, -9.9, 12} {
		if got := face.glowedAt(latitude, 1, heldIn(580, 600)); got != 0 {
			t.Errorf("at %g degrees: %g", latitude, got)
		}
	}
}

// TestAnAirglowDoesNotBrightenAcrossTheBand
//
//	tests: Face.glowedAt
//	behaviour: looking straight down the glow is as bright at every latitude
//	anti-test of: TestTheAirglowBrightensToTheLimb
//	added: 2026-12-10
func TestAnAirglowDoesNotBrightenAcrossTheBand(t *testing.T) {
	face := glowing(nil)
	middle := face.glowedAt(0, 1, heldIn(580, 600))
	for _, latitude := range []float64{-9, -5, 5, 9} {
		if got := face.glowedAt(latitude, 1, heldIn(580, 600)); got != middle {
			t.Errorf("at %g degrees %g, at the equator %g", latitude, got,
				middle)
		}
	}
}

// TestAFaceWithNoWeatherGlowsEverywhereInItsBand
//
//	tests: Face.front
//	behaviour: with no weather every way in the band is a front of full glow
//	anti-test of: TestTheBandsInsideIsDarkAndItsFrontsGlow
//	added: 2026-12-10
func TestAFaceWithNoWeatherGlowsEverywhereInItsBand(t *testing.T) {
	face := glowing(nil)
	for _, latitude := range []float64{-5, 0, 5} {
		if got := face.front(face.ways.toward(latitude, 40), 0); got != 1 {
			t.Errorf("at %g degrees, %g, want 1", latitude, got)
		}
	}
}

// TestAnAirglowsFrontsInsideTheShareAreTaken
//
//	tests: Body.Airglowing
//	behaviour: fronts a hair above nought, or a hair under one, are taken
//	anti-test of: TestAnAirglowsFrontsAreAShare
//	added: 2026-12-10
func TestAnAirglowsFrontsInsideTheShareAreTaken(t *testing.T) {
	for _, fronts := range []float64{0.001, 0.5, 0.999} {
		body, err := (Body{}).Airglowing(2, 10, fronts)
		if err != nil || body.airfronts != fronts {
			t.Errorf("fronts %g: %g, %v", fronts, body.airfronts, err)
		}
	}
}

// TestAFinePixelReadsTheFrontWhereItStands
//
//	tests: Face.front
//	behaviour: a pixel of no width reads the front at its point
//	anti-test of: TestAWidePixelReadsTheFrontAcrossIt
//	added: 2026-12-10
func TestAFinePixelReadsTheFrontWhereItStands(t *testing.T) {
	up := frameOf(maths.V(0, 1, 0), maths.V(0, 0, 1)).toward(-3, 100)
	face := glowing(newSlopedFlow(t, 2.7))
	face.calm = 1
	if got := face.front(up, 0); !(math.Abs(got-1.7) <= 1e-6) {
		t.Errorf("%g, want 1.7", got)
	}
}

// TestAChartPaintsNothingItIsNotAsked
//
//	tests: NewChart, Chart.tilesPainted
//	behaviour: a chart no ray has asked has painted no tile
//	anti-test of: TestAChartPaintsWhatIsAskedAndAsksTheFaceAtItsEdges
//	added: 2026-12-10
func TestAChartPaintsNothingItIsNotAsked(t *testing.T) {
	face, radius := chartFace(t)
	chart, ok := NewChart(face, radius, picked(t, "chart-paint-cell")*maths.Degree)
	if !ok {
		t.Fatal("no chart")
	}
	if painted, _ := chart.tilesPainted(); painted != 0 {
		t.Errorf("a chart nobody asked has painted %d tiles", painted)
	}
}

// TestTheColumnHoldsLessWhereGravityIsGreater
//
//	tests: Layer.molecules
//	behaviour: twice the gravity holds half the molecules over a square metre
//	anti-test of: TestTheColumnHoldsTheAirsWeight
//	added: 2026-12-10
func TestTheColumnHoldsLessWhereGravityIsGreater(t *testing.T) {
	air := mustGas(t, "air", flat(0), 0.0289644)
	layer := layerOf(t, air, 0, 101325, Haze{})
	if got, want := layer.molecules(2*9.80665), layer.molecules(9.80665)/2; !near(got, want, 1e-12) {
		t.Errorf("%g molecules, want %g", got, want)
	}
}

// TestAGasAloneScattersItsOwnSection
//
//	tests: Layer.optics
//	behaviour: a layer of one gas scatters that gas's section and absorbs none
//	anti-test of: TestGasesScatterByTheirShares
//	added: 2026-12-10
func TestAGasAloneScattersItsOwnSection(t *testing.T) {
	gas := mustGas(t, "heavy", flat(3e-31), 0.1)
	layer := layerOf(t, gas, 1e4, 3e4, Haze{})
	gravity := 20.0
	count := 2e4 / gravity / (0.1 / avogadro)
	made := layer.optics(275, gravity)
	if !near(made.scatter, count*3e-31, 1e-12) || made.absorb != 0 {
		t.Errorf("scatter %g, want %g; absorb %g", made.scatter,
			count*3e-31, made.absorb)
	}
}

// TestALayerWithNoHazeCarriesNone
//
//	tests: Layer.optics
//	behaviour: a layer made with no haze has none of its depth, albedo or lean
//	anti-test of: TestALayerCarriesItsHaze
//	added: 2026-12-10
func TestALayerWithNoHazeCarriesNone(t *testing.T) {
	gas := mustGas(t, "gas", flat(0), 0.02)
	made := layerOf(t, gas, 0, 1e5, Haze{}).optics(500, 10)
	if made.haze != 0 || made.hazeAlbedo != 0 || made.hazeLean != 0 {
		t.Errorf("%+v", made)
	}
}

// TestPossibleAirIsTaken
//
//	tests: NewGas, NewHaze, NewLayer
//	behaviour: a gas, a haze and a layer of two gases that can be are made
//	anti-test of: TestImpossibleAirIsRefused
//	added: 2026-12-10
func TestPossibleAirIsTaken(t *testing.T) {
	gas := mustGas(t, "gas", flat(0), 0.02)
	if _, err := NewHaze(1, 0.5, 0.5); err != nil {
		t.Errorf("a possible haze refused: %v", err)
	}
	if _, err := NewLayer(0, 1e5, []Gas{gas, gas}, []float64{0.5, 0.5},
		Haze{}); err != nil {
		t.Errorf("a layer of two gases refused: %v", err)
	}
}

// TestAFaceThatCooksSlowerHasCookedLessAtTheSameAge
//
//	tests: Face.cookedBy
//	behaviour: the slower a face cooks, the less cooked air of one age is
//	anti-test of: TestCookingOnlyDeepens
//	added: 2026-12-10
func TestAFaceThatCooksSlowerHasCookedLessAtTheSameAge(t *testing.T) {
	along := func(face *Face) float64 {
		rung, toward := face.cookedBy(1e6)
		return float64(rung) + toward
	}
	if slow, quick := along(cookingFor(2e6)), along(cookingFor(1e6)); !(slow < quick) {
		t.Errorf("slow cooking %g along, quick %g", slow, quick)
	}
}

// TestTwoCookingsAreOneMinusEToTheMinusTwo
//
//	tests: Face.cookedBy
//	behaviour: air of two cookings' age is 1 - 1/e squared of the way up
//	anti-test of: TestOneCookingIsOneMinusOneOverE
//	added: 2026-12-10
func TestTwoCookingsAreOneMinusEToTheMinusTwo(t *testing.T) {
	rung, toward := cookingFor(1e6).cookedBy(2e6)
	along := (float64(rung) + toward) / float64(rungs-1)
	if want := 1 - math.Exp(-2); !(math.Abs(along-want) <= 1e-12) {
		t.Errorf("%g of the way, want %g", along, want)
	}
}

// TestAnotherCookedHazeMakesAnotherLadder
//
//	tests: Body.ladder
//	behaviour: a body that cooks a thicker haze has a thicker top rung
//	anti-test of: TestTheLadderRunsFromNoneToAll
//	added: 2026-12-10
func TestAnotherCookedHazeMakesAnotherLadder(t *testing.T) {
	gas := mustGas(t, "gas", flat(0), 0.02)
	column := []Layer{layerOf(t, gas, 0, 1e4, Haze{})}
	thin, err := NewHaze(1.5, 0.95, 0.6)
	if err != nil {
		t.Fatal(err)
	}
	thick, err := NewHaze(3, 0.95, 0.6)
	if err != nil {
		t.Fatal(err)
	}
	top := rungs - 1
	if got := (Body{cooked: thin}).ladder(column)[top][0].haze.depth; got != 1.5 {
		t.Errorf("thin top rung %g, want 1.5", got)
	}
	if got := (Body{cooked: thick}).ladder(column)[top][0].haze.depth; got != 3 {
		t.Errorf("thick top rung %g, want 3", got)
	}
}

// TestCookingIsTakenOverAnyTimeWithAHaze
//
//	tests: Body.Cooked
//	behaviour: a hazed column is cooked over a tiny time or an enormous one
//	anti-test of: TestCookingNeedsAHaze
//	added: 2026-12-10
func TestCookingIsTakenOverAnyTimeWithAHaze(t *testing.T) {
	gas := mustGas(t, "gas", flat(0), 0.02)
	hazed, err := NewHaze(1, 0.9, 0)
	if err != nil {
		t.Fatal(err)
	}
	held := []Layer{layerOf(t, gas, 0, 1e5, hazed)}
	for _, seconds := range []float64{1e-9, 1e12} {
		if _, err := (Body{}).Cooked(held, seconds); err != nil {
			t.Errorf("cooked over %g s refused: %v", seconds, err)
		}
	}
}

// TestTheGarbageMeasureSeesGarbage
//
//	tests: package
//	behaviour: the allocation count the garbage test reads is above nought for garbage
//	anti-test of: TestAFacesPointMakesNoGarbage
//	added: 2026-12-10
func TestTheGarbageMeasureSeesGarbage(t *testing.T) {
	made := testing.AllocsPerRun(antiRuns, func() {
		garbageSink = make([]byte, antiGarbage)
	})
	if !(made > 0) {
		t.Fatalf("a run that makes garbage was measured at %g", made)
	}
}

// TestAZoneOfNoAirIsNotDimmed
//
//	tests: Face.At
//	behaviour: a zone with an empty column is as bright as the bare one
//	anti-test of: TestAZonesAirDimsIt
//	added: 2026-12-10
func TestAZoneOfNoAirIsNotDimmed(t *testing.T) {
	body := bareBody(t, 1, []Layer{})
	star := maths.V(0, 0, 1)
	face := NewFace(body, maths.V(0, 1, 0), star, star.Scale(1e12), even(), 1)
	tilt := 10 * maths.Degree
	north := maths.V(0, math.Sin(tilt), math.Cos(tilt)).Scale(6e7)
	south := maths.V(0, -math.Sin(tilt), math.Cos(tilt)).Scale(6e7)
	if got := face.At(north).G / face.At(south).G; !near(got, 1, 1e-9) {
		t.Errorf("north over south %g, want 1", got)
	}
}

// TestZonesThatCoverThePlanetAreTaken
//
//	tests: NewZone, NewBody
//	behaviour: two zones that meet at the equator and reach both poles are taken
//	anti-test of: TestZonesMustCoverThePlanet
//	added: 2026-12-10
func TestZonesThatCoverThePlanetAreTaken(t *testing.T) {
	south, err := NewZone(-90, 0, nil)
	if err != nil {
		t.Fatal(err)
	}
	north, err := NewZone(0, 90, nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := NewBody(6e7, 25, 1, []Zone{south, north}); err != nil {
		t.Errorf("zones that cover the planet refused: %v", err)
	}
}

// TestOneLayerAndNoLayerAreColumns
//
//	tests: NewZone
//	behaviour: a column of one layer, or of none, is taken
//	anti-test of: TestAColumnRunsDown
//	added: 2026-12-10
func TestOneLayerAndNoLayerAreColumns(t *testing.T) {
	gas := mustGas(t, "gas", flat(0), 0.02)
	one := layerOf(t, gas, 0, 100, Haze{})
	for _, column := range [][]Layer{{one}, nil} {
		if _, err := NewZone(-90, 90, column); err != nil {
			t.Errorf("a column of %d layers refused: %v", len(column), err)
		}
	}
}

// TestABodyOfNoZonesIsRefused
//
//	tests: NewBody
//	behaviour: a body with no zone covers no planet and is refused
//	anti-test of: TestABodysEdges
//	added: 2026-12-10
func TestABodyOfNoZonesIsRefused(t *testing.T) {
	if _, err := NewBody(1, 1, 1, nil); err == nil {
		t.Error("a body of no zones was taken")
	}
}

// TestALatitudeBelowAZonesEdgeIsInTheZoneBelow
//
//	tests: Face.zoneOf
//	behaviour: a hair south of an edge, and the south pole, are in the south zone
//	anti-test of: TestLatitudesFindTheirZones
//	added: 2026-12-10
func TestALatitudeBelowAZonesEdgeIsInTheZoneBelow(t *testing.T) {
	south, _ := NewZone(-90, 30, nil)
	north, _ := NewZone(30, 90, nil)
	body, err := NewBody(1, 1, 1, []Zone{south, north})
	if err != nil {
		t.Fatal(err)
	}
	face := NewFace(body, maths.V(0, 1, 0), maths.V(0, 1, 0),
		maths.V(0, 1e6, 0), even(), 1)
	if face.zoneOf(29.999) != 0 || face.zoneOf(-90) != 0 {
		t.Errorf("zones %d %d", face.zoneOf(29.999), face.zoneOf(-90))
	}
}

// TestLightFromAboveTheHorizonIsSent
//
//	tests: Face.At
//	behaviour: with the star and the eye both overhead the air sends light
//	anti-test of: TestNoLightFromBelowTheHorizon
//	added: 2026-12-10
func TestLightFromAboveTheHorizonIsSent(t *testing.T) {
	gas := mustGas(t, "gas", flat(1e-31), 0.02)
	whole, _ := NewZone(-90, 90, []Layer{layerOf(t, gas, 0, 1e5, Haze{})})
	body, _ := NewBody(1, 1, 0.5, []Zone{whole})
	up := maths.V(0, 0, 1)
	face := NewFace(body, maths.V(0, 1, 0), up, up.Scale(10), even(), 1)
	if got := face.At(up); !(got.G > 0) {
		t.Errorf("overhead star and eye: %+v", got)
	}
}

// TestHazeIsFainterWithTheStarAtTheEye
//
//	tests: Face.At
//	behaviour: a forward-leaning haze is fainter lit from the eye's own side
//	anti-test of: TestHazeIsBrightAgainstTheStar
//	added: 2026-12-10
func TestHazeIsFainterWithTheStarAtTheEye(t *testing.T) {
	gas := mustGas(t, "gas", flat(0), 0.02)
	haze, _ := NewHaze(0.05, 1, 0.8)
	whole, _ := NewZone(-90, 90, []Layer{layerOf(t, gas, 0, 1, haze)})
	body, _ := NewBody(1, 1, 0, []Zone{whole})
	tilt := 60 * maths.Degree
	behind := maths.V(math.Sin(tilt), 0, math.Cos(tilt))
	beside := maths.V(-math.Sin(tilt), 0, math.Cos(tilt))
	eye := beside.Scale(1e9)
	up := maths.V(0, 0, 1)
	lit := func(star maths.Vec) float64 {
		return NewFace(body, maths.V(0, 1, 0), star, eye, even(), 1).At(up).G
	}
	if against, with := lit(behind), lit(beside); !(against > with) {
		t.Errorf("against the star %g, with it %g", against, with)
	}
}

// TestLatitudesInsideThePolesAreNotHeld
//
//	tests: latitudeOf
//	behaviour: a point a degree short of the pole reads as 89 degrees
//	anti-test of: TestLatitudesAreHeldAtThePoles
//	added: 2026-12-10
func TestLatitudesInsideThePolesAreNotHeld(t *testing.T) {
	at := antiPolar * maths.Degree
	point := maths.V(math.Sin(at), math.Cos(at), 0)
	if got := latitudeOf(point, maths.V(1, 0, 0)); !near(got, antiPolar, 1e-12) {
		t.Errorf("%g degrees read as %g", antiPolar, got)
	}
}

// TestAnEyeAboveTheHorizonSeesIt
//
//	tests: Face.At
//	behaviour: an eye a little above a point's horizon sees light from it
//	anti-test of: TestAnEyeOnTheHorizonSeesNothing
//	added: 2026-12-10
func TestAnEyeAboveTheHorizonSeesIt(t *testing.T) {
	gas := mustGas(t, "gas", flat(1e-31), 0.02)
	whole, _ := NewZone(-90, 90, []Layer{layerOf(t, gas, 0, 1e5, Haze{})})
	body, _ := NewBody(1, 1, 0.5, []Zone{whole})
	up := maths.V(0, 0, 1)
	face := NewFace(body, maths.V(0, 1, 0), up, maths.V(10, 0, 2), even(), 1)
	if got := face.At(up); !(got.G > 0) {
		t.Errorf("%+v", got)
	}
}

// TestMethaneDoesNotScatterAsXenonDoes
//
//	tests: Methane, Xenon
//	behaviour: methane's section at 532 nm is far from xenon's
//	anti-test of: TestMethaneScattersAsMeasured
//	added: 2026-12-10
func TestMethaneDoesNotScatterAsXenonDoes(t *testing.T) {
	methane, xenon := Methane(nil).section(532), Xenon().section(532)
	if near(methane, xenon, 0.5) {
		t.Errorf("methane %g, xenon %g", methane, xenon)
	}
}

// TestNeonsIndexIsNotKryptons
//
//	tests: Neon, Krypton
//	behaviour: neon's index at 500 nm is not krypton's
//	anti-test of: TestTheNobleIndicesAreTheFormula
//	added: 2026-12-10
func TestNeonsIndexIsNotKryptons(t *testing.T) {
	if near(neonIndex(500), kryptonIndex(500), 1e-3) {
		t.Errorf("neon %g, krypton %g", neonIndex(500), kryptonIndex(500))
	}
}

// TestNeonScattersLessThanATenthOfXenon
//
//	tests: Neon, Xenon
//	behaviour: at 550 nm neon scatters under a tenth of what xenon does
//	anti-test of: TestHeavierGasesScatterMore
//	added: 2026-12-10
func TestNeonScattersLessThanATenthOfXenon(t *testing.T) {
	neon, xenon := Neon().section(550), Xenon().section(550)
	if !(neon < xenon/10) {
		t.Errorf("neon %g, xenon %g", neon, xenon)
	}
}

// TestATableOfOneRowAbsorbsThatRow
//
//	tests: MethaneAbsorbing
//	behaviour: a table of one row absorbs that row's coefficient in its band
//	anti-test of: TestMethaneAbsorbsByItsTable
//	added: 2026-12-10
func TestATableOfOneRowAbsorbsThatRow(t *testing.T) {
	absorbing, err := MethaneAbsorbing(strings.NewReader(tableRow(600, 599.8, 0.4)))
	if err != nil {
		t.Fatal(err)
	}
	if got := absorbing(600); !near(got, 0.4/kilometreAmagat, 1e-12) {
		t.Errorf("600 nm: %g", got)
	}
}

// TestAWavelengthBetweenTheBandsAbsorbsNothing
//
//	tests: MethaneAbsorbing
//	behaviour: a wavelength between two rows' bands has no absorption
//	anti-test of: TestTheMethaneTableHasItsBands
//	added: 2026-12-10
func TestAWavelengthBetweenTheBandsAbsorbsNothing(t *testing.T) {
	table := tableRow(600, 599.8, 0.4) + tableRow(900, 899.8, 18)
	absorbing, err := MethaneAbsorbing(strings.NewReader(table))
	if err != nil {
		t.Fatal(err)
	}
	if got := absorbing(750); got != 0 {
		t.Errorf("750 nm: %g", got)
	}
}

// TestAGreaterIndexScattersMore
//
//	tests: scatters
//	behaviour: at the same number and wavelength a greater index scatters more
//	anti-test of: TestTheCrossSectionIsEquationOne
//	added: 2026-12-10
func TestAGreaterIndexScattersMore(t *testing.T) {
	low := scatters(func(float64) float64 { return 3e-4 }, 2.5e25, 1.05)(500)
	high := scatters(func(float64) float64 { return 6e-4 }, 2.5e25, 1.05)(500)
	if !(high > low) || near(high, low, 0.5) {
		t.Errorf("index 6e-4 scatters %g, 3e-4 scatters %g", high, low)
	}
}

// TestTheStandardNumberIsNotAvogadros
//
//	tests: package
//	behaviour: the standard number of molecules a cubic metre is not a mole
//	anti-test of: TestTheStandardNumberIsLoschmidts
//	added: 2026-12-10
func TestTheStandardNumberIsNotAvogadros(t *testing.T) {
	if near(standard, avogadro, 0.5) {
		t.Errorf("standard %g, avogadro %g", standard, avogadro)
	}
}

// TestKryptonIsNotXenon
//
//	tests: Krypton, Xenon
//	behaviour: krypton's index at 500 nm is not xenon's
//	anti-test of: TestKryptonAndXenonAreTheirFormulas
//	added: 2026-12-10
func TestKryptonIsNotXenon(t *testing.T) {
	if near(kryptonIndex(500), xenonIndex(500), 1e-3) {
		t.Errorf("krypton %g, xenon %g", kryptonIndex(500), xenonIndex(500))
	}
}

// TestNoTwoGasesShareAMolarMass
//
//	tests: Neon, Krypton, Xenon, Methane
//	behaviour: the four gases are four different masses
//	anti-test of: TestTheMolarMasses
//	added: 2026-12-10
func TestNoTwoGasesShareAMolarMass(t *testing.T) {
	seen := map[float64]string{}
	for _, gas := range []Gas{Neon(), Krypton(), Xenon(), Methane(nil)} {
		if other, twice := seen[gas.molar]; twice {
			t.Errorf("%s and %s are both %g", gas.name, other, gas.molar)
		}
		seen[gas.molar] = gas.name
	}
}

// TestARowFarFromTheBandIsNotInIt
//
//	tests: MethaneAbsorbing
//	behaviour: a row a hundred nanometres from a band is not in that band
//	anti-test of: TestABandsEdgesAndItsColumn
//	added: 2026-12-10
func TestARowFarFromTheBandIsNotInIt(t *testing.T) {
	absorbing, err := MethaneAbsorbing(strings.NewReader(tableRow(700, 699.8, 5)))
	if err != nil {
		t.Fatal(err)
	}
	if got := absorbing(600); got != 0 {
		t.Errorf("600 nm: %g", got)
	}
}

// TestADarkDeckSendsBackNothing
//
//	tests: reflected
//	behaviour: with no air a deck of no albedo sends back no light
//	anti-test of: TestABareDeckIsACosineReflector
//	added: 2026-12-10
func TestADarkDeckSendsBackNothing(t *testing.T) {
	if got := reflected(nil, 0, 0.5, 0.5, 0.3); got != 0 {
		t.Errorf("%g", got)
	}
}

// TestALayerThatOnlyAbsorbsOverBlackSendsBackNothing
//
//	tests: reflected
//	behaviour: an absorbing layer over a black deck has nothing to send back
//	anti-test of: TestAThinGasLayerScattersItsDepth
//	added: 2026-12-10
func TestALayerThatOnlyAbsorbsOverBlackSendsBackNothing(t *testing.T) {
	if got := reflected([]optics{{absorb: 1}}, 0, 1, 1, -1); got != 0 {
		t.Errorf("%g", got)
	}
}

// TestLightIsNotTheSameWithTheCosineLeftIn
//
//	tests: reflected
//	behaviour: with the star's cosine left in, swapping star and eye does change it
//	anti-test of: TestLightIsReciprocal
//	added: 2026-12-10
func TestLightIsNotTheSameWithTheCosineLeftIn(t *testing.T) {
	stack := []optics{{scatter: 0.2, absorb: 0.05},
		{scatter: 0.1, haze: 0.8, hazeAlbedo: 0.9, hazeLean: 0.6}}
	one := reflected(stack, 0.7, 0.3, 0.8, -0.4)
	other := reflected(stack, 0.7, 0.8, 0.3, -0.4)
	if near(one, other, 1e-3) {
		t.Errorf("%g one way, %g the other", one, other)
	}
}

// TestAPhaseScaledUpIsNotWhole
//
//	tests: rayleigh.Mean
//	behaviour: a phase twice rayleigh's sums to eight pi, not four
//	anti-test of: TestThePhasesAreWhole
//	added: 2026-12-10
func TestAPhaseScaledUpIsNotWhole(t *testing.T) {
	sum := 0.0
	for i := 0; i < antiSteps; i++ {
		turn := -1 + (float64(i)+0.5)*2/antiSteps
		sum += 2 * rayleigh.Mean(turn) * 2 / antiSteps
	}
	got := 2 * math.Pi * sum
	if near(got, 4*math.Pi, 1e-2) || !near(got, 8*math.Pi, 1e-3) {
		t.Errorf("a double phase sums to %g", got)
	}
}

// TestBrightAirOverBlackSendsBackSomething
//
//	tests: reflected
//	behaviour: deep scattering air over a black deck sends light, a bare one none
//	anti-test of: TestNoMoreLightLeavesThanArrives
//	added: 2026-12-10
func TestBrightAirOverBlackSendsBackSomething(t *testing.T) {
	stack := []optics{{scatter: 5}, {haze: 5, hazeAlbedo: 1, hazeLean: 0.3}}
	if got := reflected(stack, 0, 0.5, 0.5, 0); !(got > 0) {
		t.Errorf("deep air sent back %g", got)
	}
	if got := reflected(nil, 0, 0.5, 0.5, 0); got != 0 {
		t.Errorf("a bare black deck sent back %g", got)
	}
}

// TestAHazeOfNoAlbedoScattersNothingOfItsOwn
//
//	tests: reflected
//	behaviour: a haze that scatters none of its light adds nothing to the gas
//	anti-test of: TestGasAndHazeScatterEachByItsOwn
//	added: 2026-12-10
func TestAHazeOfNoAlbedoScattersNothingOfItsOwn(t *testing.T) {
	gas := 1e-6
	layer := optics{scatter: gas, haze: 3e-6, hazeAlbedo: 0, hazeLean: 0.6}
	got := reflected([]optics{layer}, 0, 1, 1, 0.5)
	want := gas * rayleigh.Mean(0.5) / (4 * math.Pi)
	if !near(got, want, 1e-5) {
		t.Errorf("%g, want the gas's alone %g", got, want)
	}
}

// TestAHazeOfNoLeanThrowsLightEvenly
//
//	tests: henyey
//	behaviour: a haze that leans neither way throws as much on as back
//	anti-test of: TestHazeLeansForward
//	added: 2026-12-10
func TestAHazeOfNoLeanThrowsLightEvenly(t *testing.T) {
	if on, back := henyey(0, 1), henyey(0, -1); !near(on, back, 1e-12) {
		t.Errorf("on %g, back %g", on, back)
	}
}

// TestGasOverALayerIsNotDimmedByIt
//
//	tests: reflected
//	behaviour: gas above an absorbing layer is lit as if the layer were not there
//	anti-test of: TestGasUnderALayerIsDimmedBothWays
//	added: 2026-12-10
func TestGasOverALayerIsNotDimmedByIt(t *testing.T) {
	star, eye, turn := 0.5, 0.8, -0.3
	thin := optics{scatter: 1e-6}
	alone := reflected([]optics{thin}, 0, star, eye, turn)
	over := reflected([]optics{thin, {absorb: 0.4}}, 0, star, eye, turn)
	if !near(over, alone, 1e-9) {
		t.Errorf("%g over, %g alone", over, alone)
	}
}

// TestTheTurnIsTheSameSwappingStarAndEye
//
//	tests: scatterTurn
//	behaviour: the turn between star and eye is the same either way round
//	anti-test of: TestTheTurnIsBetweenStarAndEye
//	added: 2026-12-10
func TestTheTurnIsTheSameSwappingStarAndEye(t *testing.T) {
	one, other := scatterTurn(0.6, 0.8, 1.1), scatterTurn(0.8, 0.6, 1.1)
	if !near(one, other, 1e-12) {
		t.Errorf("%g one way, %g the other", one, other)
	}
}

// TestARingOfNoDepthKeepsAll
//
//	tests: Ring.kept
//	behaviour: a ring of no depth keeps all the light at every slant
//	anti-test of: TestARingKeepsByItsSlant
//	added: 2026-12-10
func TestARingOfNoDepthKeepsAll(t *testing.T) {
	ring := mustRing(t, 2, 3, 0, 0.8, 0)
	for _, slant := range []float64{1, 0.5, -0.5} {
		if got := ring.kept(slant); got != 1 {
			t.Errorf("slant %g: %g", slant, got)
		}
	}
}

// TestRingsOutsideTheBodyAreTaken
//
//	tests: Body.Ringed
//	behaviour: a ring that starts clear of the body is taken
//	anti-test of: TestRingsStandClear
//	added: 2026-12-10
func TestRingsOutsideTheBodyAreTaken(t *testing.T) {
	body := bareBody(t, 1, nil)
	if _, err := body.Ringed([]Ring{mustRing(t, 6.5e7, 7e7, 1, 0.5, 0)}); err != nil {
		t.Errorf("a ring clear of the body refused: %v", err)
	}
}

// TestAFaceOutOfTheRingsShadowIsNotDimmed
//
//	tests: Face.At
//	behaviour: a point whose way to the star misses the ring is as bright as bare
//	anti-test of: TestTheFaceIsDimmedInTheRingsShadow
//	added: 2026-12-10
func TestAFaceOutOfTheRingsShadowIsNotDimmed(t *testing.T) {
	body := bareBody(t, 1, nil)
	ring := mustRing(t, 7e7, 9e7, 0.5, 0.5, 0)
	ringed, err := body.Ringed([]Ring{ring})
	if err != nil {
		t.Fatal(err)
	}
	pole, star := maths.V(0, 1, 0), maths.V(1, 1, 0).Unit()
	eye := maths.V(1e9, 0, 0)
	p := maths.V(math.Cos(0.3), math.Sin(0.3), 0).Scale(6e7)
	bare := NewFace(body, pole, star, eye, even(), 1).At(p)
	lit := NewFace(ringed, pole, star, eye, even(), 1).At(p)
	if !(bare.G > 0) || !near(lit.G, bare.G, 1e-9) {
		t.Errorf("lit %g, bare %g", lit.G, bare.G)
	}
}

// TestAGasWithACrossSectionIsMade
//
//	tests: NewGas
//	behaviour: a gas with a cross-section is made and keeps it
//	anti-test of: TestAGasWithNoCrossSectionIsRefused
//	added: 2026-12-10
func TestAGasWithACrossSectionIsMade(t *testing.T) {
	gas, err := NewGas("thin", flat(1e-31), picked(t, "degenerate-molar"))
	if err != nil || gas.section(500) != 1e-31 {
		t.Errorf("a gas with a cross-section: %v", err)
	}
}

// TestPhosphorsOfLessThanTheWholeAreTaken
//
//	tests: Ring.Glowing
//	behaviour: phosphors that hold a quarter each give their shares of the yield
//	anti-test of: TestPhosphorsOfMoreThanTheWholeAreRefused
//	added: 2026-12-10
func TestPhosphorsOfLessThanTheWholeAreTaken(t *testing.T) {
	share := picked(t, "glow-share-half") / 2
	glowed, err := degenerateRing(t).Glowing(map[string]float64{"zns-ag": share,
		"csi-tl": share})
	if err != nil {
		t.Fatal(err)
	}
	want := share*phosphors["zns-ag"].yield + share*phosphors["csi-tl"].yield
	if glowed.glow.yield != want {
		t.Errorf("yield %g, want %g", glowed.glow.yield, want)
	}
}

// TestMoonletsOfFairNumbersAreMade
//
//	tests: Ring.Cleared
//	behaviour: one moonlet of fair numbers is made, and only one
//	anti-test of: TestMoonletsBeyondTheMostOrEndlessAreRefused
//	added: 2026-12-10
func TestMoonletsOfFairNumbersAreMade(t *testing.T) {
	made, err := degenerateRing(t).Cleared(pickedSeed(t, "degenerate-seed"), 1,
		picked(t, "degenerate-moonlet-smallest"),
		picked(t, "degenerate-moonlet-largest"),
		picked(t, "degenerate-moonlet-slope"),
		picked(t, "degenerate-moonlet-opens"),
		picked(t, "degenerate-planet-mass"))
	if err != nil || len(made.moonlets) != 1 {
		t.Errorf("one moonlet: %d, %v", len(made.moonlets), err)
	}
}

// TestGrainsOfAnotherSeedAreTaken
//
//	tests: Ring.Grained
//	behaviour: grains of fair numbers are taken whatever the seed
//	anti-test of: TestGrainsOfEndlessSizeAreRefused
//	added: 2026-12-10
func TestGrainsOfAnotherSeedAreTaken(t *testing.T) {
	ring := degenerateRing(t)
	for _, seed := range []uint64{0, 1, 99} {
		if _, err := ring.Grained("smooth", seed,
			picked(t, "degenerate-grain-smallest"),
			picked(t, "degenerate-grain-largest"),
			picked(t, "degenerate-grain-slope"),
			picked(t, "degenerate-grain-shear"),
			picked(t, "degenerate-grain-clumping")); err != nil {
			t.Errorf("seed %d refused: %v", seed, err)
		}
	}
}

// TestAirOfAFiniteAgeIsNotFull
//
//	tests: Face.cookedBy
//	behaviour: air of one cooking's age is short of the top of the ladder
//	anti-test of: TestAirOfNoAgeIsFreshAndOfEndlessAgeIsFull
//	added: 2026-12-10
func TestAirOfAFiniteAgeIsNotFull(t *testing.T) {
	cooking := picked(t, "degenerate-cooking")
	rung, toward := (&Face{cooking: cooking}).cookedBy(cooking)
	if rung == rungs-2 && toward == 1 {
		t.Errorf("air of one cooking is full: rung %d toward %g", rung, toward)
	}
}

// TestAChartOfADoubleCellIsMade
//
//	tests: NewChart
//	behaviour: a chart of twice the fair cell is made
//	anti-test of: TestAChartOfNoGridIsNotMade
//	added: 2026-12-10
func TestAChartOfADoubleCellIsMade(t *testing.T) {
	face := &Face{flow: newStillFlow(t)}
	cell := 2 * picked(t, "degenerate-chart-cell")
	chart, ok := NewChart(face, picked(t, "degenerate-chart-radius"), cell)
	if !ok || chart == nil {
		t.Errorf("no chart of a cell of %g", cell)
	}
}

// TestAChartAskedTwiceAtOnePointPaintsOneTile
//
//	tests: Chart.Within
//	behaviour: the same point asked twice paints a single tile, once
//	anti-test of: TestAChartAskedAtTheMiddleAsksTheFace
//	added: 2026-12-10
func TestAChartAskedTwiceAtOnePointPaintsOneTile(t *testing.T) {
	face, radius := chartFace(t)
	chart, ok := NewChart(face, radius, picked(t, "degenerate-chart-cell"))
	if !ok {
		t.Fatal("no chart")
	}
	point := face.ways.toward(picked(t, "chart-paint-down"),
		picked(t, "chart-paint-along")).Scale(radius)
	chart.Within(point, nothing)
	chart.Within(point, nothing)
	if painted, _ := chart.tilesPainted(); painted != single {
		t.Errorf("one point asked twice painted %d tiles", painted)
	}
}

// TestAGridOfAnotherSizeHoldsWhatItSays
//
//	tests: gridHolds
//	behaviour: a grid of three by five cells with fifteen numbers is laid
//	anti-test of: TestAGridThatHoldsLessThanItSaysIsNotLaid
//	added: 2026-12-10
func TestAGridOfAnotherSizeHoldsWhatItSays(t *testing.T) {
	if !gridHolds(newGridStub(t, 3, 5, 15)) {
		t.Error("a grid of the size it says was refused")
	}
}

// TestStormsOfFewerEddiesAreMade
//
//	tests: NewStorms
//	behaviour: storms of half the fair number of eddies are made
//	anti-test of: TestStormsOfEndlessSizeAreRefused
//	added: 2026-12-10
func TestStormsOfFewerEddiesAreMade(t *testing.T) {
	if _, err := stormsOf(t, picked(t, "degenerate-storm-eddies")/2); err != nil {
		t.Errorf("storms of fewer eddies refused: %v", err)
	}
}

// TestASpotOfAnotherFairPlaceIsMade
//
//	tests: NewSpot
//	behaviour: a spot turning the other way, at half the longitude, is made
//	anti-test of: TestASpotAtAnEndlessPlaceOrTurnIsRefused
//	added: 2026-12-10
func TestASpotOfAnotherFairPlaceIsMade(t *testing.T) {
	_, err := NewSpot(picked(t, "degenerate-spot-latitude"),
		picked(t, "degenerate-spot-longitude")/2,
		picked(t, "degenerate-spot-radius"), -picked(t, "degenerate-spot-turn"))
	if err != nil {
		t.Errorf("a spot of fair numbers refused: %v", err)
	}
}

// TestASwarmOfAnotherFairSlopeHoldsItsSpots
//
//	tests: Storms.Swarmed
//	behaviour: a swarm of a steeper fair slope holds the spots it was asked for
//	anti-test of: TestASwarmOfEndlessSlopeIsRefused
//	added: 2026-12-10
func TestASwarmOfAnotherFairSlopeHoldsItsSpots(t *testing.T) {
	storms, err := stormsOf(t, picked(t, "degenerate-storm-eddies"))
	if err != nil {
		t.Fatal(err)
	}
	count := pickedInt(t, "degenerate-swarm-count")
	made, err := storms.Swarmed(pickedSeed(t, "degenerate-seed"), count,
		picked(t, "degenerate-swarm-smallest"),
		picked(t, "degenerate-swarm-largest"),
		picked(t, "degenerate-swarm-slope")+1)
	if err != nil || len(made.spots) != count {
		t.Errorf("a swarm of %d spots holds %d, %v", count, len(made.spots), err)
	}
}

// TestAnUnknownGrainPatternIsRefused
//
//	tests: Ring.Grained
//	behaviour: a pattern the registry does not hold is refused
//	anti-test of: TestGrainPatternsFilterFineStructureAndKeepTheirSeam
//	added: 2026-12-10
func TestAnUnknownGrainPatternIsRefused(t *testing.T) {
	ring := mustRing(t, 100, 200, .3, .8, 0)
	if _, err := ring.Grained("no such pattern", 17, 1, 4, 2, 3, .6); err == nil {
		t.Error("an unknown pattern was taken")
	}
}

// TestARingWithNoMoonletsClearsNothing
//
//	tests: Ring.cleared
//	behaviour: a ring that was given no moonlets is clear nowhere
//	anti-test of: TestMoonletGapsAndPropellersStayAtTheirOrbits
//	added: 2026-12-10
func TestARingWithNoMoonletsClearsNothing(t *testing.T) {
	ring := mustRing(t, 100, 200, .3, .8, 0)
	for _, reach := range []float64{100, 150, 199} {
		if got := ring.cleared(reach, 0); got != 1 {
			t.Errorf("at %g: %g", reach, got)
		}
	}
}

// TestARingOfNoPhosphorsGlowsNothing
//
//	tests: Ring.Glowing, NewRingGlow
//	behaviour: ice with no phosphor sends no glow, however hard the x-rays
//	anti-test of: TestRingPhosphorsRespondToPowerExposureAndThickness
//	added: 2026-12-10
func TestARingOfNoPhosphorsGlowsNothing(t *testing.T) {
	plain, err := mustRing(t, 100, 200, .3, .8, 0).Glowing(nil)
	if err != nil {
		t.Fatal(err)
	}
	xrays, err := NewXrays(1e12, 30)
	if err != nil {
		t.Fatal(err)
	}
	_, dark, err := NewRingGlow(plain, 2, 50, xrays, 1)
	if err != nil {
		t.Fatal(err)
	}
	if got := dark.At(maths.V(150, 0, 0)); got != (maths.Light{}) {
		t.Errorf("ice glows without phosphors: %+v", got)
	}
}

// TestACoolerClearingIsNotBrighter
//
//	tests: radiance, Face.glowed
//	behaviour: a cooler clearing glows less than a hotter one
//	anti-test of: TestThermalClearingsAreDarkAtZeroAndBrighterWhenHotter
//	added: 2026-12-10
func TestACoolerClearingIsNotBrighter(t *testing.T) {
	warm, err := bareBody(t, 1, nil).Heated(200, 800)
	if err != nil {
		t.Fatal(err)
	}
	face := NewFace(warm, maths.V(0, 1, 0), maths.V(0, 0, 1),
		maths.V(0, 0, 1e9), even(), 1)
	if cool, hot := face.glowed(0.5, 4000, 6000), face.glowed(1, 4000, 6000); !(cool < hot) {
		t.Errorf("cooler %g, hotter %g", cool, hot)
	}
	if !(radiance(5000, 200) < radiance(5000, 800)) {
		t.Error("a cooler body radiates as much as a hotter one")
	}
}

// TestStormsWithNoSpotsOrJetsAreCalm
//
//	tests: NewStorms
//	behaviour: storms made with no jets and no swarm have no spots and are calm
//	anti-test of: TestStormRecipesKeepBoundsAndSeeds
//	added: 2026-12-10
func TestStormsWithNoSpotsOrJetsAreCalm(t *testing.T) {
	storms, err := NewStorms(5, .5, 20, 2, 2, 2, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(storms.spots) != 0 || storms.jet(10) != 0 || storms.rough(10) != 1 {
		t.Errorf("spots %d, jet %g, rough %g", len(storms.spots),
			storms.jet(10), storms.rough(10))
	}
}

// TestAFaceWithNoFlowStillReflects
//
//	tests: Face.At
//	behaviour: a face of a body with no weather has no flow and is still lit
//	anti-test of: TestFlowUsesRadiansAndFadesAtPolarWalls
//	added: 2026-12-10
func TestAFaceWithNoFlowStillReflects(t *testing.T) {
	face := NewFace(bareBody(t, 1, nil), maths.V(0, 1, 0), maths.V(0, 0, 1),
		maths.V(0, 0, 1e9), even(), 1)
	if face.flow != nil {
		t.Error("a body with no weather has a flow")
	}
	if got := face.At(maths.V(0, 0, 6e7)); !(got.G > 0) {
		t.Errorf("%+v", got)
	}
}

// TestATintOfTheOriginalIsNoTint
//
//	tests: Haze.Tinted
//	behaviour: tinting a haze by its own albedo leaves it one albedo throughout
//	anti-test of: TestHazeAndRingTintsHoldTheirEndpoints
//	added: 2026-12-10
func TestATintOfTheOriginalIsNoTint(t *testing.T) {
	haze, err := NewHaze(.2, .8, 0)
	if err != nil {
		t.Fatal(err)
	}
	haze, err = haze.Tinted(.8)
	if err != nil {
		t.Fatal(err)
	}
	for _, nm := range []float64{300, 550, 800} {
		if got := haze.albedo.at(nm); !(math.Abs(got-.8) <= 1e-12) {
			t.Errorf("at %g nm: %g", nm, got)
		}
	}
}

// TestAnUnmarkedBodyHasNoSpecialColumns
//
//	tests: NewFace
//	behaviour: a body with no caps, clearings or churn has no special column
//	anti-test of: TestStormColumnsBlendWithoutSeamsAndCookingChangesTheirLight
//	added: 2026-12-10
func TestAnUnmarkedBodyHasNoSpecialColumns(t *testing.T) {
	face := NewFace(bareBody(t, 1, nil), maths.V(0, 1, 0), maths.V(0, 0, 1),
		maths.V(0, 0, 1e9), even(), 1)
	if face.capped != absent || face.cleared != absent ||
		face.churned != absent {
		t.Errorf("capped %d, cleared %d, churned %d", face.capped,
			face.cleared, face.churned)
	}
}

// TestARingOfNoRingletsIsUniform
//
//	tests: Ring.share
//	behaviour: a ring with no ringlets has its whole depth at every reach
//	anti-test of: TestRingletsVaryDepthWithoutChangingTheRingRecipe
//	added: 2026-12-10
func TestARingOfNoRingletsIsUniform(t *testing.T) {
	plain := mustRing(t, 100, 200, .3, .8, 0)
	for reach := 100.0; reach < 200; reach++ {
		if got := plain.share(reach, 0); got != 1 {
			t.Errorf("at %g: %g", reach, got)
		}
	}
}

// TestNoAirglowLeavesTheNightFaceDark
//
//	tests: Face.At
//	behaviour: a body with no airglow sends nothing from its night face
//	anti-test of: TestAirglowReachesTheNightFaceOnlyInsideItsBand
//	added: 2026-12-10
func TestNoAirglowLeavesTheNightFaceDark(t *testing.T) {
	body := bareBody(t, 1, nil)
	face := NewFace(body, maths.V(0, 1, 0), maths.V(0, 0, -1),
		maths.V(0, 0, 1e9), even(), 1)
	if got := face.At(maths.V(0, 0, body.Radius())); got != (maths.Light{}) {
		t.Errorf("%+v", got)
	}
}

// TestSumsThatAreUntouchedAgreeWithTheObserver
//
//	tests: agreeing
//	behaviour: a copy of the sums with nothing changed still agrees
//	anti-test of: TestAFaceChecksItsSumsAgainstTheObserver
//	added: 2026-12-10
func TestSumsThatAreUntouchedAgreeWithTheObserver(t *testing.T) {
	light := even()
	copied := slices.Clone(shadesOf(light))
	if !agreeing(light, copied, whiteUnit()) {
		t.Error("untouched sums were found wrong")
	}
}

// TestWithinIsNotAnotherFacesArithmetic
//
//	tests: Face.Within
//	behaviour: a face's light is not the old arithmetic of a darker deck's face
//	anti-test of: TestWithinIsTheOldArithmeticBitForBit
//	added: 2026-12-10
func TestWithinIsNotAnotherFacesArithmetic(t *testing.T) {
	pole, star := maths.V(0, 1, 0), maths.V(0, 0, 1)
	eye := star.Scale(1e9)
	bright := NewFace(bareBody(t, 1, nil), pole, star, eye, even(), 2)
	dark := NewFace(bareBody(t, 0.3, nil), pole, star, eye, even(), 2)
	point := maths.V(0, 0, 6e7)
	if got, other := bright.Within(point, 0), oldWithin(dark, point, 0); got == other {
		t.Errorf("both faces gave %+v", got)
	}
}

// TestAWiderFaceIsNotTheThinnerFacesLight
//
//	tests: Face.Within
//	behaviour: a face lit by more bands sends more light than one lit by fewer
//	anti-test of: TestWithinLeavesNothingOfTheLastFaceInThePooledMap
//	added: 2026-12-10
func TestAWiderFaceIsNotTheThinnerFacesLight(t *testing.T) {
	star := maths.V(0, 0, 1)
	eye := star.Scale(1e9)
	wideFace := NewFace(bareBody(t, 1, nil), maths.V(0, 1, 0), star, eye, even(), 2)
	thinFace := NewFace(bareBody(t, 1, nil), maths.V(0, 1, 0), star, eye, narrow(), 2)
	point := maths.V(0, 0, 6e7)
	if got, thin := wideFace.Within(point, 0), thinFace.Within(point, 0); got == thin {
		t.Errorf("both faces gave %+v", got)
	}
}
