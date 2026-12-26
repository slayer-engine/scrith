package wake

import (
	"math"
	"testing"

	"github.com/slayer-engine/scrith/maths"
)

// highestBeside is the tallest the water stands within so many metres aft of
// a stem at nought, outside an upright bow of a half angle.
func highestBeside(raised *Raised, angle, reach float64) float64 {
	var most float64
	for back := 0.0; back < reach; back += 0.02 {
		for off := 0.1; off < reach; off += 0.05 {
			most = math.Max(most,
				raised.At(-back, back*math.Tan(angle)+off).Height)
		}
	}
	return most
}

// bowWave is the height of the bow wave of an upright wedge as Noblesse,
// Delhommeau, Guilbaud, Hendrix and Yang give it from thin-ship theory and
// their fit to measurements: Z g/V² = 2.2/(1+F) tan a/cos a, F being
// V/sqrt(g D) and D the draught.
func bowWave(angle, draught, speed float64) float64 {
	froude := speed / math.Sqrt(gravity*draught)
	return speed * speed / gravity * 2.2 / (1 + froude) *
		math.Tan(angle) / math.Cos(angle)
}

// TestBowWaveStandsAsHighAsItIsMeasured
//
//	tests: Body.Raise, Body.raise, Raised.lay, Raised.At
//	behaviour: a ten-degree wedge's bow wave is within a quarter of the fit
//	anti-test of: TestFinerBowRaisesALowerWave
//	added: 2026-12-23
func TestBowWaveStandsAsHighAsItIsMeasured(t *testing.T) {
	const angle, draught = 10 * math.Pi / 180, 1.0
	for _, speed := range []float64{4.7, 6.3} {
		raised := raisedBy(t, wedge(angle, 6, 20, draught), speed)
		got := highestBeside(raised, angle, 5)
		want := bowWave(angle, draught, speed)
		if math.Abs(got-want) > want/4 {
			t.Errorf("at %.1f metres a second the bow wave stands %.3f "+
				"metres, not %.3f", speed, got, want)
		}
	}
}

// TestFinerBowRaisesALowerWave
//
//	tests: Body.Raise, Raised.At
//	behaviour: a bow of half the angle raises half the wave, not the same one
//	anti-test of: TestBowWaveStandsAsHighAsItIsMeasured
//	added: 2026-12-23
func TestFinerBowRaisesALowerWave(t *testing.T) {
	const angle, speed = 10 * math.Pi / 180, 4.7
	full := highestBeside(raisedBy(t, wedge(angle, 6, 20, 1), speed),
		angle, 5)
	fine := highestBeside(raisedBy(t, wedge(angle/2, 6, 20, 1), speed),
		angle/2, 5)
	if part := fine / full; part < 0.4 || part > 0.62 {
		t.Fatalf("half the angle raises %.3f of the wave", part)
	}
}

// unevenness is the most the water on one side of the track differs from
// that on the other, and the most it stands anywhere looked at.
func unevenness(raised *Raised) (apart, most float64) {
	for back := -12.0; back < 30; back += 0.37 {
		for off := 1.2; off < 9; off += 0.31 {
			port, starboard := raised.At(-back, -off).Height,
				raised.At(-back, off).Height
			apart = math.Max(apart, math.Abs(port-starboard))
			most = math.Max(most, math.Max(math.Abs(port),
				math.Abs(starboard)))
		}
	}
	return apart, most
}

// TestEvenBodyRaisesTheSameWavesOnBothSides
//
//	tests: Body.Raise, Raised.At
//	behaviour: an upright wedge's port and starboard waves mirror each other
//	anti-test of: TestLeaningBodyRaisesOtherWavesOnEachSide
//	added: 2026-12-23
func TestEvenBodyRaisesTheSameWavesOnBothSides(t *testing.T) {
	apart, most := unevenness(raisedBy(t, wedge(0.2, 5, 18, 0.8), 5))
	if apart > 0.02*most {
		t.Fatalf("the sides differ by %.4f of %.4f metres", apart, most)
	}
}

// TestLeaningBodyRaisesOtherWavesOnEachSide
//
//	tests: Body.Raise, Raised.At
//	behaviour: the same wedge heeled 20 degrees raises uneven waves
//	anti-test of: TestEvenBodyRaisesTheSameWavesOnBothSides
//	added: 2026-12-23
func TestLeaningBodyRaisesOtherWavesOnEachSide(t *testing.T) {
	leaning := tilted(wedge(0.2, 5, 18, 0.8), 20*math.Pi/180)
	apart, most := unevenness(raisedBy(t, leaning, 5))
	if apart < 0.1*most {
		t.Fatalf("the sides differ by only %.4f of %.4f metres", apart,
			most)
	}
}

// TestPatternHasNoStepWhereItsWindowsMeet
//
//	tests: Raised.At, Raised.Steepest, Raised.Reach, Window.bounds
//	behaviour: across every border it climbs as its slope says, within bounds
//	anti-test of: TestPatternEndsInStillWater
//	added: 2026-12-23
func TestPatternHasNoStepWhereItsWindowsMeet(t *testing.T) {
	raised := raisedBy(t, wedge(0.2, 5, 18, 0.8), 5)
	const step = 0.003
	for place := -280.0; place < 60; place += step {
		one := raised.At(place, 0.1*place+0.3)
		other := raised.At(place+step, 0.1*(place+step)+0.3)
		climb := other.Height - one.Height
		said := step / 2 * (one.Ahead + other.Ahead +
			0.1*(one.Across+other.Across))
		if math.Abs(climb-said) > 2e-5 {
			t.Fatalf("at %.3f it climbs %.6f where its slope says %.6f",
				place, climb, said)
		}
		if math.Abs(one.Height) > raised.Reach() ||
			math.Hypot(one.Ahead, one.Across) > raised.Steepest() {
			t.Fatalf("at %.3f it is %+v, over its bounds %v and %v", place,
				one, raised.Reach(), raised.Steepest())
		}
	}
}

// TestPatternEndsInStillWater
//
//	tests: Raised.At, Raised.Bounds, Raised.Windows
//	behaviour: outside its bounds the water is flat, and inside it is not
//	anti-test of: TestPatternHasNoStepWhereItsWindowsMeet
//	added: 2026-12-23
func TestPatternEndsInStillWater(t *testing.T) {
	raised := raisedBy(t, wedge(0.2, 5, 18, 0.8), 5)
	bounds := raised.Bounds()
	if long := bounds.Max.X - bounds.Min.X; math.Abs(long-20*18) > 1 {
		t.Errorf("the pattern is %.1f metres long", long)
	}
	for _, out := range []maths.Vec{bounds.Min, bounds.Max} {
		if got := raised.At(out.X, 0); got != (Rise{}) {
			t.Errorf("at %.1f ahead the water is %+v", out.X, got)
		}
		if got := raised.At(-20, out.Z); got != (Rise{}) {
			t.Errorf("at %.1f to starboard the water is %+v", out.Z, got)
		}
	}
	if got := raised.At(-40, 0); got.Height == 0 ||
		len(raised.Windows()) != len(nested)+1 {
		t.Errorf("behind the body the water is %+v", got)
	}
}

// TestPatternNeitherMakesNorLosesWater
//
//	tests: Body.Raise
//	behaviour: the pattern's mean height is under a hundredth of its reach
//	anti-test of: TestBodyStandingStillOrDryRaisesNothing
//	added: 2026-12-23
func TestPatternNeitherMakesNorLosesWater(t *testing.T) {
	raised := raisedBy(t, wedge(0.2, 5, 18, 0.8), 5)
	outer := raised.Windows()[0]
	var sum float64
	for _, weight := range outer.Weights {
		sum += float64(weight)
	}
	mean := sum / float64(len(outer.Weights))
	if math.Abs(mean) > raised.Reach()/100 || raised.Reach() == 0 {
		t.Fatalf("the mean is %.5f metres, the reach %.3f", mean,
			raised.Reach())
	}
}

// TestBodyStandingStillOrDryRaisesNothing
//
//	tests: Body.Raise, Raised.Bounds
//	behaviour: with no speed, or no water touched, there is no pattern
//	anti-test of: TestPatternNeitherMakesNorLosesWater
//	added: 2026-12-23
func TestBodyStandingStillOrDryRaisesNothing(t *testing.T) {
	still := raisedBy(t, wedge(0.2, 5, 18, 0.8), 0)
	dry := raisedBy(t, box(-1, 1, -1, 1, 0.5, 2), 9)
	for name, raised := range map[string]*Raised{"still": still,
		"dry": dry} {
		if raised.At(-1, 1) != (Rise{}) || raised.Reach() != 0 ||
			raised.Steepest() != 0 ||
			raised.Bounds() != maths.EmptyBounds() {
			t.Errorf("a %s body raises %+v", name, raised.Bounds())
		}
	}
}

// TestRaiseRefusesASpeedNoBodyHas
//
//	tests: Body.Raise
//	behaviour: a speed under nought, without end or no number is refused
//	anti-test of: TestFasterBodyRaisesLongerWaves
//	added: 2026-12-23
func TestRaiseRefusesASpeedNoBodyHas(t *testing.T) {
	body := bodyOf(t, box(-1, 1, -0.3, 0.3, -0.5, 0.5))
	for _, speed := range []float64{-1, math.Inf(1), math.NaN()} {
		if _, err := body.Raise(speed, Water{}); err == nil {
			t.Errorf("a speed of %v was taken", speed)
		}
		for _, water := range []Water{{Stirred: speed}, {Foams: speed},
			{Lasts: speed}} {
			if _, err := body.Raise(1, water); err == nil {
				t.Errorf("water that is %+v was taken", water)
			}
		}
	}
}

// TestFasterBodyRaisesLongerWaves
//
//	tests: Body.Raise
//	behaviour: from 3 to 4.5 metres a second the waves aft grow as the square
//	anti-test of: TestRaiseRefusesASpeedNoBodyHas
//	added: 2026-12-23
func TestFasterBodyRaisesLongerWaves(t *testing.T) {
	length := func(speed float64) float64 {
		raised := raisedBy(t, wedge(0.2, 3, 8, 0.4), speed)
		var crossings []float64
		before := raised.At(-20, 0).Height
		for back := 20.02; back < 90; back += 0.02 {
			here := raised.At(-back, 0).Height
			if before < 0 && here >= 0 {
				crossings = append(crossings, back)
			}
			before = here
		}
		count := len(crossings) - 1
		if count < 2 {
			t.Fatalf("at %v only %d waves trail", speed, count)
		}
		return (crossings[count] - crossings[0]) / float64(count)
	}
	grown := length(4.5) / length(3)
	if math.Abs(grown-2.25) > 0.15 {
		t.Fatalf("the waves grow %.3f times, not 2.25", grown)
	}
}
