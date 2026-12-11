package cheeptune

import (
	"math"
	"testing"
)

// TestTheBarRootsAreRootsOfTheFreeBarsEquation
//
//	tests: package
//	behaviour: each tabulated bar root satisfies cos(x)cosh(x) = 1 and none was skipped
//	added: 2026-11-14
func TestTheBarRootsAreRootsOfTheFreeBarsEquation(t *testing.T) {
	for i, x := range barRoots {
		// cos(x)cosh(x) = 1, which is cos(x) = 1/cosh(x); written that
		// way the two sides are small and the check is not swamped by
		// cosh.
		if off := math.Cos(x) - 1/math.Cosh(x); math.Abs(off) > 1e-6 {
			t.Errorf("root %d, %v, misses by %g", i+1, x, off)
		}
		// and no root was skipped: each lies near (2n+1) pi over 2.
		near := float64(2*i+3) * math.Pi / 2
		if math.Abs(x-near) > 0.02 {
			t.Errorf("root %d, %v, is not near %v", i+1, x, near)
		}
	}
}

// TestANumberThatIsNotABarRootDoesNotPass
//
//	tests: package
//	behaviour: 4.7, near the first root but not it, misses the characteristic equation by over 1e-3
//	anti-test of: TestTheBarRootsAreRootsOfTheFreeBarsEquation
//	added: 2026-12-10
func TestANumberThatIsNotABarRootDoesNotPass(t *testing.T) {
	if off := math.Cos(4.7) - 1/math.Cosh(4.7); math.Abs(off) < 1e-3 {
		t.Errorf("4.7 passes as a root")
	}
}

// TestTheSetsRatiosAreWhatTheirWorkingGives
//
//	tests: barRatios, ringRatios
//	behaviour: the bar, tube and bowl sets have their worked ratios, level counts to match, and off-multiple modes
//	added: 2026-11-14
//
// Each set has as many ratios as levels, and a mode off the whole multiples.
func TestTheSetsRatiosAreWhatTheirWorkingGives(t *testing.T) {
	near := func(name string, got, want float64) {
		t.Helper()
		if math.Abs(got-want) > 0.001 {
			t.Errorf("%s is %.4f, want %.4f", name, got, want)
		}
	}
	bar := modeSets["bar"].ratios
	near("the bar's lowest", bar[0], 1)
	near("the bar's second", bar[1], 2.7565)
	near("the bar's third", bar[2], 5.4039)
	tube := modeSets["tube"].ratios
	near("the tube's fourth mode", tube[tubeNote], 2)
	near("the tube's fifth mode", tube[4], 2.9877)
	near("the tube's sixth mode", tube[5], 4.1728)
	ring := modeSets["bowl"].ratios
	near("the ring's lowest", ring[0], 1)
	near("the ring's second", ring[1], 2.8284)
	for name, set := range modeSets {
		if len(set.levels) != len(set.ratios) {
			t.Errorf("%s has %d ratios and %d levels", name,
				len(set.ratios), len(set.levels))
		}
		// no shipped set is a string: some mode is off every whole
		// multiple of the lowest by more than a hundredth.
		uneven := false
		for _, r := range set.ratios {
			ratio := r / set.ratios[0]
			if math.Abs(ratio-math.Round(ratio)) > 0.01 {
				uneven = true
			}
		}
		if !uneven && name != "marimba" {
			t.Errorf("%s has only whole ratios", name)
		}
	}
}

// TestABarsSecondModeIsNotAStringsSecondHarmonic
//
//	tests: barRatios
//	behaviour: the bar's second mode is 2.7565 times the lowest, not the whole 2 a string gives
//	anti-test of: TestTheSetsRatiosAreWhatTheirWorkingGives
//	added: 2026-12-10
func TestABarsSecondModeIsNotAStringsSecondHarmonic(t *testing.T) {
	if got := barRatios(6, 0, 1)[1]; math.Abs(got-2) < 0.5 {
		t.Errorf("the bar's second mode is %.4f, a string's harmonic", got)
	}
}
