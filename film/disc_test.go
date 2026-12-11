package film

import (
	"math"
	"testing"

	"github.com/slayer-engine/scrith/maths"
)

// aDisc is a sun drawn as a disc, two degrees across so the sums below
// are quick, a little off straight up.
func aDisc() Sun {
	return Sun{Toward: maths.V(0.1, 1, -0.2), Strength: maths.RGB(3, 2, 1),
		Size: 2 * math.Pi / 180, Disc: true}
}

// TestASunsDiscLightsAsItsStrengthSays
//
//	tests: Sun.Shown
//	behaviour: a disc's radiance summed over the solid angle it fills is its strength again
//	added: 2026-11-14
//
// Far from the disc the sky shows nothing of it.
func TestASunsDiscLightsAsItsStrengthSays(t *testing.T) {
	sun := aDisc()
	middle := sun.Toward.Unit()
	across := middle.Cross(maths.V(1, 0, 0)).Unit()
	other := middle.Cross(across)
	const rings, turns = 400, 200
	limit := sun.Size / 2 * 1.02
	var sum maths.Light
	for i := range rings {
		out := (float64(i) + 0.5) / rings * limit
		for j := range turns {
			turn := (float64(j) + 0.5) / turns * 2 * math.Pi
			turnCosine := math.Cos(turn)
			turnSine := math.Sin(turn)
			aside := across.Scale(turnCosine).Add(other.Scale(turnSine))
			outCosine := math.Cos(out)
			outSine := math.Sin(out)
			way := middle.Scale(outCosine).Add(aside.Scale(outSine))
			area := outSine * (limit / rings) * (2 * math.Pi / turns)
			alignment := way.Dot(middle)
			sum = sum.Add(sun.Shown(way).Scale(area * alignment))
		}
	}
	want := sun.Strength
	if !(math.Abs(sum.R-want.R) <= 0.01*want.R && math.Abs(sum.B-want.B) <= 0.01*want.B) {
		t.Errorf("the disc lights with %v, its strength is %v", sum, want)
	}
	if got := sun.Shown(maths.V(1, 0, 0)); got != (maths.Light{}) {
		t.Errorf("far from the disc the sky shows %v of it", got)
	}
}

// TestTheWaysAcrossADiscLieWithinIt
//
//	tests: Sun.Spread
//	behaviour: the eight ways a shadow is sought along lie within the disc, gathered about its middle
//	added: 2026-11-14
func TestTheWaysAcrossADiscLieWithinIt(t *testing.T) {
	sun := aDisc()
	ways := sun.Spread()
	if len(ways) != 8 {
		t.Fatalf("%d ways across the disc, want 8", len(ways))
	}
	middle := sun.Toward.Unit()
	var mean maths.Vec
	for i, way := range ways {
		alignment := way.Dot(middle)
		apart := math.Acos(math.Min(1, alignment))
		if !(apart <= sun.Size/2) {
			t.Errorf("way %d is %v from the middle, past the edge %v", i,
				apart, sun.Size/2)
		}
		mean = mean.Add(way)
	}
	meanAlignment := mean.Unit().Dot(middle)
	if off := math.Acos(math.Min(1, meanAlignment)); !(off <= sun.Size/8) {
		t.Errorf("the ways gather %v from the middle", off)
	}
}

// TestSpreadCountDefaultsWhenTheCountIsNotPositive
//
//	tests: Sun.SpreadCount
//	behaviour: a count of nothing or less asks for the default spread
//	added: 2026-12-10
func TestSpreadCountDefaultsWhenTheCountIsNotPositive(t *testing.T) {
	sun := aDisc()
	if got := len(sun.SpreadCount(0)); got != spread {
		t.Errorf("a count of 0 gave %d ways, want %d", got, spread)
	}
	if got := len(sun.SpreadCount(-4)); got != spread {
		t.Errorf("a count of -4 gave %d ways, want %d", got, spread)
	}
}

// TestSpreadCountKeepsAPositiveCount
//
//	tests: Sun.SpreadCount
//	behaviour: a positive count gives that many ways
//	anti-test of: TestSpreadCountDefaultsWhenTheCountIsNotPositive
//	added: 2026-12-10
func TestSpreadCountKeepsAPositiveCount(t *testing.T) {
	if got := len(aDisc().SpreadCount(3)); got != 3 {
		t.Errorf("a count of 3 gave %d ways", got)
	}
}

// TestDiscsSeeOnlySunsDrawnAsDiscs
//
//	tests: Disced, Discs
//	behaviour: Disced keeps the suns drawn as discs, in order, and no point sun or other lamp
//	added: 2026-11-14
//
// Discs shows what they show.
func TestDiscsSeeOnlySunsDrawnAsDiscs(t *testing.T) {
	sun := aDisc()
	point := Sun{Toward: sun.Toward, Strength: maths.Grey(9),
		Size: sun.Size}
	second := aDisc()
	second.Toward = maths.V(0, 0, 1)
	suns := Disced([]Emitter{sun, point, Radar{}, second})
	if len(suns) != 2 || suns[0] != sun || suns[1] != second {
		t.Fatalf("the suns drawn as discs are %v", suns)
	}
	if got, want := Discs(suns, sun.Toward), sun.Shown(sun.Toward); got != want {
		t.Errorf("toward the sun, the discs show %v, want %v", got, want)
	}
}
