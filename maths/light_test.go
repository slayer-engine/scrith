package maths_test

import (
	"testing"

	"github.com/slayer-engine/scrith/maths"
)

// TestLightsArithmetic
//
//	tests: RGB, Light.Add, Light.Scale, Light.Times
//	behaviour: light adds, scales and multiplies part by part, as worked by hand
//	added: 2026-11-01
func TestLightsArithmetic(test *testing.T) {
	first, tint := light(test, "a"), light(test, "tint")
	grey := maths.Grey(picked(test, "half"))
	if got, want := maths.RGB(unity, unity, unity), maths.Grey(unity); got != want {
		test.Errorf("rgb of three ones is %v, not grey %v", got, want)
	}
	if got, want := first.Add(grey), light(test, "a plus half grey"); got != want {
		test.Errorf("add: %v, want %v", got, want)
	}
	if got, want := first.Scale(picked(test, "doubling")), light(test, "a doubled"); got != want {
		test.Errorf("scale: %v, want %v", got, want)
	}
	if got, want := first.Times(tint), light(test, "a through the tint"); got != want {
		test.Errorf("times: %v, want %v", got, want)
	}
}

// TestGreyIsTheSameOfAllThree
//
//	tests: Grey
//	behaviour: grey is the same amount of red, green and blue
//	added: 2026-11-01
func TestGreyIsTheSameOfAllThree(test *testing.T) {
	half := picked(test, "half")
	if got := maths.Grey(half); got.R != half || got.G != half || got.B != half {
		test.Errorf("grey of a half is %v", got)
	}
}

// TestLuminanceIsTheEyesWeighting
//
//	tests: Light.Luminance
//	behaviour: the luminance of each pure part is its Rec. 709 weight
//	added: 2026-11-01
func TestLuminanceIsTheEyesWeighting(test *testing.T) {
	for part, want := range map[maths.Light]float64{
		maths.RGB(unity, nought, nought): picked(test, "weight-red"),
		maths.RGB(nought, unity, nought): picked(test, "weight-green"),
		maths.RGB(nought, nought, unity): picked(test, "weight-blue"),
	} {
		if got := part.Luminance(); got != want {
			test.Errorf("%v looks %v, want %v", part, got, want)
		}
	}
}
