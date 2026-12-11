package texture

import (
	"math"
	"testing"

	"github.com/slayer-engine/scrith/maths"
)

// TestAStreetOfStormsHasThatManySpots
//
//	tests: Street.spots
//	behaviour: a street of three storms is three spots
//	anti-test of: TestAStreetOfNoStormsIsNone
//	added: 2026-12-10
func TestAStreetOfStormsHasThatManySpots(t *testing.T) {
	if got := (Street{Count: 3, Size: 0.1}).spots(); len(got) != 3 {
		t.Errorf("a street of 3 is %d spots", len(got))
	}
}

// TestAPointOfANumberIsANumberOfLight
//
//	tests: Banded.At, Thin.At
//	behaviour: a banded giant and a thin disc at an ordinary point give light that is a number
//	anti-test of: TestAPointOfNoNumberIsNoNumberOfLight
//	added: 2026-12-10
func TestAPointOfANumberIsANumberOfLight(t *testing.T) {
	b := Banded{Paints: []maths.Light{maths.Grey(0.2), maths.Grey(0.8)}}
	if got := b.At(maths.V(1, 0.5, 0.2)); math.IsNaN(got.R) {
		t.Errorf("a banded giant at a point is %v", got)
	}
	d := Thin{Inner: 1, Outer: 10, Hot: 6000, Bright: 1}
	if got := d.At(maths.V(3, 0, 2)); math.IsNaN(got.R) {
		t.Errorf("a thin disc at a radius is %v", got)
	}
}

// TestAPictureOfPixelsIsNotDark
//
//	tests: Picture.At
//	behaviour: a picture of pixels with colour in them is light where it is read
//	anti-test of: TestAPictureOfNoPixelsIsDark
//	added: 2026-12-10
func TestAPictureOfPixelsIsNotDark(t *testing.T) {
	if got := (Picture{Image: grid()}).At(maths.V(1, 0, 0)); got == (maths.Light{}) {
		t.Errorf("a picture of pixels is dark: %v", got)
	}
}

// TestAnAuroraOfOneColourDoesNotRunWithHeight
//
//	tests: Aurora.At
//	behaviour: an aurora whose fringe, bottom and top are one colour is that colour at every height
//	anti-test of: TestAuroraColourRunsWithHeight
//	added: 2026-12-10
func TestAnAuroraOfOneColourDoesNotRunWithHeight(t *testing.T) {
	one := maths.RGB(0.3, 1, 0.35)
	a := Aurora{Radius: 10, Low: 1, High: 3, Fringe: one, Bottom: one, Top: one}
	for _, length := range []float64{11.0, 11.4, 12.9} {
		if got := a.At(maths.V(length, 0, 0)); !near(got, one) {
			t.Errorf("at %v the aurora is %v, not %v", length, got, one)
		}
	}
}

// TestBandedWithNoRoilIsTheCleanBand
//
//	tests: Banded.At
//	behaviour: with no roil, fine roil, jets or mottle a point is the band at its latitude, noise or not
//	anti-test of: TestBandedRoilIsTheNoiseOverTheGrainAndShear
//	added: 2026-12-10
//
// Held in full: with no roil, fine roil, jets or mottle a point is the band at
// its latitude, however the noise would move it.
func TestBandedWithNoRoilIsTheCleanBand(t *testing.T) {
	b := Banded{Paints: []maths.Light{maths.Grey(0.2), maths.Grey(0.8), maths.RGB(0.9, 0.3, 0.1)}, Seed: 5}
	for _, p := range []maths.Vec{maths.V(1, 0.3, 0.2), maths.V(0.2, -0.6, 0.7)} {
		latitude, _ := b.where(p)
		if got, want := b.At(p), b.band(latitude); !near(got, want) {
			t.Errorf("at %v the band is %v, want %v", p, got, want)
		}
	}
}
