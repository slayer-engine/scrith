package gas

import (
	"math"
	"testing"

	"github.com/janearc/celestial/radiation"
	"github.com/slayer-engine/scrith/film"
	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/scene/thing"
)

// TestHazeScattersBlueAndRedAlike
//
//	tests: Haze, Gas.Scatter
//	behaviour: a gas with no rule scatters blue and red alike
//	anti-test of: TestAirFromItsOwnNumbers
//	added: 2026-12-10
//
// Haze has no rule, so its blue and its red are the table's one figure:
// they scatter alike, where air's blue scatters by the fourth power more.
func TestHazeScattersBlueAndRedAlike(t *testing.T) {
	blue, red := maths.Band{Nanometres: 450}, maths.Band{Nanometres: 650}
	if b, r := Haze().Scatter(blue), Haze().Scatter(red); b != r || b != 1e-4 {
		t.Errorf("haze scatters %v blue and %v red, want 1e-4 both", b, r)
	}
	if Air().Scatter(blue) <= Air().Scatter(red) {
		t.Error("air scatters no more blue than red")
	}
}

// TestALaserThroughNoExtinctionDoesNotFall
//
//	tests: Single, Uniform
//	behaviour: a beam seen through a path that passes all light is as bright far along as near
//	anti-test of: TestALaserThroughHazeFallsByBeersLaw
//	added: 2026-12-10
//
// With no extinction along the beam, the light of it does not fall with
// distance: a through that passes all shows the beam as bright at four as
// at two.
func TestALaserThroughNoExtinctionDoesNotFall(t *testing.T) {
	haze := Haze().per(1000)
	laser := film.Laser{Aim: maths.V(1, 0, 0), Width: 0.01,
		Strength: maths.RGB(0, 1, 0), Length: 100}
	band := maths.Band{Nanometres: 532}
	clear := Uniform(haze, 0)
	see := func(x float64) float64 {
		return Single(haze, 1, band, []thing.Lamp{laser}, maths.V(x, 0, 0),
			maths.V(0, 0, 1), clear).G
	}
	near, far := see(2), see(4)
	if !(near > 0) {
		t.Fatalf("the beam at two is %g", near)
	}
	wantClose(t, "the beam at four", far, near)
}

// TestMarsIsNotVenus
//
//	tests: Venus, Mars
//	behaviour: mars scatters far less than venus at 550 nm and has an asymmetry where venus has none
//	anti-test of: TestVenusAndMarsHaveTheirOwnAirs
//	added: 2026-12-10
//
// Mars's air scatters a hundredth of what venus's does at 550 nm, and it
// throws light forward where venus's is even.
func TestMarsIsNotVenus(t *testing.T) {
	green := maths.Band{Nanometres: 550}
	if v, m := Venus().Scatter(green), Mars().Scatter(green); !(v > 50*m) {
		t.Errorf("venus scatters %v and mars %v", v, m)
	}
	if Venus().Phase != 0 || Mars().Phase == 0 {
		t.Errorf("venus's asymmetry is %v and mars's %v", Venus().Phase, Mars().Phase)
	}
}

// TestOpticsDiffersFromTheRuleOutsideItsReach
//
//	tests: Gas.optics
//	behaviour: a band the rule does not reach is answered by the table, not by the rule
//	anti-test of: TestOpticsIsTheOldDerivationBitForBit
//	added: 2026-12-10
//
// Outside the rule's reach, short of 300 nm and past 1200 nm, optics is
// the table's figure and not what the rule would give there.
func TestOpticsDiffersFromTheRuleOutsideItsReach(t *testing.T) {
	g := marked()
	for _, nm := range []float64{250, 1500} {
		a, s := g.optics(maths.Band{Nanometres: nm})
		if ruleA, ruleS := g.Visible(nm); a == ruleA || s == ruleS {
			t.Errorf("%v nm is answered %v and %v, the rule's", nm, a, s)
		}
	}
}

// TestAGasWithNoRuleAnswersEveryBandFromItsTable
//
//	tests: Gas.optics
//	behaviour: a gas with no rule answers each band from its range table
//	anti-test of: TestTheRuleAnswersTheVisibleAndTheNearEdges
//	added: 2026-12-10
//
// With no rule no band is the rule's: the same gas as a rule's table gives
// its table's figure at each wavelength, the visible's at 550, the
// ultraviolet's at 350 and the infrared's at 1000.
func TestAGasWithNoRuleAnswersEveryBandFromItsTable(t *testing.T) {
	g := marked()
	g.Visible = nil
	for _, c := range []struct {
		nm   float64
		want Optics
	}{
		{550, Optics{3, 4}}, {350, Optics{1, 2}}, {1000, Optics{5, 6}},
	} {
		a, s := g.optics(maths.Band{Nanometres: c.nm})
		if a != c.want.Absorb || s != c.want.Scatter {
			t.Errorf("%v nm gives %v and %v, want %v", c.nm, a, s, c.want)
		}
	}
}

// TestOnlyTheZeroBandIsTakenAs550
//
//	tests: Gas.optics
//	behaviour: the rule is asked 550 nm for the zero band and the band's own wavelength for any other
//	anti-test of: TestTheZeroBandIsTheEyes
//	added: 2026-12-10
//
// The zero band is taken as 550 nm and no other band is: a rule that notes
// the wavelength it is asked at is asked 550 for the zero band, and 450
// for 450.
func TestOnlyTheZeroBandIsTakenAs550(t *testing.T) {
	var asked float64
	g := Gas{Visible: func(nm float64) (float64, float64) {
		asked = nm
		return 1, 1
	}}
	for _, c := range []struct{ band, want float64 }{{0, 550}, {450, 450}} {
		g.optics(maths.Band{Nanometres: c.band})
		if asked != c.want {
			t.Errorf("the band %v asked the rule for %v, want %v", c.band, asked, c.want)
		}
	}
}

// TestABandARangeHoldsIsNotOpaque
//
//	tests: Gas.optics, Gas.Scatter, Gas.Extinction, Gas.Transmit
//	behaviour: a band in a declared range gives the table's finite figures and passes some of a metre
//	anti-test of: TestABandNoRangeHoldsIsOpaque
//	added: 2026-12-10
//
// A band a range holds absorbs what the table says, scatters what it
// says, and passes a share of a metre that is not none.
func TestABandARangeHoldsIsNotOpaque(t *testing.T) {
	g := Gas{Ranges: map[radiation.Range]Optics{
		thing.Visible(): {Absorb: 3, Scatter: 4}}}
	b := maths.Band{Nanometres: 550}
	if a, _ := g.optics(b); a != 3 {
		t.Errorf("550 nm absorbs %v, want 3", a)
	}
	if s, e := g.Scatter(b), g.Extinction(b); s != 4 || e != 7 {
		t.Errorf("550 nm scatters %v and is extinguished by %v, want 4 and 7", s, e)
	}
	wantClose(t, "a metre of 550 nm", g.Transmit(b, 1), math.Exp(-7))
}

// TestAGasOfNoRangeAndNoRulePassesNothing
//
//	tests: Gas.Spectrum
//	behaviour: a gas with no range table and no rule has a spectrum of no ranges
//	anti-test of: TestASpectrumPassesByBeersLaw
//	added: 2026-12-10
//
// Such a gas has nothing to pass: the spectrum has no range in it, and
// gives nothing off.
func TestAGasOfNoRangeAndNoRulePassesNothing(t *testing.T) {
	s := (Gas{}).Spectrum(2)
	if len(s.Passes) != 0 || len(s.Gives) != 0 {
		t.Errorf("an empty gas passes %v and gives %v", s.Passes, s.Gives)
	}
}

// TestVenusPassesNoXRayWhereMarsPassesMost
//
//	tests: Gas.Spectrum
//	behaviour: over ten metres venus passes next to no x-ray and mars most of it
//	anti-test of: TestTheOtherGasesPassByBeersLaw
//	added: 2026-12-10
//
// Over ten metres, venus's x-ray is stopped, e^-390, where mars's is all
// but passed, e^-0.05: the same law at the two ends.
func TestVenusPassesNoXRayWhereMarsPassesMost(t *testing.T) {
	venus := Venus().Spectrum(10).Passes[radiation.XRay()]
	mars := Mars().Spectrum(10).Passes[radiation.XRay()]
	if venus > 1e-100 || mars < 0.9 {
		t.Errorf("venus passes %v of x-ray and mars %v", venus, mars)
	}
}

// TestNoTwoGasesShareTheirVisibleFigures
//
//	tests: Air, Haze, Venus, Mars
//	behaviour: each gas's visible absorption and scattering differ from every other gas's
//	anti-test of: TestTheTablesAreHeldAsTheyAre
//	added: 2026-12-10
//
// A table copied from another's would be held and would be wrong.
func TestNoTwoGasesShareTheirVisibleFigures(t *testing.T) {
	for i, a := range held {
		for _, b := range held[i+1:] {
			if a.ranges[thing.Visible()] == b.ranges[thing.Visible()] {
				t.Errorf("%s and %s share the visible figures", a.gas.Name, b.gas.Name)
			}
		}
	}
}

// TestTheVisibleIsTheRuleNotTheTableWhereThereIsARule
//
//	tests: Gas.optics
//	behaviour: where a gas has a rule the visible band is the rule's and not the range table's entry
//	anti-test of: TestEachRangeAnswersFromItsTable
//	added: 2026-12-10
//
// At 550 nm, in the visible, a gas with a rule answers by the rule, which
// is not its table's figure for the visible.
func TestTheVisibleIsTheRuleNotTheTableWhereThereIsARule(t *testing.T) {
	for _, h := range held {
		if h.gas.Visible == nil {
			continue
		}
		table := h.ranges[thing.Visible()]
		a, s := h.gas.optics(maths.Band{Nanometres: 550})
		if a == table.Absorb && s == table.Scatter {
			t.Errorf("%s at 550 nm is the table's %v", h.gas.Name, table)
		}
	}
}

// TestAirsScatterHasNoFloor
//
//	tests: Air
//	behaviour: air's rule keeps falling by the fourth power red of 550 nm, with no floor
//	anti-test of: TestAirsRuleIsRayleighAndAHump
//	added: 2026-12-10
//
// Air has no flat floor of dust: at 1100 nm its scattering is the fourth
// power of half again, a sixteenth of the coefficient, and not a figure
// it never falls below.
func TestAirsScatterHasNoFloor(t *testing.T) {
	_, s := Air().Visible(1100)
	wantClose(t, "air's scatter at 1100 nm", s, 1.16e-5/16)
}

// TestVenusAbsorbsBlueMoreThanAirDoes
//
//	tests: Venus, Air
//	behaviour: venus's rule absorbs more at 440 nm than at 660 nm, air's less
//	anti-test of: TestVenusRuleIsRayleighAndABlueHump
//	added: 2026-12-10
//
// Venus absorbs more blue than red, its hump being in the blue; air,
// whose hump is in the red, the other way about.
func TestVenusAbsorbsBlueMoreThanAirDoes(t *testing.T) {
	venusBlue, _ := Venus().Visible(440)
	venusRed, _ := Venus().Visible(660)
	airBlue, _ := Air().Visible(440)
	airRed, _ := Air().Visible(660)
	if !(venusBlue > venusRed) || !(airBlue < airRed) {
		t.Errorf("venus absorbs %v blue and %v red, air %v and %v",
			venusBlue, venusRed, airBlue, airRed)
	}
}

// TestMarsAbsorptionStaysBetweenItsFloorAndItsTop
//
//	tests: Mars
//	behaviour: across 440 to 1200 nm mars's absorption is never below 5e-6 nor above 2.5e-5
//	anti-test of: TestMarsRuleIsGasDustAndARamp
//	added: 2026-12-10
//
// Mars's absorption is its floor and a ramp of at most 2e-5 on top, so
// from 440 nm up it stays between 5e-6 and 2.5e-5: no hump rises above
// its ramp.
func TestMarsAbsorptionStaysBetweenItsFloorAndItsTop(t *testing.T) {
	const floor, top = 5e-6, 2.5e-5
	for nm := 440.0; nm <= 1200; nm += 10 {
		a, _ := Mars().Visible(nm)
		if a < floor || a > top {
			t.Errorf("mars absorbs %v at %v nm, outside %v to %v", a, nm, floor, top)
		}
	}
}

// TestTheRulesHaveNoEdgeInsideTheVisible
//
//	tests: Air, Venus
//	behaviour: from 400 to 700 nm neither rule gives its ultraviolet figures
//	anti-test of: TestARuleChangesAtItsUltravioletEdge
//	added: 2026-12-10
//
// Across the visible no rule has fallen back on its ultraviolet figures:
// there the edge is behind them.
func TestTheRulesHaveNoEdgeInsideTheVisible(t *testing.T) {
	for nm := 400.0; nm <= 700; nm += 25 {
		if a, s := Air().Visible(nm); a == 1e-2 || s == 6e-5 {
			t.Errorf("air at %v nm gives the ultraviolet's %v and %v", nm, a, s)
		}
		if a, s := Venus().Visible(nm); a == 1e-2 || s == 1e-2 {
			t.Errorf("venus at %v nm gives the ultraviolet's %v and %v", nm, a, s)
		}
	}
}

// TestAVisibleTableWithNoScatteringInscattersNothing
//
//	tests: VisibleTable.Gas, Gas.Inscatter
//	behaviour: a table of absorption and no scattering gives a gas that in-scatters no light
//	anti-test of: TestVisibleTableDelegatesHomogeneousSingleScatterToGas
//	added: 2026-12-10
//
// A table that does not scatter in-scatters nothing, whatever it absorbs.
func TestAVisibleTableWithNoScatteringInscattersNothing(t *testing.T) {
	table, err := NewVisibleTable([]VisibleSample{
		{Nanometres: 465, Absorb: 0.3},
		{Nanometres: 610, Absorb: 0.3},
	}, 0.4)
	if err != nil {
		t.Fatal(err)
	}
	got := table.Gas("soot").Inscatter(maths.Band{Nanometres: 550}, maths.RGB(2, 3, 5), 0.2)
	if got != (maths.Light{}) {
		t.Errorf("a table of no scattering in-scattered %v", got)
	}
}

// TestAVisibleTableOfAnAsymmetryUsesHenyeyGreenstein
//
//	tests: VisibleTable.Gas, Gas.PhaseAt
//	behaviour: a table of phase a half gives henyey and greenstein's lobe and not rayleigh's
//	anti-test of: TestVisibleTablePhaseZeroUsesRayleighNotIsotropicHenyeyGreenstein
//	added: 2026-12-10
//
// Henyey and greenstein's lobe square on is 0.75/(4 pi 1.25^1.5).
func TestAVisibleTableOfAnAsymmetryUsesHenyeyGreenstein(t *testing.T) {
	table, err := NewVisibleTable([]VisibleSample{
		{Nanometres: 465}, {Nanometres: 610},
	}, 0.5)
	if err != nil {
		t.Fatal(err)
	}
	got := table.Gas("half").PhaseAt(0)
	wantClose(t, "the lobe square on", got, 0.75/(4*math.Pi*math.Pow(1.25, 1.5)))
	if got == 3/(16*math.Pi) {
		t.Error("a table of a half gave rayleigh's lobe")
	}
}

// TestALitBeamOverAnEndlessPathIsTheLobe
//
//	tests: VisibleTable.SingleScatter
//	behaviour: a lit beam over an endless path of a faintly scattering table gives the light times the lobe
//	anti-test of: TestVisibleTableSingleScatterKeepsBlackSourceFiniteAtExtremeOpticalDepth
//	added: 2026-12-10
//
// The scattering over the extinction is one, where a black beam over the
// faintest gave nothing.
func TestALitBeamOverAnEndlessPathIsTheLobe(t *testing.T) {
	table, err := NewVisibleTable([]VisibleSample{
		{Nanometres: 465, Scatter: 1e-300},
		{Nanometres: 610, Scatter: 1e-300},
	}, 0)
	if err != nil {
		t.Fatal(err)
	}
	got, err := table.SingleScatter(550, math.Inf(1), maths.Grey(1), 0)
	if err != nil {
		t.Fatal(err)
	}
	wantLight(t, "a lit beam", got, maths.Grey(3/(16*math.Pi)))
}

// TestACoefficientSumAtTheLimitOfAFloatIsAccepted
//
//	tests: NewVisibleTable
//	behaviour: absorption and scattering that sum to the largest float are accepted
//	anti-test of: TestVisibleTableRefusesFiniteCoefficientsWhoseExtinctionOverflows
//	added: 2026-12-10
//
// Two coefficients that sum to the largest float are a float: accepted,
// one past which is not.
func TestACoefficientSumAtTheLimitOfAFloatIsAccepted(t *testing.T) {
	half := math.MaxFloat64 / 2
	if _, err := NewVisibleTable([]VisibleSample{
		{Nanometres: 465, Absorb: half, Scatter: half},
		{Nanometres: 610, Absorb: half, Scatter: half},
	}, 0); err != nil {
		t.Errorf("a sum at the limit of a float was refused: %v", err)
	}
}

// TestPhaseDoesNotKeepTheDirectFormWhereItBreaks
//
//	tests: Gas.PhaseAt
//	behaviour: an asymmetry one float inside one, looking along it, gives a finite lobe, not the direct form's
//	anti-test of: TestGasPhaseKeepsPreviousArithmeticBitForBitForOrdinaryInputs
//	added: 2026-12-10
//
// Where the direct form divides by nothing, at the narrowest lobe, the
// lobe is not the direct form's: that is an endless figure, and what is
// given is not.
func TestPhaseDoesNotKeepTheDirectFormWhereItBreaks(t *testing.T) {
	phase, cosine := math.Nextafter(1, 0), 1.0
	direct := (1 - phase*phase) /
		(4 * math.Pi * math.Pow(1+phase*phase-2*phase*cosine, 1.5))
	got := (Gas{Phase: phase}).PhaseAt(cosine)
	if finite(direct) && direct > 0 {
		t.Fatalf("the direct form is %v here, and no fallback was needed", direct)
	}
	if !finite(got) || got <= 0 {
		t.Errorf("the lobe is %v, want finite and positive", got)
	}
}

// TestATableMadeAfterTheCallersChangeHoldsIt
//
//	tests: NewVisibleTable, VisibleTable.At
//	behaviour: a change to the caller's samples before the table is made is in the table
//	anti-test of: TestVisibleTableOwnsItsSampleData
//	added: 2026-12-10
//
// The table holds what it was given when it was made: a sample changed
// before then is the sample the table has.
func TestATableMadeAfterTheCallersChangeHoldsIt(t *testing.T) {
	samples := []VisibleSample{{Nanometres: 465, Absorb: 0.1}, {Nanometres: 610, Absorb: 0.2}}
	samples[0].Absorb = 99
	table, err := NewVisibleTable(samples, 0)
	if err != nil {
		t.Fatal(err)
	}
	if got, err := table.At(465); err != nil || got.Absorb != 99 {
		t.Errorf("the table holds %+v, %v, want an absorption of 99", got, err)
	}
}
