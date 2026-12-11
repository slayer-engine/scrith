package spectrum

import (
	"testing"

	"github.com/janearc/libtheme-css/primitives/swatch"
	"github.com/slayer-engine/scrith/maths"
)

// Bounds on the sunlight an observer's range holds, in watts a square
// metre. The whole sun above the air is 1361; the visible range holds
// more than a fifth of it and a good deal less than all of it.
const (
	leastSunlightTotal = 300.0
	mostSunlightTotal  = 1361.0
	// The sun's light, by wavelength, peaks between these two, in
	// nanometres: Wien's law gives about 500 for its surface.
	bluestPeak  = 450
	reddestPeak = 560
)

// TestSunlightFillsTheObservedRangeWithItsPower
//
//	tests: Sunlight
//	behaviour: sunlight is positive at every nanometre observed, with a total a fraction of the solar constant
//	added: 2026-12-10
func TestSunlightFillsTheObservedRangeWithItsPower(t *testing.T) {
	low, high := swatch.Observed()
	light := Sunlight()
	if len(light) != high-low+1 {
		t.Fatalf("%d wavelengths; the range %d to %d has %d", len(light),
			low, high, high-low+1)
	}
	for nm := low; nm <= high; nm++ {
		if !(light[nm] > 0) {
			t.Fatalf("sunlight at %d nm is %v; want above nought", nm, light[nm])
		}
	}
	if total := light.Total(); total < leastSunlightTotal || total > mostSunlightTotal {
		t.Errorf("total %g W/m2; want between %g and %g", total,
			leastSunlightTotal, mostSunlightTotal)
	}
}

// TestSunlightFallsAwayFromItsPeak
//
//	tests: Sunlight
//	behaviour: sunlight is strongest in the green and weaker at both ends of the range
//	anti-test of: TestSunlightFillsTheObservedRangeWithItsPower
//	added: 2026-12-10
func TestSunlightFallsAwayFromItsPeak(t *testing.T) {
	low, high := swatch.Observed()
	light := Sunlight()
	peak := low
	for nm := low; nm <= high; nm++ {
		if light[nm] > light[peak] {
			peak = nm
		}
	}
	if peak < bluestPeak || peak > reddestPeak {
		t.Errorf("the peak is at %d nm; want between %d and %d", peak,
			bluestPeak, reddestPeak)
	}
	if !(light[low] < light[peak] && light[high] < light[peak]) {
		t.Errorf("the ends %g and %g are not below the peak %g", light[low],
			light[high], light[peak])
	}
}

// TestATotalAddsEveryNanometre
//
//	tests: Spectrum.Total
//	behaviour: the total is the sum of the light at each nanometre
//	added: 2026-12-10
func TestATotalAddsEveryNanometre(t *testing.T) {
	if got := (Spectrum{400: 1, 500: 2.5, 600: 0.5}).Total(); got != 4 {
		t.Errorf("total %g; want 4", got)
	}
}

// TestNoLightTotalsNothing
//
//	tests: Spectrum.Total
//	behaviour: a spectrum with no wavelengths totals nought
//	anti-test of: TestATotalAddsEveryNanometre
//	added: 2026-12-10
func TestNoLightTotalsNothing(t *testing.T) {
	if got := (Spectrum{}).Total(); got != 0 {
		t.Errorf("total %g; want 0", got)
	}
}

// TestALongWavelengthPicturesAsRed
//
//	tests: Spectrum.Picture
//	behaviour: light at 650 nm is more red than blue, and sunlight lights every channel
//	added: 2026-12-10
func TestALongWavelengthPicturesAsRed(t *testing.T) {
	const exposure = 1e-2
	red := Spectrum{650: 1}.Picture(exposure)
	if !(red.R > red.B) {
		t.Errorf("650 nm pictures as %+v; want red above blue", red)
	}
	sun := Sunlight().Picture(exposure)
	if !(sun.R > 0 && sun.G > 0 && sun.B > 0) {
		t.Errorf("sunlight pictures as %+v; want every channel above nought", sun)
	}
}

// TestNoLightOrNegativeLightPicturesAsNoLight
//
//	tests: Spectrum.Picture
//	behaviour: no light, no exposure, and negative light give no negative channel
//	anti-test of: TestALongWavelengthPicturesAsRed
//	added: 2026-12-10
func TestNoLightOrNegativeLightPicturesAsNoLight(t *testing.T) {
	for name, picture := range map[string]maths.Light{
		"no wavelengths": Spectrum{}.Picture(1),
		"no exposure":    Spectrum{650: 1}.Picture(0),
		"negative light": Spectrum{650: -1}.Picture(1),
	} {
		if picture.R < 0 || picture.G < 0 || picture.B < 0 {
			t.Errorf("%s pictures as %+v; want no negative channel", name,
				picture)
		}
	}
	if got := (Spectrum{650: 1}).Picture(0); got.R != 0 || got.G != 0 || got.B != 0 {
		t.Errorf("no exposure pictures as %+v; want black", got)
	}
}
