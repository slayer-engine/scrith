package rayleigh

import (
	"math"
	"testing"
)

// tolerance is how near a computed number must be to its worked value.
const tolerance = 1e-12 // defined: double precision, a few steps of it

// quadrature is the steps of the midpoint sum over the sphere.
const quadrature = 20000 // defined: fine enough for the tolerance

// TestTheMeanScaledPhaseDoesNotIntegrateToOne
//
//	tests: Mean
//	behaviour: the phase scaled to a mean of one integrates over the sphere to four pi, not to one
//	anti-test of: TestPhaseIntegratesToOne
//	added: 2026-12-10
func TestTheMeanScaledPhaseDoesNotIntegrateToOne(t *testing.T) {
	sum := 0.0
	for step := range quadrature {
		cosine := -1 + (float64(step)+0.5)*2/quadrature
		sum += Mean(cosine) * 2 * math.Pi * 2 / quadrature
	}
	if math.Abs(sum-4*math.Pi*1) > 1e-6 || math.Abs(sum-1) < 1 { // defined: the midpoint sum's error
		t.Errorf("the mean-scaled phase integrates to %g, want four pi", sum)
	}
}

// TestPhaseIntegratesToOne
//
//	tests: Phase
//	behaviour: the phase per steradian integrates to one over the sphere
//	added: 2026-12-09
func TestPhaseIntegratesToOne(t *testing.T) {
	sum := 0.0
	for step := range quadrature {
		cosine := -1 + (float64(step)+0.5)*2/quadrature
		sum += Phase(cosine) * 2 * math.Pi * 2 / quadrature
	}
	if math.Abs(sum-1) > 1e-8 { // defined: the midpoint sum's error
		t.Errorf("phase integrates to %g, want 1", sum)
	}
}

// TestTheMeanIsNotThePhasePerSteradian
//
//	tests: Mean, Phase
//	behaviour: at no cosine is the mean-scaled phase the per-steradian phase
//	anti-test of: TestMeanIsFourPiPhase
//	added: 2026-12-10
func TestTheMeanIsNotThePhasePerSteradian(t *testing.T) {
	for _, cosine := range []float64{-1, -0.3, 0, 0.5, 1} {
		if Mean(cosine) == Phase(cosine) {
			t.Errorf("mean and phase are both %g at %g", Mean(cosine), cosine)
		}
	}
}

// TestMeanIsFourPiPhase
//
//	tests: Mean, Phase
//	behaviour: the mean-scaled phase is four pi times the per-steradian phase
//	added: 2026-12-09
func TestMeanIsFourPiPhase(t *testing.T) {
	for _, cosine := range []float64{-1, -0.3, 0, 0.5, 1} {
		if got, want := Mean(cosine), 4*math.Pi*Phase(cosine); math.Abs(got-want) > tolerance {
			t.Errorf("mean at %g is %g, want %g", cosine, got, want)
		}
	}
}

// TestAGasOfIndexOneHasNoCrossSection
//
//	tests: CrossSection
//	behaviour: a gas with the refractive index of a vacuum scatters nothing
//	anti-test of: TestCrossSectionOfAir
//	added: 2026-12-10
func TestAGasOfIndexOneHasNoCrossSection(t *testing.T) {
	if got := CrossSection(550, 1, 2.5469e25, 1.034); got != 0 {
		t.Errorf("an index of one gives a cross section of %g", got)
	}
}

// TestCrossSectionOfAir
//
//	tests: CrossSection
//	behaviour: nitrogen's index of 1.000298 at 550 nm gives about 5.2e-31 square metres (Bodhaine and others 1999)
//	added: 2026-12-09
func TestCrossSectionOfAir(t *testing.T) {
	got := CrossSection(550, 1.000298, 2.5469e25, 1.034)
	if got < 4.5e-31 || got > 5.5e-31 { // defined: the worked range
		t.Errorf("cross section %g, want about 5e-31", got)
	}
}

// TestCrossSectionFallsAsFourthPower
//
//	tests: CrossSection
//	behaviour: the cross section falls as the fourth power of the wavelength
//	added: 2026-12-09
func TestCrossSectionFallsAsFourthPower(t *testing.T) {
	blue := CrossSection(450, 1.0003, 2.5e25, 1)
	red := CrossSection(750, 1.0003, 2.5e25, 1)
	if want := math.Pow(750.0/450.0, 4); math.Abs(blue/red-want) > 1e-9 {
		t.Errorf("ratio %g, want %g", blue/red, want)
	}
}

// TestCrossSectionIsNotFlat
//
//	tests: CrossSection
//	behaviour: a cross section is not independent of the wavelength
//	anti-test of: TestCrossSectionFallsAsFourthPower
//	added: 2026-12-09
func TestCrossSectionIsNotFlat(t *testing.T) {
	if CrossSection(450, 1.0003, 2.5e25, 1) == CrossSection(750, 1.0003, 2.5e25, 1) {
		t.Error("cross section did not change with wavelength")
	}
}

// TestNoDrawTurnsPastTheEnds
//
//	tests: SampleCosine
//	behaviour: no draw from nought to one gives a cosine below minus one or above one
//	anti-test of: TestSampleCosineEnds
//	added: 2026-12-10
func TestNoDrawTurnsPastTheEnds(t *testing.T) {
	const draws = 1000 // defined: a thousand steps from nought to one
	for step := 0; step <= draws; step++ {
		if got := SampleCosine(float64(step) / draws); math.Abs(got) > 1+tolerance {
			t.Errorf("draw %d of %d turns by %g", step, draws, got)
		}
	}
}

// TestSampleCosineEnds
//
//	tests: SampleCosine
//	behaviour: the ends and middle of the draw give the ends and middle of the cosine, which rises with it
//	added: 2026-12-09
func TestSampleCosineEnds(t *testing.T) {
	for draw, want := range map[float64]float64{0: -1, 0.5: 0, 1: 1} { // defined: the ends and middle
		if got := SampleCosine(draw); math.Abs(got-want) > tolerance {
			t.Errorf("draw %g turns by %g, want %g", draw, got, want)
		}
	}
	if !(SampleCosine(0.25) < SampleCosine(0.75)) {
		t.Error("cosine did not rise with the draw")
	}
}
