package thing

import (
	"testing"

	"github.com/janearc/celestial/radiation"
)

// TestASpectrumThatDeclaresNothingIsOpaqueAndDark
//
//	tests: Spectrum.Through, Spectrum.Emits
//	behaviour: a spectrum declaring no range passes and gives nothing
//	anti-test of: TestSpectrumByRange
//	added: 2026-12-10
//
// A spectrum answers by the range it declares; one that declares none is
// opaque and dark in every band, the zero band and the visible too.
func TestASpectrumThatDeclaresNothingIsOpaqueAndDark(t *testing.T) {
	var none Spectrum
	for _, name := range []string{"gamma", "green", "zero", "radio"} {
		band := radiantBand(t, name)
		if none.Through(band) != nought || none.Emits(band) != nought ||
			none.Scatters(band) != nought {
			t.Errorf("a spectrum that declares nothing answers at %s", name)
		}
	}
}

// TestAnExcitedGasWithNoLinesGivesOffNothing
//
//	tests: Excited
//	behaviour: excited gas with no lines gives off nothing at any wavelength
//	anti-test of: TestExcitedGasGlowsInLines
//	added: 2026-12-10
//
// Excited gas gives off its lines at their wavelengths; a gas with no
// lines has none to glow at, not at the wavelengths the lines of another
// gas are at and not between.
func TestAnExcitedGasWithNoLinesGivesOffNothing(t *testing.T) {
	gas := Excited{Width: picked(t, "radiant-gas-width"),
		Passes: picked(t, "radiant-gas-passes")}
	for _, name := range []string{"h-alpha", "o-iii", "between-lines"} {
		if got := gas.Emits(radiantBand(t, name)); got != nought {
			t.Errorf("a gas with no lines gives off %v at %s", got, name)
		}
	}
}

// TestABandOutsideTheVisibleIsNotTheVisible
//
//	tests: Range, Visible
//	behaviour: gamma, x-ray, infrared and radio bands are not the visible
//	anti-test of: TestTheVisibleIsARange
//	added: 2026-12-10
//
// A visible band's range is Visible; a band of another range is in that
// range and is not Visible.
func TestABandOutsideTheVisibleIsNotTheVisible(t *testing.T) {
	for _, name := range []string{"gamma", "xray", "infrared", "radio"} {
		if got := Range(radiantBand(t, name)); got == Visible() {
			t.Errorf("the %s band is in the visible", name)
		}
	}
}

// TestARangeNotDeclaredAnswersNothingWhereOthersOverlap
//
//	tests: Spectrum.Through
//	behaviour: a thing declaring only a range not holding a band passes none
//	anti-test of: TestOverlappingRangesTakeTheNarrowestDeclared
//	added: 2026-12-10
//
// Where ranges overlap the narrowest declared answers; a thing that
// declares only a range that does not hold the band has no answer at
// all: radio does not hold 110 nm, and the ultraviolet does not hold a
// microwave.
func TestARangeNotDeclaredAnswersNothingWhereOthersOverlap(t *testing.T) {
	onlyRadio := Spectrum{Passes: map[radiation.Range]float64{
		radiation.Radio(): picked(t, "radiant-radio-pass")}}
	if got := onlyRadio.Through(radiantBand(t, "overlap")); got != nought {
		t.Errorf("110 nm passes %v through a thing that declares radio", got)
	}
	onlyUltraviolet := Spectrum{Passes: map[radiation.Range]float64{
		radiation.Ultraviolet(): picked(t, "radiant-ultraviolet-pass")}}
	if got := onlyUltraviolet.Through(radiantBand(t, "microwave")); got != nought {
		t.Errorf("a microwave passes %v through the ultraviolet", got)
	}
}
