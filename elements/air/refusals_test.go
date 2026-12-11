package air

import (
	"errors"
	"math"
	"slices"
	"strings"
	"testing"

	"github.com/slayer-engine/scrith/elements/air/mocks"
	"github.com/slayer-engine/scrith/elements/air/skylight"
	"go.uber.org/mock/gomock"
)

// brokenModes is Venus's data with the modes of every layer copied and
// changed by a function, so that the shared data is left as it was.
func brokenModes(change func(*modeData)) data {
	changed := venusRead
	changed.Layers = slices.Clone(venusRead.Layers)
	for index := range changed.Layers {
		changed.Layers[index].Modes = slices.Clone(changed.Layers[index].Modes)
		for mode := range changed.Layers[index].Modes {
			change(&changed.Layers[index].Modes[mode])
		}
	}
	return changed
}

// TestAColumnOfAModeWithNoWidthIsRefused
//
//	tests: data.column, data.mix, data.particles
//	behaviour: a mode whose population cannot be made refuses the column
//	anti-test of: TestAColumnOfTheShippedModesIsMade
//	added: 2026-12-10
func TestAColumnOfAModeWithNoWidthIsRefused(t *testing.T) {
	changed := brokenModes(func(mode *modeData) { mode.Width.Value = 0 })
	if _, err := changed.column(550); err == nil {
		t.Error("a mode of no width gave a column")
	}
}

// TestAColumnOfTheShippedModesIsMade
//
//	tests: data.column, data.mix, data.particles
//	behaviour: the modes as shipped, copied, give a column
//	anti-test of: TestAColumnOfAModeWithNoWidthIsRefused
//	added: 2026-12-10
func TestAColumnOfTheShippedModesIsMade(t *testing.T) {
	changed := brokenModes(func(*modeData) {})
	if _, err := changed.column(550); err != nil {
		t.Errorf("the modes as shipped gave no column: %v", err)
	}
}

// TestAWavelengthOfNoLengthIsRefusedByTheParticles
//
//	tests: data.mix
//	behaviour: the particles of a wavelength of nought are refused
//	anti-test of: TestAWavelengthOf550IsMixedByTheParticles
//	added: 2026-12-10
func TestAWavelengthOfNoLengthIsRefusedByTheParticles(t *testing.T) {
	if _, err := venusRead.mix(venusRead.Layers[0], 0); err == nil {
		t.Error("a wavelength of nought gave a mixture")
	}
}

// TestAWavelengthOf550IsMixedByTheParticles
//
//	tests: data.mix
//	behaviour: the particles of a wavelength of 550 nm are mixed
//	anti-test of: TestAWavelengthOfNoLengthIsRefusedByTheParticles
//	added: 2026-12-10
func TestAWavelengthOf550IsMixedByTheParticles(t *testing.T) {
	if _, err := venusRead.mix(venusRead.Layers[0], 550); err != nil {
		t.Errorf("550 nm: %v", err)
	}
}

// TestAReferenceWavelengthOfNoLengthIsRefused
//
//	tests: data.particles
//	behaviour: particles scaled from a reference wavelength of nought are refused
//	anti-test of: TestTheShippedReferenceWavelengthGivesParticles
//	added: 2026-12-10
//
// the particles' own wavelength is good, so it is the reference that is
// refused.
func TestAReferenceWavelengthOfNoLengthIsRefused(t *testing.T) {
	changed := venusRead
	changed.Particles.Reference.Value = 0
	if _, err := changed.particles(venusRead.Layers[0], 550); err == nil {
		t.Error("a reference of nought gave particles")
	}
}

// TestTheShippedReferenceWavelengthGivesParticles
//
//	tests: data.particles
//	behaviour: particles scaled from the reference wavelength as shipped are given
//	anti-test of: TestAReferenceWavelengthOfNoLengthIsRefused
//	added: 2026-12-10
func TestTheShippedReferenceWavelengthGivesParticles(t *testing.T) {
	if _, err := venusRead.particles(venusRead.Layers[0], 550); err != nil {
		t.Errorf("the shipped reference: %v", err)
	}
}

// TestAGasOfNoCarbonDioxideShareIsRefused
//
//	tests: gasData.standInCross, gasData.meanCross
//	behaviour: a stand-in share outside dry air is refused, as is a wavelength of nought
//	anti-test of: TestTheShippedGasGivesACrossSection
//	added: 2026-12-10
func TestAGasOfNoCarbonDioxideShareIsRefused(t *testing.T) {
	changed := venusRead.Gas
	changed.StandIn.Value = -1
	if _, err := changed.standInCross(550); err == nil {
		t.Error("a stand-in of -1 ppm gave a cross section")
	}
	if _, err := changed.meanCross(550); err == nil {
		t.Error("a stand-in of -1 ppm gave a mean cross section")
	}
	if _, err := venusRead.Gas.standInCross(0); err == nil {
		t.Error("a wavelength of nought gave a cross section")
	}
}

// TestTheShippedGasGivesACrossSection
//
//	tests: gasData.standInCross, gasData.meanCross
//	behaviour: the shipped gas gives a positive cross section at 550 nm
//	anti-test of: TestAGasOfNoCarbonDioxideShareIsRefused
//	added: 2026-12-10
func TestTheShippedGasGivesACrossSection(t *testing.T) {
	stand, err := venusRead.Gas.standInCross(550)
	mean, meanErr := venusRead.Gas.meanCross(550)
	if err != nil || meanErr != nil || !(stand > 0) || !(mean > 0) {
		t.Errorf("stand-in %g (%v), mean %g (%v)", stand, err, mean, meanErr)
	}
}

// TestEarthRefusesAWavelengthOfNoLength
//
//	tests: earthGas.cross, earthData.colour
//	behaviour: Earth's column at a wavelength of nought is refused
//	anti-test of: TestEarthGivesAColumnAndACrossSectionAt550
//	added: 2026-12-10
func TestEarthRefusesAWavelengthOfNoLength(t *testing.T) {
	if _, err := Earth(0); err == nil {
		t.Error("Earth gave a column at nought")
	}
	changed := copiedEarth(t)
	changed.Gas.CarbonDioxide.Value = -1 // picked: under no share at all
	if _, err := changed.Gas.cross(550); err == nil {
		t.Error("a carbon dioxide of -1 ppm gave a cross section")
	}
}

// TestEarthGivesAColumnAndACrossSectionAt550
//
//	tests: earthGas.cross, earthData.colour
//	behaviour: Earth's column at 550 nm is given, and the cross section of its gas as shipped
//	anti-test of: TestEarthRefusesAWavelengthOfNoLength
//	added: 2026-12-10
func TestEarthGivesAColumnAndACrossSectionAt550(t *testing.T) {
	if _, err := Earth(550); err != nil {
		t.Errorf("Earth at 550 nm: %v", err)
	}
	if got, err := earthRead.Gas.cross(550); err != nil || !(got > 0) {
		t.Errorf("the cross section of Earth's gas: %g, %v", got, err)
	}
}

// TestEarthDataTallerThanTheStandardIsRefusedByItsColumn
//
//	tests: earthData.column
//	behaviour: shells above the standard atmosphere's top are refused
//	anti-test of: TestEarthDataToTheStandardsTopGivesAColumn
//	added: 2026-12-10
func TestEarthDataTallerThanTheStandardIsRefusedByItsColumn(t *testing.T) {
	taller := copiedEarth(t)
	last := len(taller.Shells.Runs) - 1
	taller.Shells.Runs[last].To = 1e6 // picked: past the standard's 86 km
	if _, err := taller.column(550); err == nil {
		t.Error("shells past the standard gave a column")
	}
}

// TestEarthDataToTheStandardsTopGivesAColumn
//
//	tests: earthData.column
//	behaviour: shells up to the standard atmosphere's top give a column
//	anti-test of: TestEarthDataTallerThanTheStandardIsRefusedByItsColumn
//	added: 2026-12-10
func TestEarthDataToTheStandardsTopGivesAColumn(t *testing.T) {
	if _, err := copiedEarth(t).column(550); err != nil {
		t.Errorf("shells to the standard's top gave no column: %v", err)
	}
}

// TestANamedAirRefusesAWavelengthOutsideTheIndex
//
//	tests: planetAir.Column
//	behaviour: a named air passes its column's refusal on
//	anti-test of: TestANamedAirGivesAColumnInsideTheIndex
//	added: 2026-12-10
func TestANamedAirRefusesAWavelengthOutsideTheIndex(t *testing.T) {
	known, err := Named("venus", fixtureSun(t))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := known.Air.Column(100); err == nil {
		t.Error("a wavelength of 100 nm gave a column")
	}
}

// TestANamedAirGivesAColumnInsideTheIndex
//
//	tests: planetAir.Column
//	behaviour: a named air gives its column at a wavelength inside the index
//	anti-test of: TestANamedAirRefusesAWavelengthOutsideTheIndex
//	added: 2026-12-10
func TestANamedAirGivesAColumnInsideTheIndex(t *testing.T) {
	known, err := Named("venus", fixtureSun(t))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := known.Air.Column(550); err != nil {
		t.Errorf("550 nm gave no column: %v", err)
	}
}

// refusingAir is a generated mock of an air whose column is refused.
func refusingAir(t *testing.T) *mocks.MockAir {
	air := mocks.NewMockAir(gomock.NewController(t))
	air.EXPECT().Name().Return(thinName).AnyTimes()
	air.EXPECT().Column(gomock.Any()).Return(skylight.Column{},
		errors.New("no column")).AnyTimes()
	return air
}

// TestAPlanIsRefusedForAnAirThatRefusesItsColumn
//
//	tests: NewPlan
//	behaviour: the air's refusal is passed on, naming the air and the wave
//	anti-test of: TestAPlanIsMadeForAnAirThatGivesItsColumn
//	added: 2026-12-10
func TestAPlanIsRefusedForAnAirThatRefusesItsColumn(t *testing.T) {
	known := Known{Air: refusingAir(t), Photons: fewPhotons,
		Views: venusViews, Azimuths: venusAzimuths}
	_, err := NewPlan(known, thinGround)
	if err == nil || !strings.Contains(err.Error(), thinName+" at ") {
		t.Errorf("the refusal reads %v", err)
	}
}

// TestAPlanIsMadeForAnAirThatGivesItsColumn
//
//	tests: NewPlan
//	behaviour: an air that gives its column at every wave is given a plan
//	anti-test of: TestAPlanIsRefusedForAnAirThatRefusesItsColumn
//	added: 2026-12-10
func TestAPlanIsMadeForAnAirThatGivesItsColumn(t *testing.T) {
	known := thinKnown(t, thinDepth/thinTop, fewPhotons)
	if _, err := NewPlan(known, thinGround); err != nil {
		t.Errorf("an air that gives its column was refused: %v", err)
	}
}

// TestAPlanWithNoPhotonsCannotBeSolved
//
//	tests: Plan.Solve, Plan.enough
//	behaviour: a walk the solver refuses is refused whole, in the first walk and each wavelength's
//	anti-test of: TestNamedAtmospheresSolveAtGround
//	added: 2026-12-10
//
// the walk is refused whole in the first walk, for the count, and in the
// walk of each wavelength.
func TestAPlanWithNoPhotonsCannotBeSolved(t *testing.T) {
	plan := thinPlan(t)
	plan.photons = 0
	if _, err := plan.Solve(); err == nil ||
		!strings.Contains(err.Error(), "nm") {
		t.Errorf("a walk of no photons: %v", err)
	}
	plan.wanted, plan.most = 100, mostPhotons // picked: any crossings
	if _, err := plan.enough(); err == nil {
		t.Error("a first walk of no photons gave a count")
	}
	if _, err := plan.Solve(); err == nil {
		t.Error("a plan wanting crossings of no photons was solved")
	}
}

// thickPlan is the plan of an air thick enough that a short walk holds
// crossings above the horizon, as the pilot's count is read from.
func thickPlan(t *testing.T) Plan {
	t.Helper()
	plan, err := NewPlan(thinKnown(t, 5/thinTop, thickPhotons), thinGround)
	if err != nil {
		t.Fatal(err)
	}
	return plan.For(wayAt(thirty*degree, none))
}

// thickPhotons is the photons of the thick plan: enough that its bins
// above the horizon hold crossings.
const thickPhotons = 400000 // picked: a few seconds' walk of one wave

// TestAPlanForFewCrossingsWalksTheAirsPhotons
//
//	tests: Plan.enough
//	behaviour: where the pilot walk holds more than is wanted, the count stays at the air's photons
//	anti-test of: TestAPlanForManyCrossingsWalksAtMostItsMost
//	added: 2026-12-10
func TestAPlanForFewCrossingsWalksTheAirsPhotons(t *testing.T) {
	plan := thickPlan(t)
	plan.wanted, plan.most = 1e-9, mostPhotons // picked: far under the pilot's
	photons, err := plan.enough()
	if err != nil || photons != thickPhotons {
		t.Errorf("%d photons, %v; want %d", photons, err, thickPhotons)
	}
}

// TestAPlanForManyCrossingsWalksAtMostItsMost
//
//	tests: Plan.enough
//	behaviour: where the pilot walk holds far fewer than wanted, the count is held to the plan's most
//	anti-test of: TestAPlanForFewCrossingsWalksTheAirsPhotons
//	added: 2026-12-10
func TestAPlanForManyCrossingsWalksAtMostItsMost(t *testing.T) {
	plan := thickPlan(t)
	plan.wanted, plan.most = 1e12, 4*thickPhotons // picked: past any pilot's
	photons, err := plan.enough()
	if err != nil || photons != 4*thickPhotons {
		t.Errorf("%d photons, %v; want %d", photons, err, 4*thickPhotons)
	}
}

// TestNoZenithBinInASpanHoldsNothing
//
//	tests: Fields.held
//	behaviour: a span that holds the middle of no zenith bin holds no crossings, and is a number
//	anti-test of: TestASpanHoldingZenithBinsHoldsTheirCrossings
//	added: 2026-12-10
func TestNoZenithBinInASpanHoldsNothing(t *testing.T) {
	narrow := skylight.Suns{From: 0.01, To: 0.02} // picked: between middles
	if held := knownCounts().held(narrow); held != 0 || math.IsNaN(held) {
		t.Errorf("a narrow span held %v", held)
	}
}

// TestASpanHoldingZenithBinsHoldsTheirCrossings
//
//	tests: Fields.held
//	behaviour: a span that holds the middles of zenith bins holds their crossings, the median of them
//	anti-test of: TestNoZenithBinInASpanHoldsNothing
//	added: 2026-12-10
func TestASpanHoldingZenithBinsHoldsTheirCrossings(t *testing.T) {
	whole := skylight.Suns{From: 0, To: math.Pi}
	if held := knownCounts().held(whole); !(held > 0) {
		t.Errorf("the whole span held %v", held)
	}
}
