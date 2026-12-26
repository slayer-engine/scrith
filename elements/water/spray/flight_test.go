package spray

import (
	"math"
	"slices"
	"testing"

	"github.com/slayer-engine/scrith/maths"
)

// pieces are how thick torn has a sheet at many places and times, as a hull
// under way has them, and how much faster it is there, both on the mean.
func pieces() (thicks []float64, faster float64) {
	const places, times = 4000, 25
	for place := range places {
		for at := range times {
			thick, fast, _ := torn(maths.V(float64(place)*0.31, 1,
				float64(place%40)*0.17), maths.V(-5, 0, 0.7),
				float64(at)*0.43)
			thicks = append(thicks, thick)
			faster += fast / (places * times)
		}
	}
	return thicks, faster
}

// TestATornSheetKeepsItsWater
//
//	tests: torn, rent.at, drawn
//	behaviour: at any age a sheet's pieces have one share of its water each on the mean
//	anti-test of: TestASheetTearsAsItFlies
//	added: 2026-12-24
func TestATornSheetKeepsItsWater(t *testing.T) {
	thicks, faster := pieces()
	var squares float64
	for _, thick := range thicks {
		squares += thick * thick / float64(len(thicks))
	}
	near(t, "the mean square of its thickness", squares, strays, 0.05)
	if math.Abs(faster) > 0.01 {
		t.Errorf("it goes faster by %.3f of its speed on the mean", faster)
	}
	for _, old := range []float64{0, tears / 2, tears, Lives} {
		var all float64
		for _, thick := range thicks {
			all += drawn(thick, old) / float64(len(thicks))
		}
		near(t, "a piece's share", all, 1, 0.05)
	}
}

// TestASheetTearsAsItFlies
//
//	tests: drawn, torn, rent.at
//	behaviour: whole as it leaves the skin, it is strings with next to nothing between them later
//	anti-test of: TestATornSheetKeepsItsWater
//	added: 2026-12-24
func TestASheetTearsAsItFlies(t *testing.T) {
	thicks, _ := pieces()
	slices.Sort(thicks)
	thin, thick := thicks[len(thicks)/20], thicks[len(thicks)*19/20]
	near(t, "the thin's share at first", drawn(thin, 0), 1, 1e-12)
	near(t, "the thick's share at first", drawn(thick, 0), 1, 1e-12)
	if apart := drawn(thick, tears) / drawn(thin, tears); apart < 10 {
		t.Errorf("torn, the thick has %.1f times the thin's water", apart)
	}
	// a tear goes aft with the water, and stays by no place on the skin
	slides := maths.V(-4, 0, 0)
	var with, by float64
	for index := range 400 {
		at, seconds := maths.V(float64(index)*0.7, 0, 0.3), 0.8
		const later = 0.1
		first, _, _ := torn(at, slides, seconds)
		gone, _, _ := torn(at.Add(slides.Scale(later)), slides,
			seconds+later)
		stayed, _, _ := torn(at, slides, seconds+later)
		with += math.Abs(gone - first)
		by += math.Abs(stayed - first)
	}
	if with > by/2 {
		t.Errorf("it changes by %.1f where the water goes and by %.1f where "+
			"it does not", with, by)
	}
}

// TestALargeDropFallsBack
//
//	tests: flown, brake, size.slowed
//	behaviour: thrown up at four metres a second it is down again a little sooner than with no air
//	anti-test of: TestAMistGoesWithTheWind
//	added: 2026-12-24
func TestALargeDropFallsBack(t *testing.T) {
	from, still := maths.V(3, 0, -2), maths.Vec{}
	up := maths.V(0, 4, 0)
	if at := flown(0, from, up, still, 1, 0, 0); at != from {
		t.Errorf("before it goes it is at %v", at)
	}
	top := flown(0, from, up, still, 1, 0, 0.35).Y
	if top < 0.5 || top > 0.5*4*4/gravity {
		t.Errorf("it goes %.2f metres up", top)
	}
	bare := 2 * up.Y / gravity
	if flown(0, from, up, still, 1, 0, bare*3/4).Y < 0 ||
		flown(0, from, up, still, 1, 0, bare).Y > 0 {
		t.Errorf("three quarters of the way it is at %.2f, and then %.2f",
			flown(0, from, up, still, 1, 0, bare*3/4).Y,
			flown(0, from, up, still, 1, 0, bare).Y)
	}
	aside := flown(0, from, up, maths.V(7, 0, 0), 1, 0, 0.8).X - from.X
	if aside < 0.1 || aside > 3 {
		t.Errorf("the wind takes it %.2f metres", aside)
	}
	// held less it goes higher, and not at all as high as with no air
	less, none := flown(0, from, up, still, 0.3, 0, 0.35).Y,
		flown(0, from, up, still, 0, 0, 0.35).Y
	if !(top < less && less < none) {
		t.Errorf("held less it goes %.3f metres up, and not held %.3f", less,
			none)
	}
	// past the table's end the air holds a drop as it does at the end
	if brake(0, 1e4) != brake(0, brakeStep*(brakeSteps-1)) {
		t.Error("the table has no end")
	}
	const fast = 7.3
	near(t, "how fast it is slowed", brake(0, fast), sizes[0].slowed(fast),
		0.001)
}

// TestAMistGoesWithTheWind
//
//	tests: flown, brake
//	behaviour: loose, the finest drops stop, hang and go as far as the wind; until then they go with the largest
//	anti-test of: TestALargeDropFallsBack
//	added: 2026-12-24
func TestAMistGoesWithTheWind(t *testing.T) {
	last := len(sizes) - 1
	up, wind := maths.V(0, 4, 0), maths.V(6, 0, 0)
	at := flown(last, maths.Vec{}, up, wind, 1, 0, 1)
	if at.Y < -0.3 || at.Y > 0.3 {
		t.Errorf("a second on it is %.2f metres up", at.Y)
	}
	if at.X < 5.4 || at.X > 6 {
		t.Errorf("the wind took it %.2f metres in going six", at.X)
	}
	const loose = 0.33
	if in := flown(last, maths.Vec{}, up, wind, 1, loose, loose); !in.Near(
		flown(0, maths.Vec{}, up, wind, 1, 0, loose), 1e-9) {
		t.Errorf("in the sheet it is at %v", in)
	}
	if high := flown(last, maths.Vec{}, up, wind, 1, loose, 1).Y; high <
		at.Y+0.3 {
		t.Errorf("torn off higher up it is %.2f metres up", high)
	}
}
