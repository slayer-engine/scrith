package moonlight

import (
	"math"
	"testing"

	"github.com/janearc/celestial/measure"
	"github.com/slayer-engine/scrith/maths"
)

// near is whether a value is within a share of what it should be.
func near(got, want, share float64) bool {
	return math.Abs(got-want) <= share*math.Abs(want)
}

// TestSunlightIsNotTheMoonsLight
//
//	tests: Sunlight, Full, Disc
//	behaviour: the sun's light is far above the full moon's at every wave, and the face's radiance is not the sun's
//	anti-test of: TestSunlightIsTheIAUsSun
//	added: 2026-12-10
//
// the face's radiance is no more the sun's than the moon's light is.
func TestSunlightIsNotTheMoonsLight(t *testing.T) {
	sun, moon, face := Sunlight(), Full(), Disc()
	for _, nm := range []int{400, 550, 700} {
		if !(sun[nm] > 1e4*moon[nm]) {
			t.Errorf("at %d nm the sun %v is not far above the moon %v",
				nm, sun[nm], moon[nm])
		}
		if near(face[nm], sun[nm], 0.5) {
			t.Errorf("at %d nm the face %v is the sun's %v", nm, face[nm],
				sun[nm])
		}
	}
}

// TestSunlightIsTheIAUsSun
//
//	tests: Sunlight
//	behaviour: sunlight totals the nominal 1361 W a square metre and is planck's law at 550 nm times the disc
//	anti-test of: TestSunlightIsNotTheMoonsLight
//	added: 2026-11-01
//
// The iau's nominal sun, worked out here in si from resolution b3's
// luminosity and radius and the codata constants, with no use of the
// package: its total light at an astronomical unit is the nominal
// solar irradiance, 1361 W a square metre (b3), and its light at
// 550 nm is planck's law there, times pi, times the disc's size.
func TestSunlightIsTheIAUsSun(t *testing.T) {
	const (
		luminosity, radius, au = 3.828e26, 6.957e8, 149597870700.0
		sigma, h, c, k         = 5.670374419e-8, 6.62607015e-34,
			299792458.0, 1.380649e-23
	)
	irradiance := luminosity / (4 * math.Pi * au * au)
	if !near(irradiance, 1361, 2e-4) {
		t.Errorf("the nominal sun gives %v W/m2 at an au", irradiance)
	}
	kelvin := math.Pow(luminosity/(4*math.Pi*radius*radius*sigma), 0.25)
	metres := 550e-9
	planck := 2 * h * c * c / math.Pow(metres, 5) /
		math.Expm1(h*c/(metres*k*kelvin)) * 1e-9
	want := planck * math.Pi * (radius / au) * (radius / au)
	if got := Sunlight()[550]; !near(got, want, 1e-9) {
		t.Errorf("sunlight at 550 nm is %v W/m2/nm, si says %v", got, want)
	}
}

// TestTheFullMoonIsNotTheWholeSun
//
//	tests: Full
//	behaviour: the full moon is under a ten-thousandth of the sun's at every wave, so the shares are applied
//	anti-test of: TestTheFullMoonIsTheSunsTimesItsAlbedoAndSize
//	added: 2026-12-10
//
// the shares are the albedo and the size.
func TestTheFullMoonIsNotTheWholeSun(t *testing.T) {
	sun, moon := Sunlight(), Full()
	for _, nm := range []int{400, 550, 700} {
		if !(moon[nm] > 0 && moon[nm] < sun[nm]/1e4) {
			t.Errorf("at %d nm the moon is %v of the sun", nm,
				moon[nm]/sun[nm])
		}
	}
}

// TestTheFullMoonIsTheSunsTimesItsAlbedoAndSize
//
//	tests: Full
//	behaviour: the full moon is the sun's light times its albedo and (radius over distance) squared, at every wave
//	anti-test of: TestTheFullMoonIsNotTheWholeSun
//	added: 2026-11-01
//
// The fact sheet's albedo, 0.12, times its radius, 1737.4 km, over its
// distance, 384,400 km, squared.
func TestTheFullMoonIsTheSunsTimesItsAlbedoAndSize(t *testing.T) {
	share := 0.12 * (1737.4 / 384400) * (1737.4 / 384400)
	sun, moon := Sunlight(), Full()
	for _, nm := range []int{400, 550, 700} {
		if !near(moon[nm], sun[nm]*share, 1e-12) {
			t.Errorf("at %d nm the moon is %v of the sun", nm,
				moon[nm]/sun[nm])
		}
	}
	if whole := 1361 * share; !near(whole, 3.34e-3, 2e-3) {
		t.Errorf("the full moon over every wavelength is %v W/m2", whole)
	}
}

// TestTheMoonsFaceIsItsLight
//
//	tests: Disc, Full
//	behaviour: the face's radiance times the disc's solid angle is the full moon's light, at every wave
//	anti-test of: TestTheMoonsFaceIsNotItsLightPerSteradian
//	added: 2026-11-01
//
// Radiance times the disc's solid angle, pi (1737.4 / 384,400) squared.
func TestTheMoonsFaceIsItsLight(t *testing.T) {
	size := 1737.4 / 384400
	face, full := Disc(), Full()
	for _, nm := range []int{420, 600, 780} {
		if !near(face[nm]*math.Pi*size*size, full[nm], 1e-12) {
			t.Errorf("at %d nm the face gives %v, the moon %v", nm,
				face[nm]*math.Pi*size*size, full[nm])
		}
	}
}

// TestTheMoonsFaceIsNotItsLightPerSteradian
//
//	tests: Disc, Full
//	behaviour: the face's radiance is far above the moon's light at the earth, the radiance spread over a tiny disc
//	anti-test of: TestTheMoonsFaceIsItsLight
//	added: 2026-12-10
func TestTheMoonsFaceIsNotItsLightPerSteradian(t *testing.T) {
	face, full := Disc(), Full()
	for _, nm := range []int{420, 600, 780} {
		if !(face[nm] > 1e4*full[nm]) {
			t.Errorf("at %d nm the face %v is not far above the light %v",
				nm, face[nm], full[nm])
		}
	}
}

// TestALowMoonIsDimmerAndRedder
//
//	tests: Spectrum.Through
//	behaviour: a moon four degrees up keeps less than one overhead, and less of its blue, so it is redder
//	anti-test of: TestThroughRefusesWhatTheAirCannotAnswer
//	added: 2026-11-01
//
// The air takes its share: a moon overhead from kilauea's 1222 m keeps
// most of its green.
func TestALowMoonIsDimmerAndRedder(t *testing.T) {
	height := measure.Metres(1222)
	high, err := Full().Through(height, measure.Radians(math.Pi/2))
	if err != nil {
		t.Fatal(err)
	}
	low, err := Full().Through(height, measure.Radians(4*math.Pi/180))
	if err != nil {
		t.Fatal(err)
	}
	above := Full()
	if !(high[550]/above[550] > 0.85) || !(low[550] < high[550]) {
		t.Errorf("green kept: %v overhead, %v low", high[550]/above[550],
			low[550]/above[550])
	}
	if !(low[700]/low[450] > high[700]/high[450]) {
		t.Error("the low moon is not redder than the high one")
	}
	if !(low.Total() < high.Total()) {
		t.Error("the low moon is not dimmer")
	}
}

// TestMoonlightIsSunlightsColour
//
//	tests: Spectrum.Picture
//	behaviour: the moon's light seen in a picture is warm of white, its red at least its blue, and neither zero
//	anti-test of: TestAnEmptySpectrumPicturesDark
//	added: 2026-11-01
func TestMoonlightIsSunlightsColour(t *testing.T) {
	seen := Full().Picture(1e5)
	if !(seen.R >= seen.B) || !(seen.B > 0) {
		t.Errorf("moonlight seen as %v", seen)
	}
}

// TestAnEmptySpectrumPicturesDark
//
//	tests: Spectrum.Picture, Spectrum.Total
//	behaviour: a spectrum with no light totals nought and pictures as no light, however the exposure
//	anti-test of: TestMoonlightIsSunlightsColour
//	added: 2026-12-10
func TestAnEmptySpectrumPicturesDark(t *testing.T) {
	empty := Spectrum{}
	if empty.Total() != 0 {
		t.Errorf("no light totals %v", empty.Total())
	}
	if seen := empty.Picture(1e5); seen != (maths.Light{}) {
		t.Errorf("no light seen as %v", seen)
	}
}
