package texture

import (
	"math"
	"testing"

	"github.com/slayer-engine/scrith/maths/noise"
)

// TestThinStreaksWithNoShearAreAskedAtTheAngleAlone
//
//	tests: Thin.At
//	behaviour: with no shear the streaks are asked at the angle round the disc and not turned by the radius
//	anti-test of: TestThinStreaksAreAskedAtTheAngleRoundTheDisc
//	added: 2026-12-10
func TestThinStreaksWithNoShearAreAskedAtTheAngleAlone(t *testing.T) {
	disc := Thin{Inner: 2, Outer: 14, Hot: 25000, Bright: 2, Streaks: 0.5, Seed: 1}
	n := noise.Fractal(1, 1, 2*math.Cos(0), 2*math.Sin(0), 3)
	want := 2 * 0.6462463565813805 * (1 + 0.5*2*n)
	if got := disc.At(streakPoint).Luminance(); !within(got, want, 1e-9) {
		t.Errorf("a luminance of %v, want %v", got, want)
	}
	if turned := streakDisc(0.5).At(streakPoint).Luminance(); within(turned, want, 1e-9) {
		t.Errorf("a sheared disc is as the unsheared one, %v", turned)
	}
}
