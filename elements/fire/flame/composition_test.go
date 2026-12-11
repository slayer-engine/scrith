package flame

import (
	"github.com/janearc/celestial/bands"
	"github.com/janearc/celestial/measure"
	"github.com/slayer-engine/scrith/radiance"
	"math"
	"testing"
)

func lineSpec() CompositionSpec {
	return CompositionSpec{Reference: measure.Kelvin(1900), Continuum: 0, Lines: []LineSpec{
		{Species: "Na I", Wavelength: measure.Metres(588.995e-9), Radiance: 2, Convention: "air", Source: "https://physics.nist.gov/PhysRefData/Handbook/Tables/sodiumtable2.htm"},
		{Species: "Na I", Wavelength: measure.Metres(589.5924e-9), Radiance: 1, Convention: "air", Source: "https://physics.nist.gov/PhysRefData/Handbook/Tables/sodiumtable2.htm"},
	}}
}

func spectralPower(light bands.Light) float64 {
	first, last := light.Span()
	sum := 0.0
	for b := first; b <= last; b++ {
		sum += light.Power(b)
	}
	return sum
}

// TestCompositionPreservesIntegratedLinesAndItsAuthoredThermalLaw
//
//	tests: NewComposition, composition.spectrum, composition.Lines
//	behaviour: the lines keep their power, the spectrum follows the thermal law, a caller's edits stay out
//	added: 2026-11-09
//
// The power kept is the integrated power, and the law is the authored one.
func TestCompositionPreservesIntegratedLinesAndItsAuthoredThermalLaw(t *testing.T) {
	spec := lineSpec()
	profile, err := NewComposition(spec)
	if err != nil {
		t.Fatal(err)
	}
	// Independent band construction and Planck ratio, not a colour-name check.
	atHot := bands.Lines(map[float64]float64{588.995: 2, 589.5924: 1})
	got := profile.spectrum(spec.Reference)
	lo, hi := atHot.Span()
	for b := lo; b <= hi; b++ {
		if !(math.Abs(got.Power(b)-atHot.Power(b)) <= 1e-12) {
			t.Fatal("line energy moved or changed")
		}
	}
	if !(math.Abs(spectralPower(got)-3) <= 1e-12) {
		t.Fatal("line radiance was treated as spectral density")
	}
	cold := measure.Kelvin(1200)
	want := 0.0
	for _, line := range spec.Lines {
		want += line.Radiance * radiance.Planck(cold, line.Wavelength).InWattsPerNanometre() / radiance.Planck(spec.Reference, line.Wavelength).InWattsPerNanometre()
	}
	coldPower := spectralPower(profile.spectrum(cold))
	if !(math.Abs(coldPower-want) <= 1e-12) {
		t.Fatal("wrong temperature response")
	}
	spec.Lines[0].Radiance = 900
	copy := profile.Lines()
	copy[0].Radiance = 800
	referencePower := spectralPower(profile.spectrum(profile.spec.Reference))
	if !(math.Abs(referencePower-3) <= 1e-12) {
		t.Fatal("caller changed immutable composition")
	}
}

// TestCompositionAddsItsContinuumToItsLines
//
//	tests: NewComposition, composition.spectrum
//	behaviour: a continuum of a quarter adds a quarter of the black body to the lines' power
//	anti-test of: TestCompositionPreservesIntegratedLinesAndItsAuthoredThermalLaw
//	added: 2026-11-09
func TestCompositionAddsItsContinuumToItsLines(t *testing.T) {
	spec := lineSpec()
	spec.Continuum = .25
	profile, err := NewComposition(spec)
	if err != nil {
		t.Fatal(err)
	}
	heat := measure.Kelvin(1700)
	expected := spectralPower(blackBody(heat)) * .25
	lineOnly, _ := NewComposition(lineSpec())
	expected += spectralPower(lineOnly.spectrum(heat))
	heatPower := spectralPower(profile.spectrum(heat))
	if !(math.Abs(heatPower-expected) <= 1e-10) {
		t.Fatal("continuum not added")
	}
}

// TestACompositionContinuumThatCannotBeIsRefused
//
//	tests: NewComposition
//	behaviour: a continuum of one is taken where one below nought, above one or NaN is refused
//	anti-test of: TestCompositionAddsItsContinuumToItsLines
//	added: 2026-12-10
//
// The same continuum the adding test takes at a quarter, at its far edge and
// just past each edge.
func TestACompositionContinuumThatCannotBeIsRefused(t *testing.T) {
	whole := lineSpec()
	whole.Continuum = 1
	if _, err := NewComposition(whole); err != nil {
		t.Fatal("a continuum of one refused:", err)
	}
	for _, continuum := range []float64{-1, 2, math.NaN()} {
		bad := lineSpec()
		bad.Continuum = continuum
		if _, err := NewComposition(bad); err == nil {
			t.Fatalf("a continuum of %v accepted", continuum)
		}
	}
}

// TestACompositionLineThatCannotBeIsRefused
//
//	tests: NewComposition
//	behaviour: no reference heat, a line with no wavelength, radiance or source, or no lines is refused
//	anti-test of: TestCompositionPreservesIntegratedLinesAndItsAuthoredThermalLaw
//	added: 2026-12-10
//
// The preserving test takes lineSpec as it stands; each row here alters one
// thing in that spec, an unknown convention among them.
//
// An infinite or a negative radiance is refused, each by itself.
func TestACompositionLineThatCannotBeIsRefused(t *testing.T) {
	for _, alter := range []func(*CompositionSpec){
		func(s *CompositionSpec) { s.Reference = measure.Kelvin(0) },
		func(s *CompositionSpec) { s.Lines[0].Wavelength = measure.Metres(0) },
		func(s *CompositionSpec) { s.Lines[0].Radiance = math.Inf(1) },
		func(s *CompositionSpec) { s.Lines[0].Radiance = -1 },
		func(s *CompositionSpec) { s.Lines[0].Source = "" },
		func(s *CompositionSpec) { s.Lines[0].Convention = "guess" },
		func(s *CompositionSpec) { s.Lines = nil },
	} {
		bad := lineSpec()
		alter(&bad)
		if _, err := NewComposition(bad); err == nil {
			t.Fatal("invalid composition accepted")
		}
	}
}
