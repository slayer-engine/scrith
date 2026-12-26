package oceantex

import (
	"math"
	"testing"
)

// TestClearDeepWaterIsDarkAndBlue
//
//	tests: DeepWater, inherent
//	behaviour: a few hundredths come back, blue, and blue goes furthest in it
//	anti-test of: TestRichWaterIsGreenAndClosesIn
//	added: 2026-12-23
func TestClearDeepWaterIsDarkAndBlue(t *testing.T) {
	for _, chlorophyll := range []float64{0, 0.07} {
		clear := DeepWater(chlorophyll)
		if !(clear.Back.B > 3*(clear.Back.G+clear.Back.R) &&
			clear.Back.G > 0 && clear.Back.R >= 0 && clear.Back.B < 0.12) {
			t.Errorf("%g: it sends back %v", chlorophyll, clear.Back)
		}
		if !(clear.Takes.B < clear.Takes.G && clear.Takes.G < clear.Takes.R) {
			t.Errorf("%g: it takes %v", chlorophyll, clear.Takes)
		}
	}
	// at 610 nm pure water absorbs 0.2644 a metre [PF97] and scatters 0.0012
	pure := DeepWater(0)
	if math.Abs(pure.Absorbs.R-0.2644) > 1e-4 ||
		math.Abs(pure.Takes.R-0.2656) > 1e-3 {
		t.Errorf("a metre of pure water absorbs %g of the red and takes %g",
			pure.Absorbs.R, pure.Takes.R)
	}
}

// TestRichWaterIsGreenAndClosesIn
//
//	tests: DeepWater, inherent
//	behaviour: with more growing in it, it is greener and hides things sooner
//	anti-test of: TestClearDeepWaterIsDarkAndBlue
//	added: 2026-12-23
func TestRichWaterIsGreenAndClosesIn(t *testing.T) {
	clear, rich := DeepWater(0.07), DeepWater(8)
	if !(rich.Back.G > rich.Back.B && rich.Back.B < clear.Back.B/3) {
		t.Errorf("rich water sends back %v, and clear %v", rich.Back,
			clear.Back)
	}
	if !(rich.Takes.G > 3*clear.Takes.G && rich.Takes.B > 3*clear.Takes.B &&
		rich.Takes.R > clear.Takes.R) {
		t.Errorf("rich water takes %v, and clear %v", rich.Takes, clear.Takes)
	}
	for _, water := range []Deep{clear, rich} {
		if !(water.Absorbs.R < water.Takes.R &&
			water.Absorbs.G < water.Takes.G &&
			water.Absorbs.B < water.Takes.B) {
			t.Errorf("it absorbs %v of what it takes, %v", water.Absorbs,
				water.Takes)
		}
	}
}
