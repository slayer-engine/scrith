package flame

import (
	"math"
	"testing"
	"time"

	"github.com/slayer-engine/scrith/maths"
)

// axisHeat is how hot a fire is a share of its height up its axis, at its time
// zero.
func axisHeat(t *testing.T, fire Fire, up float64) float64 {
	t.Helper()
	flame := body(t, fire)
	return flame.Heat(maths.V(0, up*fire.Height, 0)).InKelvin()
}

// TestTheContinuousFlameHoldsItsHeat
//
//	tests: Body.Heat
//	behaviour: up its axis the heat holds at the hottest through 0.4 of the height, and above it falls
//	added: 2026-11-01
//
// At twice that height the heat is half the hottest's lead over the edge,
// within a tenth of it, as the flame's breath and eddies move the point. A
// straight fall to the edge at the tip would leave a fifth.
//
// In the continuous flame the eddies move an axis point a little off the
// axis too: with six octaves and mccaffrey's speeds, measured 10-18, up
// to 1.3 K under the hottest. held to 3 K.
//
// The heat holds through the continuous flame, 0.4 of the height.
func TestTheContinuousFlameHoldsItsHeat(t *testing.T) {
	fire := campfire
	fire.Seed = 11
	hot, edge := fire.Hottest.InKelvin(), fire.Edge.InKelvin()
	for _, up := range []float64{0.05, 0.2, 0.35} {
		if got := axisHeat(t, fire, up); !(math.Abs(got-hot) <= 3) {
			t.Errorf("%g of the way up, %g K, want the hottest %g", up, got,
				hot)
		}
	}
	middle := 2 * continuous
	want := edge + (hot-edge)/2
	if got := axisHeat(t, fire, middle); !(math.Abs(got-want) <= (hot-edge)/10) {
		t.Errorf("at %g of the way up, %g K, want about %g", middle, got,
			want)
	}
}

// TestTheTonguesThinWithHeight
//
//	tests: Body.Density, Body.Tick
//	behaviour: above the continuous flame the tongues come and go, fewer the higher, almost none at the tip
//	anti-test of: TestContinuousFlameOccupancyIncludesItsBorder
//	added: 2026-11-01
//
// The continuous flame has soot nearly always on its axis; above it the
// tongues come and go.
func TestTheTonguesThinWithHeight(t *testing.T) {
	flame := body(t, campfire)
	there := func(up float64) float64 {
		held := 0
		const looks = 400
		for k := range looks {
			at := flame.Tick(time.Duration(k) * 37 *
				time.Millisecond).(*Body)
			angle := float64(k)
			p := maths.V(0.02*math.Sin(angle), up*campfire.Height,
				0.02*math.Cos(angle))
			if at.Density(p) > 0 {
				held++
			}
		}
		return float64(held) / looks
	}
	low, half, high, tip := there(0.2), there(0.5), there(0.8),
		there(0.97)
	if low < 0.95 || !(half > high) || !(high > tip) || tip > 0.1 ||
		half < 0.3 {
		t.Errorf("there %g low, %g half way, %g high, %g at the tip", low,
			half, high, tip)
	}
}
