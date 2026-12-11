package flame

import (
	"math"
	"testing"
	"time"

	"github.com/janearc/celestial/measure"
	"github.com/janearc/libtheme-css/spaces/srgb"
	"github.com/slayer-engine/scrith/maths"
	"github.com/slayer-engine/scrith/observer"
)

// campfire is a fire half a metre across, as quintiere and mccaffrey's
// cribs were fitted: 0.8 a metre, 1100 K, cooling to 800 K at its edge.
var campfire = Fire{Radius: 0.25, Height: 0.6, Absorption: 0.8,
	Hottest: measure.Kelvin(1100), Edge: measure.Kelvin(800), Seed: 7}

// body is a fire's body at an exposure of one, or the test stops.
func body(t *testing.T, fire Fire) *Body {
	t.Helper()
	made, err := NewBody(fire, 1)
	if err != nil {
		t.Fatal(err)
	}
	return made
}

// low is a point on the axis a fifth of the way up.
func low(fire Fire) maths.Vec { return maths.V(0, 0.2*fire.Height, 0) }

// TestAFlameIsTheSameAtATime
//
//	tests: Body.Tick, Body.Density, Body.Heat
//	behaviour: a flame asked at one time is the same bit for bit however often, and another time moves it
//	added: 2026-11-01
func TestAFlameIsTheSameAtATime(t *testing.T) {
	first, again := body(t, campfire).Tick(time.Second).(*Body),
		body(t, campfire).Tick(time.Second).(*Body)
	moved := false
	later := first.Tick(time.Second + 130*time.Millisecond).(*Body)
	for i := range 50 {
		angle := float64(i)
		p := maths.V(0.1*math.Sin(angle), 0.012*float64(i), 0.05)
		if first.Density(p) != again.Density(p) ||
			first.Heat(p) != again.Heat(p) {
			t.Fatalf("at %v the flame was two flames", p)
		}
		moved = moved || later.Density(p) != first.Density(p)
	}
	if !moved {
		t.Error("an eighth of a second later the flame had not moved")
	}
}

// TestAFlameGlowsAtItsOwnTemperature
//
//	tests: Body.Shine
//	behaviour: the glow at a point is the table's at the flame's heat there, and Planck's law at its hottest
//	added: 2026-11-01
//
// The glow at every point is a black body at the flame's temperature there,
// by kirchhoff's law, and at its hottest it is srgb's reading of planck's law
// at that temperature, brighter than at the edge.
func TestAFlameGlowsAtItsOwnTemperature(t *testing.T) {
	fire := body(t, campfire)
	glow := fire.Shine()
	for i := range 20 {
		p := maths.V(0.01*float64(i), 0.03*float64(i), 0)
		if glow.At(p) != fire.glows.at(fire.Heat(p)) {
			t.Fatalf("at %v the glow is not the heat's", p)
		}
	}
	light := blackBody(campfire.Hottest)
	red, green, blue := srgb.Light(observer.Swatch(light))
	hottest := fire.glows.at(campfire.Hottest)
	for c, want := range [3]float64{red, green, blue} {
		got := [3]float64{hottest.R, hottest.G, hottest.B}[c]
		if !near(got, math.Max(0, want), 1e-12) && !(want < 0 && got == 0) {
			t.Errorf("channel %d at its hottest is %v, planck says %v", c,
				got, want)
		}
	}
	if !(hottest.Luminance() > fire.glows.at(campfire.Edge).Luminance()) {
		t.Error("the hottest middle is no brighter than the edge")
	}
}

// TestAFlameIsInsideItsBox
//
//	tests: Body.Density, Body.Bounds
//	behaviour: soot is there in the middle low down, and the flame's box holds that point
//	added: 2026-11-01
func TestAFlameIsInsideItsBox(t *testing.T) {
	fire := body(t, campfire)
	if !(fire.Density(low(campfire)) > 0) {
		density := fire.Density(low(campfire))
		t.Errorf("the middle low down is clear: %v", density)
	}
	box := fire.Bounds()
	middle := low(campfire)
	if middle.X < box.Min.X || middle.X > box.Max.X || middle.Y < box.Min.Y ||
		middle.Y > box.Max.Y || middle.Z < box.Min.Z || middle.Z > box.Max.Z {
		t.Errorf("the box %v leaves out the middle %v", box, middle)
	}
}

// TestAFlameHasNoSootOutsideItsBox
//
//	tests: Body.Density, Body.Bounds
//	behaviour: there is no soot below the flame's base, above its tip or past its sides
//	anti-test of: TestAFlameIsInsideItsBox
//	added: 2026-12-10
func TestAFlameHasNoSootOutsideItsBox(t *testing.T) {
	fire := body(t, campfire)
	box := fire.Bounds()
	for _, p := range []maths.Vec{maths.V(0, -0.01, 0),
		maths.V(0, box.Max.Y+0.01, 0), maths.V(box.Max.X+0.01, 0.1, 0),
		maths.V(0, 0.1, box.Min.Z-0.01)} {
		if got := fire.Density(p); got != 0 {
			t.Errorf("at %v, outside, there is soot: %v", p, got)
		}
	}
}

// TestAFlameBreathesAtItsFrequency
//
//	tests: Body.breath, Body.Tick, puffPeriod
//	behaviour: a flame four times as wide breathes at twice the time of the narrow one, with a mean of nought
//	added: 2026-11-01
//
// A flame puffs at the frequency its width gives: one four times as wide puffs
// half as often, by 1.5 over the square root of the width. Each period is
// kept to the nanosecond, so the two agree to a millionth of the height, not
// bit for bit.
func TestAFlameBreathesAtItsFrequency(t *testing.T) {
	wide := campfire
	wide.Radius *= 4
	narrow, broad := body(t, campfire), body(t, wide)
	sum := 0.0
	for i := range 4000 {
		at := time.Duration(i) * 37 * time.Millisecond
		one := narrow.Tick(at).(*Body).breath()
		other := broad.Tick(2 * at).(*Body).breath()
		if !(math.Abs(one-other) <= 1e-6) {
			t.Fatalf("at %v the narrow breathes %v, the wide at twice "+
				"%v", at, one, other)
		}
		sum += one
	}
	if mean := sum / 4000; !(math.Abs(mean) <= 0.01) {
		t.Errorf("over many puffs the flame is %v of itself taller", mean)
	}
}

// TestAFlameIsThickerToBlue
//
//	tests: Tilt, Body.Tint
//	behaviour: the flame is thicker to blue than red by soot's tilt at the eye's three wavelengths
//	added: 2026-11-01
//
// Worked out here: (550/610)^1.39, 1, (550/465)^1.39.
func TestAFlameIsThickerToBlue(t *testing.T) {
	tint := body(t, campfire).Tint()
	want := [3]float64{math.Pow(550.0/610, 1.39), 1,
		math.Pow(550.0/465, 1.39)}
	for c, got := range [3]float64{tint.R, tint.G, tint.B} {
		if !near(got, want[c], 1e-12) {
			t.Errorf("channel %d meets %v of its density, not %v", c, got,
				want[c])
		}
	}
}

// TestABodyThatCannotBeIsRefused
//
//	tests: NewBody
//	behaviour: no size, soot below nought, no heat, an edge hotter than the middle or no exposure makes no flame
//	anti-test of: TestZeroAbsorptionIsAValidTransparentNonemittingFlame
//	added: 2026-11-01
func TestABodyThatCannotBeIsRefused(t *testing.T) {
	broken := []func(*Fire){
		func(fire *Fire) { fire.Radius = 0 },
		func(fire *Fire) { fire.Height = math.NaN() },
		func(fire *Fire) { fire.Absorption = -1 },
		func(fire *Fire) { fire.Hottest = measure.Kelvin(0) },
		func(fire *Fire) { fire.Edge = measure.Kelvin(2000) },
	}
	for i, breaking := range broken {
		fire := campfire
		breaking(&fire)
		if _, err := NewBody(fire, 1); err == nil {
			t.Errorf("broken fire %d was made", i)
		}
	}
	if _, err := NewBody(campfire, 0); err == nil {
		t.Error("a fire with no exposure was made")
	}
}
