package planet

import (
	"math"
	"testing"

	"github.com/slayer-engine/scrith/scatter/rayleigh"
)

// near is whether two finite numbers agree to a share of the larger.
func near(got, want, share float64) bool {
	if math.IsInf(got, 0) || math.IsNaN(got) {
		return false
	}
	return math.Abs(got-want) <= share*math.Max(math.Abs(got),
		math.Abs(want))
}

// TestABareDeckIsACosineReflector
//
//	tests: reflected
//	behaviour: with no air a white deck sends back the star's cosine over pi
//	added: 2026-11-01
func TestABareDeckIsACosineReflector(t *testing.T) {
	for _, look := range []struct{ star, eye, turn float64 }{
		{1, 1, -1}, {0.5, 0.9, -0.2}, {0.2, 0.3, 0.7},
	} {
		got := reflected(nil, 1, look.star, look.eye, look.turn)
		want := look.star / math.Pi
		if !near(got, want, 1e-12) {
			t.Errorf("star %g eye %g: %g, want %g", look.star, look.eye,
				got, want)
		}
	}
}

// TestAnAbsorbingLayerOnlyDims
//
//	tests: reflected
//	behaviour: a layer that only absorbs adds no light and dims the deck below
//	anti-test of: TestAnEmptyLayerChangesNothing
//	added: 2026-11-01
func TestAnAbsorbingLayerOnlyDims(t *testing.T) {
	layer := optics{absorb: 0.3}
	star, eye := 0.6, 0.8
	got := reflected([]optics{layer}, 0.5, star, eye, -0.5)
	want := 0.5 * star / math.Pi * math.Exp(-0.3*(1/star+1/eye))
	if !near(got, want, 1e-12) {
		t.Errorf("%g, want %g", got, want)
	}
}

// TestAnEmptyLayerChangesNothing
//
//	tests: reflected
//	behaviour: a layer of nothing changes nothing
//	anti-test of: TestAnAbsorbingLayerOnlyDims
//	added: 2026-11-01
func TestAnEmptyLayerChangesNothing(t *testing.T) {
	alone := reflected(nil, 0.4, 0.7, 0.5, 0.1)
	under := reflected([]optics{{}}, 0.4, 0.7, 0.5, 0.1)
	if alone != under {
		t.Errorf("%g alone, %g under an empty layer", alone, under)
	}
}

// TestAThinGasLayerScattersItsDepth
//
//	tests: reflected
//	behaviour: a thin gas layer over black sends back its single scattering
//	added: 2026-11-01
func TestAThinGasLayerScattersItsDepth(t *testing.T) {
	tau := 1e-6
	layer := optics{scatter: tau}
	got := reflected([]optics{layer}, 0, 1, 1, -1)
	want := tau * rayleigh.Mean(-1) / (4 * math.Pi)
	if !near(got, want, 1e-5) {
		t.Errorf("%g, want %g", got, want)
	}
}

// TestLightIsReciprocal
//
//	tests: reflected
//	behaviour: per watt on the ground, swapping star and eye changes nothing
//	added: 2026-11-01
func TestLightIsReciprocal(t *testing.T) {
	stack := []optics{{scatter: 0.2, absorb: 0.05},
		{scatter: 0.1, haze: 0.8, hazeAlbedo: 0.9, hazeLean: 0.6}}
	one := reflected(stack, 0.7, 0.3, 0.8, -0.4) / 0.3
	other := reflected(stack, 0.7, 0.8, 0.3, -0.4) / 0.8
	if !near(one, other, 1e-12) {
		t.Errorf("%g one way, %g the other", one, other)
	}
}

// TestThePhasesAreWhole
//
//	tests: rayleigh.Mean, henyey
//	behaviour: both phases sum to four pi over every way out, losing nothing
//	added: 2026-11-01
func TestThePhasesAreWhole(t *testing.T) {
	for name, phase := range map[string]func(float64) float64{
		"rayleigh": rayleigh.Mean,
		"haze":     func(turn float64) float64 { return henyey(0.7, turn) },
	} {
		const steps = 200000
		sum := 0.0
		for i := 0; i < steps; i++ {
			turn := -1 + (float64(i)+0.5)*2/steps
			sum += phase(turn) * 2 / steps
		}
		if got := 2 * math.Pi * sum; !near(got, 4*math.Pi, 1e-6) {
			t.Errorf("%s sums to %g, want 4 pi", name, got)
		}
	}
}

// TestNoMoreLightLeavesThanArrives
//
//	tests: reflected
//	behaviour: light sent back over the whole sky never exceeds what came in
//	added: 2026-11-01
func TestNoMoreLightLeavesThanArrives(t *testing.T) {
	stack := []optics{{scatter: 5}, {haze: 5, hazeAlbedo: 1,
		hazeLean: 0.3}}
	for _, star := range []float64{1, 0.5, 0.1} {
		left := 0.0
		const rings, rounds = 400, 400
		for i := 0; i < rings; i++ {
			eye := (float64(i) + 0.5) / rings
			for k := 0; k < rounds; k++ {
				round := 2 * math.Pi * (float64(k) + 0.5) / rounds
				turn := scatterTurn(star, eye, round)
				left += reflected(stack, 1, star, eye, turn) * eye *
					(1.0 / rings) * (2 * math.Pi / rounds)
			}
		}
		if left > star*(1+1e-3) {
			t.Errorf("star %g: %g leaves of %g", star, left, star)
		}
	}
}

// TestGasAndHazeScatterEachByItsOwn
//
//	tests: reflected
//	behaviour: gas scatters by rayleigh's phase, haze by its lean and albedo
//	added: 2026-11-01
func TestGasAndHazeScatterEachByItsOwn(t *testing.T) {
	gas, haze, albedo, lean := 1e-6, 3e-6, 0.5, 0.6
	layer := optics{scatter: gas, haze: haze, hazeAlbedo: albedo,
		hazeLean: lean}
	for _, turn := range []float64{-1, 0.5} {
		got := reflected([]optics{layer}, 0, 1, 1, turn)
		want := (gas*rayleigh.Mean(turn) + haze*albedo*henyey(lean, turn)) /
			(4 * math.Pi)
		if !near(got, want, 1e-5) {
			t.Errorf("turned %g: %g, want %g", turn, got, want)
		}
	}
}

// TestHazeLeansForward
//
//	tests: henyey
//	behaviour: a haze leaning forward throws light on more than back
//	added: 2026-11-01
func TestHazeLeansForward(t *testing.T) {
	lean := 0.6
	got, want := henyey(lean, 1), (1+lean)/((1-lean)*(1-lean))
	if !near(got, want, 1e-12) {
		t.Errorf("straight on %g, want %g", got, want)
	}
	if !(henyey(lean, 1) > henyey(lean, -1)) {
		t.Error("the haze throws more light back than on")
	}
}

// TestNothingScatteringHasNoPhase
//
//	tests: optics.phase
//	behaviour: a layer with nothing that scatters has no phase
//	anti-test of: TestEqualScatterersShareThePhase
//	added: 2026-11-01
func TestNothingScatteringHasNoPhase(t *testing.T) {
	if got := (optics{absorb: 1}).phase(0.3); got != 0 {
		t.Errorf("phase %g", got)
	}
}

// TestGasUnderALayerIsDimmedBothWays
//
//	tests: reflected
//	behaviour: gas under an absorbing layer is dimmed on the way in and out
//	added: 2026-11-01
func TestGasUnderALayerIsDimmedBothWays(t *testing.T) {
	star, eye, turn := 0.5, 0.8, -0.3
	thin := optics{scatter: 1e-6}
	alone := reflected([]optics{thin}, 0, star, eye, turn)
	under := reflected([]optics{{absorb: 0.4}, thin}, 0, star, eye, turn)
	if want := alone * math.Exp(-0.4*(1/star+1/eye)); !near(under, want,
		1e-9) {
		t.Errorf("%g under, want %g", under, want)
	}
}

// TestTheTurnIsBetweenStarAndEye
//
//	tests: scatterTurn
//	behaviour: the turn is the angle between the way from the star and to the eye
//	added: 2026-11-01
func TestTheTurnIsBetweenStarAndEye(t *testing.T) {
	for _, look := range []struct{ star, eye, round, want float64 }{
		{0.6, 0.6, 0, -1},
		{1, 0.3, 2, -0.3},
		{0.6, 0.8, math.Pi / 3, -0.72},
		{0.6, 0.8, math.Pi, 0}, // 0.48 less 0.8 times 0.6: square on
	} {
		got := scatterTurn(look.star, look.eye, look.round)
		if !(math.Abs(got-look.want) <= 1e-12) {
			t.Errorf("%+v: %g", look, got)
		}
	}
}

// TestEqualScatterersShareThePhase
//
//	tests: optics.phase
//	behaviour: gas and haze scattering equally throw light by their mean phase
//	anti-test of: TestNothingScatteringHasNoPhase
//	added: 2026-11-01
func TestEqualScatterersShareThePhase(t *testing.T) {
	layer := optics{scatter: 1, haze: 2, hazeAlbedo: 0.5, hazeLean: 0.4}
	got := layer.phase(0.3)
	want := (rayleigh.Mean(0.3) + henyey(0.4, 0.3)) / 2
	if !near(got, want, 1e-12) {
		t.Errorf("%g, want %g", got, want)
	}
}
