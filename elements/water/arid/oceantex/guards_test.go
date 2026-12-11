package oceantex

import (
	"errors"
	"strings"
	"testing"
)

// TestShippedLimitsAreValid
//
//	tests: parseLimits
//	behaviour: the embedded limits file reads and meets the smallest numbers a wave grid, picture and shore need
//	added: 2026-12-10
//
// The file reads at start-up.
func TestShippedLimitsAreValid(t *testing.T) {
	if _, err := parseLimits(limitsRaw); err != nil {
		t.Fatal(err)
	}
	if limits.WaveCells < 4 || limits.ImagePixels < 1 || limits.ShoreCells < 9 {
		t.Errorf("the shipped limits are %+v", limits)
	}
}

// TestLimitsRefuseWhatCannotBuildAnything
//
//	tests: parseLimits
//	behaviour: a file that does not read, or holds numbers too small for the smallest grid, is refused
//	anti-test of: TestShippedLimitsAreValid
//	added: 2026-12-10
func TestLimitsRefuseWhatCannotBuildAnything(t *testing.T) {
	for _, bad := range []string{
		"wave-cells: many\n",
		"wave-cells: 2\nimage-pixels: 1\nshore-cells: 9\n",
		"wave-cells: 4\nimage-pixels: 0\nshore-cells: 9\n",
		"wave-cells: 4\nimage-pixels: 1\nshore-cells: 8\n",
	} {
		if _, err := parseLimits([]byte(bad)); err == nil {
			t.Errorf("accepted limits %q", bad)
		}
	}
}

// TestMustStopsOnAnError
//
//	tests: must
//	behaviour: an error stops the program with that error, and none gives the value back
//	added: 2026-12-10
func TestMustStopsOnAnError(t *testing.T) {
	broken := errors.New("the file is torn")
	var stopped any
	func() {
		defer func() { stopped = recover() }()
		must(0, broken)
	}()
	if stopped != broken {
		t.Errorf("must stopped with %v, not %v", stopped, broken)
	}
	if got := must(7, nil); got != 7 {
		t.Errorf("must gave %d for 7", got)
	}
}

// TestShippedStandardGaugeIsFound
//
//	tests: gaugeNamed
//	behaviour: the table holds the plain gauge, so the program starts
//	anti-test of: TestMustStopsOnAnError
//	added: 2026-12-10
func TestShippedStandardGaugeIsFound(t *testing.T) {
	if standard.Name() != plain {
		t.Errorf("the standard gauge is %q, not %q", standard.Name(), plain)
	}
}

// TestSeaTooWildForTheGridIsRefused
//
//	tests: WaveCascades
//	behaviour: a wind so strong its waves overflow is refused, not drawn
//	anti-test of: TestWaveCascadesMatchViewSurface
//	added: 2026-12-10
func TestSeaTooWildForTheGridIsRefused(t *testing.T) {
	_, err := WaveCascades(Sea{Wind: 1e200, Fetch: 1e200}, 0, 1)
	if err == nil || !strings.Contains(err.Error(), "nonfinite") {
		t.Errorf("a wind of 1e200 gave %v", err)
	}
}

// TestSeaOfNoWavesIsRefusedAtTheShore
//
//	tests: NewShoreSurface
//	behaviour: a wind so slight its waves have no height is refused
//	anti-test of: TestShoreSurfaceSamplesExistingShoreModel
//	added: 2026-12-10
func TestSeaOfNoWavesIsRefusedAtTheShore(t *testing.T) {
	shore := &Shore{extent: 100, step: 50, across: 3,
		height: []float64{-10, -2, 2, -10, -2, 2, -10, -2, 2}}
	const slight = 1e-80
	_, err := NewShoreSurface(shore, Sea{Wind: slight, Fetch: 5000, Depth: 10}, 1, 42)
	if err == nil || !strings.Contains(err.Error(), "arriving wave height") {
		t.Errorf("a wind of %g gave %v", slight, err)
	}
}
