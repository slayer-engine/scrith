package texture

import (
	"math"
	"testing"

	"github.com/slayer-engine/scrith/maths"
)

// peakByHand is the profile r^-3/4 (1 - r^-1/2)^1/4 at its peak, worked
// from the derivative, not from the code. the log of the profile is
// -3/4 ln r + 1/4 ln(1 - r^-1/2), and it is flat where 3/r = (1/2)
// r^-3/2 / (1 - r^-1/2), which is 3 = 3.5 r^-1/2, so r^-1/2 is 6/7.
//
// so r is 49/36. there r^-3/4 is (6/7)^1.5 and the second factor is
// (1 - 6/7)^1/4 = 7^-1/4, so the peak is (6/7)^1.5 * 7^-1/4, which bc
// gives as 0.48787133923227617.
var peakByHand = math.Pow(6.0/7, 1.5) * math.Pow(7, -0.25)

// shares are the profile over its peak at some radii, from bc:
// e(-0.75*l(r)) * e(0.25*l(1 - sqrt(1/r))) / 0.48787133923227617. each is
// below one, since the peak is the largest.
var shares = []struct{ r, share float64 }{
	{1.2, 0.9712913712267185},
	{1.45, 0.9953826544437553},
	{2, 0.8966016358667303},
	{4, 0.6093856204353388},
	{10, 0.3314534621914452},
	{25, 0.1733852642550332},
}

// TestThinProfileIsNothingAtAndInsideTheEdge
//
//	tests: profile
//	behaviour: the profile is zero at the inner edge and inside it, and not a number there would be
//	anti-test of: TestThinProfilePeaksWhereTheDerivativeSays
//	added: 2026-11-01
//
// The profile is zero at the inner edge and inside it, and not a number there
// would be: the square root of a share above one leaves a negative to take the
// fourth root of.
func TestThinProfileIsNothingAtAndInsideTheEdge(t *testing.T) {
	for _, r := range []float64{1, 0.999, 0.5, 0, -3} {
		if got := profile(r); got != 0 {
			t.Errorf("the profile at %v is %v", r, got)
		}
	}
}

// TestThinProfilePeaksWhereTheDerivativeSays
//
//	tests: profile
//	behaviour: the profile peaks at 49/36 of the inner radius, as the derivative says, and falls off either side
//	anti-test of: TestThinProfileIsNothingAtAndInsideTheEdge
//	added: 2026-11-01
//
// Held in full: the profile peaks at 49/36 of the inner radius at the value
// worked from its derivative, and falls away either side.
//
// The profile peaks at 49/36 of the inner radius at the value worked
// from its derivative, and the shares of the peak at other radii are
// bc's. the peak is the largest: either side of it, a hundredth, is
// less.
func TestThinProfilePeaksWhereTheDerivativeSays(t *testing.T) {
	if got := profile(49.0 / 36); !within(got, peakByHand, 1e-15) {
		t.Errorf("the profile at 49/36 is %v, worked by hand %v", got, peakByHand)
	}
	if !within(peak, peakByHand, 1e-15) {
		t.Errorf("the peak is %v, worked by hand %v", peak, peakByHand)
	}
	for _, r := range []float64{49.0/36 - 0.01, 49.0/36 + 0.01} {
		if got := profile(r); !(got < peakByHand) {
			t.Errorf("the profile at %v is %v, not below the peak", r, got)
		}
	}
	for _, c := range shares {
		if got := profile(c.r) / peakByHand; !within(got, c.share, 1e-12) {
			t.Errorf("the profile at %v is %v of the peak, bc says %v", c.r, got, c.share)
		}
	}
}

// TestThinTemperatureIsTheShareOfHot
//
//	tests: Thin.temperature
//	behaviour: the temperature is Hot times the share of the peak at the radius in inner radii, Hot at the peak
//	anti-test of: TestThinTemperatureIsNothingOutsideTheDisc
//	added: 2026-11-01
//
// Held in full: the temperature is Hot times the share of the peak at the
// radius in inner radii, Hot itself at the peak.
//
// The temperature is Hot times the share of the peak at the radius in inner
// radii, so with an inner radius of 2 the radius 2r gives the share at r.
func TestThinTemperatureIsTheShareOfHot(t *testing.T) {
	d := Thin{Inner: 2, Outer: 60, Hot: 25000, Bright: 1}
	for _, c := range shares {
		if got, want := d.temperature(2*c.r), 25000*c.share; !within(got, want, 1e-8) {
			t.Errorf("at %v inner radii the temperature is %v, want %v", c.r, got, want)
		}
	}
	if got := d.temperature(2 * 49.0 / 36); got != 25000 {
		t.Errorf("at the peak the temperature is %v, not the hottest", got)
	}
}

// TestThinTemperatureIsNothingOutsideTheDisc
//
//	tests: Thin.temperature
//	behaviour: the temperature is zero at and inside the inner edge, past the outer, and with no inner radius
//	anti-test of: TestThinTemperatureIsTheShareOfHot
//	added: 2026-12-10
//
// Held in full: the temperature is zero at and inside the inner edge and past
// the outer, and zero with no inner radius, never not a number.
func TestThinTemperatureIsNothingOutsideTheDisc(t *testing.T) {
	d := Thin{Inner: 2, Outer: 60, Hot: 25000, Bright: 1}
	for _, r := range []float64{0, 1, 2, 60.5, 100} {
		if got := d.temperature(r); got != 0 {
			t.Errorf("at %v the temperature is %v, not nought", r, got)
		}
	}
	for _, inner := range []float64{0, -1} {
		bad := Thin{Inner: inner, Outer: 60, Hot: 25000, Bright: 1}
		for _, r := range []float64{0, 0.5, 3} {
			if got := bad.temperature(r); got != 0 {
				t.Errorf("an inner radius of %v at %v is %v kelvin", inner, r, got)
			}
		}
	}
}

// thinPeakDisc is a disc of the Hot given, asked at its peak, where the
// temperature is Hot to the last digit and the share of Hot is one, so a lit
// disc is of a luminance of one (one to the fourth).
func thinPeakDisc(t *testing.T, hot float64) maths.Light {
	t.Helper()
	d := Thin{Inner: 1, Outer: 10, Hot: hot, Bright: 1}
	if k := d.temperature(49.0 / 36); k != hot {
		t.Fatalf("the peak of a disc of %v is %v kelvin", hot, k)
	}
	return d.At(maths.V(49.0/36, 0, 0))
}

// TestThinDiscIsDarkBelowFiveHundredKelvin
//
//	tests: Thin.At
//	behaviour: a disc whose peak is under 500 kelvin is dark
//	anti-test of: TestThinDiscIsLitFromFiveHundredKelvin
//	added: 2026-11-01
func TestThinDiscIsDarkBelowFiveHundredKelvin(t *testing.T) {
	if got := thinPeakDisc(t, 499); got != (maths.Light{}) {
		t.Errorf("a disc of 499 kelvin is lit: %v", got)
	}
}

// TestThinDiscIsLitFromFiveHundredKelvin
//
//	tests: Thin.At
//	behaviour: a disc whose peak is 500 kelvin or more is lit, to a luminance of one
//	anti-test of: TestThinDiscIsDarkBelowFiveHundredKelvin
//	added: 2026-11-01
func TestThinDiscIsLitFromFiveHundredKelvin(t *testing.T) {
	for _, hot := range []float64{500, 500.5, 501} {
		if got := thinPeakDisc(t, hot); !within(got.Luminance(), 1, 1e-9) {
			t.Errorf("a disc of %v kelvin has a luminance of %v, not 1", hot, got.Luminance())
		}
	}
}

// TestThinDiscIsBrightAsTheFourthPowerOfItsShare
//
//	tests: Thin.At
//	behaviour: a smooth disc is as bright as the fourth power of its temperature over the hottest, in any colour
//	anti-test of: TestThinDiscIsNotAsBrightAsItsShare
//	added: 2026-11-01
//
// A smooth disc is as bright as the fourth power of its temperature over
// the hottest, whatever its colour: the colour is at unit luminance.
//
// with Bright of 3 the luminance at r is 3 times the share to the
// fourth, by bc: 0.6462463565813805 at 2, 0.1379014422046468 at 4,
// 0.8900166314577877 at 1.2.
func TestThinDiscIsBrightAsTheFourthPowerOfItsShare(t *testing.T) {
	d := Thin{Inner: 1, Outer: 25, Hot: 25000, Bright: 3}
	for _, c := range []struct{ r, fourth float64 }{
		{2, 0.6462463565813805}, {4, 0.1379014422046468}, {1.2, 0.8900166314577877},
	} {
		got := d.At(maths.V(0, 0, c.r)).Luminance()
		if want := 3 * c.fourth; !within(got, want, 1e-9*want) {
			t.Errorf("at %v the luminance is %v, want %v", c.r, got, want)
		}
	}
}

// TestThinDiscIsNotAsBrightAsItsShare
//
//	tests: Thin.At
//	behaviour: at four inner radii a disc is under half as bright as its share of the peak: a fourth power
//	anti-test of: TestThinDiscIsBrightAsTheFourthPowerOfItsShare
//	added: 2026-12-10
//
// Held in full: at four inner radii a disc is under half as bright as the
// share of its peak, for it is the fourth power of the share.
func TestThinDiscIsNotAsBrightAsItsShare(t *testing.T) {
	d := Thin{Inner: 1, Outer: 25, Hot: 25000, Bright: 3}
	share := profile(4) / peakByHand
	if got := d.At(maths.V(0, 0, 4)).Luminance(); !(got < 3*share/2) {
		t.Errorf("the luminance is %v, not under half of %v", got, 3*share)
	}
}
